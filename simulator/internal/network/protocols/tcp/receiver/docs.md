# TCP receiver

The receiver owns passive connections, handshake admission, receive buffering,
ACK and SACK generation, ECN feedback, SYN cookies and transport close handling.
Host processing remains outside this package.

Window Scaling is negotiated on the first SYN, independently in each direction.
Wide byte-range storage retains bounded capacity; ACK/FIN windows round down
using the local shift. Stateless SYN cookies authenticate and restore scaling;
legacy cookies keep their original representation when scaling is absent.

Pure ACK admission accepts the whole advertised receive window, including
acknowledgments received after a lost FIN. A zero window accepts only its exact
next sequence. FIN and reset processing retain their separate rules.

SACK records recency on surviving buffered ranges. The latest triggering block
comes first, then the most recently first-reported survivors, even when several
newer ranges merge. This implements RFC 2018 section 4's SHOULD selection rule.
History storage stays bounded by buffered ranges; in-flight ACK reports own
immutable snapshots.
