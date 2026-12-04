# File and folder names

Use **kebab-case** for names containing multiple words: lowercase words separated
by `-`. Apply this rule to backend and frontend source files, tests, scripts,
documentation, and folders.

| Before | Preferred |
| --- | --- |
| `control_plane.go` | `control-plane.go` |
| `TopologyNodeView.tsx` | `topology-node-view.tsx` |
| `scenarioFixture.ts` | `scenario-fixture.ts` |
| `congestion_control/` | `congestion-control/` |
| `testsupport/` | `test-support/` |

Names inside source code follow their language's conventions. Renaming a file
does not rename its exported functions, React components, Go package identifier,
JSON fields, commands, or public URL. For example, the `control-plane` directory
contains the Go package `controlplane`: Go identifiers cannot contain hyphens.

## Required exceptions

- **Go test and platform suffixes:** keep `_test.go`, `_windows.go`, and combined
  suffixes such as `_windows_test.go`. For example,
  `packet-cpu-profile_windows_test.go` keeps both Go-recognized suffixes.
- **Tool-defined names:** retain `README.md`, `Dockerfile`, `go.mod`, `go.sum`,
  `package.json`, `package-lock.json`, `tsconfig*.json`, `vite.config.ts`,
  `eslint.config.js`, `.gitignore`, and other names expected by their tools.
- **Reserved Go directories:** retain `internal` and `testdata`.
- **Compound extensions:** retain `.test.ts`, `.d.ts`, and `.worker.ts`.
- **Existing SQL migrations:** retain their original names, including underscores.
  PostgreSQL stores these names in the migration ledger; renaming an applied
  migration would invalidate compatibility with existing databases.
- **Generated output and historical evidence:** do not rename dependency files,
  build output, archived profiles, or historical measurement artifacts. Apply the
  convention to maintained sources and tools that create or reference them.

Established single words such as `backend`, `frontend`, `handshake`, `snapshot`,
and `lognormal` stay single words. When renaming a file or folder, update imports,
relative links, generator and embed directives, test fixtures, and script paths
together.
