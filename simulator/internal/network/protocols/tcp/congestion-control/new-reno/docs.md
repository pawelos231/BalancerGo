# NewReno

NewReno adds its existing partial-ACK recovery behavior to the shared congestion
policy interface. Endpoint sequence ownership remains in the sender.

The full ACK keeps RFC 6582's first deflation option:
`cwnd = min(ssthresh, max(remainingFlight, MSS) + MSS)`, subject to any lower
existing ECN recovery window and the configured ceiling. That ACK ends recovery
without growing the window again. Subsequent ACKs use congestion avoidance even
when this deflation leaves `cwnd < ssthresh`; the reported phase follows that rule.

SACK completion also enters congestion avoidance; PRR retains its existing exit
at `ssthresh`. ECN preserves the post-recovery growth rule and ECE ACKs do not
grow the window. An RTO, handshake loss or idle restart clears that rule, allowing
slow start again when the restarted window is below `ssthresh`.
