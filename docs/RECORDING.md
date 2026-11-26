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
