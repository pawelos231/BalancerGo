# ns-3 transport reference

The adapter measures finite TCP uploads through a router and a shared
router-to-server link. Each client has its own full-duplex access link.
It can compare TCP, queue sharing and elapsed execution time. The router
implements IP forwarding. NAT, endpoint CPU limits, backend selection and
weight adjustments are outside the comparison.

All profiles use ns-3 commit `3e18906af20532e2e0433c3522b3d7977aee9d2d`.
Options select the TCP implementation for the same experiment.

| Flags | TCP behavior |
| --- | --- |
| `--stock=true` | Native `TcpSocketBase` with `TcpNewReno` or `TcpCubic`. |
| Default | The adapted `lb-reference-v1` profile without SACK, also supporting classical Reno. |
| `--sack=true` | Both endpoints offer SACK. This works with native TCP and the adapted `lb-reference-sack-v2` profile. |

The minimum RTO is explicitly set to 200 ms on both sides of the comparison.
The application and ns-3 normally use 1 s. The receiver acknowledges immediately.
The tests disable HyStart, timestamps, FACK, ECN, window scaling and pacing.
All profiles use `TcpClassicRecovery`. The ns-3 `LimitedTransmit` switch is
off for the cumulative-ACK path. With SACK, ns-3 can still send new data
when reported bytes leave its estimate of bytes in flight. The Go sender
also uses fresh SACK information to allow new data before recovery.

Both ns-3 profiles retain the native simplified RACK check for a lost
retransmission in [`TcpTxBuffer`](https://gitlab.com/nsnam/ns-3-dev/-/blob/3e18906af20532e2e0433c3522b3d7977aee9d2d/src/internet/model/tcp-tx-buffer.cc#L934).
The [Go sender](../simulator/internal/network/protocols/tcp/sack/docs.md)
also compares send times when a SACK covers new bytes. The two models
can still differ in how they split ranges, estimate flight and reduce
the congestion window.

## How the adapted profile differs

With SACK, every adapted sender retains the native Pipe estimate and recovery
boundary on partial ACKs. Both adapted Reno labels then use the same path.
The adapter records partial ACKs during SACK recovery and counts actual calls
to `IncreaseWindow` skipped on recovery exit. These counters describe control
flow, so a skipped call alone cannot establish its effect on transfer time.

- `reference-socket.h` adapts native NewReno socket machinery to classical
  Reno/CUBIC without negotiated SACK. The first advancing ACK ends recovery, and only classical non-SACK
  recovery uses `min(rwnd, inflated cwnd) - cumulatively outstanding bytes` as
  send credit. Duplicate ACK inflation then actually controls sending, as in
  [RFC 5681 section 3.2](https://www.rfc-editor.org/rfc/rfc5681.html#section-3.2).
- An ACK ending fast recovery deflates the window without also growing it.
  NewReno retains native partial ACK handling and full-ACK option 2. Waiting for
  another event follows the implementation guidance in
  [RFC 6582 section 6](https://www.rfc-editor.org/rfc/rfc6582.html#section-6);
  that passage does not use a formal RFC 2119 MUST.
- `reference-cubic.cc/.h` keep the pinned native CUBIC implementation, including
  its license and attribution, with three transport corrections for this profile:
  Reno startup adds at most one MSS per ACK (including after RTO), slow start
  includes equality with `ssthresh`, and the first CA epoch after RTO uses
  `K=0` and the window at that epoch as `Wmax`. See
  [RFC 3465 section 2.3](https://www.rfc-editor.org/rfc/rfc3465.html#section-2.3),
  [RFC 9438 section 4.10](https://www.rfc-editor.org/rfc/rfc9438.html#section-4.10)
  and [section 4.8](https://www.rfc-editor.org/rfc/rfc9438.html#section-4.8).
  The profile disables HyStart and uses Reno startup.

These corrections do **not** substitute our Go congestion controller for ns-3.
Native per-ACK Reno/NewReno congestion avoidance, threshold calculations,
NewReno's deflation option, CUBIC's integer CA arithmetic, minimum-RTT horizon,
friendliness approximation and conservative timeout-boundary growth remain.
Some choices intentionally differ from newer RFC profiles; this is not a claim
of complete RFC 9438 conformance. The native CUBIC copy constructor also has its
previously omitted configuration/counter fields initialized when copied.

## Build and check

Linux/WSL, with an already built matching ns-3 prefix:

```sh
python3 ns3-adapter/build.py \
  --ns3-prefix /path/to/ns3/output \
  --ns3-source /path/to/ns3-checkout \
  --output /path/to/build-output
/path/to/build-output/ns3-reference --algorithm=cubic --bytes=262144 \
  --clientBitrate=100Mbps --backendBitrate=5Mbps --queuePackets=4
```

The build checks the source revision, clean core files, matching installed TCP
headers and all six required libraries. It runs focused CUBIC and socket tests, then records compiler
commands, source/library hashes and executable hash in `profile.json`. Keep build
output outside this source folder. The JSON result names the reference profile;
optional packet/state JSONL records make timing and byte accounting auditable.
The existing binary libraries are hashed rather than rebuilt; the profile records
that limit on what the source checks establish about their build provenance.

## Reproduce a network experiment

In single-upload mode the SYN is sent at 1 s. Select original byte positions
with `--dropTargets=4381,7301,11681` or use `--dropEvery=20`. Only the first
delivery covering each chosen byte is discarded, after both link delays.
Use `--tracePackets=true --traceFile=packets.jsonl` for SACK ranges and TCP state.

Multi-client mode reads a sorted file of whitespace-separated start times
in nanoseconds and byte counts, one row per client. Ties follow file order.
Each row gets its own client IP address and listener port (8080 plus the row
index, starting at zero) on the same server. A second optional file supplies
strictly positive rates in bit/s at nondecreasing virtual times. A rate
change affects both directions as each next transmission starts.

```sh
printf '1000000000 32768\n%.0s' 1 2 3 4 > flows.txt
printf '1005000000 50000000\n1010000000 100000000\n' > rates.txt
/path/to/build-output/ns3-reference --algorithm=newReno --stock=true \
  --sack=true --flowsFile=flows.txt --rateChangesFile=rates.txt --seed=85 --duration=30 \
  --clientBitrate=1Gbps --backendBitrate=10Mbps --delayMs=0.1 \
  --accessQueue=1024 --queuePackets=3 --receiveWindow=64240 --ssthresh=64240
```

All packets on a given transmitter share its FIFO. Both queue limits count
waiting packets, excluding the packet in service. No random loss or injected
loss is used for multiple clients. The outputs count incoming TCP packets
at IPv4 local delivery and completions when the sender processes the final
cumulative ACK. A negative final time denotes an unfinished upload. Sockets
stay open through the horizon. Each device adds two bytes of PPP framing.

The build runs the focused tests and `check-runs.py` against the binary.
The latter exercises both profiles, SACK on and off, a loss-free queue,
overflow and changes of rate. Detailed experiments and raw captures stay local.
