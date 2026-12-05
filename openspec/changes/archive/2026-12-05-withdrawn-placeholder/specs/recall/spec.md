## MODIFIED Requirements

### Requirement: Withdrawn and tombstoned episodes
`list` SHALL leave out inline episodes whose `content.text` is redacted unless given `--include-withdrawn`. With it, `list` SHALL show each such episode as a placeholder carrying only the fields that cannot be redacted (`id`, `kind`, `occurred`, `container`, `ordinal`, `standpoint` and `timestamp`), its `path`, and `withdrawn: true`, and SHALL NOT show its `label`, `participants`, `place`, `links` or any other field, whether kept or redacted. A reference episode whose `content.ref` is redacted SHALL be listed and marked as a tombstone. No verb SHALL output a redacted field.

#### Scenario: Withdrawn excluded
- **WHEN** a note's text is redacted and `list --kind note` is run
- **THEN** the note is not listed, and it is listed with `--include-withdrawn`

#### Scenario: A withdrawn episode listed
- **WHEN** a note with a label and a participant has its text redacted, and `list --include-withdrawn` is run, with `--json`, `--ndjson`, or as `episode_list` with `include_withdrawn`
- **THEN** the note is listed with only `id`, `kind`, `occurred`, `standpoint`, `timestamp`, `path` and `withdrawn`, and neither its label nor its participant appears

### Requirement: Stream episodes as NDJSON
`episodes list --ndjson [--fields full|index]` SHALL write one JSON object per episode per line. It SHALL NOT be combined with `--json`. `--fields full` (the default) SHALL write whole episodes, leaving out withdrawn ones unless `--include-withdrawn`, which SHALL write each withdrawn one as the placeholder *Withdrawn and tombstoned episodes* defines. `--fields index` SHALL write exactly the seven indexed fields and `path`, SHALL parse no episode file the index already covers, and SHALL NOT filter out withdrawn episodes, because the index cannot tell them apart. Both SHALL follow *Recall is never wrong for a stale index*. With `--ndjson`, the default order SHALL be `--by recorded`. Memory SHALL grow with the number of entries, not with the size of their content.

#### Scenario: Index fast path
- **WHEN** `list --ndjson --fields index` is run over 100,000 indexed episodes
- **THEN** the first line is written in under 1 s and no episode file is opened

#### Scenario: Not mixed with JSON
- **WHEN** `list --ndjson --json` is run
- **THEN** it exits with a usage error

#### Scenario: Stale index streamed
- **WHEN** a merged file is missing from `index.yaml` and `list --ndjson --fields index` is run
- **THEN** that file is parsed and its entry appears in the stream
