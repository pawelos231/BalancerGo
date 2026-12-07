# Reno

Reno implements its existing congestion window, loss recovery and ECN response
through the shared congestion-control policy interface.

Classic fast recovery ends on the first advancing ACK and reports that exit to
TCP through `ACKResponse.ClassicRecoveryComplete`. If another hole remains,
three new duplicate ACKs can start a fresh recovery episode. SACK/PRR instead
retain the original recovery flight until its cumulative acknowledgment.
