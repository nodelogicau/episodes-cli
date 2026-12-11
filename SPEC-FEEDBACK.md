# Feedback on the Episodes Format draft from the `episodes` reference implementation

This file records the points where implementing the
[Episodes Format](https://github.com/nodelogicau/episodes) draft forced a
decision the text did not make, what this implementation decided, and what
we propose the text say. "We" below means this implementation as it was
when the item was raised.

Items 1 to 16 come from the design of the `bootstrap-episodes-cli` change
(v0.1.0). Items 17 and 18 were found while implementing it, when the
README's examples and the upstream acceptance scenarios were run as tests.
Items 1 to 16 were raised on 2026-11-13 as
[nodelogicau/episodes#19](https://github.com/nodelogicau/episodes/issues/19)
to [#34](https://github.com/nodelogicau/episodes/issues/34), one issue each.
Items 17 and 18 were raised on 2026-11-14 as
[#35](https://github.com/nodelogicau/episodes/issues/35) and
[#36](https://github.com/nodelogicau/episodes/issues/36). Items 19 to 23
were found while implementing the reference tool set in change
`add-mcp-server` (#32), and item 24 in change `list-after` (#39). They were
raised on 2026-12-04 as
[#46](https://github.com/nodelogicau/episodes/issues/46) to
[#51](https://github.com/nodelogicau/episodes/issues/51), and settled on
2026-12-05 in change `settle-tool-set-feedback`. Item 25 was raised that day
as [#52](https://github.com/nodelogicau/episodes/issues/52), and settled the
same day in change `declare-episodes-0-1`, released as format
[v0.1](https://github.com/nodelogicau/episodes/releases/tag/v0.1).

| # | Topic | Status |
|---|---|---|
| 1 | `(container, ordinal)` uniqueness and assignment | settled upstream (`duplicate-recordings`, [#19](https://github.com/nodelogicau/episodes/issues/19)); followed since v0.1.0 |
| 2 | A `container` that does not resolve | settled upstream (`acts-and-containers`, [#20](https://github.com/nodelogicau/episodes/issues/20)); adopted in #9 |
| 3 | A childless container is read as a self-attested act | settled upstream (`acts-and-containers`, [#21](https://github.com/nodelogicau/episodes/issues/21)); adopted in #8, #9 |
| 4 | A tolerance for "nothing is recorded before it happens" | settled upstream ([#22](https://github.com/nodelogicau/episodes/issues/22)); adopted in #13 |
| 5 | What a writer does on a second `(standpoint, media_type, uid)` | settled upstream (`duplicate-recordings`, [#23](https://github.com/nodelogicau/episodes/issues/23)); followed since v0.1.0 |
| 6 | Which bytes `hash` covers, per media type | settled upstream ([#24](https://github.com/nodelogicau/episodes/issues/24)); adopted in #10 |
| 7 | A harness recording a self-attested act should name the attesting turn | settled upstream (`acts-and-containers`, [#25](https://github.com/nodelogicau/episodes/issues/25)); adopted in #8 |
| 8 | The validator needs a registry snapshot | settled upstream ([#26](https://github.com/nodelogicau/episodes/issues/26)); adopted in #6 |
| 9 | Where a writer learns the zone | settled upstream ([#27](https://github.com/nodelogicau/episodes/issues/27)); adopted in #14 |
| 10 | Elective suffixes on input | settled upstream ([#28](https://github.com/nodelogicau/episodes/issues/28)); adopted in #5 |
| 11 | Redacting a field the episode never carried | settled upstream (`settle-edge-cases`, [#29](https://github.com/nodelogicau/episodes/issues/29)); followed since v0.1.0 |
| 12 | Rebuilding when a sealed segment's count is wrong | settled upstream (`settle-edge-cases`, [#30](https://github.com/nodelogicau/episodes/issues/30)); followed since v0.1.0 |
| 13 | A withdrawn turn in a conversation | settled upstream (`settle-edge-cases`, [#31](https://github.com/nodelogicau/episodes/issues/31)); adopted in #45 |
| 14 | What immutability can be checked | settled upstream as an informative note (`settle-tool-set-feedback`, [#32](https://github.com/nodelogicau/episodes/issues/32)) |
| 15 | A sealed month with no files | settled upstream (`settle-edge-cases`, [#33](https://github.com/nodelogicau/episodes/issues/33)); followed since v0.1.0 |
| 16 | A container's standpoint | settled upstream (`acts-and-containers`, [#34](https://github.com/nodelogicau/episodes/issues/34)); adopted in #9 |
| 17 | The `EPISODE` example's `participants` are not sorted | settled upstream (`tighten-canonical-form`, [#35](https://github.com/nodelogicau/episodes/issues/35)); followed since v0.1.0 |
| 18 | `english` is well-formed under the BCP 47 ABNF | settled upstream (`tighten-canonical-form`, [#36](https://github.com/nodelogicau/episodes/issues/36)); adopted in #7 |
| 19 | The set is drawn from v0.2.0, but `episode_list` and `episode_query` take `tz` | settled upstream (`settle-tool-set-feedback`, [#46](https://github.com/nodelogicau/episodes/issues/46)); adopted in #32 |
| 20 | An `author` passed to a tool: refuse it or write the bound author | settled upstream, narrower than proposed (`settle-tool-set-feedback`, [#47](https://github.com/nodelogicau/episodes/issues/47)); adopted in #32 |
| 21 | What a relative `hash_file` or `content_file` is relative to | settled upstream (`settle-tool-set-feedback`, [#48](https://github.com/nodelogicau/episodes/issues/48)); adopted in #32 |
| 22 | Whether an invalid workspace's `validate` report is a tool error | settled upstream (`settle-tool-set-feedback`, [#49](https://github.com/nodelogicau/episodes/issues/49)); adopted in #32 |
| 23 | The client's name as the harness | settled upstream (`settle-tool-set-feedback`, [#50](https://github.com/nodelogicau/episodes/issues/50)); adopted in #32 |
| 24 | `episode_list` takes `after`, which the set does not list | settled upstream (`settle-tool-set-feedback`, [#51](https://github.com/nodelogicau/episodes/issues/51)); adopted in #39 |
| 25 | Whether a reader may use `defaults.zone` for a date-alone bound | settled upstream (`declare-episodes-0-1`, [#52](https://github.com/nodelogicau/episodes/issues/52)); followed since v0.3.0 (#27) |

---

## 1. `(container, ordinal)` uniqueness and assignment

**What the draft says.** `ordinal` is a position within `container`, from 1,
"required when `container` is present and order is meaningful". The Status
section asks whether `(container, ordinal)` should be unique, and names "a
replayed turn taking an `ordinal` already used" as a duplicate.

**What we decided.** A write that repeats a pair is refused with exit 2 and
error code `duplicate`, naming the episode that holds it. `conversation turn`
assigns one more than the highest existing ordinal, under the workspace lock.
`validate` reports a repeated pair as a warning (`ordinal_repeated`), not an
error, because two branches can each assign the same next ordinal and merge
without a conflict.

**Proposal.** A writer MUST NOT write a `(container, ordinal)` pair an episode
in the workspace already holds. A validator SHOULD warn on a repeated pair
and MUST NOT reject either episode.

## 2. A `container` that does not resolve

**What the draft says.** An unresolved *link* is reported and does not make
the episode invalid. Nothing is said of an unresolved `container`, or of a
container recorded after its child.

**What we decided.** On write, `--container` must name an existing episode
minted before the new one (exit 3 if missing, exit 2 if later). In
`validate`, a container that does not resolve is a warning
(`container_unresolved`), and one whose id is not earlier is a warning
(`container_later`).

**Proposal.** Treat an unresolved container as an unresolved link is
treated: reported, never invalid. Add that a container is recorded before
its children, so its id sorts first.

## 3. A childless container is read as a self-attested act

**What the draft says.** A validator treats as a self-attested act every
`mode: none` episode that no episode names as its container. Writers SHOULD
write a container together with its first child.

**What we decided.** `conversation start` writes the container and its first
turn under one lock, container first. A crash between the two renames, or a
partial copy, leaves a childless container, which the recognition rule reads
as an act and holds to the act rules. We follow the draft: `validate` applies
the act rules to it, and for `kind: conversation` or `thread` adds an info
finding, `container_without_children`, naming the remedy (`conversation turn
<id>` appends a child, which makes it a container again and changes no
existing file).

**Proposal.** Recognise a self-attested act by shape *and* by the absence of
a container-only `kind` (`conversation`, `thread`), or add a marker field to
containers. Either removes the ambiguity rather than leaving each
implementation to report it.

## 4. A tolerance for "nothing is recorded before it happens"

**What the draft says.** A writer MUST NOT record an episode whose
`occurred.start` or `occurred.end` is later than its `timestamp`. A validator
warns, rather than fails, because clocks disagree by minutes.

**What we decided.** No tolerance on write: the refusal (exit 2) names the
difference ("by 85 minutes"). A harness given a mail `Date` a few seconds
ahead of its own clock must wait and retry, or record the time as inferred.

**Proposal.** State a tolerance a writer may apply to a time a source
*states* (for example two minutes), so that writers agree on what is
refused, and keep the validator's warning for anything beyond it.

## 5. What a writer does on a second `(standpoint, media_type, uid)`

**What the draft says.** A validator MAY report reference episodes sharing
`standpoint`, `media_type` and `uid` as possible duplicates. What a writer
should do on finding one is listed as open.

**What we decided.** `record ref` with a `uid` looks for existing reference
episodes with the same `standpoint`, `media_type` and `uid` and refuses with
exit 2 code `duplicate`, listing them, unless given `--allow-duplicate` (for
a distinct occurrence that shares a `UID`, such as one instance of a
recurring event). Different standpoints never count.

**Proposal.** A writer SHOULD NOT record a second reference episode with the
same `standpoint`, `media_type` and `uid` without an explicit override, and
SHOULD cite the existing one instead.

## 6. Which bytes `hash` covers, per media type

**What the draft says.** `hash` is taken "over the content as fetched", CRLF
normalised to LF and nothing else changed.

**What we decided.** The harness chooses the bytes and passes them with
`--hash-file`; the binary normalises CRLF and hashes.

**Proposal.** Name the bytes per media type, at least for `message/rfc822`
(the raw message as the mailbox returns it) and `text/calendar` (the
VCALENDAR object containing the event). Otherwise two harnesses recording one
email write two different hashes, and `source_status` cannot be compared
across them.

## 7. A harness recording a self-attested act should name the attesting turn

**What the draft says.** A writer MUST record an act only on explicit
attestation, "a rule for writers" that no validator can check. When the
attestation is an episode in the workspace the act names it with `via`; a
dedicated control with no conversation has no `via`.

**What we decided.** v0.1.0 required `--via` whenever the resolved source
carried `harness`. That was wrong (episodes-cli#4): a harness can come from
`EPISODES_HARNESS` or `defaults.source.harness` when a person logs their own
act, and a dedicated control built as a connector has no turn to cite,
although the draft lets it omit `via`. We now follow the review on
[nodelogicau/episodes#25](https://github.com/nodelogicau/episodes/issues/25#issuecomment-6868142537):
the rule depends on how the act was attested. `act` takes `--via <episode>`
(the attestation is that episode) or `--control` (a dedicated control, so no
episode holds it). With a harness and neither, it is refused. With no harness,
neither is required. `--control` is the caller's statement and cannot be
checked, and nothing about it is written to the file.

**Proposal.** As in the #25 review: when the attestation was made in an
episode the writer recorded, which includes every attestation made in
conversation, a self-attested act MUST link `via` that episode. Decide it
together with #21 (an explicit act marker would let `--via` and `--control`
be recorded) and #34.

## 8. The validator needs a registry snapshot

**What the draft says.** A `rel` that is neither registered in the IANA Link
Relations registry nor an absolute URI is invalid, while a reader MUST NOT
reject an episode for a `rel` it does not know.

**What we decided.** We embed a dated snapshot of the registry (reported by
`version --json` as `link_relations`), refuse an unknown lowercase rel on
write, and report one as an error in `validate`. `show`, `list` and `thread`
display the episode whatever its rels.

**Proposal.** Every validator must otherwise carry the registry and agree on
its date, and a relation registered after a validator's snapshot is invalid
to it and valid to a newer one. Make an unregistered lowercase rel a
validator warning, not invalid.

## 9. Where a writer learns the zone

**What the draft says.** "The zone is written whenever it is known, and
never guessed."

**What we decided.** When a verb supplies `occurred` itself, it writes a
zone only when one is configured: `--zone`, then `EPISODES_ZONE`, then
`defaults.zone` in `episodes.yaml` (an implementation key the draft's
"unknown keys are ignored" admits). It never takes the host's zone. With a
zone configured the offset is the zone's at that instant; without one it is
the process's local offset and no suffix is written.

**Proposal.** Define `defaults.zone` in `episodes.yaml`, so a configured zone
is portable between implementations.

## 10. Elective suffixes on input

**What the draft says.** Writers MUST NOT write any suffix but the zone;
readers MUST ignore an elective suffix they do not implement.

**What we decided.** A writer given one (`--occurred
"…[u-ca=gregory]"`) refuses with exit 2 rather than strip it, since a
writer never silently changes what it was given.

**Proposal.** Say whether a writer given an elective suffix strips it or
refuses.

## 11. Redacting a field the episode never carried

**What the draft says.** "Every path listed in `fields` is absent from the
file."

**What we decided.** `redact` refuses a path the episode does not carry and
that no earlier block already lists, so `fields` never claims a removal that
did not happen. Listing an already-redacted path again is accepted.

**Proposal.** Say whether `fields` may list a path the episode never
carried.

## 12. Rebuilding when a sealed segment's count is wrong

**What the draft says.** "A segment never changes once written" and "the
index MUST be fully reconstructible" from the files. A late merge fails
validation, naming the files.

**What we decided.** `index` rebuilds the root and writes any missing
segment, but never rewrites an existing one. A sealed month whose directory
count differs from its segment is reported with the files and the remedy
(re-mint the branch's episodes before merging), the root keeps the segment's
own count so the mismatch stays visible, and the command exits 4.

**Proposal.** State that a rebuild fails on a late merge and names the
files, rather than rewriting the segment.

## 13. A withdrawn turn in a conversation

**What the draft says.** Redacting `content.text` withdraws an inline
episode: "it carries no record, so it is out of recall".

**What we decided.** `list` leaves a withdrawn episode out unless given
`--include-withdrawn`. `thread` keeps its position as a placeholder line with
no text, so the order of the remaining turns stays readable.

**Proposal.** Say whether a reader may show a withdrawn turn's place in its
container.

**Outcome.** Upstream defined *out of recall*. A reader must not return a
withdrawn episode as content in answer to recall, but may show it as a
placeholder at its position, using only the fields that cannot be redacted
(`id`, `kind`, `occurred`, `container`, `ordinal`, `standpoint`,
`timestamp`), and leaves out a `label` that was kept. `thread` already did.
`list --include-withdrawn` showed a kept label, and with `--ndjson` the
whole remaining record; since #45 it shows only the placeholder.

## 14. What immutability can be checked

**What the draft says.** Any change to an existing file other than
`source_status` and `redacted` is non-conformant, in an open month and a
sealed one alike.

**What we decided.** `validate` reports a file whose indexed fields disagree
with its index entry as `revised`. In a sealed month that is durable
evidence, because a segment never changes. In an open month, running `index`
rewrites the root and removes the evidence, and unindexed fields
(`content.text`, `label`, `links`) are protected only by version control
anywhere. The README says so.

**Proposal.** An informative note: only indexed fields in sealed months are
verifiable without the store's history.

## 15. A sealed month with no files

**What the draft says.** "Each sealed month … has a segment."

**What we decided.** No segment is written for a month nothing was minted
in: when the first January id seals October and November, segments are
written for those two and none for an empty December.

**Proposal.** Say so, so that two implementations list the same `segments`.

## 16. A container's standpoint

**What the draft says.** "Every episode is someone's." A `mode: none`
conversation container records nobody's act or utterance.

**What we decided.** A container's standpoint defaults to the resolved
`source.author`, overridable with `--container-standpoint`. The draft
already says a container is valid whatever its standpoint.

**Proposal.** Say whose a container is, or that its standpoint is the
person whose conversation it is.

## 17. The `EPISODE` example's `participants` are not sorted

**What the draft says.** `participants` is "sorted", and canonical order is
what makes two implementations' files byte-identical. The `EPISODE` example
lists `https://github.com/benfortuna` before `https://claude.ai`.

**What we decided.** We sort by code point, so our encoding of the example
lists `https://claude.ai` first and does not round-trip the README byte for
byte. Our golden test uses the sorted form.

**Proposal.** Sort the example, and say what "sorted" sorts by (we use
Unicode code point order of the reference string).

## 18. `english` is well-formed under the BCP 47 ABNF

**What the draft says.** A validator rejects a tag that is not well-formed,
and MUST NOT reject one for a subtag missing from the registry. The
upstream scenario "An ill-formed tag" expects `english` to be rejected.

**What we decided.** Under RFC 5646's ABNF, `english` is well-formed: a
primary language subtag may be five to eight letters (reserved for
registration). To satisfy the scenario without a registry, we also reject a
primary subtag of four or more letters, which no language has. That is the
one place the check goes beyond the grammar.

**Proposal.** Either use an example that is ill-formed under the ABNF (such
as `en_AU` or `en-`), or state that a primary subtag longer than three
letters is rejected.

**Outcome.** Upstream took the first option. A well-formed tag is one that
matches the §2.1 grammar, and a validator may warn on a subtag missing from
the registry but must not reject it. The extra rejection is gone. `english`
is valid with a `language_unregistered` warning (#7).

## 19. The set is drawn from v0.2.0, but `episode_list` and `episode_query` take `tz`

**What the draft says.** The Reference Tool Set "is drawn from the verbs of
episodes-cli v0.2.0", and lists `tz?` among the parameters of
`episode_list` and `episode_query`.

**What we decided.** v0.2.0's `list` and `query` have no `--tz`. It came
with change `filter-dates-in-zone` (#27), unreleased at the time of writing:
a `--since` or `--until` given as a date alone is a day in the reader's
zone, which is `--tz`, then `EPISODES_ZONE`, then `defaults.zone`, then
UTC. The server exposes that meaning, so it ships in the release after
v0.2.0.

**Proposal.** Name the version the set is drawn from as the one that
exposes it (v0.3.0), and say what `tz` means on the recall tools: the zone
a date-alone bound is reckoned in, and that a date-time bound is unaffected.

## 20. An `author` passed to a tool: refuse it or write the bound author

**What the draft says.** "A call that passes an author is refused, or the
bound author is written and the result says so."

**What we decided.** Refused. No tool's input schema has `author`,
`harness` or `now`, and every schema forbids properties it doesn't list, so
a call passing one is rejected before it reaches the verb, and nothing is
written. A result that silently differs from what the caller asked for is
easy to miss; a refusal isn't.

**Proposal.** Keep both options if other implementations need the second,
but say that a refusal happens before anything is written.

**Outcome.** Narrower than proposed. Upstream removed the option to write
the bound author: a tool call that passes an author, a harness or a time is
refused before anything is written. We already refuse, so nothing changed.

## 21. What a relative `hash_file` or `content_file` is relative to

**What the draft says.** `hash_file` and `content_file` "are paths the
implementation reads". Nothing says what a relative path is relative to.

**What we decided.** The workspace root. A server's working directory is
wherever its client launched it, which a model can't see. The workspace
root is reported by `workspace_status`. An absolute path is used as given.

**Proposal.** Say that a relative path is resolved against the workspace
root, or that the tools take absolute paths only.

## 22. Whether an invalid workspace's `validate` report is a tool error

**What the draft says.** "A tool's result is the same as the
implementation's non-interactive output for the operation, and every
refusal the operation makes, the tool makes."

**What we decided.** `validate` on a workspace with errors exits 4 and
prints its report, with no error envelope. The tool returns that report as
an ordinary result, with `valid: false`, not as a tool error. A check that
finds problems has done its job; it hasn't refused anything.

**Proposal.** Say that `validate`'s report is its result whatever it finds.

## 23. The client's name as the harness

**What the draft says.** "The author and the harness come from the
implementation's configuration when it starts."

**What we decided.** When neither `--harness`, `EPISODES_HARNESS` nor
`defaults.source.harness` is set, the server records the connected client's
name, from MCP's `initialize`, as `source.harness`. It isn't configuration,
but it's fixed for the session and no tool can change it, and an episode
with no harness says less about how it was recorded. intentions-cli and
particulars-cli do the same.

**Proposal.** Allow the harness to come from the session's own
identification as well as from configuration, as long as no call can set
it.

## 24. `episode_list` takes `after`, which the set does not list

**What the draft says.** The Reference Tool Set lists `episode_list`'s
parameters, and has no way to resume a listing from a position.

**What we decided.** `list --after <id>`, and `after` on `episode_list`,
list only the episodes whose id sorts after a canonical id, in id order. Ids
are UUIDv7s minted under the workspace lock, so for one writer that is
recording order. A watcher keeping only the last id it saw can then process
every new episode once, including one recorded late with an earlier
occurred time, which a cursor on occurred time would miss. The cursor must
be canonical; ids with no minting instant are never listed with it, because
they have no place in that order. The executive's background loops need it
over the remote transport.

**Proposal.** List `after?` on `episode_list`: an id after which, in the
order ids were minted, episodes are listed, ordered by id. Say that the
order holds for one clock, and that a reader resuming from it should
re-read an overlap when several writers share a workspace.

## 25. Whether a reader may use `defaults.zone` for a date-alone bound

**What the draft says.** "`defaults.zone` is optional and holds one IANA
time zone name. Like every default it is read by writers only." On the
recall tools, a date-alone `since` or `until` without `tz` is reckoned "in
a zone the implementation chooses, and in UTC when it has none".

**What we decided.** `list` and `query` reckon a date-alone bound in
`--tz`, then `EPISODES_ZONE`, then the workspace's `defaults.zone`, then
UTC (change `filter-dates-in-zone`). So a reader consults a default the
text reserves for writers. It is the workspace's best statement of where
its person is, which is what someone asking about "yesterday" means.

**Proposal.** Say that a reader MAY use `defaults.zone` as the zone of a
date-alone bound. If upstream keeps defaults for writers only, we stop
consulting it when reading, and fall back from `EPISODES_ZONE` to UTC.
Raised as [#52](https://github.com/nodelogicau/episodes/issues/52).

**Outcome.** As proposed, with the rule restated as its purpose
(nodelogicau/episodes@ed45da0, format v0.1). No reader applies
`defaults.zone`, or any other default, to a value in a file, so every file
stays interpretable on its own. An informative note on the recall tools says
an implementation MAY reckon a date-alone bound in `defaults.zone` when the
call gives no `tz` and its own configuration names no zone: that interprets
the query, not any file. Our order (`--tz`, `EPISODES_ZONE`,
`defaults.zone`, UTC) is the one upstream describes, so nothing changed.

## 26. Whether a note of a future arrangement should be refused

**What the draft says.** "Nothing is recorded before it happens": a writer
MUST NOT record an episode whose `occurred.start` or `occurred.end` is later
than its recording instant. A note is its writer's account, and a calendar
episode "records an arrangement".

**What we found.** In episodes-bench (2026-12-04, Haiku 5.5), a person asked
to "log my dentist appointment tomorrow at nine". In 8 of 9 runs, the agent's
first write was refused as later than now. It then wrote a note with
`occurred` set to now and the appointment in its text. That note conforms to
the format: it records, at the moment it was written, a statement about the
future. It is still the record the rule exists to prevent, a meeting that
stays recorded after it is cancelled.

**What we decided.** We considered asking the format to forbid a note whose
content is only a future arrangement, and declined. A calendar episode
legitimately records an arrangement for later, and a format rule that tells
the two apart would have to interpret the note's text, which the format
never does. The remedy belongs to the implementation (change
`add-episodes-skill`):
- the refusal now says "record it once it has happened, and don't record a
  note of it now in its place";
- the embedded skill tells an agent not to reword a refused write until it
  passes.

**Proposal.** None. Recorded so the question is not raised again.
