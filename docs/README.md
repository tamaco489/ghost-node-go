# ghost-node-go

[English](./README.md) | [日本語](./README.ja.md)

## About this repository

An HTTP server written in Go that serves as a target for load testing tools.

The only endpoint so far is `GET /v1/health`, which reports that the server is alive.

## Goals

- **Act as a target for measurements**: provide a server whose behavior is known in advance, so that you can check whether a load testing tool measures correctly
- **Learn how servers are structured**: build it with Clean Architecture and check the dependency direction between layers with a linter

## Out of scope

- Production use
- Real authentication and integration with external services
- TLS
- Real-time communication over WebSocket or UDP

## Technologies

| Item           | Details                        |
| -------------- | ------------------------------ |
| Language       | Go                             |
| Architecture   | Clean Architecture             |
| Protocol       | REST over HTTP/1.1 with JSON   |
| Testing        | The standard `testing` package |
| Linting        | golangci-lint (`depguard`)     |
| API definition | OpenAPI, Swagger UI            |
| Database       | PostgreSQL                     |
| Containers     | Docker Compose                 |
| Commands       | just                           |
| CI             | GitHub Actions                 |

## Usage

You need [just](https://just.systems/), and Go and golangci-lint at the versions in [.tool-versions](../.tool-versions). To read the API definition in a browser or to run the database, you also need Docker.

```sh
just run      # start the server (stop with Ctrl-C)
just health   # in another terminal, call the health check
just go-lint  # check formatting, lint, and layer dependencies
just go-test  # run the tests
```

The load port listens on `127.0.0.1:28080`, and the admin port on `127.0.0.1:29090`. Run `just` to list the other commands.

## Documentation

| Document                                         | Contents                                                                              |
| ------------------------------------------------ | ------------------------------------------------------------------------------------- |
| [Running the server](./usage/running.md)         | Startup details, environment variables, database, linting and testing                 |
| [API](./api/load.md)                             | Behavior of the API, `curl` examples                                                  |
| [API definition](./api/load.openapi.yaml)        | Paths, fields, and status codes (OpenAPI, descriptions in Japanese)                   |
| [Admin API](./api/admin.md)                      | Metrics on the admin port, metric names, `curl` examples                              |
| [Admin API definition](./api/admin.openapi.yaml) | Paths, fields, and status codes of the admin port (OpenAPI, descriptions in Japanese) |
