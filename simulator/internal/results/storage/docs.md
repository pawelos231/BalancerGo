# PostgreSQL results

[store.go](store.go) owns database readiness, the connection pool, migrations, and writer coordination. Run, series, sample, and comparison queries serve [recording](../recording/docs.md) and application APIs; [migrations](migrations/docs.md) define the embedded schema.

Verification: [tests](tests/docs.md).
