## Context

`redact --fields content.text` withdraws an inline episode. Its other redactable fields (`label`, `participants`, `place`, `links`, `content.language`) may be kept, and may be redacted later. The index holds exactly the seven fields that cannot be redacted, and `list --ndjson --fields index` writes them and `path`.

## Goals / Non-Goals

**Goals:**

- No recall output shows a withdrawn episode's redactable fields, whether they were kept or not.
- One placeholder shape on every `list` path and over MCP.

**Non-Goals:**

- `show <id>`. Showing one episode by id is not recall, and the person asking already holds the id. It prints the file as it is.
- `thread`. Its placeholder (`id`, `ordinal`, `withdrawn`) is already within the rule.

## Decisions

**The placeholder is the index item plus `withdrawn: true`.** It reuses `indexItem`, so the fields and their JSON form are the ones `--fields index` already writes, and `container` and `ordinal` appear only when present. Alternative: `listItem` without the redactable fields. Rejected, because `listItem` also carries `mode`, and keeping a second list of allowed fields in step with the format's closed set would drift.

**`--ndjson --fields full` writes the placeholder, not the episode.** A caller asking for withdrawn episodes in full still gets only what may be shown. The placeholder is marked `withdrawn: true` and has `path`, so a consumer can tell it from an episode. Alternative: keep writing the whole remaining record. Rejected: it is the case the format's rule is about.

**The text line drops the label and keeps `[withdrawn]`.**

## Risks / Trade-offs

- [A caller relied on a withdrawn episode's label or `mode` from `list`] → Unlikely, and the label is exactly what the format says not to show. Recorded in the CHANGELOG under Changed.
