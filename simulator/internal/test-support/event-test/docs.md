# Test event callbacks

[events.go](events.go) adapts small test callbacks to typed engine events, including configuration and resource phases. Tests use it to arrange virtual-time actions without adding callback storage to the production [engine](../../../engine/docs.md).
