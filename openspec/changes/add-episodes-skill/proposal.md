## Why

particulars-cli and intentions-cli each ship a skill that teaches an agent their discipline, and serve it in their MCP instructions. episodes ships one paragraph of instructions (`internal/mcp/server.go`) and no skill, and CI notes that the skill check was dropped because "episodes has no skill yet". The 2026-12-04 episodes-bench report (Haiku 5.5, 38 scenarios × 3, instructions only) shows what the paragraph leaves untaught:

- `attest/future` passes 0% of the time.
- `attest/confirmed` passes 0%: `via` was right 0 of 22 times, because the agent linked the remark rather than the request.
- `timing/open-end` passes 33%: the agent invents an end.
- `redact/requested` passes 67%, with 14 over-redactions.
- 36 notes were written that nobody asked for.

Recall passes 100%.

`attest/future` shows that a rule the binary already enforces is not enough. The format says "nothing is recorded before it happens", and the binary refuses such a write. In 8 of 9 runs, though, the agent took the refusal and retried. It moved `occurred` to now and put the future into a note's text. The format allows that note, so only a stated discipline, and a refusal that says what to do instead, can stop it.

## What Changes

- **A skill, `episodes`.** It is embedded from `skills/episodes/SKILL.md` and written against the Reference Tool Set's tool names, with a short section mapping each tool to its CLI verb. It is opinionated, aimed at the classes the bench fails:
  - Record only what has happened. When a write is refused as not yet happened, do not reword it until it passes: the turn already holds what the person said, and a plan is intentions' business.
  - An act's `via` is the turn that asked for it, not the turn that mentioned it.
  - An act still going on is recorded with no end.
  - Redact only what the request covers: the episodes it names, and the fields that carry what was named. Never redact the request itself.
  - Write a note only when asked to.
- **`episodes skill show` and `episodes skill install`.** These behave as they do in intentions-cli:
  - presets `claude`, `copilot`, `agents`, `cursor` and `agents-md`;
  - `--user`, `--dir`, `--file`, `--force` and `--check`;
  - a version stamp and ownership marker, and a refusal to overwrite a file that has no marker.

  The code is copied, not shared. A shared module across the three CLIs is deferred.
- **MCP instructions carry the skill.** `initialize` instructions become a header naming the workspace, followed by the skill's body. The prompt `episodes-discipline` returns the same text. No command-to-tool preamble is needed, because the skill already names tools.
- **The refusal says what to do.** A write refused because `occurred.start` is later than the recording instant tells the caller to record it once it has happened, and not to record a note of it now in its place. The exit code (2) and error code (`occurred_after_recording`) are unchanged. `validate`'s warning on a file already written keeps its current text.
- **CI** restores the skill-check job: `episodes skill install --check` on the repository's own installed copy.
- **SPEC-FEEDBACK** records a rule that was considered and declined: the format should not forbid a note of a future arrangement, because a calendar episode legitimately records one.

## Capabilities

### New Capabilities
- `skill-distribution`: the embedded `episodes` skill, what it teaches, `skill show` and `skill install` with their presets, ownership markers, and `--check`.

### Modified Capabilities
- `mcp-server`: `initialize` instructions carry the skill's body after a workspace header, and the `episodes-discipline` prompt returns the same text.
- `occurred-time`: *Nothing is recorded before it happens*. A refused write's message says to record the episode once it has happened, and not to record a note now in its place.

## Impact

- **New:** `skills/episodes/SKILL.md` and `skills/skills.go` (embed and render), `internal/cli/cmd_skill.go`, and the installed copy `.claude/skills/episodes/SKILL.md`.
- **`internal/mcp/server.go`:** the `instructions` constant is replaced by rendered text, and a prompt is registered.
- **`internal/model/rules.go`:** the refusal hint for `occurred.start`, written only in write mode.
- **Also changed:** `.github/workflows/ci.yml`, `README.md` (the `skill` verbs), `CHANGELOG.md` and `SPEC-FEEDBACK.md`.
- **Not changed:** the format, the tools, or their results. This change adds no MCP Skills extension (`skills/list`).
- **Measurement:** rerun episodes-bench with the skill and compare the result with the 2026-12-04 report.
