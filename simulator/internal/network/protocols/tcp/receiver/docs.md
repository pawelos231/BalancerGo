# TCP receiver

The receiver owns passive connections, handshake admission, receive buffering,
ACK and SACK generation, ECN feedback, SYN cookies and transport close handling.
Host processing remains outside this package.
