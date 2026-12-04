# PostgreSQL setup and readiness

E8.1 provides a PostgreSQL connection, versioned migration initialization and a
storage readiness endpoint. It does not yet define metric tables, persist
experiment results or provide a server Results API. The current browser Results
library remains local to the browser.

## Run with Docker Compose

From the repository root, with Docker Desktop running Linux containers:

```sh
docker compose up --build
```

Compose starts the frontend, backend and `postgres` service. PostgreSQL uses
`postgres:18-alpine`, a `pg_isready` healthcheck and the named `postgres_data`
volume mounted at `/var/lib/postgresql`. The PostgreSQL 18 image keeps its data
under that directory. The backend starts independently of PostgreSQL health;
the simulator remains available while storage initializes or is unavailable.

The database port is published only on the local machine at `127.0.0.1:5433`.
The backend container connects to `postgres:5432` on the Compose network.
The default credentials below are for local development:

| Variable | Default | Purpose |
| --- | --- | --- |
| `POSTGRES_USER` | `loadbalancer` | Database role created on first initialization. |
| `POSTGRES_DB` | `loadbalancer` | Database created on first initialization. |
| `POSTGRES_PASSWORD` | `loadbalancer` | Password for the development role. |
| `POSTGRES_PORT` | `5433` | Local host port; containers continue to use port `5432`. |
| `LB_DATABASE_URL` | URL built from the credentials above and `postgres:5432` | Backend connection string. An explicit empty value disables storage. |

Override these variables in the shell before starting Compose. For example, in
PowerShell:

```powershell
$env:POSTGRES_PORT = '5434'
$env:POSTGRES_PASSWORD = 'local-development-password'
docker compose up --build
```

When `LB_DATABASE_URL` is unset, Compose builds its value from `POSTGRES_USER`,
`POSTGRES_PASSWORD` and `POSTGRES_DB`, with `sslmode=disable` for this local
database. If credentials contain reserved URL characters such as `@`, `:` or
`/`, also set `LB_DATABASE_URL` explicitly with those components URL-encoded.
Use a connection string appropriate to your database when overriding it to
connect elsewhere.

`POSTGRES_USER`, `POSTGRES_DB` and `POSTGRES_PASSWORD` initialize an empty data
volume. Changing them later does not update roles, passwords or databases in an
existing volume; the backend connection string must match the stored database.

## Storage readiness

With the default Compose backend port:

```powershell
Invoke-RestMethod 'http://localhost:8081/storage/status'
```

`GET /storage/status` returns a JSON object with a `status` field:

| Status | HTTP code | Meaning |
| --- | --- | --- |
| `disabled` | `200` | No `LB_DATABASE_URL` is configured. |
| `unavailable` | `503` | Storage is configured, but a connection or required migrations are not ready. |
| `ready` | `200` | The database connection is usable and required migrations are applied. |

For example, ready storage includes `"status":"ready"`. A healthy PostgreSQL
container alone does not establish application readiness: the backend must also
connect and apply its migrations. `/healthz` remains an HTTP liveness check and
does not depend on database availability. The frontend waits for backend
liveness, so a storage outage does not block access to simulation controls.

The endpoint returns the last background check without querying PostgreSQL.
Checks run every two real seconds, with a three-second operation timeout, so a
database outage or recovery can take a few seconds to appear. `schemaVersion`
identifies the verified migration version. Invalid connection-string syntax
fails startup with a configuration error; an unavailable server is retried.

## Persistent data

The `postgres_data` named volume survives backend/database container recreation,
`docker compose down` and later `docker compose up` commands. Compose prefixes the
volume name with its project name. Use the same project when restarting to reuse
the same database. Removing the volume, including with `docker compose down -v`,
deletes its data.

At this stage the volume retains migration metadata rather than saved
experiment results. Migrations apply in version order and record successful
versions so a later backend startup does not reapply them.
Applied SQL checksums are verified as well. A changed or incompatible migration
ledger keeps storage unavailable rather than reporting a successful connection
as ready. Migration checks run transactionally and recover after the problem is
corrected.

## Run the backend natively

Without `LB_DATABASE_URL`, `go run .` and CLI execution remain database-free.
To use the Compose database from a native HTTP backend, first start only the
database from the repository root:

```powershell
docker compose up -d postgres
$env:LB_DATABASE_URL = 'postgres://loadbalancer:loadbalancer@127.0.0.1:5433/loadbalancer?sslmode=disable'
Set-Location simulator
go run .
```

Adjust the credentials and port when using overrides. The native HTTP backend
defaults to port `8080`, so its readiness endpoint is
`http://localhost:8080/storage/status`. To return to database-free execution in
PowerShell, remove the variable before starting the backend:

```powershell
Remove-Item Env:LB_DATABASE_URL -ErrorAction SilentlyContinue
```

## Run PostgreSQL integration tests

From `simulator/`, set a PostgreSQL admin URL and run the storage tests:

```powershell
$env:LB_TEST_DATABASE_URL = 'postgres://loadbalancer:loadbalancer@127.0.0.1:5433/loadbalancer?sslmode=disable'
go test ./internal/results/storage/...
```

The integration tests are skipped when `LB_TEST_DATABASE_URL` is unset. Its role
must be able to create databases. Each test creates and removes only its own
uniquely named `lb_storage_test_...` database; existing application data is not
used for migration tests. Unit tests and HTTP status tests need no PostgreSQL.
