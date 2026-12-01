## Why

An agent watching a workspace needs to process every new episode exactly once over time, keeping nothing but a position (#39). The executive keeps a cursor over each store it watches: each pass reads everything after the cursor, processes it, and moves the cursor on. Processing a record twice does no harm, but skipping one loses it.

`list` can order by recording (`--by recorded`, by id) but filters only by when an episode occurred. A cursor on occurred time misses anything recorded late with an earlier occurred time: a backfill, an `import`, a note about yesterday. The only other way today is `--by recorded` with no filter, skipping ids up to the cursor, which reads the whole store on every pass, and with `--limit` returns the oldest episodes rather than the ones after the cursor.

## What Changes

- `list --after <id>` keeps only episodes whose id sorts after `<id>`, by Unicode code point, which for canonical ids is recording order. `<id>` need not name an episode in the workspace.
- `--after` implies `--by recorded`, and overrides the `--by ordinal` default that `--container` brings. An explicit `--by occurred` or `--by ordinal` with `--after` is a usage error.
- A cursor that is not a canonical id (`epi_` and a lowercase UUIDv7) is a usage error. Episodes whose ids are not canonical are never listed under `--after`, since they have no place in recording order.
- `--after` composes with every other filter, with `--include-withdrawn`, with `--limit` (applied after ordering, so a pass pages with `--after <last id seen>`), and with `--ndjson` in both field sets.
- Months before the cursor's are not read.
- `episode_list` takes `after`, as the verb's flag.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `recall`: *List episodes* gains `--after` in its synopsis and a new requirement, *Resume after an episode*, defines it.

## Impact

- `internal/query`: `Filter` gains `After`, applied by `Match`, so the `--json`, `--ndjson` and `--fields index` paths all honour it.
- `internal/cli/cmd_recall.go`: the flag, its checks, and the month bound for the entry view.
- `internal/mcp/tools.go`: `after` on `episode_list`.
- README, `list --help`, CHANGELOG, and an item in SPEC-FEEDBACK, since the Reference Tool Set does not list `after`.
- Depends on #40 for the guarantee it documents: before it, `import` could commit episodes behind a cursor.
