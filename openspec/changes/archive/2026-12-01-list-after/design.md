## Context

Ids are `epi_` and a lowercase UUIDv7. `record` mints its id under the workspace lock, and since #40 so does `import`, chunk by chunk. A UUIDv7's leading 48 bits are its minting instant in Unix milliseconds, and google/uuid's `NewV7` keeps ids from one process strictly increasing within a millisecond. For one writer on one clock, then, id order is the order episodes are committed in, and the string order of canonical ids (lowercase hex) is their UUID order.

Episodes are sharded by the UTC month of their id's minting instant, and the entry view (`Workspace.Entries`, `EachEntry`) already takes a lowest month to read from, which `--container` uses.

Episodes change in place: `redact` (which is how an episode is withdrawn) and `observe` keep the id.

## Goals / Non-Goals

**Goals:**

- A watcher that keeps only the last id it saw misses no episode recorded afterwards by a single writer.
- A pass costs the months from the cursor's on, not the whole store.
- The same result from the CLI and over MCP.

**Non-Goals:**

- Seeing changes to episodes behind the cursor. A withdrawal or an observation of an episode already passed does not move it past the cursor. Watchers learn of those from the notifications sent after `observe` and `redact`.
- Ordering across several writers with independent clocks. See Risks.
- A per-workspace sequence number.

## Decisions

**Compare ids as strings, after the cursor exclusively.** Canonical ids are lowercase hex in fixed positions, so code-point order is UUID order is minting order. The cursor itself is never listed, so `--after <last id seen>` pages without repeats. Alternative: compare decoded minting instants. Rejected: it loses the order within a millisecond that the counter bits carry, and adds nothing for canonical ids.

**The cursor must be canonical; the episode need not exist.** A cursor's position is defined by the id alone, so a cursor naming an episode that was never written here, or one minted elsewhere, still works. A non-canonical cursor (a `legacy/` id, or an uppercase UUID that `MintedAt` accepts) has no defined position: code-point order puts uppercase hex before lowercase, and a legacy id anywhere. It is a usage error.

**Non-canonical episodes are never listed under `--after`.** By the same reasoning they have no place in recording order. They predate the cursor in any workspace this implementation wrote, so leaving them out loses nothing a watcher can act on, where letting the string order decide would list a legacy `epi_zzz` on every pass, after every cursor. Alternative: list them on every pass. Rejected, since the caller cannot tell new from old.

**`--after` implies `--by recorded`; another explicit `--by` is a usage error.** Filtering by id and ordering by occurred time or ordinal would make `--limit` page in the wrong order: the next page's cursor would not be the last id of this one. With `--container` the default order is ordinal; `--after` overrides that default, as `--ndjson` overrides occurred. Alternative: allow any order. Rejected for the paging reason.

**Applied in `query.Filter.Match`.** The filter is applied to index entries and again to each parsed file, on the `--json`, `--ndjson` and `--fields index` paths. Putting `After` there covers all of them, and `query` already shares `Filter` but has no flag that sets it.

**The month bound is the cursor's month, or the container's if later.** No episode after the cursor can live in an earlier month, since its id would sort before the cursor's month. Legacy files are still listed by the view and then dropped by the filter.

## Risks / Trade-offs

- [Several writers with clocks that disagree can mint an id that sorts before a cursor already passed] → Documented. A watcher can re-read an overlap: keep its cursor a few seconds behind the newest id it processed, since processing twice is harmless. A sequence assigned at write time is the fix if several writers per workspace become usual.
- [`--now` and `EPISODES_NOW` set the minting instant, and can set it before the newest id] → They are test-facing. Documented in `list --help`: an episode recorded with an earlier fixed clock can sort behind a cursor.
- [Changes behind the cursor are not seen] → Documented as a non-goal, with the notification path named.

## Migration Plan

None. A new flag and parameter; nothing existing changes.

## Open Questions

- Whether the Reference Tool Set should list `after` on `episode_list`. Recorded in SPEC-FEEDBACK.
