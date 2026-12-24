# ns-3 transport reference

This tool compares one finite TCP upload through a three-node, two-hop path.
It measures packet accounting and virtual completion time, not load-balancing
policies, NAT, host CPU costs or simulator throughput. The upload starts at 1 s;
sockets stay open until the configured horizon so FIN does not change the result.

`lb-reference-v1` is a **modified comparison profile**, built against ns-3 commit
`3e18906af20532e2e0433c3522b3d7977aee9d2d`. It is not an unmodified ns-3 release.
Earlier captures and their original executable remain historical baselines.

The comparison profile explicitly sets minimum RTO to **200 ms**, matching the
archived Go comparison inputs. Native ns-3 defaults to **1 s**; BalancerGo now
uses that default too. Replaying the historical profile still requires an
explicit 200 ms minimum on both sides. Changing only the adapter would leave
the paired inputs mismatched; saved results have not been rerun with the new
application default.

## Corrections

- `reference-socket.h` adapts native NewReno socket machinery to classical
  Reno/CUBIC: the first advancing ACK ends recovery, and only classical non-SACK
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
python3 benchmarks/ns3-reference/build.py \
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

The paired 20-scenario campaign and full before/after Markdown/JSON reports live
locally under `research/comparisson/2026-12-07-reference-adapter-fixes/`.
It reuses the previous exact 60 JSON configurations and Go executable, executes
both models again, checks ledger invariants, and verifies all Go model results
against the unchanged baseline. Packet totals can change when recovery changes
the later sequence of queue admissions and drops.

Maintained sources in root `benchmarks/` belong to `every`; `main` keeps this
folder local. Research captures and generated executables remain ignored.
