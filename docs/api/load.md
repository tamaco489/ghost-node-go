# API

[English](./load.md) | [日本語](./load.ja.md)

Behavior of the endpoints and examples of calling them.

## Endpoints

Paths, fields, and status codes are in the OpenAPI definition, [load.openapi.yaml](./load.openapi.yaml) (descriptions in Japanese).

You can read the definition in Swagger UI in a browser. It needs only Docker and [just](https://just.systems/); the server does not have to be running.

```sh
just api-docs-up    # start Swagger UI
just api-docs-down  # stop it
```

After it starts, open <http://127.0.0.1:28081>. Reload the page after editing the definition. The page has no button for sending requests, because the server returns no CORS headers and the browser could not read the response.

## Health check

`GET /v1/health` reports that the server can respond. It does not look at the state of other components.

```sh
curl -i http://127.0.0.1:28080/v1/health
```

## Errors

Errors from the router have this shape, with `Content-Type: application/json`.

```json
{ "error": { "code": "route_not_found", "message": "route not found" } }
```

The checks run in the order below, and the first match decides the response.

| Case                                                                                                   | Status | `code`                   |
| ------------------------------------------------------------------------------------------------------ | ------ | ------------------------ |
| Method is not one of GET, HEAD, POST, PUT, PATCH, DELETE, CONNECT, OPTIONS, or TRACE                   | 501    | `method_not_implemented` |
| No path matches                                                                                        | 404    | `route_not_found`        |
| Path matches, but the method differs (`Allow` lists the allowed methods, `GET, HEAD` for `/v1/health`) | 405    | `method_not_allowed`     |

The responses of a handler that is registered for a path are not changed by this shape.
