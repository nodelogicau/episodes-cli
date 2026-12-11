## Context

particulars-cli added read-only REST views, with conventions meant to carry over to the sibling stores, and intentions-cli has followed.

In episodes-cli each MCP tool already runs its CLI verb in-process. The server builds the verb's arguments from the tool's typed input and runs them one call at a time, under the server's lock and its shutdown drain. The tool's result is the verb's `--json` output.

## Goals / Non-Goals

**Goals:**
- A plain HTTP client gets every read the executive gets, with the same values.
- The conventions are particulars-cli's, unchanged.
- One process serves `/mcp` and `/api/v1/` over one workspace.

**Non-Goals:**
- Writes over REST.
- Change feeds. `list --after` already gives a watcher a cursor, and `/episodes?after=` exposes it.
- Moving the HTTP plumbing into a shared package. episodes' shutdown, which drains calls and then closes sessions, differs from the other two stores', and it stays as it is.

## Decisions

**Views run the read-only tools directly.** `mcp.Server.CallRead(ctx, tool, args)` finds the tool's definition and refuses any tool that writes or isn't annotated read-only. It then decodes `args` into the tool's input type, refusing unknown fields, and runs it through the same path as an MCP call: argument building, the verb, the lock and the drain. No session is needed, because the server already dispatches by definition. A view's value is therefore the verb's `--json` output by construction.

**A route table maps HTTP to tool arguments.**
- The engine is the same as intentions-cli's.
- Each route names its tool, and its path wildcards fill the arguments of the same name: `/episodes/{container}/thread` fills `episode_thread`'s `container`.
- Each query parameter declares its kind (text, boolean or integer) and whether it is required.
- Parameters are parsed strictly before the call.

**Errors come from the verb.**
- The verb's error envelope becomes the body.
- The code maps to a status: `usage` and `invalid` → 400, `not_found` → 404, anything else → 500.
- Input that fails to decode is `usage`.
- A call refused during shutdown is a 500 `runtime` error.

**`api.Guard` holds the auth for `/api/`.**
- With a token, a missing or wrong bearer gets a JSON 401, compared in constant time over hashes.
- Without a token, a non-loopback `Host` gets 403.
- `/mcp` keeps its current bearer check and the SDK's own `Host` check. The existing `httpHandler` and `serveHTTP` remain as wrappers over the new `httpMux` and `serveHTTPWith`, so the HTTP tests pass unchanged.

**The startup line lists each path as a full address**, for example `127.0.0.1:8080/mcp and 127.0.0.1:8080/api/v1/`. An MCP-only line reads `at ADDR/mcp` as before.

**ETag, caching and OpenAPI** follow particulars:
- the ETag is SHA-256 of the body, truncated to 32 hex characters;
- `Cache-Control: no-cache`;
- 304 on a match;
- `openapi.json` is embedded, and a test holds its `paths` equal to the route table.

## Risks / Trade-offs

- [REST reads wait behind writes] → Every call runs one at a time, as MCP calls already do. Reads are fast, and a slow write delays a read rather than racing it.
- [Every request reloads what the verb reads] → This is acceptable for one person's workspace. The ETag saves transfer, not server work.

## Migration Plan

Nothing to migrate. `serve --mcp` behaves as before. Release as a minor version.
