package app

import (
	"bytes"
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	"load-balancer/http/contract"
	"load-balancer/internal/experiment/scenario"
	scenariomodels "load-balancer/internal/experiment/scenario/models"
	"load-balancer/internal/randomness"
	"load-balancer/internal/results/storage"
	"load-balancer/internal/test-support"
)

func matrixScenarioFile(t *testing.T, directory, name string, input scenariomodels.Scenario) string {
	t.Helper()
	document, err := scenario.EncodeDocument(input)
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(directory, name)
	if err := os.WriteFile(path, document, 0600); err != nil {
		t.Fatal(err)
	}
	return path
}

func matrixPlanFile(t *testing.T, directory string, plan any) string {
	t.Helper()
	document, err := json.Marshal(plan)
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(directory, "matrix.json")
	if err := os.WriteFile(path, document, 0600); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestMatrixPreflightBuildsRelativeCartesianAttemptsWithExactMetadata(t *testing.T) {
	directory := t.TempDir()
	input := testsupport.Scenario()
	input.Fixed.Execution.Duration = 10 * time.Millisecond
	matrixScenarioFile(t, directory, "first.json", input)
	input.Fixed.Execution.Seed = 99
	matrixScenarioFile(t, directory, "second.json", input)
	planPath := matrixPlanFile(t, directory, seriesPlan{
		SeriesPlanVersion: 1,
		Scenarios:         []string{"first.json", "second.json"},
		Algorithms:        []string{"roundRobin", "leastConnections"},
		Seeds:             []string{"9007199254740993", "-9223372036854775808"},
		Repetitions:       2,
	})
	attempts, index, err := loadScenarioMatrix(planPath)
	if err != nil {
		t.Fatal(err)
	}
	if len(attempts) != 16 || len(index.Runs) != 16 || len(index.SeriesPlan) == 0 {
		t.Fatalf("matrix product = %d, %+v", len(attempts), index)
	}
	variants := make(map[string]int)
	for i, attempt := range attempts {
		entry := index.Runs[i]
		variants[entry.VariantID]++
		if entry.VariantID == "" || entry.Scenario == "" || entry.Algorithm == "" || entry.WeightPolicy != "manual" ||
			entry.Seed != strconv.FormatInt(attempt.seed, 10) || entry.Repetition < 1 || entry.Repetition > 2 {
			t.Fatalf("attempt metadata = %+v", entry)
		}
		if attempt.loaded.definition.Fixed.Execution.Seed != attempt.seed {
			t.Fatal("compiled attempt lost exact seed")
		}
		for _, state := range attempt.loaded.plan.Normalized().States {
			if state.LoadBalancer.Algorithm != entry.Algorithm {
				t.Fatal("algorithm override omitted a timeline state")
			}
		}
	}
	if len(variants) != 4 {
		t.Fatalf("seeds/repetitions became separate variants: %+v", variants)
	}
	for _, count := range variants {
		if count != 4 {
			t.Fatalf("variant has %d attempts, want four", count)
		}
	}
	if index.Runs[0].Seed != "9007199254740993" || index.Runs[2].Seed != "-9223372036854775808" {
		t.Fatal("seed order or precision changed")
	}
}

func TestMatrixPayloadAndWeightsPreserveSYNOnlyAndAllStates(t *testing.T) {
	directory := t.TempDir()
	input := testsupport.Scenario()
	input.Fixed.Execution.Duration = 20 * time.Millisecond
	initial := input.States["0"]
	synOnly := scenariomodels.SourceSYNOnly
	initial.Workload.ClientGroups = append(initial.Workload.ClientGroups, scenariomodels.ClientGroup{
		ID:         "probe",
		Count:      1,
		SourceMode: &synOnly,
	})
	input.States["0"] = initial
	input.States["10000000"] = initial
	matrixScenarioFile(t, directory, "mixed.json", input)
	path := matrixPlanFile(t, directory, seriesPlan{
		SeriesPlanVersion:     1,
		Scenarios:             []string{"mixed.json"},
		Algorithms:            []string{"leastConnections"},
		WeightPolicies:        []string{"manual", "auto"},
		PayloadBytesPerClient: []int{7, 13},
		Repetitions:           1,
	})
	attempts, index, err := loadScenarioMatrix(path)
	if err != nil {
		t.Fatal(err)
	}
	if len(attempts) != 4 {
		t.Fatalf("payload/weight product=%d", len(attempts))
	}
	labels := make(map[string]bool)
	for i, attempt := range attempts {
		labels[index.Runs[i].Scenario] = true
		if !strings.Contains(index.Runs[i].Scenario, "payloadBytesPerClient=") {
			t.Fatal("scenario label omitted payload dimension")
		}
		for _, state := range attempt.loaded.plan.Normalized().States {
			if state.LoadBalancer.Algorithm != "leastConnections" {
				t.Fatal("later state retained another algorithm")
			}
			for _, group := range state.ClientGroups {
				if group.SourceMode == scenariomodels.SourceSYNOnly {
					if group.Stream.Bytes == 7 || group.Stream.Bytes == 13 {
						t.Fatal("payload override changed SYN-only source settings")
					}
					continue
				}
				if group.Stream.Bytes != 7 && group.Stream.Bytes != 13 {
					t.Fatalf("TCP payload not overridden: %+v", group.Stream)
				}
				for _, override := range group.Overrides {
					if override.Stream.Bytes != group.Stream.Bytes {
						t.Fatal("individual TCP override escaped payload dimension")
					}
				}
			}
		}
	}
	if len(labels) != 2 {
		t.Fatalf("payload labels were merged: %+v", labels)
	}
}

func TestMatrixRejectsMalformedOrOversizedPlansBeforeArtifacts(t *testing.T) {
	for _, document := range []string{
		`{"seriesPlanVersion":1,"seriesPlanVersion":1,"scenarios":["input.json"]}`,
		`{"seriesPlanVersion":1,"scenarios":["input.json"],"unknown":true}`,
		`{"seriesPlanVersion":1,"scenarios":[]}`,
		`{"seriesPlanVersion":1,"scenarios":["input.json"],"algorithms":[]}`,
		`{"seriesPlanVersion":1,"scenarios":["input.json"],"seeds":[1]}`,
		`{"seriesPlanVersion":1,"scenarios":["input.json"],"seeds":["9223372036854775808"]}`,
		`{"seriesPlanVersion":1,"scenarios":["input.json"],"payloadBytesPerClient":[null]}`,
		`{"seriesPlanVersion":1,"scenarios":["input.json"],"payloadBytesPerClient":[1.5]}`,
		`{"seriesPlanVersion":1,"scenarios":["input.json"],"repetitions":101}`,
		`{"seriesPlanVersion":1,"scenarios":["input.json"],"seeds":["1","2","3"],"repetitions":100}`,
	} {
		if _, err := decodeSeriesPlan([]byte(document)); err == nil {
			t.Fatalf("invalid plan accepted: %s", document)
		}
	}
	directory := t.TempDir()
	matrixScenarioFile(t, directory, "input.json", testsupport.Scenario())
	path := matrixPlanFile(t, directory, seriesPlan{
		SeriesPlanVersion: 1,
		Scenarios:         []string{"input.json"},
		Algorithms:        []string{"roundRobin", "invalid"},
		Repetitions:       1,
	})
	outputDirectory := filepath.Join(directory, "output")
	var output bytes.Buffer
	if err := runScenarioMatrix(context.Background(), configuration{
		seriesPlanPath:  path,
		outputDirectory: outputDirectory,
	}, &output); err == nil {
		t.Fatal("invalid later variant passed preflight")
	}
	if _, err := os.Stat(outputDirectory); !os.IsNotExist(err) || output.Len() != 0 {
		t.Fatalf("rejected plan created artifacts: %v, %s", err, output.String())
	}
	seeds := make([]string, storage.MaxSeriesAttempts+1)
	for i := range seeds {
		seeds[i] = "1"
	}
	if _, err := parseSeriesSeeds(strings.Join(seeds, ",")); err == nil {
		t.Fatal("legacy seed admission exceeded the attempt limit")
	}
}

func TestMatrixRejectsTCPRandomPayloadBindingBeforeOutput(t *testing.T) {
	directory := t.TempDir()
	input := testsupport.Scenario()
	input.Fixed.RandomProfiles = map[string]randomness.Profile{
		"payload": {
			Kind:  randomness.KindConstant,
			Unit:  randomness.UnitBytes,
			Value: testsupport.Pointer("7"),
		},
	}
	input.Fixed.Workload.Defaults.BytesProfile = "payload"
	matrixScenarioFile(t, directory, "random.json", input)
	path := matrixPlanFile(t, directory, seriesPlan{
		SeriesPlanVersion:     1,
		Scenarios:             []string{"random.json"},
		PayloadBytesPerClient: []int{13},
		Repetitions:           1,
	})
	outputDirectory := filepath.Join(directory, "output")
	if err := runScenarioMatrix(context.Background(), configuration{
		seriesPlanPath:  path,
		outputDirectory: outputDirectory,
	}, &bytes.Buffer{}); err == nil || !strings.Contains(err.Error(), "bytesProfile") {
		t.Fatalf("random payload override = %v", err)
	}
	if _, err := os.Stat(outputDirectory); !os.IsNotExist(err) {
		t.Fatal("rejected random payload override created an output directory")
	}
}

func TestMatrixUsesExistingSeriesExecutionAndPreservesLegacyIndex(t *testing.T) {
	directory := t.TempDir()
	input := testsupport.Scenario()
	input.Fixed.Execution.Duration = 10 * time.Millisecond
	matrixScenarioFile(t, directory, "input.json", input)
	path := matrixPlanFile(t, directory, seriesPlan{
		SeriesPlanVersion: 1,
		Scenarios:         []string{"input.json"},
		Seeds:             []string{"1", "1"},
		Repetitions:       1,
	})
	var stdout bytes.Buffer
	outputDirectory := filepath.Join(directory, "reports")
	if err := runScenarioMatrix(context.Background(), configuration{
		seriesPlanPath:  path,
		outputDirectory: outputDirectory,
	}, &stdout); err != nil {
		t.Fatal(err)
	}
	var index contract.ExperimentSeriesReport
	if err := json.Unmarshal(stdout.Bytes(), &index); err != nil {
		t.Fatal(err)
	}
	if index.Status != "finished" || len(index.Runs) != 2 ||
		index.Runs[0].Repetition != 1 || index.Runs[1].Repetition != 2 ||
		index.Runs[0].VariantID != index.Runs[1].VariantID {
		t.Fatalf("shared series output = %+v", index.Runs)
	}
	for _, entry := range index.Runs {
		if _, err := os.Stat(filepath.Join(outputDirectory, entry.Report)); err != nil {
			t.Fatal(err)
		}
	}
	legacy := newSeriesIndex([]byte(`{}`), []int64{1, 1})
	encoded, err := json.Marshal(legacy)
	if err != nil {
		t.Fatal(err)
	}
	for _, field := range []string{`"variantId"`, `"repetition"`, `"seriesPlan"`} {
		if bytes.Contains(encoded, []byte(field)) {
			t.Fatalf("legacy file-only index gained optional metadata: %s", encoded)
		}
	}
}

func TestMatrixCLIFlagAdmission(t *testing.T) {
	if _, _, err := readPreparedTestConfiguration(t, "-series-plan", "matrix.json", "-output-dir", "reports"); err != nil {
		t.Fatal(err)
	}
	for _, arguments := range [][]string{
		{"-series-plan", "matrix.json"},
		{"-series-plan=", "-output-dir", "reports"},
		{"-series-plan", "matrix.json", "-scenario", "input.json", "-output-dir", "reports"},
		{"-series-plan", "matrix.json", "-seeds", "1", "-output-dir", "reports"},
		{"-series-plan", "matrix.json", "-algorithm", "roundRobin", "-output-dir", "reports"},
	} {
		if _, _, err := readPreparedTestConfiguration(t, arguments...); err == nil {
			t.Fatalf("conflicting matrix flags accepted: %v", arguments)
		}
	}
}
