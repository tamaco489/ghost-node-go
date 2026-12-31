# Running the server

[English](./running.md) | [日本語](./running.ja.md)

Details of starting and stopping the server, and how to run the checks and tests.

## Start and stop

```sh
just run
```

On startup the server logs the address it listens on. When it receives `SIGINT` (Ctrl-C) or `SIGTERM`, it stops accepting connections, waits up to 10 seconds for requests in progress, and then exits.

| Environment variable | Description       | Default           |
| -------------------- | ----------------- | ----------------- |
| `SERVER_ADDR`        | Address to listen | `127.0.0.1:28080` |

`just health` calls the default address.

## Timeouts

| Target                                    | Timeout |
| ----------------------------------------- | ------- |
| Reading the request headers               | 5 s     |
| Reading the whole request                 | 10 s    |
| Writing the response                      | 10 s    |
| Keeping a connection for the next request | 60 s    |

## Checks and tests

| Command                   | What it does                                            |
| ------------------------- | ------------------------------------------------------- |
| `just go-fmt`             | Formats Go files in `cmd/`, `internal/` (rewrites them) |
| `just go-lint`            | Formatting, lint, layer dependencies                    |
| `just go-test`            | Tests (with the data race detector)                     |
| `just go-mod-check`       | Missing or unused modules in `go.mod`                   |
| `just hooks-test`         | Claude Code hooks                                       |
| `just shell-lint`         | Shell scripts                                           |
| `just workflow-lint`      | Workflow syntax                                         |
| `just workflow-audit`     | Workflow security                                       |
| `just actions-lock-check` | Pinned actions                                          |

## Layers and dependency direction

| Location                       | Contents                                              | Internal layers it may import |
| ------------------------------ | ----------------------------------------------------- | ----------------------------- |
| `internal/domain/`             | Business rules                                        | None                          |
| `internal/usecase/`            | Application flow, repository interfaces               | `domain`                      |
| `internal/adapter/handler/`    | Parsing HTTP requests and responding                  | `usecase`, `domain`           |
| `internal/adapter/repository/` | Implementations of `usecase` interfaces               | `usecase`, `domain`           |
| `internal/infrastructure/`     | HTTP server start and stop, adjustable clock, metrics | `domain`                      |
| `cmd/server/`                  | Wiring                                                | All                           |

`depguard` in [.golangci.yaml](../../.golangci.yaml) checks the direction.
