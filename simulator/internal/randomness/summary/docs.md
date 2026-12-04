# Configured mean summaries

[summary.go](summary.go) computes realized whole-unit means and error bounds, including flooring and truncated distributions. Capacity preparation uses these summaries before execution; the calculations consume no [random stream](../source/docs.md).

Verification: [tests](tests/docs.md).
