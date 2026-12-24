# Branch synchronization

- `every` contains the complete tracked project, including root `examples/`,
  `plan/`, `scripts/` and `benchmarks/`.
- `main` must not track root `examples/`, `example/`, `plan/`, `scripts/` or
  `benchmarks/`. Keep these local.
- Preserve each branch's `.gitignore` when synchronizing. Local backup, research,
  paper and generated benchmark artifacts remain ignored on both branches.
- Maintained root scripts, benchmark tools, documentation and fixtures belong
  only on `every`. Go benchmark sources inside `simulator/` remain shared.
- Transfer shared changes as separate commits; do not merge `every` wholesale into
  `main`. Before pushing, verify that shared files match and excluded folders are
  absent from `main`.
- Keep the standalone `ns3-adapter/` sources, tests, build script and README on both branches.
