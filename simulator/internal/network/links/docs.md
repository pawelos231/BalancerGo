# Links

Directed links, shared ingress inputs and forwarding outputs share one package
because their queues, transmission state and arrival slots cooperate directly.
They model serialization, travel, loss, duplication and congestion marking.

Typed deliveries retain the canonical packet pointer and original endpoint owner.
Callback adapters remain convenience APIs. Randomness and timers keep their
existing virtual-time order.
