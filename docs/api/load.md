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

A path that is not defined gets 404. A defined path with the wrong method gets 405, with the allowed methods in `Allow`.
