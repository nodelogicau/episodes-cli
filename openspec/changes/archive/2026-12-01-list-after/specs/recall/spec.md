## MODIFIED Requirements

### Requirement: List episodes
`episodes list [--since V] [--until V] [--tz Z] [--standpoint S] [--kind K] [--container C] [--after ID] [--include-withdrawn] [--by occurred|recorded|ordinal] [--limit N]` SHALL list matching episodes. By default it SHALL order them by the `occurred.start` instant (a date alone counted as the start of that day in `tz`, or else UTC), with ties broken by id. `--by recorded` SHALL order by id. With `--container`, the default SHALL be `--by ordinal`: ascending `ordinal`, then by id compared by Unicode code point, with children that have no `ordinal` after those with one, ordered by id. `--by ordinal` without `--container` SHALL be a usage error. `--since` and `--until` SHALL select episodes whose occurred interval overlaps the range, each bound reckoned as *Date bounds in the reader's zone* says. `--after` SHALL behave as *Resume after an episode* says.

#### Scenario: What Ada said last week
- **WHEN** `list --standpoint https://example.com/ada --since 2026-11-02 --until 2026-11-09` is run
- **THEN** only Ada's episodes that occurred in that range are listed, in occurred order

#### Scenario: A container's children
- **WHEN** a container has children with ordinals 1, 3, 5 and 5 (two branches merged) and one with no ordinal, and `list --container` is run
- **THEN** they are listed 1, 3, then the two 5s by id, then the one with no ordinal

## ADDED Requirements

### Requirement: Resume after an episode
`list --after ID` SHALL list only episodes whose id is canonical (`epi_` and a lowercase UUIDv7) and sorts after `ID` by Unicode code point, ordered by id. `ID` SHALL itself be canonical, or the command SHALL fail with a usage error; it need not name an episode in the workspace. `--after` SHALL imply `--by recorded`, also with `--container`, and an explicit `--by occurred` or `--by ordinal` with it SHALL be a usage error. It SHALL combine with the other filters, with `--include-withdrawn`, with `--ndjson` in either field set, and with `--limit`, which SHALL apply after ordering. Months before the cursor's minting month SHALL NOT be read. `episode_list` SHALL take the same filter as `after`.

#### Scenario: A backfill is not missed
- **WHEN** a watcher has listed up to episode `X`, and an episode is then recorded whose occurred time is a day before `X`'s
- **THEN** `list --after X` lists the new episode

#### Scenario: Paging a pass
- **WHEN** ten episodes were recorded after `X`, and `list --after X --limit 4` is run, then again with `--after` set to the last id each time
- **THEN** the passes list 4, 4 and 2 episodes, in id order, each once, and the short page ends the pass

#### Scenario: A cursor that names no episode
- **WHEN** `list --after ID` is run with a canonical id that no episode in the workspace has
- **THEN** the episodes whose ids sort after `ID` are listed

#### Scenario: Another order
- **WHEN** `list --after X --by occurred` is run
- **THEN** it exits with a usage error

#### Scenario: A legacy cursor
- **WHEN** `list --after epi_import-42` is run
- **THEN** it exits with a usage error

#### Scenario: A legacy episode
- **WHEN** the workspace holds `epi_zzz` under `legacy/`, and `list --after X` is run with any canonical `X`
- **THEN** `epi_zzz` is not listed

#### Scenario: Over MCP
- **WHEN** `episode_list` is called with `after: X` and `limit: 100`
- **THEN** the result equals `list --after X --limit 100 --json`
