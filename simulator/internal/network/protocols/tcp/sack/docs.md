# SACK scoreboard

The scoreboard tracks acknowledged byte ranges for sender recovery. It depends on
packet range values and shared TCP MSS defaults, without endpoint ownership.

## Detecting a lost retransmission

The [sender](../sender/docs.md) uses `rack.go` automatically when SACK is
negotiated. Suppose a retry goes out at 8 ms. A new SACK covers data sent
at 10 ms and leaves the retry missing below the highest reported range.
The sender can now repair it again, subject to its normal send limits.
The time the ACK arrives is irrelevant to this comparison. A repeated
report or a send at exactly 8 ms supplies no new evidence.

RACK keeps the latest send time for each outstanding byte range from the
first retry in an episode. Partial feedback can split a range. A lost copy
leaves the flight estimate, and its replacement counts once. Only a
cumulative ACK releases payload. A timeout discards the previous evidence.

This is the simplified rule in the pinned ns-3
`TcpTxBuffer::MarkRetransmittedSegmentsLost`. It assumes zero reordering
tolerance, so delayed copies can cause unnecessary retransmissions. Original
losses still use the existing SACK rules. Adaptive reordering windows and
the tail loss probe described in [RFC 8985](https://www.rfc-editor.org/rfc/rfc8985.html)
are outside this profile.
