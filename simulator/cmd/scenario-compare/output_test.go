package main

import (
	"io/fs"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

// Existing archives are rejected before repository, case or environment reads can cause any output writes.
func TestExistingOutputSurvivesAllRejectedInvocations(t *testing.T) {
	workspace := t.TempDir()
	destination := filepath.Join(workspace, "archive")
	if err := os.MkdirAll(filepath.Join(destination, "inputs"), 0755); err != nil {
		t.Fatal(err)
	}
	for relative, data := range map[string]string{
		"environment.json":       `{"sentinel":"environment"}`,
		"inputs/cpu-static.json": `{"sentinel":"input"}`,
		"measurements.json":      `{"sentinel":"measurements"}`,
		"README.md":              "Sentinel report; retain these exact bytes.\n",
	} {
		if err := os.WriteFile(filepath.Join(destination, filepath.FromSlash(relative)), []byte(data), 0644); err != nil {
			t.Fatal(err)
		}
	}
	malformed := filepath.Join(workspace, "invalid-environment.json")
	if err := os.WriteFile(malformed, []byte(`{"unfinished":`), 0644); err != nil {
		t.Fatal(err)
	}
	before := outputTree(t, destination)
	guardError := rejectExistingOutput(destination)
	if guardError == nil {
		t.Fatal("existing output archive was admitted")
	}
	for _, example := range []struct {
		name string
		args []string
	}{
		{"valid case", []string{"-case", "cpu-static"}},
		{"unknown case", []string{"-case", "not-a-case"}},
		{"invalid environment", []string{"-case", "cpu-static", "-environment", malformed}},
	} {
		t.Run(example.name, func(t *testing.T) {
			args := []string{"-repo-root", filepath.Join(workspace, "missing-repository"), "-output", destination}
			args = append(args, example.args...)
			err := runArguments(args)
			if err == nil || !strings.Contains(err.Error(), guardError.Error()) {
				t.Fatalf("existing-output guard did not run before other work: %v", err)
			}
			if after := outputTree(t, destination); !reflect.DeepEqual(after, before) {
				t.Fatal("rejected invocation changed sentinel archive bytes or directory contents")
			}
		})
	}
}

// Invalid inputs do not leave even an empty artifact directory behind.
func TestInvalidFreshRunCreatesNoOutput(t *testing.T) {
	repo, err := filepath.Abs(filepath.Join("..", "..", ".."))
	if err != nil {
		t.Fatal(err)
	}
	workspace := t.TempDir()
	malformed := filepath.Join(workspace, "invalid-environment.json")
	if err := os.WriteFile(malformed, []byte(`{"unfinished":`), 0644); err != nil {
		t.Fatal(err)
	}
	for _, example := range []struct {
		name string
		args []string
	}{
		{"unknown-case", []string{"-case", "not-a-case"}},
		{"invalid-environment", []string{"-case", "cpu-static", "-environment", malformed}},
	} {
		t.Run(example.name, func(t *testing.T) {
			destination := filepath.Join(workspace, example.name)
			args := []string{"-repo-root", repo, "-output", destination}
			if err := runArguments(append(args, example.args...)); err == nil {
				t.Fatal("invalid run was accepted")
			}
			if _, err := os.Lstat(destination); !os.IsNotExist(err) {
				t.Fatalf("invalid run created its artifact destination: %v", err)
			}
		})
	}
}

// The output guard uses link identity, including dangling links, rather than following targets.
func TestRejectExistingOutputFilesDirectoriesAndSymlinks(t *testing.T) {
	workspace := t.TempDir()
	file := filepath.Join(workspace, "file")
	if err := os.WriteFile(file, []byte("sentinel"), 0644); err != nil {
		t.Fatal(err)
	}
	for _, path := range []string{workspace, file} {
		if err := rejectExistingOutput(path); err == nil {
			t.Fatalf("existing target %s was admitted", path)
		}
	}
	if err := rejectExistingOutput(filepath.Join(workspace, "absent")); err != nil {
		t.Fatalf("fresh output was rejected: %v", err)
	}
	t.Run("dangling symlink", func(t *testing.T) {
		link := filepath.Join(workspace, "dangling-link")
		if err := os.Symlink(filepath.Join(workspace, "missing-target"), link); err != nil {
			t.Skipf("symlink creation unavailable on this platform: %v", err)
		}
		if err := rejectExistingOutput(link); err == nil {
			t.Fatal("dangling output symlink was admitted")
		}
	})
}

// Path selection is read-only and gives each default run a fresh private destination.
func TestOutputDirectoryDefaultsAreUniquePrivateAndUncreated(t *testing.T) {
	repo := t.TempDir()
	first, err := outputDirectory(repo, "")
	if err != nil {
		t.Fatal(err)
	}
	second, err := outputDirectory(repo, "")
	if err != nil {
		t.Fatal(err)
	}
	if first == second {
		t.Fatal("successive default runs selected the same output destination")
	}
	privateRoot := filepath.Join(repo, ".repo-backups")
	for _, destination := range []string{first, second} {
		relative, err := filepath.Rel(privateRoot, destination)
		if err != nil || !filepath.IsAbs(destination) || relative == "." || relative == ".." ||
			filepath.IsAbs(relative) || strings.HasPrefix(relative, ".."+string(filepath.Separator)) {
			t.Fatalf("default output escaped the private repository directory: %s, %v", destination, err)
		}
	}
	explicit := filepath.Join(repo, "explicit-output")
	actual, err := outputDirectory(repo, explicit)
	if err != nil || actual != explicit {
		t.Fatalf("explicit output path changed: %s, %v", actual, err)
	}
	if entries, err := os.ReadDir(repo); err != nil || len(entries) != 0 {
		t.Fatalf("read-only output path selection created files or directories: %v", err)
	}
}

// Directory entries use nil bytes; files retain their complete contents for an exact archive comparison.
func outputTree(t *testing.T, root string) map[string][]byte {
	t.Helper()
	result := make(map[string][]byte)
	err := filepath.WalkDir(root, func(path string, entry fs.DirEntry, walkError error) error {
		if walkError != nil {
			return walkError
		}
		relative, err := filepath.Rel(root, path)
		if err != nil {
			return err
		}
		if entry.IsDir() {
			result[relative] = nil
			return nil
		}
		result[relative], err = os.ReadFile(path)
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	return result
}
