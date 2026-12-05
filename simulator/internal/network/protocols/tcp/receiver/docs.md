# TCP receiver

The receiver owns passive connections, handshake admission, receive buffering,
ACK and SACK generation, ECN feedback, SYN cookies and transport close handling.
Host processing remains outside this package.

Window Scaling is negotiated on the first SYN, independently in each direction.
Wide byte-range storage retains bounded capacity; ACK/FIN windows round down
using the local shift. Stateless SYN cookies authenticate and restore scaling;
legacy cookies keep their original representation when scaling is absent.
