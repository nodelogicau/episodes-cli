## Why

The format now defines *out of recall* (nodelogicau/episodes@7fab23b, settling nodelogicau/episodes#31): a reader may show that a withdrawn episode exists and where it stands, using only the fields that cannot be redacted (`id`, `kind`, `occurred`, `container`, `ordinal`, `standpoint`, `timestamp`), and leaves out a `label` that was kept, since a later redaction could remove it.

`thread` already shows only a withdrawn turn's id and ordinal. `list --include-withdrawn` does not: its text and `--json` output show a kept label, and `--ndjson` writes the whole remaining record, label, participants, place and links included. Found in the review of #44, which records the settlement in SPEC-FEEDBACK as item 13.

## What Changes

- `list --include-withdrawn` lists each withdrawn episode as a placeholder: the seven fields that cannot be redacted, `path`, and `withdrawn: true`, in `--json`, in `--ndjson --fields full`, and over MCP. The text line drops the label.
- `--ndjson --fields index` is unchanged: it already writes exactly those fields.
- `thread` is unchanged.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `recall`: *Withdrawn and tombstoned episodes* defines the placeholder; *Stream episodes as NDJSON* writes it for a withdrawn episode under `--fields full`.

## Impact

- `internal/cli/render.go`: `withdrawnItem`, used by `listItem`; `listLine` drops a withdrawn episode's label.
- `internal/cli/cmd_recall.go`: `--ndjson --fields full` writes the placeholder; help text.
- `internal/mcp/tools.go`: `include_withdrawn`'s description.
- README and CHANGELOG. A caller that read `label`, `mode` or other fields of a withdrawn episode from `list --include-withdrawn` no longer gets them.
