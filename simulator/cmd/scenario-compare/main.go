// scenario-compare executes fixed scenario comparisons in fresh serial worker processes.
package main

import (
	cryptorand "crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"runtime/debug"
	"sort"
	"strings"
	"time"

	"load-balancer/internal/experiment/scenario"
)

type inputRecord struct {
	Case             string `json:"case"`
	Family           string `json:"family"`
	Path             string `json:"path"`
	Seed             int64  `json:"seed"`
	NativeSHA256     string `json:"nativeSHA256"`
	NormalizedSHA256 string `json:"normalizedSHA256"`
}

type runRecord struct {
	Case              string      `json:"case"`
	Repetition        int         `json:"repetition"`
	Warmup            bool        `json:"warmup"`
	WorkerWallSeconds float64     `json:"workerWallSeconds"`
	Measurement       Measurement `json:"measurement"`
}

type campaign struct {
	Version             int                  `json:"version"`
	CreatedAtUTC        string               `json:"createdAtUTC"`
	SourceRevision      string               `json:"sourceRevision"`
	WorkingTreeStatus   string               `json:"workingTreeStatus"`
	WorkingDiffSHA256   string               `json:"workingDiffSHA256"`
	HarnessSHA256       string               `json:"harnessSHA256"`
	BinarySHA256        string               `json:"binarySHA256"`
	GoVersion           string               `json:"goVersion"`
	GOOS                string               `json:"goos"`
	GOARCH              string               `json:"goarch"`
	GOMAXPROCS          int                  `json:"gomaxprocs"`
	GOGC                string               `json:"gogcEnvironment"`
	GOMEMLIMIT          string               `json:"gomemlimitEnvironment"`
	BuildSettings       []debug.BuildSetting `json:"buildSettings"`
	Environment         json.RawMessage      `json:"environment,omitempty"`
	CPUQueue            int                  `json:"cpuQueue"`
	MeasuredRepetitions int                  `json:"measuredRepetitions"`
	Inputs              []inputRecord        `json:"inputs"`
	Runs                []runRecord          `json:"runs"`
}

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run() error {
	return runArguments(os.Args[1:])
}

func runArguments(arguments []string) error {
	flags := flag.NewFlagSet("scenario-compare", flag.ContinueOnError)
	root := flags.String("repo-root", ".", "repository root")
	output := flags.String("output", "", "new artifact directory; default is a unique path under .repo-backups")
	filter := flags.String("case", "", "one fixed case, for an excluded pilot")
	queue := flags.Int("cpu-queue", 32, "CPU-pressure backend waiting slots: 32 or 64")
	repeats := flags.Int("repeats", 3, "measured repetitions after one excluded warmup")
	worker := flags.Bool("worker", false, "execute one admitted input and emit its scalar measurements")
	input := flags.String("input", "", "worker native scenario input")
	environment := flags.String("environment", "", "wrapper hardware/build metadata JSON")
	if err := flags.Parse(arguments); err != nil {
		return err
	}
	if *worker {
		return runWorker(*filter, *input)
	}
	if (*queue != 32 && *queue != 64) || *repeats < 1 {
		return fmt.Errorf("cpu-queue must be 32 or 64 and repeats must be positive")
	}
	repo, err := filepath.Abs(*root)
	if err != nil {
		return err
	}
	destination, err := outputDirectory(repo, *output)
	if err != nil {
		return err
	}
	if err := rejectExistingOutput(destination); err != nil {
		return err
	}
	var selected []comparisonCase
	for _, entry := range comparisonCases() {
		if *filter == "" || entry.Name == *filter {
			selected = append(selected, entry)
		}
	}
	if len(selected) == 0 {
		return fmt.Errorf("unknown case %q", *filter)
	}
	executable, err := os.Executable()
	if err != nil {
		return err
	}
	result, err := provenance(repo, executable, *environment)
	if err != nil {
		return err
	}
	result.CPUQueue, result.MeasuredRepetitions = *queue, *repeats
	var inputs []preparedInput
	for _, entry := range selected {
		input, err := prepareInput(repo, entry, *queue)
		if err != nil {
			return err
		}
		inputs = append(inputs, input)
		result.Inputs = append(result.Inputs, input.record)
	}
	// Reserve a brand-new destination only after every read-only admission check has passed.
	if err := os.MkdirAll(filepath.Dir(destination), 0755); err != nil {
		return err
	}
	if err := os.Mkdir(destination, 0755); err != nil {
		return fmt.Errorf("reserve new artifact destination: %w", err)
	}
	if err := os.Mkdir(filepath.Join(destination, "inputs"), 0755); err != nil {
		return err
	}
	if len(result.Environment) != 0 {
		if err := writeJSON(filepath.Join(destination, "environment.json"), result.Environment); err != nil {
			return err
		}
	}
	for _, input := range inputs {
		if err := os.WriteFile(filepath.Join(destination, filepath.FromSlash(input.record.Path)), input.native, 0644); err != nil {
			return err
		}
	}
	baseline := make(map[string]VirtualMetrics)
	for round := 0; round <= *repeats; round++ {
		for index := range selected {
			position := (index + round) % len(selected)
			if round%2 == 0 {
				position = len(selected) - 1 - position
			}
			entry := selected[position]
			path := filepath.Join(destination, "inputs", entry.Name+".json")
			started := time.Now()
			command := exec.Command(executable, "-worker", "-case", entry.Name, "-input", path)
			command.Dir = repo
			data, err := command.Output()
			if err != nil {
				if failure, ok := err.(*exec.ExitError); ok {
					return fmt.Errorf("%s: %w: %s", entry.Name, err, failure.Stderr)
				}
				return err
			}
			var measurement Measurement
			if err := json.Unmarshal(data, &measurement); err != nil {
				return fmt.Errorf("%s worker output: %w", entry.Name, err)
			}
			if measurement.EngineWallSeconds <= 0 {
				return fmt.Errorf("%s finished below the wall-clock measurement resolution", entry.Name)
			}
			if err := validateMetrics(entry, measurement.Metrics); err != nil {
				return err
			}
			if previous, ok := baseline[entry.Name]; ok {
				before, _ := json.Marshal(previous)
				after, _ := json.Marshal(measurement.Metrics)
				if string(before) != string(after) {
					return fmt.Errorf("%s virtual results differ across fresh processes", entry.Name)
				}
			} else {
				baseline[entry.Name] = measurement.Metrics
			}
			result.Runs = append(result.Runs, runRecord{
				Case:              entry.Name,
				Repetition:        round,
				Warmup:            round == 0,
				WorkerWallSeconds: time.Since(started).Seconds(),
				Measurement:       measurement,
			})
			fmt.Printf("%s round %d: engine %.6fs\n", entry.Name, round, measurement.EngineWallSeconds)
		}
	}
	if err := writeJSON(filepath.Join(destination, "measurements.json"), result); err != nil {
		return err
	}
	if err := writeReport(destination, result); err != nil {
		return err
	}
	fmt.Println("Artifacts: " + destination)
	return nil
}

func outputDirectory(repoRoot, requested string) (string, error) {
	if requested != "" {
		return filepath.Abs(requested)
	}
	var suffix [8]byte
	if _, err := cryptorand.Read(suffix[:]); err != nil {
		return "", err
	}
	name := "scenario-compare-" + time.Now().UTC().Format("20060102T150405Z") + "-" + hex.EncodeToString(suffix[:])
	return filepath.Join(repoRoot, ".repo-backups", name), nil
}

func rejectExistingOutput(path string) error {
	if _, err := os.Lstat(path); err == nil {
		return fmt.Errorf("refusing existing artifact destination %q; choose a fresh directory", path)
	} else if !os.IsNotExist(err) {
		return err
	}
	return nil
}

func runWorker(name, path string) error {
	entry, err := caseByName(name)
	if err != nil {
		return err
	}
	document, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	input, err := scenario.DecodeDocument(document)
	if err != nil {
		return err
	}
	measurement, err := measureCase(input, entry.Checkpoints)
	if err != nil {
		return err
	}
	return json.NewEncoder(os.Stdout).Encode(measurement)
}

type preparedInput struct {
	record inputRecord
	native []byte
}

func prepareInput(root string, entry comparisonCase, queue int) (preparedInput, error) {
	input, err := buildCase(root, entry, queue)
	if err != nil {
		return preparedInput{}, err
	}
	plan, err := scenario.Compile(input)
	if err != nil {
		return preparedInput{}, err
	}
	native, err := scenario.EncodeDocument(input)
	if err != nil {
		return preparedInput{}, err
	}
	normalized, err := scenario.EncodeNormalizedDocument(plan.Normalized())
	if err != nil {
		return preparedInput{}, err
	}
	native = append(native, '\n')
	return preparedInput{native: native, record: inputRecord{
		Case:             entry.Name,
		Family:           entry.Family,
		Path:             "inputs/" + entry.Name + ".json",
		Seed:             input.Fixed.Execution.Seed,
		NativeSHA256:     digest(native),
		NormalizedSHA256: digest(normalized),
	}}, nil
}

func writeJSON(path string, value any) error {
	data, err := json.MarshalIndent(value, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, append(data, '\n'), 0644)
}

func digest(data []byte) string {
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:])
}

func gitOutput(root string, arguments ...string) ([]byte, error) {
	command := exec.Command("git", append([]string{"-c", "core.safecrlf=false", "-C", root}, arguments...)...)
	return command.Output()
}

func provenance(root, executable, environment string) (campaign, error) {
	result := campaign{
		Version:      1,
		CreatedAtUTC: time.Now().UTC().Format(time.RFC3339),
		GoVersion:    runtime.Version(),
		GOOS:         runtime.GOOS,
		GOARCH:       runtime.GOARCH,
		GOMAXPROCS:   runtime.GOMAXPROCS(0),
		GOGC:         os.Getenv("GOGC"),
		GOMEMLIMIT:   os.Getenv("GOMEMLIMIT"),
	}
	if build, ok := debug.ReadBuildInfo(); ok {
		result.BuildSettings = build.Settings
	}
	for _, query := range []struct {
		arguments []string
		target    *string
	}{
		{[]string{"rev-parse", "HEAD"}, &result.SourceRevision},
		{[]string{"status", "--short"}, &result.WorkingTreeStatus},
	} {
		data, err := gitOutput(root, query.arguments...)
		if err != nil {
			return result, err
		}
		*query.target = strings.TrimSpace(string(data))
	}
	diff, err := gitOutput(root, "diff", "--binary", "HEAD")
	if err != nil {
		return result, err
	}
	result.WorkingDiffSHA256 = digest(diff)
	files, err := filepath.Glob(filepath.Join(root, "simulator", "cmd", "scenario-compare", "*.go"))
	if err != nil {
		return result, err
	}
	files = append(files, filepath.Join(root, "examples", "comparisons", "e7-final", "run.ps1"))
	sort.Strings(files)
	hash := sha256.New()
	for _, path := range files {
		data, err := os.ReadFile(path)
		if err != nil {
			return result, err
		}
		relative, _ := filepath.Rel(root, path)
		fmt.Fprintf(hash, "%s\x00%s\x00", filepath.ToSlash(relative), digest(data))
	}
	result.HarnessSHA256 = hex.EncodeToString(hash.Sum(nil))
	binary, err := os.ReadFile(executable)
	if err != nil {
		return result, err
	}
	result.BinarySHA256 = digest(binary)
	if environment != "" {
		result.Environment, err = os.ReadFile(environment)
		if err != nil {
			return result, err
		}
		if !json.Valid(result.Environment) {
			return result, fmt.Errorf("environment metadata must be JSON")
		}
		var object map[string]json.RawMessage
		if err := json.Unmarshal(result.Environment, &object); err != nil || object == nil {
			return result, fmt.Errorf("environment metadata must be a JSON object")
		}
		var machine machineMetadata
		if err := json.Unmarshal(result.Environment, &machine); err != nil {
			return result, fmt.Errorf("environment metadata field types: %w", err)
		}
		if machine.OS == "" || machine.CPU == "" || machine.PhysicalCores <= 0 || machine.LogicalProcessors <= 0 {
			return result, fmt.Errorf("environment metadata requires OS, CPU and positive core/processor counts")
		}
	}
	return result, nil
}
