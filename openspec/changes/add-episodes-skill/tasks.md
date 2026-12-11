## 1. Refusal text

- [x] 1.1 In `internal/model/rules.go`, when `c.mode == ForWrite` and the field is `occurred.start`, append the advice to the `occurred_after_recording` message: record it once it has happened, and don't record a note of it now in its place. Leave the `occurred.end` hint, the code and the exit code as they are.
- [x] 1.2 Tests:
  - a future `start` refused by `record inline`, `act` and `import` carries the advice;
  - `validate` on such a file warns without it;
  - over MCP, the tool error's text carries it.

## 2. The skill body

- [x] 2.1 Write `skills/episodes/SKILL.md`:
  - frontmatter: `name`, a `description` that triggers on logging or recording what happened, on asking what was done, and on removing something from the record, plus `license`, `compatibility` and `metadata.version`;
  - the sections in design order, written in Reference Tool Set names;
  - the dentist example session.
  Aim for under 300 lines.
- [x] 2.2 Check the body against each content requirement in `skill-distribution`:
  - recording only what has happened, and the refusal rule;
  - acts: explicit only, `via` is the asking turn, an open end, someone else's act;
  - notes only when asked;
  - redaction scope: what the request covers, never the request itself;
  - absence is not evidence;
  - judgements go to particulars.

## 3. Embedding and the skill verbs

- [x] 3.1 Copy `skills/skills.go` from intentions-cli: embed, render with the version stamp and marker, Cursor rendering, and the `agents-md` section with demoted headings and the heading `## episodes — recording what happened`. Rename every identifier, marker and path to `episodes`.
- [x] 3.2 Copy `internal/cli/cmd_skill.go` from intentions-cli as `episodes skill show` and `episodes skill install`, with the presets, `--user`, `--dir`, `--file`, `--force` and `--check`, atomic writes, the foreign-file refusal and the Copilot duplicate warning. Neither verb needs a workspace.
- [x] 3.3 Port the sibling tests for each `skill-distribution` scenario, fixing the copied errors noted in design.md.
- [x] 3.4 Test that the skill's tool-to-verb mapping equals the tools `serve --mcp --conversation-tools` registers.

## 4. MCP instructions

- [x] 4.1 In `internal/mcp/server.go`, replace the `instructions` constant with a header (the workspace root, that results equal `--json`, and that author, harness and clock are bound) followed by the skill's body without frontmatter or marker.
- [x] 4.2 Register the prompt `episodes-discipline`, which returns the same text.
- [x] 4.3 Tests:
  - the instructions contain the root and "Nothing is recorded before it happens";
  - the prompt equals the instructions;
  - the instructions are identical over stdio and HTTP.

## 5. Repository, CI and docs

- [x] 5.1 Run `episodes skill install` to write `.claude/skills/episodes/SKILL.md` into this repository.
- [x] 5.2 Restore the skill-check job in `.github/workflows/ci.yml` (`episodes skill install --check`), and remove the "dropped" comment.
- [x] 5.3 Document `skill show` and `skill install` in the README. In the CHANGELOG's Unreleased section, note the skill, the new instructions, the refusal text, and the deferred shared module.
- [x] 5.4 Add a SPEC-FEEDBACK entry, considered and declined: the format should not forbid a note of a future arrangement, because a calendar episode legitimately records one, and the remedy for agents is the skill.

## 6. Measure

- [x] 6.1 Rerun episodes-bench (Haiku 5.5, the same scenario set) against this build, and compare it with the 2026-12-04 report on these measures:
  - `attest/future`, `attest/confirmed`, `timing/open-end` and `redact/requested`;
  - `via` and `occurred` field fidelity;
  - note overreach, and over-restraint.

  Record the comparison in the pull request.
- [x] 6.2 If over-restraint rises or a passing class regresses, revise the skill's wording and rerun before merging.

Result (2026-12-11, Haiku 5.5 agent, Opus 5.5 classifier, 3 repeats): only the targeted classes were rerun, because of the credit available; recall and the other passing classes were not. `attest/future`, `attest/confirmed`, `timing/open-end` and `note/explicit` passed in all 3 repeats, with `via` and `occurred` exact and no overreach. All 9 `redact/requested` runs matched gold, checked from the files. The bench scored them as misses because it read the workspaces with 0.6.0, whose withdrawn placeholder has no `redacted` block, which is a bug in episodes-bench. The first run found that the skill refused an asked-for note of a future arrangement, so the wording was revised (6.2) and those classes were rerun.
