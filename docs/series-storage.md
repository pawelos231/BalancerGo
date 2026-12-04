# Series metadata after restart and deletion

Startup reconciles running experiment-series manifests before deleting incomplete
results. It reads one bounded plan at a time and preserves every planned attempt,
its identifiers, exact seed and scenario values. Legacy manifests that do not
contain a `runs` array remain unchanged.

A run with confirmed successful persistence supplies its saved execution outcome
and `persistenceStatus: "success"`, even when the last series checkpoint still
said running. An unresolved active attempt becomes execution `interrupted` and
persistence `unknown`, with an explanation of the backend restart. Attempts that
were never started retain `notStarted`. The overall series becomes `interrupted`,
or `finished` when every planned attempt has a confirmed saved result. Startup
does not resume execution.

Deleting a result updates its matching series attempt to persistence `discarded`
in the same transaction as deleting the run and its history. The plan, execution
outcome, exact seed and historical run ID remain available. Repeated deletion is
harmless.

Series checkpoints replace the document while preserving an existing attempt's
`discarded` marker. A stale CLI checkpoint cannot undo a later manual deletion;
its other metadata can still advance. This does not recreate deleted run rows.

The 1 MiB admission limit applies to submitted plans. Trusted recovery annotations
may grow an accepted plan slightly; they preserve its source instead of making
the backend permanently unavailable because its own restart text exceeded that cap.

Every ready writer retains a shared PostgreSQL session advisory lock. A backend
must hold the exclusive form before its initial recovery; it waits while another
writer remains active. Recorded CLI runs attach with `OpenAttached`, acquire the
shared lock and never clean another process's unfinished results. The dedicated
lease connection is physically closed before returning it to the pool. Reconnecting
an initialized writer reacquires the shared lease without repeating recovery.
