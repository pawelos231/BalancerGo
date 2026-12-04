package architecture_test

import (
	"go/parser"
	"go/token"
	"io/fs"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

// Check production imports directly, including files for other build targets.
// Tests may cross boundaries to compare the public contract with native values.
func TestArchitectureDependencyDirections(t *testing.T) {
	domain := []string{
		"engine", "internal/host", "algorithms",
		"internal/network/links", "internal/network/packet", "internal/network/protocols",
		"nodes/client", "nodes/server", "nodes/balancer",
		"internal/experiment/scenario", "internal/experiment/simulation",
		"internal/control-plane", "internal/control-plane/measurements",
	}
	type rule struct {
		directory string
		forbidden []string
	}
	rules := make([]rule, 0, len(domain)+2)
	for _, directory := range domain {
		rules = append(rules, rule{directory, []string{
			"model",
			"http/contract", "http/presentation", "http/server",
			"internal/app", "http/live", "internal/experiment/execution", "internal/test-support",
		}})
	}
	rules = append(rules,
		// Weight policies receive detached delivered values, without access to physical resources.
		rule{"internal/control-plane", []string{
			"engine", "internal/host", "internal/network/links", "nodes",
			"internal/experiment/scenario", "internal/experiment/simulation",
			"algorithms", "internal/network/protocols",
		}},
		// Congestion algorithms receive scalar facts; they cannot access hosts or the engine.
		rule{"internal/network/protocols/tcp/congestion-control", []string{
			"engine", "internal/host", "internal/network/links", "nodes", "algorithms",
			"internal/experiment/scenario", "internal/experiment/simulation",
			"internal/network/protocols/tcp/sender", "internal/network/protocols/tcp/receiver",
		}},
		// Each endpoint owns its state; neither reaches into the other endpoint.
		rule{"internal/network/protocols/tcp/sender", []string{"internal/network/protocols/tcp/receiver"}},
		rule{"internal/network/protocols/tcp/receiver", []string{"internal/network/protocols/tcp/sender"}},
		// Protocols receive workload and host callbacks, without importing their callers.
		rule{"internal/network/protocols", []string{
			"nodes", "algorithms", "internal/experiment/scenario",
			"internal/experiment/simulation",
		}},
		// Shared TCP values stay below their implementations; packet values have no domain owner.
		rule{"internal/network/protocols/tcp", []string{
			"internal/network/protocols/tcp/sender", "internal/network/protocols/tcp/receiver",
			"internal/network/protocols/tcp/congestion-control", "internal/network/protocols/tcp/sack",
		}},
		rule{"internal/network/packet", []string{""}},
		// Scenario data and local checks cannot call the stages that consume them.
		rule{"internal/experiment/scenario/models", []string{
			"internal/experiment/scenario/validators", "internal/experiment/scenario/resolution",
			"internal/experiment/scenario/compilation", "internal/experiment/simulation",
		}},
		rule{"internal/experiment/scenario/validators", []string{
			"internal/experiment/scenario/resolution", "internal/experiment/scenario/compilation",
		}},
		rule{"internal/experiment/scenario/resolution", []string{
			"internal/experiment/scenario/compilation",
		}},
		// An empty package prefix forbids every import from this module: contract
		// DTOs cannot acquire domain, presentation, transport or application types.
		rule{"http/contract", []string{""}},
		rule{"http/server", []string{
			"internal/experiment/simulation", "http/presentation", "model", "internal/network/links",
			"internal/app", "http/live", "internal/experiment/execution", "internal/test-support",
		}},
		// Starting the application stays above interactive sessions and execution.
		rule{"http/live", []string{"internal/app", "internal/test-support"}},
		rule{"internal/experiment/execution", []string{
			"internal/app", "http/live", "http/presentation", "http/server", "internal/test-support",
		}},
		rule{"http/presentation", []string{
			"internal/app", "http/live", "internal/experiment/execution", "http/server", "internal/test-support",
		}},
		// Shared test fixtures must never become a production dependency.
		rule{"internal/app", []string{"internal/test-support"}},
	)

	// Algorithm packages share contracts and window rules, not each other's implementations.
	const congestionRoot = "internal/network/protocols/tcp/congestion-control/"
	congestionAlgorithms := []string{"reno", "new-reno", "tahoe", "cubic", "none"}
	for _, algorithm := range congestionAlgorithms {
		forbidden := []string{congestionRoot + "factory"}
		for _, other := range congestionAlgorithms {
			if other != algorithm {
				forbidden = append(forbidden, congestionRoot+other)
			}
		}
		rules = append(rules, rule{congestionRoot + algorithm, forbidden})
	}

	const module = "load-balancer"
	// This test now lives three directories below the simulator source root.
	sourceRoot := filepath.Join("..", "..", "..")
	for _, restriction := range rules {
		t.Run(restriction.directory, func(t *testing.T) {
			files := 0
			directory := filepath.Join(sourceRoot, filepath.FromSlash(restriction.directory))
			err := filepath.WalkDir(directory, func(path string, entry fs.DirEntry, walkErr error) error {
				if walkErr != nil {
					return walkErr
				}
				// Sampling may inspect resources; decision policies only consume delivered values.
				if entry.IsDir() && restriction.directory == "internal/control-plane" && entry.Name() == "measurements" {
					return filepath.SkipDir
				}
				if entry.IsDir() && restriction.directory == "internal/network/protocols/tcp" && path != directory {
					return filepath.SkipDir
				}
				if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".go") || strings.HasSuffix(entry.Name(), "_test.go") {
					return nil
				}
				files++
				positions := token.NewFileSet()
				source, err := parser.ParseFile(positions, path, nil, parser.ImportsOnly)
				if err != nil {
					return err
				}
				for _, declaration := range source.Imports {
					imported, err := strconv.Unquote(declaration.Path.Value)
					if err != nil {
						return err
					}
					for _, forbidden := range restriction.forbidden {
						prefix := module
						if forbidden != "" {
							prefix += "/" + forbidden
						}
						if imported == prefix || strings.HasPrefix(imported, prefix+"/") {
							t.Errorf("%s: %s must not depend on %s", positions.Position(declaration.Pos()), restriction.directory, imported)
						}
					}
				}
				return nil
			})
			if err != nil {
				t.Fatal(err)
			}
			if files == 0 {
				t.Fatal("architecture check found no production Go files")
			}
		})
	}
}
