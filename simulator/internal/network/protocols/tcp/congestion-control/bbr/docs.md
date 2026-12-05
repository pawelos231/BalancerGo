# BBRv1 congestion control

This package implements the BBRv1 bandwidth/RTprop model and STARTUP, DRAIN,
PROBE_BW, and PROBE_RTT phases. The pinned references are Linux v4.19
`net/ipv4/tcp_bbr.c` and `tcp_rate.c`, plus Cardwell et al., ACM Queue (2016).
The sender provides delivery samples; this policy owns gains, windows and pacing
deadlines. Packet construction, ACK/SACK parsing, loss detection and timers remain
in the transport sender. `model.go` updates the bandwidth filter, full-pipe check,
pacing rate and congestion window in that order. PROBE_RTT requires a packet round
whose delivery boundary starts after its low-flight timer begins.
This is a fixed-MSS model without kernel TSO/GSO,
long-term policer detection, or BBRv2/v3 behavior. ECN and optional PRR are rejected.
