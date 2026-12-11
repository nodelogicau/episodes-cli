# Changelog

All notable changes to `episodes` are recorded here. The format follows
[Keep a Changelog](https://keepachangelog.com/en/1.1.0/).

## [Unreleased]

## [0.7.0] - 2026-12-11

An agent skill that teaches the discipline the tools can't enforce, served as
the MCP instructions and installable for other harnesses, and a future-time
refusal that says what to do instead.

### Added

- **An agent skill, `episodes`**, embedded in the binary. It teaches what the
  tools can't enforce: record only what has happened, act only on an explicit
  request (with `via` naming the turn that asked), write a note only when
  asked, and redact what the request covers and nothing more. It's written in
  the Reference Tool Set's names, with a table mapping tools to verbs. It is
  aimed at the classes episodes-bench failed on 2026-12-04. See
  [Agent skill](README.md#agent-skill).
- **`skill show` and `skill install`**, as in intentions-cli: presets
  `claude`, `copilot`, `agents`, `cursor` and `agents-md`, plus `--user`,
  `--dir`, `--file`, `--force` and `--check`. The code is a copy of
  intentions-cli's. A module shared by the three CLIs is deferred.
- **MCP instructions carry the skill**, after a header naming the workspace.
  The prompt `episodes-discipline` returns the same text.

### Changed

- **A write refused for a future `occurred.start` says what to do instead:**
  "record it once it has happened, and don't record a note of it now in its
  place". Agents refused here tended to retry with `occurred` moved to now
  and the future in a note's text. The exit code (2) and error code
  (`occurred_after_recording`) are unchanged, and `validate`'s warning keeps
  its text.
- MCP Go SDK v1.7.0 → v1.9.1. No change to tools or results.
  - **`serve --http`:** this stateful server doesn't serve protocol `2026-07-28`. A client that asks for it now gets a JSON-RPC `-32022` error listing the versions the server does support, so it can retry with one. Previously it got a plain-text 400.
  - **Hardening:** caps on JSON nesting, stdio frames and HTTP bodies; fixes for session leaks and deadlocks; idle-stream keep-alive for proxies.

## [0.6.0] - 2026-12-05

Read-only REST views for clients that need no model, and withdrawn episodes
shown only by the fields that cannot be redacted.

### Added

- **`serve --api` serves read-only REST views** under `/api/v1/` on the
  `--http` listener, beside `/mcp` or alone, for a client that needs no model
  (an app backend). See [docs/rest.md](docs/rest.md).
  - **Six views**: episodes (list and one by id), a container's thread,
    query, validation and status. Each runs the matching read-only tool, so
    its body is the verb's `--json` output.
  - **Shared conventions** with the other memory stores' servers: `GET` and
    `HEAD` only, strict query parameters, `{"error": {"code", "message"}}`
    with the CLI's codes mapped to statuses, a body-hashed `ETag` with 304 on
    `If-None-Match`, and `GET /api/v1/openapi.json`.
  - **The same token** guards `/api/` as `/mcp`, with a JSON 401. Without a
    token, `/api/` answers only a loopback `Host`, against DNS rebinding.
  - `serve` now needs `--mcp` or `--api`, and `--api` needs `--http`. An
    episodes-cli extension, not part of the Episodes Format.

### Changed

- **`list --include-withdrawn` shows a withdrawn episode as a placeholder**
  (change `withdrawn-placeholder`): only the fields that cannot be redacted
  (`id`, `kind`, `occurred`, `container`, `ordinal`, `standpoint`,
  `timestamp`), `path`, and `withdrawn: true`, in text, `--json`, `--ndjson`
  and `episode_list`. A kept `label`, `participants`, `place` and `links` are
  no longer shown, as the format's *out of recall* now requires
  (nodelogicau/episodes#31).

## [0.5.0] - 2026-12-01

Resuming a listing after an episode, for agents that watch a workspace, and
ids from `import` that keep recording order.

### Added

- **`list --after <id>`: resume after an episode in recording order** (#42,
  #39, change `list-after`). Lists only the episodes whose id sorts after the
  cursor, which implies `--by recorded`, so a watcher keeping only the last
  id it saw misses no episode recorded later, backfills included. `--limit`
  pages with `--after <last id>`. The cursor must be a canonical id but need
  not exist; episodes with legacy ids are never listed with it. Months
  before the cursor's are not read. `episode_list` takes `after` too.

### Fixed

- **`import` mints ids under each chunk's lock** (#40). Ids were minted for
  the whole batch before any chunk was written, so an episode another writer
  recorded between chunks sorted after the chunks still to come. Id order is
  now the order episodes are committed in, which a reader resuming after the
  newest id it saw relies on. With `--now`, ids keep their fixed instants.

## [0.4.0] - 2026-11-30

The MCP server over Streamable HTTP, for hosted clients, and an install
script for Linux and macOS.

### Added

- **`install.sh`: a checksum-verified installer for Linux and macOS** (#37),
  as in `particulars` and `intentions`. `curl -sSL …/install.sh | sh` installs
  the latest release, or the one `EPISODES_VERSION` names, to
  `/usr/local/bin` or `~/.local/bin`. It also works with `wget` alone, as on
  Alpine. A workflow checks it on Linux (amd64 and arm64), macOS, Alpine and
  Debian, and that a bad checksum is refused.

- **`episodes serve --mcp --http ADDR`: the MCP server over Streamable HTTP**
  (#36, change `http-transport`). The same tools, results and refusals as over
  stdio, at `/mcp`, for clients in a hosted runtime. Requests need
  `Authorization: Bearer <token>`, the token read from `--http-token-file`
  or `EPISODES_HTTP_TOKEN`; without a token the server listens only on
  loopback. `GET /healthz` answers without the token. Sessions share the
  workspace one call at a time, each with its own client name as harness,
  and a nameless session is recorded as `http`. Over HTTP, `hash_file` and
  `content_file` must lie inside the workspace root. SIGTERM lets calls in
  flight finish, for up to 30 s, and exits 0. Without `--http`, `serve
  --mcp` is unchanged.

## [0.3.0] - 2026-11-21

An MCP server and a Claude Desktop extension, and date filters in your zone.

### Changed

- **A bare date in `--since` or `--until` is a day in your zone, not UTC**
  (#27, change `filter-dates-in-zone`). On `list` and `query`, the zone is
  `--tz`, then `EPISODES_ZONE`, then `defaults.zone`, then UTC. In a
  Melbourne workspace, `list --since 2026-11-16` now includes an email at
  09:12 on the 16th. If you set a zone and filter by dates, results now
  follow local days. `--json` reports the zone used as `zone` when a bound
  is a date alone. Date-time bounds and stored values are unchanged.

### Added

- **`episodes serve --mcp`: the format's reference tool set over MCP** (#32,
  change `add-mcp-server`). Eleven tools by default, from
  `episode_record_inline` to `workspace_status`, plus `conversation_start`
  and `conversation_turn` with `--conversation-tools`. Each tool runs its
  verb, so results and refusals are the verb's `--json`. The author, harness
  and clock are bound when the server starts: no tool takes them, and
  `EPISODES_NOW` is ignored. `act_attest` requires `via`. Resources
  `episode://{id}` and `episode://{id}/thread` notify subscribers after
  `observe` and `redact`. New dependency:
  `github.com/modelcontextprotocol/go-sdk` v1.7.0. `SPEC-FEEDBACK.md`
  items 19 to 23 record where the set was made concrete.
- **A Claude Desktop extension, `episodes-<version>.mcpb`**, attached to
  each release and listed in `checksums.txt`. It bundles `serve --mcp` for
  macOS (universal) and Windows and asks for a workspace folder and an
  optional author. `make bundle` builds one locally, and CI checks it is
  complete. Ported from intentions-cli.
- **`--tz` on `list` and `query`**, the zone a bare-date `--since` or
  `--until` is reckoned in. As on `record`, it's a usage error without one.

### Fixed

- **`validate` no longer warns `id_from_future` on an episode written in the
  same second** (#28). Now from the clock is whole seconds, but ids are
  minted to the millisecond, so `record` followed at once by `validate`
  could report a broken clock. An id is now compared at the second it was
  minted in.

## [0.2.0] - 2026-11-21

Recall by free text, and installing with Homebrew.

### Added

- **`episodes query <text>`: recall by free text, with no model** (#16,
  upstream change `recall-by-query`, nodelogicau/episodes#38 to #42). It
  follows the format's baseline. The query and each of its terms are trimmed
  of whitespace and of punctuation at their edges, and an episode matches
  when any of them occurs, under full Unicode case folding, in its `label` or
  its inline text. A term equal to its `content.uid` also matches. Results
  carry `resolution` (`uid` or `lexical`) and `matched`. They are ordered by
  resolution, then by distinct terms matched, then by id, newest first, and
  `--limit` applies last. A container is returned only when it matched
  itself. `list`'s filters apply, and `--participant` compares references as
  written. Withdrawn episodes are never returned, and a redacted field never
  matches. There is no cache, so a query reads every file the filters leave:
  1.15 s over 20,000 episodes, or 650 ms with `--standpoint` halving them.
  Adds the dependency `golang.org/x/text` for case folding.
- **Homebrew cask** (#21). `brew install nodelogicau/tap/episodes` on macOS
  or Linux, from the same tap as `particulars` and `intentions`. GoReleaser
  publishes the cask with each release, and it clears macOS's quarantine
  flag, since the binaries are not signed or notarised.

## [0.1.0] - 2026-11-21

The first release. A complete, byte-stable writer for every shape of episode
in the `episodes/0.1` draft, the two permitted mutations, recall, bulk
import, sharding, the index, and a validator. It includes the upstream spec
changes behind #5 to #15. Issue numbers below are this repository's, and
`nodelogicau/episodes#N` refers to the format's.

### Added

- **Workspace.** `init` writes `episodes.yaml` (`format`, `workspace.id`,
  optional `defaults.source` and `defaults.zone`), `episodes/` and an empty
  `index.yaml`. A workspace is found by `--workspace`, then a strict
  `EPISODES_WORKSPACE`, then the nearest `episodes.yaml` or `.episodes`
  pointer. A workspace whose `format` is not `episodes/0.1` is refused with
  exit 1. `workspace` and `workspace pointer`.
- **The `EPISODE` object.** Ids are `epi_` + UUIDv7, minted with a monotonic
  counter. Fields are written in canonical order with deterministic YAML:
  quoted `occurred` bounds, literal block text, sorted `participants` and
  `links`, and UTC `Z` instants. Files are read in any order. Unknown fields
  are kept, re-emitted unchanged, and given no meaning.
- **`occurred` as RFC 9557.** The offset governs, and the zone is written
  only when it is supplied or configured. A date alone may carry `tz`.
  Writers refuse mixed forms, `planned`, and an `--occurred` without
  `--basis`. Suffixes on `--occurred` and `--end` are normalised, with a
  warning naming what was dropped (#5, #14):
  - an elective suffix other than the zone is dropped;
  - a zone that contradicts the offset, or one with no rules, is left out,
    and the offset is written alone;
  - a critical suffix other than the zone is refused;
  - a critical zone is written without the flag when it agrees with the
    offset, and refused when it doesn't.

  `--zone`, `EPISODES_ZONE` and `defaults.zone` apply only to a time taken
  from the clock. A `stated` date-time may be up to five minutes after the
  recording instant, for mail whose `Date` header runs fast, and is written
  as stated. `recorded` and `inferred` times get no allowance, and a date
  alone gets one day (#13).
- **Content.** Four modes: `inline`, `ref`, `none`, and `attested` for acts,
  which carries no other key, `language` included (#8). `derivation`. `uid`
  requires `media_type`. `--message-id` is converted to `mid:`. `sha256`
  hashes are taken over CRLF-normalised bytes. `language` accepts every tag
  the RFC 5646 §2.1 grammar accepts, in canonical case. A well-formed tag
  whose subtag the registry lacks, such as `english`, is written with a
  `language_unregistered` warning. Ill-formed tags such as `en_AU`, and
  `und`, are refused (#7). A reference episode never holds text, and an
  inline one never holds a `uid`.
- **Recording verbs.**
  - `record inline`.
  - `record ref` refuses a duplicate `(standpoint, media_type, uid)` unless
    `--allow-duplicate`. Its help text and the README say which bytes to
    hash for each `media_type`, what to do when you hold only a provider's
    rendering, and that a hash identifies one stored copy. A hash given
    without `--media-type` is written with a warning (#10).
  - `conversation start` writes the container and its first turn under one
    lock. `conversation turn` assigns the next ordinal, and a repeated
    `(container, ordinal)` is refused as `duplicate`.
  - `act` writes a self-attested act with `content: {mode: attested}`.
    `--via <episode>` names the episode that holds the attestation, and
    `--control` says the person used a dedicated logging control, which the
    binary cannot check. A harness must give one of them. The JSON result
    carries `attestation` (`via`, `control` or `author`) (#4, #8).
- **`import`: bulk creation from NDJSON** (#1). Each line is an episode to
  create, given with the episode's own fields. The binary mints the ids in
  line order and supplies `type`, `source` and one `timestamp` for the
  batch. A line carrying any of those, `source_status`, `redacted`, or a key
  the format doesn't define is refused. `"@key"` names a line, so a later
  one can use `"@<key>"` as its `container` or a link `href`, as for an
  email and its attachments in one batch. `"ordinal": "auto"` takes the
  next position under the lock. Every line is checked before any is
  written. `--on-error stop|skip` decides whether one bad line stops the
  batch, and a line whose dependency fails fails as `dependency_failed`.
  `--on-duplicate refuse|skip|allow` makes re-running a connector safe.
  Writes go in chunks of 1,000, each under the lock with one index update,
  so a capture hook waits at most one chunk. The result maps each line to
  its id, or says why it was skipped or failed, as text, `--json` or
  `--ndjson`. Self-attested acts are refused, as is a container no line
  written names.
- **Links.** RFC 8288 typed links. `record` accepts a `rel` from the
  embedded IANA Link Relations snapshot (2026-10-13) or an absolute URI.
  Episode targets must exist and be earlier. A link restating containment
  is refused. A link may carry `anchor`, only as the episode's own
  `content.ref`, and sorts after an unanchored link with the same `rel` and
  `href`. `record ref --memento <uri>` writes a `memento` link to a snapshot
  you already archived, anchored to `--ref`. Recording never archives
  anything itself (#15).
- **Accumulation.** No verb edits or deletes an episode. Creation is atomic
  and exclusive. One store function performs every rewrite and refuses any
  change beyond `source_status` and redaction. An advisory lock on
  `episodes.yaml` (`flock`, or `LockFileEx` on Windows) is held from minting
  to the index upsert.
- **`observe`** writes `source_status` from a stated state, a hash of fetched
  content, or a version. `verified` is always set to now, and `detected` only
  when the state changes.
- **`redact`** removes fields from the closed set and merges with any
  earlier block. It is irreversible, never touches another episode, and
  every result gives the git-history notice. Redacting `content.ref` also
  redacts whichever of `content.uid`, `version`, `hash` and `links` the
  episode carries, and names them in the result (`added`). It repairs an
  earlier redaction of `content.ref` that left them. A redacted uid is
  deleted from the uid cache, including when the redaction was merged in
  from another clone (#12).
- **Recall.** `show [--children]` locates the file without the index. `list`
  filters by occurred interval, standpoint, kind and container, and leaves
  out withdrawn episodes unless asked. It orders by occurred instant, or by
  `--by occurred|recorded|ordinal`. `list --container` defaults to the
  container's order: by `ordinal`, then id, with children that have no
  `ordinal` last, as `show --children` and `thread` do (#11). `thread` gives
  withdrawn turns a placeholder. Recall lists directories and parses
  whatever the index lacks, so a stale index never makes it wrong.
- **`list --ndjson [--fields full|index]`** (#1) streams one episode per
  line, in recorded (id) order by default. `--fields index` writes the seven
  indexed fields and `path` without opening any file the index covers, and
  lists withdrawn episodes too, since the index can't tell them apart.
- **Sharding and the index.** Months come from the UUIDv7 instant, with
  `legacy/` for other ids. Sealing allows a month of grace. Sealed segments
  carry a `count`, and none is written for an empty month. Late merges are
  detected by count. A create that opens no month and whose id sorts last
  appends its entry to `index.yaml`'s bytes rather than re-encoding the
  index (#2). `index` rebuilds and never rewrites a segment, and
  `index --check` compares without writing.
- **The uid cache** (#3). `record ref` and `import` find duplicates through
  a cache kept outside the workspace, in the user cache directory (or
  `$EPISODES_CACHE_DIR`), keyed by `workspace.id` and the workspace's path.
  It is reconciled with the directory listing, parsing only files it has
  not seen, and every hit is checked against its file, so a stale cache
  never refuses wrongly. A cache that can't be read is rebuilt, and one
  that can't be written is skipped.
- **`validate`** covers every error, warning and info finding the draft
  names, including:
  - `revised`, for indexed fields that disagree with the index;
  - `late_merge` and broken clocks;
  - `possible_duplicate`;
  - the act rules, which apply to every `mode: attested` episode and to no
    other (#9). A `mode: none` episode with no children is a container whose
    children are missing, and gets the warning `container_without_children`.
    `container_later` is checked only when both ids are UUIDv7;
  - a stated time more than five minutes ahead of `timestamp` (#13);
  - `link_rel_unregistered`, a warning rather than an error, for a rel of
    registered form that is missing from the snapshot (#6). A rel of
    neither that form nor an absolute URI is an error;
  - anchors that are not `content.ref` or sit on an inline episode, a
    `memento` without an anchor, and a `memento` whose `href` is an episode
    id (#15);
  - `redaction_incomplete`, for each field a redaction of `content.ref`
    left behind (#12).

  `validate` parses every file.
- **`version` and `--version`** print the binary version, the format it
  implements and the link-relation snapshot date, as text or `--json`.
- **Releases.** Archives for darwin, linux and windows on amd64 and arm64,
  with `checksums.txt`, built by GoReleaser on a `v*` tag.
- **Acceptance.** Every scenario in the upstream specs (7 capabilities, 40
  requirements, 78 scenarios) has a test, as does every scenario in this
  repository's specs.
- `SPEC-FEEDBACK.md`, with 18 items for the draft.
- `docs/benchmarks.md`:
  - a create at 20,000 open-month entries takes 52 ms (target 100 ms);
  - a duplicate lookup at 20,000 reference episodes takes 52 ms;
  - importing 10,000 references into 20,000 entries takes 5.9 s (target
    10 s);
  - the first line of `list --ndjson --fields index` over 100,000
    episodes arrives in 126 ms (target 1 s).

### Notes for files written before this release

- Builds before this release wrote acts as `content: {mode: none}`. They
  read as containers with no children, with a warning, and are not
  rewritten. A build that predates `attested` reports `invalid_mode` on an
  act written by this one.
