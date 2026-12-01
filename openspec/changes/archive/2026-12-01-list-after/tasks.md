## 1. Filter

- [x] 1.1 Add `After` to `query.Filter`. `Match` keeps an entry only when its id is canonical and sorts after `After` by code point.

## 2. list

- [x] 2.1 Add `--after <id>`. Refuse a non-canonical id, and an explicit `--by` other than `recorded`, as usage errors. Otherwise set `--by recorded`, before the `--container` and `--ndjson` defaults apply.
- [x] 2.2 Read the entry view from the later of the cursor's month and the container's, on both the `--json` and `--ndjson` paths.

## 3. MCP

- [x] 3.1 Add `after` to `episode_list`'s input, as the `--after` flag, and mention it in the tool's description.

## 4. Tests

- [x] 4.1 Episodes after the cursor in id order, the cursor excluded; a backfilled episode (an earlier occurred time, recorded later) is listed.
- [x] 4.2 A cursor naming no episode in the workspace works.
- [x] 4.3 `--limit` pages: `--after <last id>` gives the next page, and a short page ends the pass.
- [x] 4.4 Usage errors: `--by occurred` or `--by ordinal` with `--after`, a legacy cursor, an uppercase cursor.
- [x] 4.5 A legacy episode is never listed under `--after`.
- [x] 4.6 `--container` with `--after` orders by id; other filters and `--include-withdrawn` compose.
- [x] 4.7 `--ndjson`, in both field sets, honours `--after`; episodes in months before the cursor's are not listed.
- [x] 4.8 Over MCP, `episode_list` with `after` equals `list --after --json`.

## 5. Wrap-up

- [x] 5.1 `list --help` and the README: the flag, paging, what a cursor does not see, and the multi-writer and `--now` caveats.
- [x] 5.2 A CHANGELOG entry under Unreleased, and an item in SPEC-FEEDBACK.
- [x] 5.3 Archive the change and sync `recall`.
