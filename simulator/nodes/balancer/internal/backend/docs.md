# Observed backend state

Retains weights, delivered resource reports, backend lifetimes, and health-check timers for the [balancer](../../docs.md). [state.go](state.go) separates observed health from physical availability; the parent owns probe transport and CPU admission.
