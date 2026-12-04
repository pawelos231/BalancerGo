# Congestion policy factory

The factory selects none, Tahoe, Reno, NewReno or CUBIC from shared TCP
configuration. It adapts configuration without owning endpoint or packet queues.
