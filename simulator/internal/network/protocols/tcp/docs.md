# Shared TCP values

This package holds connection and transfer snapshots, TCP configuration, defaults,
MSS validation and endpoint feedback counters. It depends only on packet values
and the standard library.

Sender, receiver and congestion-control implementations import these shared values.
This package must not import those implementations or their factory.
