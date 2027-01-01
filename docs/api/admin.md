# Admin API

[English](./admin.md) | [日本語](./admin.ja.md)

The admin port exposes the counters of the server. It runs apart from the load port and has its own routes, so the requests for the metrics are not counted as load.

## Endpoints

The paths, fields, and status codes are in [admin.openapi.yaml](./admin.openapi.yaml) (descriptions in Japanese).

To read the definition in Swagger UI, run `just api-docs-up`, open <http://127.0.0.1:28081>, and choose `admin` in the list of definitions at the top of the page.

## Metrics

`GET /metrics` returns the counters in the Prometheus text format, with `Content-Type: text/plain; version=0.0.4`.

```sh
curl -i http://127.0.0.1:29090/metrics
```

Only the requests and connections of the load port are counted. The admin port is not counted.

## Metric names

| Name                                         | Type      | Meaning                                                                   |
| -------------------------------------------- | --------- | ------------------------------------------------------------------------- |
| `ghost_node_http_requests_total`             | counter   | Requests, with the labels `method`, `endpoint`, and `status`              |
| `ghost_node_http_request_duration_seconds`   | histogram | Time from entering the handler to leaving it, with the same labels        |
| `ghost_node_http_connections`                | gauge     | Connections open now                                                      |
| `ghost_node_http_connections_accepted_total` | counter   | Connections accepted                                                      |
| `ghost_node_http_connections_rejected_total` | counter   | Connections closed at once without a response, because of the limit       |
| `ghost_node_fault_injections_total`          | counter   | Injected faults. Only the `# HELP` and `# TYPE` lines are written for now |

The labels mean the following.

- `method` is `GET`, `POST`, `PUT`, or `DELETE`. Any other method is `other`.
- `endpoint` is the registered path, such as `/v1/health`, without the method. A request that matches no route is `unmatched`.
- `status` is the status of the response. `499` means the client closed the connection before the response was complete.

## Errors

Errors have the same shape as on the load port. See [the load API](./load.md#errors).

If the values cannot be written, `GET /metrics` returns `500` with this body.

```json
{ "error": { "code": "internal_error", "message": "internal server error" } }
```
