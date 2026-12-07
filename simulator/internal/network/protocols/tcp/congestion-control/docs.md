# Congestion control

Shared policy interfaces describe ACK, loss, ECN and send-state inputs. Window
arithmetic is shared by the algorithm packages; the factory selects a configured
implementation.

`ACKResponse.ClassicRecoveryComplete` reports a classic recovery exit as a
transport action. Reno and CUBIC set it on their first advancing ACK, allowing
another three duplicate ACKs to repair a second hole in that flight. NewReno
keeps its partial-ACK retry and old-flight boundary; SACK/PRR wait for the full
recovery flight. The sender also keeps post-RTO and ECN guards independent of
this signal. Diagnostic phase names do not control these transitions.

The optional `DeliveryRateObserver` receives sender-derived rate samples only
when BBRv1 is selected. Its `bbr` package owns bandwidth/RTprop filters, the four
BBRv1 phases, model windows, and virtual pacing deadlines. Compact `SendState`
reads exclude diagnostic allocations; classic policies keep their existing path.
