# Network

`packet` owns immutable packet metadata and flow values. `links` owns directed
transmission, queues and typed arrival storage. `protocols/tcp` owns shared TCP
configuration and state, with endpoint and congestion implementations below it.

Links retain original packet and endpoint pointers through delivery. The engine's
single owner drives link and endpoint state in virtual time.
