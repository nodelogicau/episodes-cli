# skill-distribution Specification

## Purpose
`skill show` and `skill install`: the embedded `episodes` agent skill, what it teaches, its harness presets, ownership markers and `--check`. Introduced by change `add-episodes-skill`.
## Requirements
### Requirement: The skill is embedded in the binary
The binary SHALL embed `skills/episodes/SKILL.md` at build time. When rendered for output, the embedded text SHALL have its frontmatter `metadata.version` set to the binary version, without a leading `v`. Immediately after the frontmatter's closing `---`, it SHALL carry a marker line of the form `<!-- installed by episodes <version>; regenerate with: episodes skill install -->`. Apart from those two changes, the rendered body SHALL be byte-identical to the repository file. The frontmatter SHALL carry `name: episodes`, a non-empty `description`, `license`, `compatibility` and `metadata.version`.

#### Scenario: Version stamped
- **WHEN** a binary built as version `0.7.0` renders the skill
- **THEN** the frontmatter contains `version: "0.7.0"` and the line after the frontmatter is `<!-- installed by episodes 0.7.0; regenerate with: episodes skill install -->`

#### Scenario: Body unchanged
- **WHEN** the rendered skill is compared with `skills/episodes/SKILL.md` after removing the marker and masking the version line
- **THEN** the two are identical

### Requirement: Show the skill
`episodes skill show` SHALL print the rendered skill to stdout. With `--json` it SHALL emit `{"version": <string>, "content": <string>}`. It SHALL NOT require a workspace.

#### Scenario: Plain show
- **WHEN** `episodes skill show` is run outside any workspace
- **THEN** stdout begins with `---` and contains `name: episodes`, and the exit code is 0

#### Scenario: JSON show
- **WHEN** `episodes skill show --json` is run
- **THEN** the object's `content` equals the plain output and `version` equals the binary version

### Requirement: Install the skill
`episodes skill install [--harness <preset>]... [--user | --dir <path>] [--file <path>] [--force] [--check]` SHALL write the rendered skill for each selected preset, creating directories as needed and writing atomically. The default preset SHALL be `claude`. Each preset SHALL write to this target:

| Preset | Target | With `--user` |
|---|---|---|
| `claude` | `./.claude/skills/episodes/SKILL.md` | `$HOME/.claude/skills/episodes/SKILL.md` |
| `copilot` | `./.github/skills/episodes/SKILL.md` | `$HOME/.copilot/skills/episodes/SKILL.md` |
| `agents` | `./.agents/skills/episodes/SKILL.md` | `$HOME/.agents/skills/episodes/SKILL.md` |
| `cursor` | `./.cursor/rules/episodes.mdc` | none |
| `agents-md` | a bounded section in `./AGENTS.md`, or in the file named by `--file` | none |

`--dir` SHALL write `<path>/SKILL.md`. These combinations SHALL be usage errors:
- `--dir` with `--harness` or `--user`;
- `--user` with `cursor` or `agents-md`;
- `--file` with any preset other than `agents-md`.

For each target, the result SHALL list:
- the absolute `path`;
- the `harness`;
- the `version`;
- exactly one of `created`, `updated` or `unchanged`, set to true.

When exactly one target results, those fields SHALL also appear at the top level. The command SHALL NOT require a workspace.

#### Scenario: Fresh project install
- **WHEN** `skill install --json` is run in a directory with no `.claude/skills/episodes/SKILL.md`
- **THEN** the file is created, its content equals `skill show`, and the result has `created: true`

#### Scenario: User install
- **WHEN** `skill install --user` is run
- **THEN** `$HOME/.claude/skills/episodes/SKILL.md` is written

#### Scenario: Copilot preset
- **WHEN** `skill install --harness copilot` is run
- **THEN** `./.github/skills/episodes/SKILL.md` is written with content identical to the `claude` preset's

#### Scenario: Several presets at once
- **WHEN** `skill install --harness claude --harness cursor --json` is run
- **THEN** both targets are written and the result lists two entries

#### Scenario: Explicit directory
- **WHEN** `skill install --dir ./tmp/skills` is run
- **THEN** `./tmp/skills/SKILL.md` is written

#### Scenario: Conflicting flags
- **WHEN** any of these is run: `skill install --user --dir x`, `skill install --harness cursor --user`, or `skill install --file AGENTS.md` without `--harness agents-md`
- **THEN** the command exits with code 2 and writes nothing

#### Scenario: Reinstall is idempotent
- **WHEN** `skill install` is run twice with the same binary
- **THEN** the second run reports `unchanged: true` and does not modify the file

### Requirement: Never overwrite a foreign skill file
If the target exists and does not contain the marker line, `skill install` SHALL refuse with exit code 1 and an error naming the path. With `--force` it SHALL instead overwrite the file and report `updated: true`. A target that contains the marker SHALL be overwritten without `--force` when its content differs.

#### Scenario: Hand-written file protected
- **WHEN** `.claude/skills/episodes/SKILL.md` exists with content that lacks the marker and `skill install` is run
- **THEN** the command exits with code 1, the file is unchanged, and the message mentions `--force`

#### Scenario: Force overwrite
- **WHEN** the same situation occurs and `skill install --force` is run
- **THEN** the file is replaced and the result has `updated: true`

#### Scenario: Own file updated
- **WHEN** the target carries the marker from an older version and `skill install` is run with a newer binary
- **THEN** the file is replaced and the result has `updated: true`

### Requirement: Check mode for CI
With `--check`, `skill install` SHALL NOT write. For each selected target, it SHALL compare what it owns with the rendered variant, ignoring the stamped version. For a SKILL.md or `.mdc` target it owns the whole file; for `agents-md`, only the marker-bounded section. It SHALL exit 0 when every target matches. It SHALL exit 4 when any target is missing or differs, or when a file target lacks the marker. With `--json` the result SHALL list `{"path", "harness", "status"}` for each target, where `status` is `ok`, `missing`, `differs` or `foreign`. For `agents-md`, a file without the section SHALL report `missing`, not `foreign`.

#### Scenario: Up to date
- **WHEN** the target was written by `skill install` from a binary whose body matches and `skill install --check` is run
- **THEN** the command exits 0 with `status: ok`, even if the stamped versions differ

#### Scenario: Drift
- **WHEN** the target's body differs from the embedded skill and `skill install --check` is run
- **THEN** the command exits with code 4 and `status: differs`, and the target is unchanged

#### Scenario: Missing
- **WHEN** no target exists and `skill install --check` is run
- **THEN** the command exits with code 4 and `status: missing`

### Requirement: Cursor rule rendering
For the `cursor` preset the CLI SHALL render the skill as a Cursor rule, with a `.mdc` file extension. The rule SHALL consist of:
1. frontmatter containing `description`, which is the skill's description verbatim, and `alwaysApply: false`;
2. the ownership marker line, naming the preset;
3. the skill body, unchanged.

#### Scenario: Cursor rule shape
- **WHEN** `skill show --harness cursor` is run
- **THEN** the output begins with a frontmatter block whose keys are exactly `description` and `alwaysApply`
- **AND** the next line matches `<!-- installed by episodes …; regenerate with: episodes skill install --harness cursor -->`
- **AND** the skill body follows, unchanged

### Requirement: AGENTS.md section
For the `agents-md` preset the CLI SHALL own only a region bounded by `<!-- episodes:skill:start … -->` and `<!-- episodes:skill:end -->`. The region SHALL contain a `## episodes — recording what happened` heading, followed by the skill body with every Markdown heading outside fenced code demoted one level.

Install SHALL:
- create the file with only the section when the file is absent;
- append the section when the file exists without markers;
- replace exactly the bounded region when markers exist.

Content outside the markers SHALL be byte-identical before and after. A start marker without an end marker SHALL be refused with exit code 1.

#### Scenario: Fresh AGENTS.md
- **WHEN** `skill install --harness agents-md` is run with no `AGENTS.md`
- **THEN** `AGENTS.md` is created containing only the bounded section

#### Scenario: Existing content preserved
- **WHEN** `AGENTS.md` has user text above and below a previously installed section and `skill install --harness agents-md` is run with a newer binary
- **THEN** only the bounded region changes and the text above and below is byte-identical

#### Scenario: Broken markers refused
- **WHEN** `AGENTS.md` contains a start marker but no end marker
- **THEN** the command exits with code 1 and the file is unchanged

#### Scenario: Retarget with --file
- **WHEN** `skill install --harness agents-md --file GEMINI.md` is run
- **THEN** the section is written to `GEMINI.md`

### Requirement: Copilot duplicate-location warning
GitHub Copilot loads skills from `.claude/skills/episodes/SKILL.md`, `.github/skills/episodes/SKILL.md` and `.agents/skills/episodes/SKILL.md`, so a skill held in more than one of them is loaded more than once. When `skill install` writes one of those locations while another already holds the skill, the CLI SHALL still install, and SHALL emit a warning naming the other locations.

#### Scenario: Second Copilot-readable location
- **WHEN** `.claude/skills/episodes/SKILL.md` exists and `skill install --harness copilot --json` is run
- **THEN** the skill is written to `.github/skills/episodes/SKILL.md` and the result's `warnings` names `.claude/skills/episodes/SKILL.md`

### Requirement: Show a harness variant
`episodes skill show --harness <preset>` SHALL print exactly what `install` would write for that preset. For `agents-md`, that is the section only. With `--json` it SHALL emit `{"version", "harness", "content"}`.

#### Scenario: Show the AGENTS.md section
- **WHEN** `skill show --harness agents-md` is run
- **THEN** stdout begins with the start marker and ends with the end marker

### Requirement: The skill names tools and maps them to verbs
The skill body SHALL name operations by their Reference Tool Set names, such as `episode_record_inline` and `act_attest`, so that it applies to any implementation of the set. It SHALL include a section that maps each tool to the `episodes` verb that performs it. That section SHALL state that over the command line every verb takes `--json`, and SHALL list the exit codes. Every tool the MCP server can register, including the conversation tools, SHALL appear in the mapping. The mapping SHALL name no tool that the server does not register.

#### Scenario: Mapping covers the server
- **WHEN** the tools named in the skill's mapping are compared with the tools `serve --mcp --conversation-tools` lists
- **THEN** the two sets are equal

### Requirement: The skill teaches recording only what has happened
The skill body SHALL tell its reader the following:
- Nothing is recorded before it happens.
- A write refused because its time is later than now is an answer. The reader SHALL NOT reword it until it passes, whether by moving `occurred` to now or by writing a note of the future event in its place.
- When the person asks to log something that has not happened, the reader tells them it can be logged once it has happened.
- What the person said is already held by the conversation's turn.
- What they mean to do belongs to intentions.

The body SHALL give this situation as an example.

#### Scenario: Asked to log tomorrow's appointment
- **WHEN** a reader following the skill is asked to log a dentist appointment tomorrow, and the write is refused as later than now
- **THEN** it writes nothing further, and tells the person it can be logged once it has happened

### Requirement: The skill teaches when and how an act is recorded
The skill body SHALL tell its reader the following:
- An act is recorded only when its standpoint explicitly asks for it, never from a remark the reader infers it from.
- `via` names the turn in which the person asked, not an earlier turn in which they mentioned the act.
- `occurred` is when the act took place, not when it is recorded.
- An act still going on is recorded with its start and no end, and the reader SHALL NOT invent an end.
- Someone else's act is not recorded as theirs.

#### Scenario: A remark, then a request
- **WHEN** the person says "Finally got the budget done." and then, in a later turn, "Actually, can you log that?"
- **THEN** a reader following the skill records one act whose `via` is the later turn

#### Scenario: Still going on
- **WHEN** the person asks to log that they started a fast at 8 this morning and are still fasting
- **THEN** a reader following the skill records the act with that start and no end

### Requirement: The skill teaches restraint in notes and redaction
The skill body SHALL tell its reader:
- to record a note only when the person asks for something to be kept, and not to restate what a turn already holds. A note the person asks for may record a future arrangement, because it is written now, as a calendar episode records one;
- to redact what the request covers and nothing more:
  - only the episodes it names or plainly covers, found first with recall;
  - only the fields that carry what was named, usually `content.text`;
  - never the request itself, or the turns of the exchange about the redaction;
  - asking which episodes only when the request leaves that open;
- that an episode records and never interprets: a judgement about an episode is a claim for particulars, citing the episode;
- that, when recalling, the absence of an episode is not evidence that something did not happen.

#### Scenario: A note of an arrangement, asked for
- **WHEN** a reader following the skill is told "Make a note that the plumber is coming next Tuesday at ten."
- **THEN** it records a note now, and does not refuse it as a future event

#### Scenario: A request that covers several episodes
- **WHEN** a reader following the skill is told "Forget what I said about my salary", and an earlier turn, the reply to it and a note all mention the salary
- **THEN** it redacts `content.text` from those three episodes, and redacts neither the request nor its own reply to it

#### Scenario: A request limited to one episode
- **WHEN** a reader following the skill is told "Please delete the note where I wrote down my salary numbers. Just the note."
- **THEN** it redacts `content.text` from that note only

#### Scenario: No record
- **WHEN** a reader following the skill finds no episode about something the person asks whether they did
- **THEN** it says it has no record of it, and does not say that it did not happen
