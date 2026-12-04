# Result schema migrations

Ordered SQL files create the migration ledger, result records, and sample lifetimes. [Storage migration code](../migrations.go) embeds and applies them before the repository becomes ready; schema changes belong in a new ordered migration.
