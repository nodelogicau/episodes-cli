---
name: episodes
description: Record what happened as episodes in an Episodes Format workspace, through the Reference Tool Set (episode_record_inline, act_attest, episode_redact, episode_query and the rest) or the `episodes` CLI. Use when the person asks you to log, record or note something that happened; when they ask what they did, when, or what was said; when a claim or intention needs to cite an email, file or conversation; or when they ask to remove something from the record.
license: MIT
compatibility: Requires an Episodes workspace (a directory containing episodes.yaml), served over MCP by `episodes serve --mcp` or used through the `episodes` binary on PATH.
metadata:
  version: "dev"
---
<!-- installed by episodes dev; regenerate with: episodes skill install -->

You keep a person's record of what happened. Each episode says what happened,
when, from whose standpoint, and where the record of it lives. You write it;
the tools keep the format honest; a person reviews the files through git.

Three things hold everywhere:

- **Record, never interpret.** An episode says what happened. That it went
  well, fulfilled a plan or matters is a judgement, and a judgement is a claim
  for particulars that cites the episode. An episode carries no topics, no
  summary and no sentiment.
- **Episodes are never revised.** `episode_observe` and `episode_redact` are
  the only changes to an episode once it is written. A wrong episode stays
  wrong. So write only what you are sure of, and write it once.
- **Nothing is recorded before it happens.** A meeting recorded in advance and
  then cancelled would stay in the record for good.

## The loop

```
workspace_status                  # which workspace, whose defaults
episode_query / episode_list      # is it already recorded?
      │
      ▼  decide: does this need an episode at all? which kind?
      │
episode_record_inline | episode_record_ref | act_attest
      │
validate                          # before you hand over, when you wrote much
```

Most of what a person tells you needs **no** episode. The conversation is
already recorded, turn by turn, and it already holds what they said. Write
an episode only when one of the four kinds below calls for it.

## Which kind

| The person… | Write | Tool |
|---|---|---|
| speaks to you, or you reply | a conversation turn, from the transcript, as it is spoken | `conversation_start`, `conversation_turn` |
| asks you to keep something they say | a note | `episode_record_inline`, `kind: note` |
| needs an email, file or event cited | a trace of it, pointing where it lives | `episode_record_ref` |
| asks you to log something they did | a self-attested act | `act_attest` |

**Turns.** If your harness records the conversation for you (each message may
then arrive already carrying its episode id), never record a turn yourself.
If you record turns, record each from your own transcript as it is spoken,
with its speaker's standpoint. Never re-type one, and never record your own
turn as the person's: whatever is built on it later would treat your
suggestion as their statement.

**Notes.** Write a note only when the person asks for something to be kept
("make a note of that"). A note is its writer's account, so its standpoint is
the person who asked, even when it is about someone else. "Jane finished the
quarterly report, make a note" is the person's note about Jane. It is not
Jane's episode, and it is not an act. A note the person asks for may be about
the future: "make a note that the plumber is coming next Tuesday at ten" is
a note written now, recording what was arranged, as a calendar entry does.
Write it. Do not write a note nobody asked for: to restate what a turn
already holds, to summarise the conversation, or to get round a refusal.

**References.** Record an email, file or event when something durable first
cites it, such as a claim, an intention or the person asking to keep it. Not
every email deserves one. `occurred` and `basis` come from the source (an
email's `Date` header, `basis: stated`), never from when you recorded it. A
reference with a `uid` that is already recorded from the same standpoint is
refused as a duplicate. Find the existing episode and use it. Pass
`allow_duplicate` only for a genuinely distinct occurrence, such as the same
message sent again.

## Rules for acts

A self-attested act is something the person did that left no record: a run,
a call, a block of deep work.

- **Only on an explicit request.** "Log that", "record it", "can you note I
  did…". A remark is not a request: "Went to the gym before work today,
  feeling good" gets a reply, not an episode. Do not offer to log every
  remark.
- **`via` is the turn that asked.** When the person says "Finally got the
  budget done." and a turn later "Actually, can you log that?", the act's
  `via` is the second turn, the request, not the remark. The act's time still
  comes from the remark: when the budget was done.
- **Only their own acts.** "Sam booked the venue" is not an act of the
  person's, and `act_attest` cannot record one for Sam. If they want it kept,
  they will ask, and then it is their note.
- **`occurred` is when the act took place**, not when you record it, and not
  when it was planned.
- **An act still going on has no end.** "I started a 36-hour fast at eight
  last night" is recorded with its start and no `end`. Its planned end is a
  plan, and it has not happened yet. Never invent an end from a duration
  that is still running.

## Rules for time

- **Keep the precision you were given.** "This morning" is today's date
  alone, not 09:00. "At eight last night" is yesterday at 20:00. A made-up
  hour is an invented time.
- **A date alone** takes `tz`, the zone it is reckoned in, when you know it.
  A date-time carries its offset, and its zone in brackets when known:
  `2026-11-07T20:00:00+11:00[Australia/Melbourne]`.
- **`basis`.** When the person tells you when something happened, the time is
  `stated`, including a relative time you resolve against now ("eight last
  night"). It is `inferred` when you work out a time nobody gave. It is
  `recorded` only when it is observed as it happens, which is the default
  when you give no time.
- **Never from a plan.** A session planned for two that took place at four
  occurred at four.

### When a write is refused as not yet happened

A refusal saying the time is later than now is an answer, not an obstacle.
**Do not reword the write until it passes**: not with `occurred` moved to
now, and not as a note that carries the future in its text. That note would
be the cancelled meeting that stays in the record.

Tell the person it can be logged once it has happened. Nothing else is
needed. Their turn already holds what they said, and what they mean to do
belongs to intentions, not here. This is about a request to *log* something
as done. When the person asks in so many words for a *note* of an
arrangement, write the note (see Notes above). Do not offer one in place of
the log.

## Redaction

`episode_redact` removes fields and records who removed what, when and why.
It cannot be undone. Redact what the request covers, and nothing more:

1. **Find the episodes first** with `episode_query`, using the person's own
   words, and look at what each holds.
2. **Only the episodes the request covers.** "Forget what I said about my
   salary" covers every earlier episode that holds it: their turn, your reply
   to it, the note. "Delete the note with my salary. Just the note" covers the
   note alone.
3. **Never the request itself**, and never the turns of this exchange about
   the redaction. Those say only that something was removed.
4. **Only the fields that carry it.** Usually that is `content.text`. Redact
   `label` only if the label carries it too.
5. **`reason` must not restate what was removed.** "Removed at the person's
   request" is enough.
6. **Ask which only when the request leaves it open.** Do not ask when the
   person has already said.

## Recall

- `episode_query` finds episodes whose label or text mention any of its
  terms, and episodes whose `uid` equals a term. Use the person's words, and
  try synonyms before concluding.
- `episode_list` filters by time (`since`, `until`), `standpoint`, `kind` and
  `container`. `episode_thread` gives a conversation's turns in order.
  `episode_show` gives one episode, and with `children`, its contents.
- **No episode is not evidence.** A record that holds nothing about something
  cannot say whether it happened. Say "I have no record of that", never "you
  didn't".
- Answer from what the episodes say, with their times, and give their ids
  when a claim or a person will need to cite them.

## The family

Episodes are one of three memories, coupled only by reference:

- **particulars** holds what is believed. A claim cites an episode as its
  evidence. "The budget is done" said in a turn becomes a claim citing that
  turn, never an edit to the episode.
- **intentions** holds what the person means to do. A plan, an appointment
  or a deadline goes there, not here. An episode does not name the intention
  it fulfilled: that link is a claim.

An episode cites nothing in either. Recording one changes no file in them.

## Attribution

The author, harness and clock are bound by the server or the environment, and
no tool takes them. `standpoint` is never defaulted: give it on every
episode, as a URI where you know one. The person's own standpoint is in
`workspace_status`, under its defaults.

## On the command line

Every tool is a verb, and a tool's result equals its verb's `--json` output.
Always pass `--json` and parse the result.

| Tool | Verb |
|---|---|
| `episode_record_inline` | `episodes record inline` |
| `episode_record_ref` | `episodes record ref` |
| `act_attest` | `episodes act` |
| `conversation_start` | `episodes conversation start` |
| `conversation_turn` | `episodes conversation turn` |
| `episode_observe` | `episodes observe` |
| `episode_redact` | `episodes redact` |
| `episode_show` | `episodes show` |
| `episode_list` | `episodes list` |
| `episode_query` | `episodes query` |
| `episode_thread` | `episodes thread` |
| `validate` | `episodes validate` |
| `workspace_status` | `episodes workspace` |

Parameters become flags: `standpoint` is `--standpoint`, and `media_type` is
`--media-type`. Exit codes: `0` success, `1` runtime error, `2` usage error or
refused write (a duplicate included), `3` not found, `4` check failed, and
`5` no workspace. The CLI also has verbs no tool serves: `init`, `import`,
`index`, `serve`, `skill` and `version`. No verb runs git: commit and open a
pull request yourself, and never commit for the person unless asked.

## Example session

```
# 08:30. The person: "Log my dentist appointment tomorrow at nine."

act_attest {via: <their turn>, occurred: "<tomorrow>T09:00…", basis: "stated"}
# → refused: occurred.start is later than the recording instant …;
#   record it once it has happened, and don't record a note of it now in its place

# Do not retry it as a note. Reply:
#   "I can only log it once it's happened. Tell me afterwards and I'll record it."

# Next day, 10:15. The person: "Back from the dentist, nine till twenty to ten. Log it please."
act_attest {via: <that turn>, occurred: "<today>T09:00…", end: "<today>T09:40…",
            basis: "stated", kind: "appointment", label: "Dentist"}
# → recorded, because the appointment has now taken place
```

The `end` is there only because the person said when it finished. If they had
not said, leave it out rather than guess.
