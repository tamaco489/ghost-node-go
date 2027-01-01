# Running the server

[English](./running.md) | [日本語](./running.ja.md)

How to start and stop the server and the database, and how to run the checks and tests.

## Start and stop

```sh
just run
```

On startup the server logs the address it listens on. When it receives `SIGINT` (Ctrl-C) or `SIGTERM`, it stops accepting connections, waits up to 10 seconds for requests in progress, and then exits.

| Environment variable | Description               | Default           |
| -------------------- | ------------------------- | ----------------- |
| `SERVER_ADDR`        | Address of the load port  | `127.0.0.1:28080` |
| `ADMIN_ADDR`         | Address of the admin port | `127.0.0.1:29090` |

`just health` calls the default address of the load port.

## Ports and connection limits

| Port  | Environment variable | Default address   | Connection limit |
| ----- | -------------------- | ----------------- | ---------------- |
| Load  | `SERVER_ADDR`        | `127.0.0.1:28080` | 4096             |
| Admin | `ADMIN_ADDR`         | `127.0.0.1:29090` | 64               |

When the number of open connections reaches the limit, a new connection is closed at once without a response. The metrics count only the connections to the load port. See [the admin API](../api/admin.md).

If either port cannot be opened, the server closes the other one and exits with a non-zero status. On shutdown, both ports are stopped.

## Timeouts

| Target                                    | Timeout |
| ----------------------------------------- | ------- |
| Reading the request headers               | 5 s     |
| Reading the whole request                 | 10 s    |
| Writing the response                      | 10 s    |
| Keeping a connection for the next request | 60 s    |

## Start and stop the database

The database is PostgreSQL, which runs in the container defined in [compose.yaml](../../compose.yaml). The server does not use the database yet, so it runs without it.

First, copy [.env.example](../../.env.example) to `.env` and set `POSTGRES_PASSWORD`. If it is empty, `just db-up` stops with an error.

```sh
cp .env.example .env
```

| Command        | What it does                                         |
| -------------- | ---------------------------------------------------- |
| `just db-up`   | Starts it and waits until it accepts connections     |
| `just db-down` | Stops it and removes the container. The data is kept |
| `just db-logs` | Shows the logs                                       |
| `just db-psql` | Connects to the running database with `psql`         |

It listens on `127.0.0.1:25432`. The database and the user are both named `ghost_node_go`.

The password is set when the data volume is first created. Changing the value in `.env` later does not change the password in the database.

## Generate the SQL

Checks the CSV files in [db/master](../../db/master) and generates the SQL to load into the database in `db/generated/`. The tool is in [tools/sqlgen](../../tools/sqlgen) and runs with the local Go. It does not need the database.

```sh
just db-gen
```

It writes three files: `master.sql`, `shared.sql`, and `users.sql`. `users.sql` is over 300 MB, so the generated SQL is not committed.

## Checks and tests

| Command                   | What it does                                                                  |
| ------------------------- | ----------------------------------------------------------------------------- |
| `just go-fmt`             | Formats Go files in `cmd/`, `internal/` (rewrites them)                       |
| `just go-lint`            | Formatting, lint, layer dependencies                                          |
| `just go-test`            | Tests (with the data race detector)                                           |
| `just go-mod-check`       | Missing or unused modules in `go.mod`                                         |
| `just sqlgen-lint`        | Formatting and lint of the SQL generator                                      |
| `just sqlgen-test`        | Tests of the SQL generator                                                    |
| `just sqlgen-mod-check`   | Missing or unused modules in the SQL generator                                |
| `just db-gen-check`       | Generates the SQL twice and checks that both match (rewrites `db/generated/`) |
| `just hooks-test`         | Claude Code hooks                                                             |
| `just shell-lint`         | Shell scripts                                                                 |
| `just workflow-lint`      | Workflow syntax                                                               |
| `just workflow-audit`     | Workflow security                                                             |
| `just actions-lock-check` | Pinned actions                                                                |

## Layers and dependency direction

| Location                       | Contents                                                                                             | Internal layers it may import |
| ------------------------------ | ---------------------------------------------------------------------------------------------------- | ----------------------------- |
| `internal/domain/`             | Business rules                                                                                       | None                          |
| `internal/usecase/`            | Application flow, repository interfaces                                                              | `domain`                      |
| `internal/adapter/handler/`    | Parsing HTTP requests and responding                                                                 | `usecase`, `domain`           |
| `internal/adapter/repository/` | Implementations of `usecase` interfaces                                                              | `usecase`, `domain`           |
| `internal/infrastructure/`     | HTTP server start and stop, adjustable clock, seeded random numbers, metrics, DB connection settings | `domain`                      |
| `cmd/server/`                  | Wiring                                                                                               | All                           |

`depguard` in [.golangci.yaml](../../.golangci.yaml) checks the direction.
