## MODIFIED Requirements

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
- **WHEN** `episodes serve --api` is run
- **THEN** it exits with a usage error saying `--api` needs `--http`
