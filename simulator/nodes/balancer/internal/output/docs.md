# Outgoing destination bindings

[output.go](output.go) binds each balancer exit to an endpoint instance and direction. It submits packets to [network resources](../../../../internal/network/docs.md), which own queueing and transmission, while [connection mappings](../connections/docs.md) retain the relevant binding.
