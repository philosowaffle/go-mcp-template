# Runbook

## Prerequisites

- Go (version in `go.mod`), Docker with Compose, Task (`go-task`)

## Local Setup

1. Copy `.env.example` to `.env` and fill in the values.
2. `task build`, then `task test`.

## Telemetry

Traces and metrics are off until `OTEL_EXPORTER_OTLP_ENDPOINT` is set (see
`.env.example`). To look at them locally, run a collector with a UI, such as Jaeger,
which takes OTLP over HTTP on port 4318:

```sh
docker run --rm -p 16686:16686 -p 4318:4318 jaegertracing/jaeger
OTEL_EXPORTER_OTLP_TRACES_ENDPOINT=http://localhost:4318/v1/traces task run
```

Each MCP call is a span (`tools/call <tool>`) under its HTTP request, with
`mcp.response.size` (bytes) and `mcp.response.tokens_estimate` (bytes / 4). Metrics
go to a collector that takes them: `mcp.server.response.size` and
`mcp.server.operation.duration`, histograms by method and tool. Without a collector,
`<PREFIX>_LOG_LEVEL=debug` logs each call's size and duration.

## Skills

The server publishes the skills in `skills/` over MCP (`io.modelcontextprotocol/skills`):
`skills/list` and `skills/get` for the catalog, and `resources/read` on
`skill://<name>/<path>` for each file. To see what a running server serves:

```sh
H=(-H 'Content-Type: application/json' -H 'Accept: application/json, text/event-stream')
curl -s "${H[@]}" http://127.0.0.1:8080/ -d '{"jsonrpc":"2.0","id":1,"method":"skills/list"}'
curl -s "${H[@]}" http://127.0.0.1:8080/ \
  -d '{"jsonrpc":"2.0","id":2,"method":"resources/read","params":{"uri":"skill://echo-text/SKILL.md"}}'
```

Add `-H "Authorization: Bearer $TOKEN"` when auth is on.

### Checking skills reach the client through a gateway

An MCP gateway or proxy in front of the server may not forward extension methods or
`skill://` resources yet. Before relying on skills there, check through the gateway's
endpoint, the way the client connects:

1. `initialize`: the response's `capabilities.extensions` must include
   `io.modelcontextprotocol/skills`, next to `capabilities.resources`. If the gateway
   rebuilds capabilities, the extension is often what goes missing.
2. `skills/list` (send the gateway's `Mcp-Session-Id` header if `initialize` returned
   one): it must return the same skills, URIs, digests and sizes as the server does
   directly. A "method not found" error means the gateway doesn't forward it.
3. `resources/read` on one `skill://` URI: the content must come back unchanged. A
   gateway that namespaces or rewrites resource URIs breaks the skill's manifest.

If any step fails, connect the client to the server directly for skills, or keep the
guidance in tool descriptions until the gateway forwards them.

## Troubleshooting

Add entries as they come up.
