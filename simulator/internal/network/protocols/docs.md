# Protocols

TCP is the implemented transport. Its shared configuration and detached state live
in `tcp`; sender, receiver, SACK and congestion-control packages own implementations.
The UDP packet identifier is reserved and has no transport implementation.
