# Read-only REST views

`episodes serve --api --http <addr>` serves one workspace as plain `GET`
resources under `/api/v1/`. It is for a client that needs no model: an app
backend showing a timeline or a thread without paying for an agent to fetch
it. An agent uses MCP (`--mcp`). The two can share one process:

```sh
EPISODES_HTTP_TOKEN=… episodes serve --mcp --api --workspace /data --http :8080
```

The app reads `/api/v1/…` and the agent calls `/mcp`. Both work on one
workspace, one call at a time.

The REST API is an episodes-cli extension. It is not part of the Episodes
Format specification. Its conventions are shared with the other memory
stores' servers (`particulars`, `intentions`).

## Views

Each view runs the named read-only tool in-process, and a tool is its verb.
So the body is compact JSON with the same value as the verb's `--json`
output. Query parameters are the verb's flags in snake case.

| Route | Query parameters | Same value as |
|---|---|---|
| `/api/v1/episodes` | `since`, `until`, `tz`, `standpoint`, `kind`, `container`, `include_withdrawn`, `after`, `by`, `limit` | `list --json` (`episode_list`) |
| `/api/v1/episodes/{id}` | `children` | `show <id> --json` (`episode_show`) |
| `/api/v1/episodes/{container}/thread` | — | `thread <container> --json` (`episode_thread`) |
| `/api/v1/query` | `text` (required), `since`, `until`, `tz`, `standpoint`, `kind`, `container`, `participant`, `limit` | `query <text> --json` (`episode_query`) |
| `/api/v1/validation` | — | `validate --json` (`validate`) |
| `/api/v1/status` | — | `workspace --json` (`workspace_status`) |
| `/api/v1/openapi.json` | — | the OpenAPI 3.1 document for all of the above |

Booleans are `true` or `false`. A watcher can page through everything
recorded with `/api/v1/episodes?after=<last id seen>&limit=100`, as with
`list --after`.

## Conventions

- **Read-only.** `GET` and `HEAD` only. Anything else gets 405 with
  `Allow: GET, HEAD`. Only read-only tools can be reached; no view writes.
- **Strict parameters.** An unknown parameter, a single-valued one given
  twice, a boolean other than `true`/`false`, or a negative or non-integer
  `limit` is a 400 `usage` error that names the parameter.
- **Errors** are `{"error": {"code": "…", "message": "…"}}`, the verb's own
  error. The codes are the CLI's, mapped to statuses:

  | Code | Status |
  |---|---|
  | `usage`, `invalid` | 400 |
  | `unauthorized` | 401 |
  | `forbidden` | 403 |
  | `not_found` | 404 (an unknown id, or an unknown path under `/api/`) |
  | `method_not_allowed` | 405 |
  | anything else (`runtime`, …) | 500 |

- **Caching.** Every response carries an `ETag` hashed from its body, and
  `Cache-Control: no-cache`. Send it back as `If-None-Match` to get 304 when
  nothing changed. The server still reads the workspace for each request;
  the ETag saves the transfer and the client's work.

## Authentication

The token is the same one that guards `/mcp`: the trimmed contents of
`--http-token-file`, else `$EPISODES_HTTP_TOKEN`. When one is set, every
request under `/api/` needs `Authorization: Bearer <token>`, or it gets 401
`unauthorized`. `/healthz` never needs the token.

Without a token, the server listens only on loopback, and answers `/api/`
only when the request's `Host` is `127.0.0.1`, `::1` or `localhost`. Anything
else gets 403 `forbidden`, which stops a web page using DNS rebinding to read
the workspace through the person's browser.
