# Spec: Elicitation helper for confirmations and account linking

**Issue:** #13
**Status:** Complete

## Problem

Elicitation is generally available in Claude: a tool can stop, ask the user something
through a form or a link, and carry on. Servers made from this template should gate
costly or destructive actions behind a confirmation, and could replace "here's a URL,
go sign in" flows. They run statelessly and never call the client back, so the
server-initiated `elicitation/create` request doesn't fit. go-sdk supports the
stateless pattern instead: multi round-trip requests (SEP-2322), where a handler
returns input requests and an opaque request state, and the client retries the call
with the answers. Every repo would need the same plumbing, so it lives here.

## Acceptance Criteria

- [x] A helper for confirm (form) and link (URL) elicitation using SEP-2322 input
  requests (`TestConfirm_AcceptProceeds`, `TestConfirm_DeclineStops`,
  `TestLink_URLMode`)
- [x] `RequestState` is tamper-evident and bound to the tool and its arguments
  (`TestConfirm_StateIsTamperEvident`, `TestConfirm_StateBoundToToolAndArguments`,
  `TestConfirm_ExpiredStateAsksAgain`, `TestConfirm_MissingAnswerAsksAgain`)
- [x] Graceful fallback for clients without elicitation support
  (`TestConfirm_NoElicitationFallsBack`, `TestLink_FormOnlyClientFallsBack`)
- [x] An example tool and tests for the confirm, decline and fallback paths
  (`confirm_echo`, `TestConfirmEcho_ConfirmDeclineFallback`, and over stateless
  Streamable HTTP `TestMCPElicitation`)
- [x] The runbook covers verifying elicitation through a gateway
- [x] `internal/elicit` is owned in the manifest, so downstream repos get a
  `template-sync` issue

## Notes

- **API.** `elicit.FromEnv(EnvPrefix)` makes one `Gate` per server. A handler calls
  `gate.Confirm(req, message)` or `gate.Link(req, message, url)`. A non-nil result
  goes back to the client unchanged (it asks, or asks again); otherwise the outcome is
  `Confirmed`, `Declined` or `Unsupported`. Decline and cancel both count as declined,
  as does accepting the form with `confirm` set to false.
- **Request state.** `base64url(payload).base64url(HMAC-SHA256)`. The payload holds
  the question's kind, the tool name, a SHA-256 of the canonical arguments (sorted
  keys, no whitespace), an expiry (10 minutes) and a nonce. A retry whose state
  doesn't verify, doesn't match the call, has expired or carries no answer is asked
  again, never treated as an answer. The state isn't single-use: within its 10
  minutes the same answer would confirm the identical call again. Making it
  single-use needs a store, which a stateless server doesn't have; binding to the
  exact arguments limits a replay to repeating the action the user already approved.
- **Key.** `<PREFIX>_ELICIT_KEY`, at least 32 bytes. Unset, a random key is made at
  startup, so a question pending across a restart is just asked again. Several
  instances behind one endpoint need the same key.
- **Who gets asked.** Only clients on protocol 2026-07-28 or later that declare the
  elicitation mode (`form`, or an empty elicitation capability, for `Confirm`; `url`
  for `Link`). Older clients would need a server-to-client request, which a stateless
  server can't make, so they get `Unsupported` and the tool's usual behaviour.
- **Link.** Accepting a URL elicitation only means the user went through the page,
  so the tool should still check the account afterwards. URL mode also has an
  `elicitation/complete` notification, which a stateless server can't send; it isn't
  used.
- **Downstream.** vault-mcp #89 and speediance-mcp #16 (confirmations) and kroger-mcp
  #68 (account linking) build on this once their repos sync.
