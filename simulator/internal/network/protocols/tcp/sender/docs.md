# TCP sender

The sender owns active connection state, byte-sequence transmission, retransmission,
ECN feedback, congestion integration and close handling. Payload sources supply
bytes without owning transport state.

The sender offers optional Window Scaling in SYNs and requires a matching peer
offer. Its initial SYN-ACK window remains unscaled, then ordinary ACKs update the
wide byte window using the peer's fixed shift. Zero windows pause new payload;
current updates can reopen them without acknowledging additional bytes.
