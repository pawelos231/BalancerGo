package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// One-case pilots and short repeat counts describe their actual run counts, including their excluded warmup.
func TestReportDescribesConfiguredRepetitionsAndHardware(t *testing.T) {
	for _, repetitions := range []int{1, 2} {
		t.Run(fmt.Sprint(repetitions), func(t *testing.T) {
			directory := t.TempDir()
			result := campaign{
				MeasuredRepetitions: repetitions,
				Environment: json.RawMessage(`{"os":"Test OS","osVersion":"1.2","cpu":"Test CPU",` +
					`"physicalCores":2,"logicalProcessors":4}`),
			}
			if err := writeReport(directory, result); err != nil {
				t.Fatal(err)
			}
			data, err := os.ReadFile(filepath.Join(directory, "README.md"))
			if err != nil {
				t.Fatal(err)
			}
			text := string(data)
			if !strings.Contains(text, fmt.Sprintf("across all %d runs per case", repetitions+1)) ||
				!strings.Contains(text, fmt.Sprintf("small sample of %d measured repetition", repetitions)) ||
				strings.Contains(text, "all four runs") || strings.Contains(text, "Three repetitions") {
				t.Fatal("report described a hardcoded campaign size")
			}
			if !strings.Contains(text, "Test OS 1.2; Test CPU, 2 physical cores / 4 logical processors") ||
				!strings.Contains(text, "environment `unset` / `unset`") {
				t.Fatal("report omitted the concise hardware or default runtime-setting interpretation")
			}
		})
	}
}
