## 1. Placeholder

- [x] 1.1 Add `withdrawnItem`: `indexItem` of the episode's entry and path, with `withdrawn: true`. `listItem` returns it for a withdrawn episode.
- [x] 1.2 `listLine` leaves out a withdrawn episode's label.
- [x] 1.3 `list --ndjson --fields full --include-withdrawn` writes the placeholder for a withdrawn episode.

## 2. Tests

- [x] 2.1 A withdrawn note with a kept label, participant, place and link: `list --include-withdrawn` in `--json`, text and `--ndjson`, and `episode_list` with `include_withdrawn`, show exactly the placeholder fields and none of the kept values.

## 3. Wrap-up

- [x] 3.1 `list --help`, the flag's usage, `include_withdrawn`'s description, and the README.
- [x] 3.2 A CHANGELOG entry under Unreleased.
- [x] 3.3 Archive the change and sync `recall`.
