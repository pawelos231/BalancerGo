package storage_test

import (
	"context"
	"encoding/json"
	"os/exec"
	"path/filepath"
	"testing"
	"time"

	"load-balancer/http/contract"
	"load-balancer/internal/test-support"
)

// The entire plan exists before execution, repeated seeds retain distinct IDs,
// and deleting one saved run leaves the planned attempt visible in its series.
func TestCLIRecordsDurableSeriesAndPreservesDeletedAttempts(t *testing.T) {
	databaseURL := isolatedStorageDatabase(t)
	store, _ := startStorageForTest(t, databaseURL)
	awaitStorageStatus(t, store, storageReady)
	t.Setenv("LB_DATABASE_URL", databaseURL)
	input := testsupport.CLIScenario()
	inputPath := testsupport.WriteCLIInput(t, input)
	executable := filepath.Join(t.TempDir(), "simulator.exe")
	build := exec.Command("go", "build", "-o", executable, ".")
	build.Dir = filepath.Join("..", "..", "..", "..", "..", "..")
	if output, err := build.CombinedOutput(); err != nil {
		t.Fatalf("build CLI: %v\n%s", err, output)
	}
	output := testsupport.ExecuteCLI(t, executable,
		"-scenario", inputPath, "-seeds", "1,2,1",
		"-output-dir", filepath.Join(t.TempDir(), "recorded-series"), "-record-results",
	)
	if output.Err != nil {
		t.Fatalf("recorded series failed: %v\n%s", output.Err, output.Stderr)
	}
	var index contract.ExperimentSeriesReport
	if err := json.Unmarshal(output.Stdout, &index); err != nil {
		t.Fatal(err)
	}
	if index.SeriesID == "" || len(index.Runs) != 3 {
		t.Fatalf("missing complete plan: %+v", index)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	runs, err := store.ListRuns(ctx, 100)
	if err != nil || len(runs) != 3 {
		t.Fatalf("durable runs = %d: %v", len(runs), err)
	}
	for _, entry := range index.Runs {
		if entry.RunID == "" || entry.ExecutionStatus != "finished" || entry.PersistenceStatus != "success" {
			t.Fatalf("missing independent execution/persistence outcome: %+v", entry)
		}
	}
	if index.Runs[0].RunID == index.Runs[2].RunID {
		t.Fatal("same seed reused run identity")
	}
	if _, err := store.DeleteRun(ctx, runs[0].ID); err != nil {
		t.Fatal(err)
	}
	series, err := store.GetSeries(ctx, index.SeriesID)
	if err != nil {
		t.Fatal(err)
	}
	var retained contract.ExperimentSeriesReport
	if err := json.Unmarshal(series.Manifest, &retained); err != nil {
		t.Fatal(err)
	}
	if len(retained.Runs) != 3 || retained.Status != "finished" {
		t.Fatalf("deletion erased plan: %+v", retained)
	}
}
