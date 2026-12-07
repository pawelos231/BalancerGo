# CUBIC

CUBIC owns cubic window growth, epoch timing and its existing loss and ECN
responses. Shared policy inputs supply virtual time and sender state.

Its classic recovery profile exits on the first advancing ACK and reports
`ACKResponse.ClassicRecoveryComplete`, allowing a second three-duplicate-ACK
loss signal within the old flight. SACK/PRR retain their full-flight recovery
boundary. This transport choice does not change CUBIC's window arithmetic.
