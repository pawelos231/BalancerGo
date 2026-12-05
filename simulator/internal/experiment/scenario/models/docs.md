Input and normalized configuration values share one model package. Type methods and the strict JSON codec live beside their types. Prepared initial network profile choices remain private and immutable.

[queue-defaults.go](queue-defaults.go) resolves omitted network queue capacities
when reading native JSON: local ingress value, network default, then 1024.
Explicit zero is retained, and CPU queues have their own defaults.

`FixedLoadBalancerConfig` holds run-wide forwarding mode, TX selector and interface
profile. Separate interface patches permit only rate and waiting capacity;
normalized states expose concrete client/backend RX/TX link settings.
