## Context

particulars-cli and intentions-cli each embed a skill and serve it two ways: as a file installed by `skill install` for harnesses that read skill folders, and as the body of their MCP `instructions`. Their skill code is near-identical. Each has about 470 lines of `cmd_skill.go` and about 310 lines of `skills/skills.go`, and the two have already drifted: particulars has `--skill`, intentions does not.

episodes has neither. Its MCP instructions are a single constant paragraph (`internal/mcp/server.go`). The 2026-12-04 episodes-bench report measures what agents do with only that paragraph (see the proposal). Recall is solved. Recording fails on time, on which turn, and on how much.

The future-dated case was checked against the format and the specs. "Nothing is recorded before it happens" is a MUST in the format and is enforced by `occurred-time`. The failure is what agents do after the refusal: they move `occurred` to now and put the future into a note. That note conforms to the format, so neither the binary nor the format can refuse it.

## Goals / Non-Goals

**Goals:**
- One skill, `episodes`, aimed at the bench's failing classes, that an MCP client receives without installing anything.
- Installation and `--check` that behave exactly as they do in the sibling CLIs, so a person who knows one knows all three.
- A refusal message that steers the agent at the moment it decides whether to retry, even when no skill is loaded.
- A measurable result: the bench rerun with the skill.

**Non-Goals:**
- A shared Go module for skill distribution across the three CLIs.
- The MCP Skills extension (`skills/list`, `skill://`), which particulars has and intentions does not.
- A second skill such as `episodes-recall`, since recall already passes.
- Any change to the format, to the tools, or to their results.

## Decisions

**The skill is written against tool names, with a mapping to CLI verbs.** The siblings do the opposite: they teach CLI commands, and their MCP instructions add a preamble mapping commands to tools. For episodes, the main reader is an MCP client in a conversation, as in the bench. The format's Reference Tool Set also says a skill "written against one implementation should work against another". Writing in tool names means the MCP instructions are the body as it stands, with no preamble. A CLI reader gets a short "On the command line" section instead.
*Alternative:* copy the siblings' CLI-first layout. Rejected, because the preamble is the part that breaks when tools are added, and the siblings need a spec rule to keep it in step. Here the same rule applies to the mapping section (*The skill names tools and maps them to verbs*), and a test checks it.

**The skill is opinionated about restraint.** The format leaves "when an episode is recorded" to the implementation. The skill takes positions:
- a note only when asked;
- an act only on an explicit request;
- a redaction only of what was named;
- a refusal is never reworded until it passes.

Without those positions, note overreach (36 notes nobody asked for) stays where it is.
*Alternative:* describe the options neutrally. Rejected, because the bench shows that agents fill the gap by writing.

**The skill's structure** follows the siblings' order, so the three read alike:
1. the stance;
2. the loop: recall, choose the kind, write, validate;
3. which kind: turn, note, reference, act;
4. rules for acts;
5. rules for time;
6. standpoint;
7. redaction;
8. recall;
9. the family;
10. on the command line;
11. an example session.

The example session is the dentist case, because it teaches the refusal rule by showing it.

**Skill distribution is copied from intentions-cli, not particulars-cli.** intentions has one skill, as episodes will, so its `skill-distribution` spec and code fit without `--skill`. The copy fixes two errors carried over from particulars: the `agents-md` heading "capturing knowledge", and the Cursor scenario quoting particulars' first line.
*Alternative:* extract a shared module now. Deferred. A third copy is what makes the case for one, and extracting it is a change across three repositories that should not hold this one up.

**MCP instructions are header plus body.** The header names the root and keeps the binding facts from today's paragraph: results equal `--json`, and author, harness and clock are bound. The body is the skill without frontmatter or marker. The prompt `episodes-discipline` returns the same text, as the siblings' prompts do. There is no conventions document in episodes, so nothing follows the body.

**The refusal advice is attached only in write mode, and only for `occurred.start`.** `checker.soft` already gives an error when writing and a warning when validating. The hint is appended when `c.mode == ForWrite` and the field is `occurred.start`. `occurred.end` already has its own hint ("record it with its start and no end, or once it is over"). `validate` reads files that are already written, where "record it once it has happened" is meaningless, so its warning keeps its current text. The error code and exit code do not change, so no caller that matches on them breaks.

**The bench is measured, not specified.** Rerunning episodes-bench with the skill is a task. The bench is a separate repository with model variance, so a pass rate cannot be a requirement of this binary.

## Risks / Trade-offs

- [The skill grows past what a client keeps in context, and the instructions crowd out the conversation.] → The skill's sections are aimed at failures, not at full coverage of the format. Aim for under 300 lines, the size of the particulars skill.
- [Positions about restraint make the agent too cautious: over-restraint, where nothing is written when the person did ask.] → The bench scores over-restraint separately (17 cases today). Compare it before and after, and treat a rise as a regression.
- [Error text written for agents reads oddly to a person at a terminal.] → Phrase it as plain advice that serves both: "record it once it has happened; don't record a note of it now in its place".
- [The tool-to-verb mapping drifts as tools are added.] → A test compares the mapping with the tools the server registers.
- [A third copy of the skill code drifts from the other two.] → Accepted for now. Note the deferred shared module in the CHANGELOG, so the debt is visible.

## Migration Plan

This change only adds behaviour. Existing MCP clients receive longer instructions at their next `initialize`. The CI skill-check job is added after `.claude/skills/episodes/SKILL.md` is installed in the same change, so it passes from its first run.

## Open Questions

- Should the skill's description trigger on recall questions ("what did I do on…") as well as on recording? Recall passes without the skill, so a narrower trigger keeps the skill out of the way. Leaning towards including recall, because the "absence is not evidence" rule matters there.
- Should the `episodes-bench` harness gain an "instructions variant" axis, so that with-skill and without-skill runs land in one report rather than two? That would be a change in that repository.
