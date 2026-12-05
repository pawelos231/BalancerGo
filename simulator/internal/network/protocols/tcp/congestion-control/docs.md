# Congestion control

Shared policy interfaces describe ACK, loss, ECN and send-state inputs. Window
arithmetic is shared by the algorithm packages; the factory selects a configured
implementation.

The optional `DeliveryRateObserver` receives sender-derived rate samples only
when BBRv1 is selected. Its `bbr` package owns bandwidth/RTprop filters, the four
BBRv1 phases, model windows, and virtual pacing deadlines. Compact `SendState`
reads exclude diagnostic allocations; classic policies keep their existing path.
