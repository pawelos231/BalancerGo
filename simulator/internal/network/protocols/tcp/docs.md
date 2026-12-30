# Shared TCP values

This package holds connection and transfer snapshots, TCP configuration, defaults,
MSS validation and endpoint feedback counters. It depends only on packet values
and the standard library.

`congestion.go` chooses omitted startup windows from MSS: 4, 3 or 2 segments
under RFC 5681's bounds. A supplied window is an explicit experiment setting.
`sequence-acceptance.go` checks pure ACK positions inside the advertised receive window;
FIN and reset handling keep their separate sequence rules.

`window-scaling.go` selects RFC 7323 shifts in 0..14 and converts between wide
byte windows and the 16-bit wire field. SYN windows use shift zero. Window
Scaling defaults to off; scenario buffers can reach `65535 << 14` when enabled.

`recovery.go` defines the independent classic/PRR choice and recovery snapshots.
The sender's optional RFC 9937 implementation owns recovery byte credit; the CC
policy still owns the target window and the SACK scoreboard still selects holes.
Negotiated SACK also enables [RACK for lost retransmissions](sack/docs.md)
with both recovery policies.

Sender, receiver and congestion-control implementations import these shared values.
This package must not import those implementations or their factory.
