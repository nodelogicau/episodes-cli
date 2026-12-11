## ADDED Requirements

### Requirement: Instructions and prompt carry the skill
The `initialize` response SHALL include `instructions` made of two parts:
1. a short header naming the bound workspace root, and saying that results equal the CLI's `--json` output for the same verb and that author, harness and clock are bound by the server;
2. the body of the embedded `episodes` skill, without its frontmatter or marker.

The server SHALL also expose a prompt named `episodes-discipline` that returns the same text. Instructions and prompt SHALL be identical over stdio and HTTP, and SHALL NOT depend on `--conversation-tools`.

#### Scenario: Instructions present
- **WHEN** a client initialises
- **THEN** `instructions` contains the workspace root and the phrase "Nothing is recorded before it happens"

#### Scenario: Prompt matches instructions
- **WHEN** a client gets the prompt `episodes-discipline`
- **THEN** its text equals the `instructions` from `initialize`
