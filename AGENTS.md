# Branch synchronization

- `every` contains the complete tracked project, including root `examples/` and `plan/`.
- `main` must not track root `examples/`, `example/` or `plan/`. Keep these local.
- Preserve each branch's `.gitignore` when synchronizing. Local backup, research,
  paper and generated benchmark artifacts remain ignored on both branches.
- Maintained benchmark tools, documentation and fixtures belong on both branches.
- Transfer shared changes as separate commits; do not merge `every` wholesale into
  `main`. Before pushing, verify that shared files match and excluded folders are
  absent from `main`.
