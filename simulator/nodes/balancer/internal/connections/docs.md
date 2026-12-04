# Balancer connection mappings

[table.go](table.go) registers client instances, pins backend routes, and maintains lookup indexes and mapping counts. Connection activity and expiry belong to this [balancer](../../docs.md) view; endpoint TCP state belongs to the protocol owners.
