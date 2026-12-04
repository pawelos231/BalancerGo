# Test CPU callbacks

[work.go](work.go) adapts callbacks to host work receivers and submits packet or task work. It helps tests observe completion and discard behavior in the shared [CPU model](../../host/docs.md); production owners retain their own typed state.
