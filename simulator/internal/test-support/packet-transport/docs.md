# Immediate test transport

[packet-transport.go](packet-transport.go) delivers packets synchronously and exposes a receiver callback for isolated checks. It implements the [network](../../network/docs.md) boundaries while letting tests omit extra travel events.
