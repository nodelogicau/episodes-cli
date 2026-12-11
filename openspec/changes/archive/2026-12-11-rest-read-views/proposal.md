## Why

The executive's architecture (nodelogicau/executive ADR 0006) has two kinds of client for each memory store. The executive reasons and calls memory over MCP. The planning app's backend calls memory over REST for deterministic reads such as timelines and threads, without paying for a model. particulars-cli and intentions-cli now serve read-only REST views beside `/mcp`. episodes-cli should serve its reads the same way, with the same conventions, so the app talks to all three stores alike.

## What Changes

- `serve --api` serves read-only REST views under `/api/v1/` on the `--http` listener, beside `/mcp` or alone.
- Six views: `/episodes` (list), `/episodes/{id}`, `/episodes/{container}/thread`, `/query`, `/validation` and `/status`.
- Each view runs the matching read-only tool in-process. A tool is its verb, so the body is the verb's `--json` output.
- The conventions are particulars-cli's:
  - `GET` and `HEAD` only;
  - strict query parameters;
  - `{"error": {"code", "message"}}` with the CLI's codes mapped to statuses;
  - a body-hashed `ETag` with 304 on `If-None-Match`;
  - an embedded `openapi.json`.
- The bearer token guards `/api/` as it guards `/mcp`. Without a token, `/api/` answers only a loopback `Host`, as a guard against DNS rebinding.
- **BREAKING (usage only):** `serve` needs `--mcp` or `--api`, and `--api` needs `--http`. `serve` without `--mcp` was already a usage error, and only its message changes.

## Capabilities

### New Capabilities
- `rest-api`: read-only REST views of one workspace, their conventions, and how they are enabled and authenticated.

### Modified Capabilities
- `mcp-server`: `serve` accepts `--api` alongside or instead of `--mcp`.

## Impact

- New package `internal/api`: routes, strict parameters, ETags, the OpenAPI document, and `Guard` for the token and loopback-`Host` checks.
- `internal/mcp`: the new `CallRead` runs a read-only tool as an MCP call would.
- `internal/cli/cmd_serve.go`: the `--api` flag, and a mux that mounts `/mcp` and `/api/` on request.
- Docs: new `docs/rest.md`, plus a README section and a CHANGELOG entry.
- No change to the format, the files or any tool's result.
