# mcp-server Specification

## Purpose
`serve --mcp`: the Episodes Format's Reference Tool Set over the Model Context Protocol, one workspace per server. Introduced by change `add-mcp-server`.
## Requirements
### Requirement: Serve a workspace over MCP
`episodes serve [--mcp] [--api] [--workspace W] [--author A] [--harness H] [--model M] [--conversation-tools] [--http ADDR] [--http-token-file F]` SHALL run a server bound to one workspace, resolved as every verb resolves it. With `--mcp` it SHALL serve the Model Context Protocol. Without `--http` the server SHALL speak stdio, and stdout SHALL carry only the protocol. With `--http` it SHALL speak Streamable HTTP as *HTTP transport* requires, and SHALL write nothing to stdout. With `--api` it SHALL also serve the read-only REST views that `rest-api` defines, on the same listener. Diagnostics SHALL go to stderr. `serve` with neither `--mcp` nor `--api` SHALL be a usage error. So SHALL `--api` without `--http`, and `--http-token-file` without `--http`. When no workspace is found, `serve` SHALL fail as a verb does, before speaking either transport. The server SHALL report the binary's version as its implementation version.

#### Scenario: Started without --mcp
- **WHEN** `episodes serve` is run
- **THEN** it exits with a usage error and writes nothing to stdout

#### Scenario: No workspace
- **WHEN** `episodes serve --mcp` is run outside any workspace with no `--workspace` or `EPISODES_WORKSPACE`
- **THEN** it exits with the error a verb gives for no workspace, before any protocol message

#### Scenario: No workspace over HTTP
- **WHEN** `episodes serve --mcp --http 127.0.0.1:8080` is run outside any workspace with no `--workspace` or `EPISODES_WORKSPACE`
- **THEN** it exits with the error a verb gives for no workspace, without listening

#### Scenario: API without HTTP
- **WHEN** `episodes serve --api` is run without `--http`
- **THEN** it exits 2 with a usage error saying `--api` needs `--http`

### Requirement: The reference tool set
The server SHALL list these tools, named as the format's Reference Tool Set names them: `episode_record_inline`, `episode_record_ref`, `act_attest`, `episode_observe`, `episode_redact`, `episode_show`, `episode_list`, `episode_query`, `episode_thread`, `validate` and `workspace_status`. With `--conversation-tools` it SHALL also list `conversation_start` and `conversation_turn`; without the flag, it SHALL NOT list them, and a call to either SHALL be refused as an unknown tool. `episode_show`, `episode_list`, `episode_query`, `episode_thread`, `validate` and `workspace_status` SHALL carry `readOnlyHint`. `episode_redact` SHALL carry `destructiveHint`. The other writing tools SHALL carry `destructiveHint: false`.

#### Scenario: Default tool list
- **WHEN** a client lists tools from `serve --mcp`
- **THEN** it sees the eleven tools, and neither conversation tool

#### Scenario: Conversation tools on request
- **WHEN** a client lists tools from `serve --mcp --conversation-tools`
- **THEN** it sees thirteen tools, including `conversation_start` and `conversation_turn`

### Requirement: A tool is its verb
Each tool SHALL perform the verb it is named after, as `--json` would: `episode_record_inline` is `record inline`, `episode_record_ref` is `record ref`, `conversation_start` and `conversation_turn` are `conversation start` and `conversation turn`, `act_attest` is `act`, `episode_observe` is `observe`, `episode_redact` is `redact`, `episode_show` is `show`, `episode_list` is `list`, `episode_query` is `query`, `episode_thread` is `thread`, `validate` is `validate`, and `workspace_status` is `workspace`. Parameters SHALL be the verb's flags and arguments in snake case, as the Reference Tool Set lists them. A repeatable flag SHALL be a list: `participants`, `links` as `{rel, href}` objects, `mementos` and `fields`. `text` SHALL be a value; there SHALL be no `text_file`. A parameter not in the tool's schema SHALL be refused. A successful call's result SHALL be the verb's `--json` output, as structured content and as its JSON text. A call the verb refuses or rejects SHALL be a tool error carrying the verb's error code and message. A value SHALL never be read as a flag, whatever it begins with. `validate` SHALL return its report as a result, not an error, whether or not the workspace is valid.

#### Scenario: Record an inline note
- **WHEN** `episode_record_inline` is called with `kind: note`, `standpoint: https://example.com/ada` and `text: "the invoice"`
- **THEN** a note is written, and the result is what `record inline … --json` would print, with `occurred.basis: recorded`

#### Scenario: A refusal is the verb's
- **WHEN** `episode_record_ref` is called with a `(standpoint, media_type, uid)` an existing reference episode has, and no `allow_duplicate`
- **THEN** the result is a tool error with code `duplicate`, naming the existing episode, and nothing is written

#### Scenario: Text that looks like a flag
- **WHEN** `episode_record_inline` is called with `text: "--kind=other"`
- **THEN** the episode's text is `--kind=other` and its kind is the one given

#### Scenario: Links as objects
- **WHEN** `episode_record_inline` is called with `links: [{rel: via, href: epi_T}]`
- **THEN** the episode carries that link, as `--link via=epi_T` would write it

#### Scenario: An invalid workspace still reports
- **WHEN** `validate` is called on a workspace with an error
- **THEN** the result is the report, with `valid: false`, and is not a tool error

### Requirement: Author, harness and clock are bound
No tool SHALL accept `author`, `harness` or `now`, and a call that passes one SHALL be refused as an unknown parameter. The server SHALL bind `source.author` from `--author`, then `EPISODES_AUTHOR`, then `defaults.source.author`, and `source.harness` from `--harness`, then `EPISODES_HARNESS`, then `defaults.source.harness`, then the connected client's name. Every writing tool SHALL accept `model`, used for that call. Without it, the model SHALL be bound from `--model`, then `EPISODES_MODEL`, then `defaults.source.model`. `source.timestamp`, the minting instant and any time defaulted to now SHALL come from the server's clock. `EPISODES_NOW` SHALL be ignored, and the server SHALL say so on stderr when it is set.

#### Scenario: An author in a call
- **WHEN** `episode_record_inline` is called with `author: https://example.com/eve`
- **THEN** the call is refused and nothing is written

#### Scenario: The client's name as harness
- **WHEN** no `--harness`, `EPISODES_HARNESS` or `defaults.source.harness` is set and a client named `claude-code` records a note
- **THEN** the note's `source.harness` is `claude-code`

#### Scenario: EPISODES_NOW ignored
- **WHEN** `EPISODES_NOW` is `2020-01-01T00:00:00Z` as the server starts, and a note is recorded
- **THEN** the note's `source.timestamp` and id come from the clock, and stderr said that `EPISODES_NOW` is ignored

### Requirement: Acts are attested through an episode
`act_attest` SHALL require `via`, `occurred` and `basis`, and SHALL have no `control` and no `standpoint` parameter. The act's standpoint SHALL be the bound author. `via` SHALL name an episode in the workspace when the call is made, whose standpoint is the bound author; any other SHALL be refused as `act` refuses it. When the server has no bound author, `act_attest` SHALL be refused.

#### Scenario: Missing via
- **WHEN** `act_attest` is called with `occurred` and `basis` but no `via`
- **THEN** the call is refused

#### Scenario: Via from another standpoint
- **WHEN** `act_attest` is called with `via` naming Claude's turn, and the bound author is Ada
- **THEN** the call is refused with `act`'s code for a `via` from another standpoint

### Requirement: Files the server reads
`hash_file` on `episode_record_ref` and `content_file` on `episode_observe` SHALL be paths the server reads. A relative path SHALL be resolved against the workspace root. The bytes SHALL be read exactly as the verb reads them. Over HTTP, the path SHALL be resolved against the workspace root with symlinks evaluated. A path whose result does not lie inside the root SHALL be refused as a usage error, before anything is read or written. That includes an absolute path outside the root, a path that climbs out with `..`, and a symlink that leads outside.

#### Scenario: A relative content file
- **WHEN** `episode_observe` is called with `content_file: inbox/4471.eml` and that file is under the workspace root
- **THEN** the server hashes that file, as `observe --content-file <root>/inbox/4471.eml` would

#### Scenario: An outside path over HTTP
- **WHEN** an HTTP session calls `episode_record_ref` with `hash_file: /etc/passwd`, or with `hash_file: ../secrets.txt`
- **THEN** the call is refused as a usage error, and nothing is read or written

#### Scenario: A symlink out of the workspace over HTTP
- **WHEN** an HTTP session calls `episode_observe` with `content_file: inbox/link`, and `inbox/link` is a symlink to a file outside the root
- **THEN** the call is refused as a usage error, and nothing is written

### Requirement: Calls are applied one at a time
The server SHALL run one call at a time, so that ordinals, the index and the duplicate check see every earlier write.

#### Scenario: Two turns at once
- **WHEN** a client sends two `conversation_turn` calls for one container without waiting
- **THEN** they are given consecutive ordinals

### Requirement: Episodes as resources
The server SHALL offer resource templates `episode://{id}`, read as `show <id> --json`, and `episode://{id}/thread`, read as `thread <id> --json`, both as `application/json`. A client MAY subscribe to either. After a successful `episode_observe` or `episode_redact` of an episode, the server SHALL notify subscribers of `episode://{id}`, and of `episode://{container}/thread` when the episode has a container. The scheme SHALL never be written into an episode.

#### Scenario: Read an episode
- **WHEN** a client reads `episode://epi_E…`
- **THEN** it receives what `show epi_E… --json` prints

#### Scenario: Notified after redact
- **WHEN** a client subscribed to `episode://epi_C…/thread` and a turn of that conversation is redacted
- **THEN** the client is notified that `episode://epi_C…/thread` changed

### Requirement: HTTP transport
With `--http ADDR`, where `ADDR` is `host:port` and a missing host means every interface, the server SHALL serve MCP Streamable HTTP at the path `/mcp`. Every session SHALL be served by the one server bound to the workspace. Tools, results, errors, instructions and resources SHALL be identical to those over stdio, apart from the path rule in *Files the server reads*, and `--conversation-tools` SHALL apply as it does over stdio. Other paths SHALL return 404, except `/healthz`. On startup the server SHALL write to stderr the version, the workspace root, the address it listens on, and whether a token is required.

#### Scenario: The same result over both transports
- **WHEN** one client calls `episode_list` over stdio and another calls it over HTTP, on the same workspace
- **THEN** both results equal `episodes list --json`

#### Scenario: Unknown path
- **WHEN** a request is sent to `/` on a server started with `--http`
- **THEN** the response is 404

### Requirement: HTTP requires a token off loopback
The token SHALL be read from `EPISODES_HTTP_TOKEN`, or from the file named by `--http-token-file`, whose contents with surrounding whitespace trimmed are the token. The file SHALL win when both are set. An empty token SHALL count as none. When a token is configured, every request to `/mcp` SHALL carry `Authorization: Bearer <token>`. The comparison SHALL be in constant time. A request without the token, or with a different one, SHALL get 401 and SHALL not reach the server. When no token is configured, the server SHALL listen only if `ADDR`'s host is `127.0.0.1`, `::1` or `localhost`. Otherwise it SHALL exit with a usage error before listening.

#### Scenario: Missing token
- **WHEN** a server started with `EPISODES_HTTP_TOKEN=s3cret --http :8080` receives an `initialize` request with no `Authorization` header
- **THEN** the response is 401 and no session is created

#### Scenario: Correct token
- **WHEN** the same server receives `initialize` with `Authorization: Bearer s3cret`
- **THEN** a session is created and the tools are listed as over stdio

#### Scenario: Tokenless on all interfaces
- **WHEN** `episodes serve --mcp --http :8080` is started with no token configured
- **THEN** it exits with a usage error saying a token is required off loopback, and does not listen

#### Scenario: Tokenless on loopback
- **WHEN** `episodes serve --mcp --http 127.0.0.1:8080` is started with no token configured
- **THEN** it listens, and serves requests without an `Authorization` header

### Requirement: Health endpoint
`GET /healthz` SHALL return 200 with a JSON body `{"status": "ok", "version": <version>}` once the workspace is loaded and the listener is up. It SHALL not require the token, and SHALL reveal no workspace content, path or configuration.

#### Scenario: Readiness probe
- **WHEN** a container platform sends `GET /healthz` without a token to a server started with a token
- **THEN** the response is 200 with `status: ok` and the binary's version, and nothing else

### Requirement: HTTP sessions share one workspace, one call at a time
Concurrent HTTP sessions SHALL be served one call at a time across all sessions, as *Calls are applied one at a time* requires, so that ordinals, the index and the duplicate check see every earlier write from any session. Each session SHALL take the client name for `source.harness` from its own `initialize`, as *Author, harness and clock are bound* requires.

#### Scenario: Parallel records from two sessions
- **WHEN** two HTTP sessions each issue ten `episode_record_inline` calls concurrently
- **THEN** twenty episodes exist and `episodes validate` passes

#### Scenario: Turns from two sessions
- **WHEN** two HTTP sessions each send a `conversation_turn` for the same container without waiting, on a server started with `--conversation-tools`
- **THEN** the turns are given consecutive ordinals

#### Scenario: Each session's own harness
- **WHEN** a session whose client is named `executive` and a session whose client is named `connector` each record a note, with no harness bound by flag, environment or workspace default
- **THEN** the notes carry `source.harness: executive` and `source.harness: connector` respectively

### Requirement: A remote session is never the person
Over HTTP, when no harness is bound by `--harness`, `EPISODES_HARNESS` or `defaults.source.harness`, and the session's `initialize` carries no `clientInfo.name`, `source.harness` SHALL be bound to `http`. Over stdio the existing binding SHALL be unchanged.

#### Scenario: Nameless remote client
- **WHEN** an HTTP session whose `initialize` has an empty `clientInfo.name` records a note, with no harness otherwise bound
- **THEN** the note's `source.harness` is `http`

### Requirement: Clean shutdown over HTTP
On SIGTERM or SIGINT, a server speaking HTTP SHALL stop accepting new connections. It SHALL let requests in flight finish for up to 30 seconds, then exit 0. A writing call that has started SHALL either complete, or leave the workspace as it was before the call.

#### Scenario: Terminated during a write
- **WHEN** SIGTERM arrives while an `episode_record_inline` call is in flight
- **THEN** the call completes, its episode file and index entry are written, and the process exits 0

### Requirement: Instructions and prompt carry the skill
The `initialize` response SHALL include `instructions` made of two parts:
1. a short header naming the bound workspace root, and saying that results equal the CLI's `--json` output for the same verb and that author, harness and clock are bound by the server;
2. the body of the embedded `episodes` skill, without its frontmatter or marker.

The server SHALL also expose a prompt named `episodes-discipline` that returns the same text. Instructions and prompt SHALL be identical over stdio and HTTP, and SHALL NOT depend on `--conversation-tools`.

#### Scenario: Instructions present
- **WHEN** a client initialises
- **THEN** `instructions` contains the workspace root and the phrase "Nothing is recorded before it happens"

#### Scenario: Prompt matches instructions
- **WHEN** a client gets the prompt `episodes-discipline`
- **THEN** its text equals the `instructions` from `initialize`
