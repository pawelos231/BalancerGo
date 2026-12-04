# Nominal capacity

Estimates backend capacity from CPU cost and the DATA/ACK link limits, then normalizes it into routing weights. [capacity.go](capacity.go) supplies the calculation used when scenarios request automatic base weights; health and live control decisions are handled elsewhere.

Verification: [tests](tests/docs.md).
