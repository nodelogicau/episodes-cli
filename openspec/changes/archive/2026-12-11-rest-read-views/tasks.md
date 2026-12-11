## 1. In-process reads

- [x] 1.1 Add `mcp.Server.CallRead`: find the tool, refuse one that writes or isn't read-only, check its required arguments, decode into its input type refusing unknown fields, and run it through the MCP call path (lock, drain, verb). Return the structured result.

## 2. REST views

- [x] 2.1 Create `internal/api` with the intentions-cli engine: the route table, strict parsing, the method check, the JSON 404, error-code mapping, and the body-hash `ETag` with 304 and `HEAD`.
- [x] 2.2 Add `api.Guard`: a JSON 401 for a missing or wrong bearer, and 403 for a non-loopback `Host` when there is no token.
- [x] 2.3 Embed `openapi.json` and fill in `info.version` at serve time.
- [x] 2.4 `serve`: the `--api` flag and its usage errors, and `httpMux`, which mounts `/mcp` and `/api/` on request. Keep `httpHandler` and `serveHTTP` as wrappers. The startup line names each path as an address. Update the long help.

## 3. Tests

- [x] 3.1 Each route's body equals the verb's `--json`: list with filters, `after` and `limit`; show with and without children; thread; query by text and by uid; validation; and status.
- [x] 3.2 Errors: unknown, repeated and malformed parameters, `query` without text, an unknown id and path, and 405 with the workspace unchanged. `CallRead` refuses a writing tool.
- [x] 3.3 Caching: a stable body and `ETag`, 304, `HEAD`, and a changed `ETag` after a write.
- [x] 3.4 Auth and enablement: a JSON 401, a proxied `Host` with the token, 403 on rebinding, 404 without `--api`, and `/mcp` 404 with `--api` alone.
- [x] 3.5 The document's paths equal the routes. A fake caller pins the status mapping and argument building, and `Guard` has a table of its own.
- [x] 3.6 `serve` usage errors for `--api`.

## 4. Docs

- [x] 4.1 `docs/rest.md`, a README section and verbs-table row, and a CHANGELOG entry.
