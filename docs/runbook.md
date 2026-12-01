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

## Elicitation

Tools gated with `internal/elicit` ask the user through multi round-trip requests
(SEP-2322): the first `tools/call` returns `"resultType": "input_required"` with
`inputRequests` and a signed `requestState`; the client asks the user and calls the
tool again with `inputResponses` and the same `requestState`. Nothing is kept between
the two calls. The state expires after 10 minutes and holds only for the same tool and
arguments. `<PREFIX>_ELICIT_KEY` signs it (random per process when unset; see
`.env.example`).

To see the question a running server sends (2026-07-28 protocol, `_meta` per request):

```sh
H=(-H 'Content-Type: application/json' -H 'Accept: application/json, text/event-stream'
   -H 'Mcp-Protocol-Version: 2026-07-28' -H 'Mcp-Method: tools/call' -H 'Mcp-Name: confirm_echo')
META='"_meta":{"io.modelcontextprotocol/protocolVersion":"2026-07-28","io.modelcontextprotocol/clientCapabilities":{"elicitation":{"form":{}}}}'
curl -s "${H[@]}" http://127.0.0.1:8080/ \
  -d '{"jsonrpc":"2.0","id":1,"method":"tools/call","params":{"name":"confirm_echo","arguments":{"text":"hi"},'"$META"'}}'
```

### Checking elicitation reaches the client through a gateway

A gateway in front of the server must pass both halves through unchanged:

1. Call a gated tool through the gateway with a client that declares elicitation. The
   result must keep `resultType`, `inputRequests` and `requestState`. A gateway that
   rebuilds results often drops them, and the client then sees an empty result.
2. Answer the question. The retried call must reach the server with `inputResponses`
   and `requestState` intact; with debug logging the server logs the second
   `tools/call`. If the tool asks again every time, the gateway is dropping or
   rewriting `requestState`.
3. A client that doesn't declare elicitation, or speaks an older protocol, must get
   the tool's usual result with no question. If the gateway rewrites the client's
   capabilities, every client looks like this.

If a step fails, connect the client to the server directly for gated tools; the tools
still work without elicitation, as they did before.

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
