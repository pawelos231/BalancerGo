# Application entry

[bootstrap.go](bootstrap.go) reads CLI settings and starts headless runs, scenario series, matrices, or the [interactive service](../../http/live/docs.md). This package stays internal because startup is shared by CLI and HTTP modes. Configuration preparation feeds [scenario compilation](../experiment/scenario/docs.md); execution and [result recording](../results/recording/docs.md) remain shared with the rest of the backend.
