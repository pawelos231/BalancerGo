# Shared TCP values

This package holds connection and transfer snapshots, TCP configuration, defaults,
MSS validation and endpoint feedback counters. It depends only on packet values
and the standard library.

`window-scaling.go` selects RFC 7323 shifts in 0..14 and converts between wide
byte windows and the 16-bit wire field. SYN windows use shift zero. Window
Scaling defaults to off; scenario buffers can reach `65535 << 14` when enabled.

Sender, receiver and congestion-control implementations import these shared values.
This package must not import those implementations or their factory.
