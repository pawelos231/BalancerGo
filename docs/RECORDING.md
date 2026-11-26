# Recording without blocking the model

The simulation owner reads selected metrics. A separate worker writes detached
records to PostgreSQL. It never receives a world, client, backend or link pointer.

## Virtual sampling

Sampling deadlines use virtual time but live outside the DES heap. They do not
consume `MaxEvents`, allocate event IDs, or change the next model event. A periodic
observation runs after all model work at that timestamp. Creating and ending a
selected client also attempts a sample, so short-lived clients can remain visible.

The sampler checks the budget before constructing observations. Full or busy
history storage skips the attempt immediately. Per-client periodic scans rotate
through at most 256 retained client slots per deadline; large selections therefore
have partial coverage rather than stopping the model to copy every client.

Every 100 real milliseconds the sampler examines buffer pressure. At 75% occupancy
it doubles future virtual intervals; below 25% it halves them toward the requested
interval. These are recording intervals, not a change to simulation speed.

## Transfer phases

Each TCP client attempts one final transfer record when it ends or when the run
ends. SYN-only sources have no transfer record. Handshake ends on SYN/ACK, payload
runs from the first actual DATA send to its final cumulative ACK, and total
transfer includes handshake and configured gaps. Connection lifetime additionally
includes closing and TIME_WAIT. An unfinished phase is absent, never zero.

The backend attribution records the route selected by the LB. Expiring that route
later does not erase the completed transfer measurement. Endpoint samples and
transfer records share the configured record and encoded-byte limits.

## Network scopes

An endpoint's network counters describe its attached directed paths. These scopes
can overlap: the backend's incoming path is also an LB output. Do not sum endpoint
drop percentages to obtain a global percentage. The final run summary counts each
physical link and the shared ingress once, with matching offered/drop counters.

`txBytes` includes serialization of headers and retransmissions; `rxBytes` counts
delivered bytes. Neither value is application goodput. Rates divide counter changes
by the actual virtual interval between stored points.

## Bounded buffer and writer

The application owns one 16 MiB recording buffer, shared by endpoint samples and
transfer records across pending runs. Users cannot enlarge it in their sampler
JSON. Admission uses `TryLock`: a busy/full buffer drops the new attempt instead
of delaying packet processing. Each record owns its encoded bytes, and batches
copy ring slots into a separate bounded array before SQL. A small slice never
keeps the complete ring's backing storage alive.

The internal memory charge reserves six times the encoded byte capacity plus
512 bytes per record, ring storage, and one full batch's decode headroom. This
conservative charge is distinct from the encoded-byte history quota and from
PostgreSQL disk usage.

The writer sends a batch at the first threshold: 256 KiB, 1000 records, or
100 real milliseconds from its first record. It never splits a record. Ending
the run or reaching a history limit immediately flushes the partial last batch.

The first write can be retried three times with exponential full jitter. Retries
keep record IDs unchanged. A missing COMMIT response is uncertain: its payload
RAM is released after retries, but its logical record/byte reservation remains.
It is not counted as a confirmed write or a definite gap. The manifest separately
reports confirmed, dropped and uncertain records.

Limits include confirmed writes, reservations and each incoming record. Reaching
either limit closes admission for the rest of the run; previously accepted records
continue draining. It does not clear successful history or stop the simulation.

Final summaries use a separate bounded control path. Results becomes ready only
after accepted history and the final summary settle. Stop and clear has a separate
reliable cancellation/delete intent and cascades through the run's stored records.
An unconfirmed deletion is an error, never a false indication that clearing worked.
