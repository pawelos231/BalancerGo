package app

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strconv"

	"load-balancer/http/contract"
	"load-balancer/internal/experiment/scenario"
	scenariomodels "load-balancer/internal/experiment/scenario/models"
)

const maxSeriesPlanBytes = 1 << 20

// Each attempt uses the existing series execution loop and an independently
// compiled plan. Variants group configuration dimensions, not seeds/repetitions.
type seriesAttempt struct {
	loaded        loadedScenario
	variantID     string
	scenarioLabel string
	algorithm     string
	weightPolicy  string
	seed          int64
	repetition    int
}

func runScenarioMatrix(ctx context.Context, options configuration, stdout io.Writer) error {
	attempts, index, err := loadScenarioMatrix(options.seriesPlanPath)
	if err != nil {
		return err
	}
	writer, err := openCLIRecording(ctx, options)
	if err != nil {
		return err
	}
	defer writer.close()
	return executeSeriesAttempts(ctx, options, stdout, attempts, index, writer)
}

// Preflight resolves every relative source and compiles every combination
// before output directories, durable plan checkpoints or model work begin.
func loadScenarioMatrix(path string) ([]seriesAttempt, *contract.ExperimentSeriesReport, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, nil, fmt.Errorf("read series plan: %w", err)
	}
	document, readErr := io.ReadAll(io.LimitReader(file, maxSeriesPlanBytes+1))
	closeErr := file.Close()
	if readErr != nil {
		return nil, nil, fmt.Errorf("read series plan: %w", readErr)
	}
	if closeErr != nil {
		return nil, nil, closeErr
	}
	if len(document) > maxSeriesPlanBytes {
		return nil, nil, fmt.Errorf("series plan exceeds the %d-byte limit", maxSeriesPlanBytes)
	}
	plan, err := decodeSeriesPlan(document)
	if err != nil {
		return nil, nil, err
	}
	algorithms, weights := plan.Algorithms, plan.WeightPolicies
	if len(algorithms) == 0 {
		algorithms = []string{""}
	}
	if len(weights) == 0 {
		weights = []string{""}
	}
	payloads := make([]*int, 0, len(plan.PayloadBytesPerClient))
	for _, payload := range plan.PayloadBytesPerClient {
		value := payload
		payloads = append(payloads, &value)
	}
	if len(payloads) == 0 {
		payloads = []*int{nil}
	}
	explicitSeeds := make([]int64, len(plan.Seeds))
	for i, text := range plan.Seeds {
		explicitSeeds[i], _ = strconv.ParseInt(text, 10, 64)
	}
	attempts := make([]seriesAttempt, 0)
	variant := 0
	for _, sourcePath := range plan.Scenarios {
		resolved := sourcePath
		if !filepath.IsAbs(resolved) {
			resolved = filepath.Join(filepath.Dir(path), resolved)
		}
		base, err := loadScenarioFile(resolved)
		if err != nil {
			return nil, nil, fmt.Errorf("series plan scenario %q: %w", sourcePath, err)
		}
		for _, algorithm := range algorithms {
			for _, weight := range weights {
				for _, payload := range payloads {
					variant++
					loaded, err := matrixVariant(base, algorithm, weight, payload)
					if err != nil {
						return nil, nil, fmt.Errorf("series plan variant %d for %q: %w", variant, sourcePath, err)
					}
					label := sourcePath
					if payload != nil {
						label += " [payloadBytesPerClient=" + strconv.Itoa(*payload) + "]"
					}
					seeds := []int64{loaded.definition.Fixed.Execution.Seed}
					if len(explicitSeeds) != 0 {
						seeds = explicitSeeds
					}
					seedRepetitions := make(map[int64]int)
					for _, seed := range seeds {
						for range plan.Repetitions {
							seedRepetitions[seed]++
							seeded, err := scenarioForSeed(loaded, seed)
							if err != nil {
								return nil, nil, err
							}
							initial, _ := seeded.plan.StateAt(0)
							attempts = append(attempts, seriesAttempt{
								loaded:        seeded,
								seed:          seed,
								variantID:     fmt.Sprintf("variant-%04d", variant),
								scenarioLabel: label,
								algorithm:     initial.LoadBalancer.Algorithm,
								weightPolicy:  seeded.plan.Fixed().BaseWeights.Policy,
								repetition:    seedRepetitions[seed],
							})
						}
					}
				}
			}
		}
	}
	seeds := make([]int64, len(attempts))
	for i, attempt := range attempts {
		seeds[i] = attempt.seed
	}
	index := newSeriesIndex(attempts[0].loaded.document, seeds)
	index.SeriesPlan = append(json.RawMessage(nil), document...)
	for i, attempt := range attempts {
		setAttemptMetadata(&index.Runs[i], attempt)
	}
	return attempts, index, nil
}

func matrixVariant(base loadedScenario, algorithm, weight string, payload *int) (loadedScenario, error) {
	definition, err := scenario.DecodeDocument(base.document)
	if err != nil {
		return loadedScenario{}, err
	}
	if payload != nil {
		// Replacing a stochastic payload binding with a scalar would silently
		// change its random-stream contract. Require a deliberate input edit.
		for _, state := range base.plan.Normalized().States {
			for _, group := range state.ClientGroups {
				if group.SourceMode == scenariomodels.SourceSYNOnly {
					continue
				}
				if group.Stream.BytesProfile != "" {
					return loadedScenario{}, fmt.Errorf("payload override is incompatible with TCP group %q bytesProfile", group.ID)
				}
				for _, override := range group.Overrides {
					if override.Stream.BytesProfile != "" {
						return loadedScenario{}, fmt.Errorf("payload override is incompatible with TCP client %q/%d bytesProfile", group.ID, override.Index)
					}
				}
			}
		}
	}
	if weight != "" {
		definition.Fixed.BaseWeights = &scenariomodels.BaseWeightConfig{Policy: weight}
	}
	for key, state := range definition.States {
		if algorithm != "" {
			state.Resources.LoadBalancer.Algorithm = algorithm
		}
		if payload != nil {
			for groupIndex := range state.Workload.ClientGroups {
				group := &state.Workload.ClientGroups[groupIndex]
				if group.SourceMode != nil && *group.SourceMode == scenariomodels.SourceSYNOnly {
					continue
				}
				group.Stream.Bytes = payload
				group.Stream.BytesProfile = nil
				for i := range group.Overrides {
					group.Overrides[i].Stream.Bytes = payload
					group.Overrides[i].Stream.BytesProfile = nil
				}
			}
		}
		definition.States[key] = state
	}
	return compileSeriesScenario(definition)
}

func compileSeriesScenario(definition scenariomodels.Scenario) (loadedScenario, error) {
	plan, err := scenario.Compile(definition)
	if err != nil {
		return loadedScenario{}, err
	}
	document, err := scenario.EncodeDocument(definition)
	if err != nil {
		return loadedScenario{}, err
	}
	return loadedScenario{
		document:   document,
		definition: definition,
		plan:       plan,
	}, nil
}

func scenarioForSeed(base loadedScenario, seed int64) (loadedScenario, error) {
	definition := base.definition
	definition.Fixed.Execution.Seed = seed
	return compileSeriesScenario(definition)
}

func setAttemptMetadata(entry *contract.ExperimentSeriesRun, attempt seriesAttempt) {
	entry.VariantID, entry.Scenario = attempt.variantID, attempt.scenarioLabel
	entry.Algorithm, entry.WeightPolicy = attempt.algorithm, attempt.weightPolicy
	entry.Repetition = attempt.repetition
}
