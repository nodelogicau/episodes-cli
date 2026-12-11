# rest-api Specification

## Purpose
`serve --api`: read-only REST views of one workspace over HTTP, alongside or instead of MCP. Introduced by change `rest-read-views`.
## Requirements
### Requirement: Read-only views
With `serve --api --http <addr>`, the server SHALL serve the following `GET` views under `/api/v1/`. Each view SHALL run the named read-only tool with the arguments its path and query give. Its response body SHALL be compact JSON that parses to the same value as the listed verb's `--json` output against the same workspace state.

| Route | Query parameters | Tool | Same value as |
|---|---|---|---|
| `/api/v1/episodes` | `since`, `until`, `tz`, `standpoint`, `kind`, `container`, `include_withdrawn`, `after`, `by`, `limit` | `episode_list` | `list --json` |
| `/api/v1/episodes/{id}` | `children` | `episode_show` | `show <id> --json` |
| `/api/v1/episodes/{container}/thread` | none | `episode_thread` | `thread <container> --json` |
| `/api/v1/query` | `text` (required), `since`, `until`, `tz`, `standpoint`, `kind`, `container`, `participant`, `limit` | `episode_query` | `query <text> --json` |
| `/api/v1/validation` | none | `validate` | `validate --json` |
| `/api/v1/status` | none | `workspace_status` | `workspace --json` |

A path wildcard SHALL fill the tool argument of the same name. A boolean parameter SHALL accept only `true` or `false`, and `limit` only a non-negative integer. An unknown query parameter, a parameter given twice, a malformed value or a missing required parameter SHALL be a usage error that names the parameter. Only tools annotated read-only SHALL be reachable, and no view SHALL write to the workspace.

#### Scenario: A listing over REST equals the verb
- **WHEN** `GET /api/v1/episodes?kind=note` is requested
- **THEN** the response is 200 with `Content-Type: application/json`, and its body parses to the same value as `episodes list --kind note --json`

#### Scenario: A thread
- **WHEN** `GET /api/v1/episodes/epi_C/thread` is requested for a conversation container `epi_C`
- **THEN** the body equals `episodes thread epi_C --json`

#### Scenario: Query needs text
- **WHEN** `GET /api/v1/query` is requested with no `text`
- **THEN** the response is 400 with `error.code: "usage"`, and the message names `text`

#### Scenario: A writing tool is unreachable
- **WHEN** the in-process caller is asked to run `episode_record_inline`
- **THEN** it refuses before the verb runs, and nothing is written

### Requirement: Views are deterministic and cacheable
Two requests for the same view and parameters, against an unchanged workspace, SHALL return identical bodies. Every successful response SHALL carry a strong `ETag` derived from a hash of its body, and `Cache-Control: no-cache`. A request whose `If-None-Match` matches the current `ETag` SHALL get 304 with no body. `HEAD` SHALL return the headers `GET` would, with no body.

#### Scenario: Revalidation without a change
- **WHEN** a client requests `/api/v1/episodes`, then repeats the request with `If-None-Match` set to the returned `ETag`, and the workspace is unchanged
- **THEN** the second response is 304 with no body

#### Scenario: Revalidation after a write
- **WHEN** an episode is recorded between the two requests
- **THEN** the second response is 200 with a different `ETag`

### Requirement: Errors carry the CLI's codes
A failed view SHALL return a JSON body `{"error": {"code": <code>, "message": <text>}}`: the verb's error, or the router's own. The status SHALL be:

| Code | Status |
|---|---|
| `usage`, `invalid` | 400 |
| `unauthorized` | 401 |
| `forbidden` | 403 |
| `not_found` | 404 |
| `method_not_allowed` | 405 |
| anything else | 500 |

An unknown path under `/api/` SHALL return 404 with `error.code: "not_found"`. A method other than `GET` or `HEAD` SHALL return 405 with `Allow: GET, HEAD`.

#### Scenario: Unknown episode
- **WHEN** `GET /api/v1/episodes/<an id no episode has>` is requested
- **THEN** the response is 404 with `error.code: "not_found"`

#### Scenario: Writing is refused
- **WHEN** `POST /api/v1/episodes` is sent
- **THEN** the response is 405 with `Allow: GET, HEAD`, and the workspace is unchanged

### Requirement: The API describes itself
`GET /api/v1/openapi.json` SHALL return an OpenAPI 3.1 document describing every view in *Read-only views*: its path, its parameters, the error body, and the bearer security scheme. Its `info.version` SHALL be the binary's version. The document SHALL list every route the server serves under `/api/v1/`, and no route the server does not serve.

#### Scenario: The document matches the routes
- **WHEN** `openapi.json` is fetched
- **THEN** its `paths` are exactly the routes of *Read-only views* plus `/api/v1/openapi.json`, each with a `get` operation

### Requirement: The API is opt-in and authenticated
`/api/v1/` SHALL be served only when `serve` is given `--api`. `--api` SHALL require `--http`. Without `--api`, every path under `/api/` SHALL return 404. Without `--mcp`, `/mcp` SHALL return 404.

When a token is configured, every request under `/api/` SHALL carry `Authorization: Bearer <token>`. A request without it SHALL get 401 with `error.code: "unauthorized"` and a `WWW-Authenticate` header, and SHALL not reach a view.

When no token is configured, a request under `/api/` whose `Host` is not `127.0.0.1`, `::1` or `localhost` SHALL get 403 with `error.code: "forbidden"`.

#### Scenario: Not enabled
- **WHEN** `GET /api/v1/status` is sent to a server started with `serve --mcp --http 127.0.0.1:8080`
- **THEN** the response is 404

#### Scenario: Missing token
- **WHEN** a server started with `EPISODES_HTTP_TOKEN=s3cret serve --api --http :8080` receives `GET /api/v1/status` without an `Authorization` header
- **THEN** the response is 401 with `error.code: "unauthorized"`

#### Scenario: Rebinding refused without a token
- **WHEN** a tokenless server on `127.0.0.1:8080` started with `--api` receives `GET /api/v1/status` with `Host: evil.example`
- **THEN** the response is 403 with `error.code: "forbidden"`

#### Scenario: API without HTTP
- **WHEN** `episodes serve --api` is started without `--http`
- **THEN** it exits 2 with a message saying `--api` needs `--http`
