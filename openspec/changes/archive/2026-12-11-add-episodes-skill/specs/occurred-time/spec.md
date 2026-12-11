## MODIFIED Requirements

### Requirement: Nothing is recorded before it happens
A writer SHALL refuse an episode whose `occurred.start` or `occurred.end` is later than its `timestamp`, comparing a date-time as an instant, and a date alone with the recording instant's date reckoned in `tz` when present and otherwise in UTC allowing one day. Where `occurred.basis` is `stated`, a date-time MAY be up to five minutes later than `timestamp`, and SHALL be recorded as the source stated it, not clamped. This allowance SHALL NOT apply to `recorded` or `inferred` times, and SHALL NOT add to the one day allowed for a date alone. `validate` SHALL warn (`occurred_after_recording`) only beyond the allowance that applies.

When a write is refused because `occurred.start` is later than `timestamp`, the message SHALL also say to record the episode once it has happened, and SHALL say not to record a note of it now in its place. The exit code SHALL remain 2 and the error code `occurred_after_recording`. The message `validate` gives for a file already written SHALL NOT carry this advice.

#### Scenario: Ninety minutes logged at the start
- **WHEN** at 09:05 an act is recorded with start 09:00 and end 10:30 the same day
- **THEN** the write is refused with exit 2 and the message gives the 85-minute difference

#### Scenario: Open-ended recording
- **WHEN** at 09:05 an act is recorded with start 09:00 and no end
- **THEN** the write succeeds

#### Scenario: Mail dated thirty seconds ahead
- **WHEN** at 03:23:30Z `record ref` is given a mail whose `Date` header is 03:24:00Z, with `--basis stated`
- **THEN** the write succeeds, `start` is written as stated, and `validate` reports no `occurred_after_recording`

#### Scenario: Beyond the allowance
- **WHEN** a stated date-time is five minutes and one second later than `timestamp`
- **THEN** the write is refused with exit 2, and `validate` warns on such a file

#### Scenario: No allowance for a recorded time
- **WHEN** a `recorded` date-time is thirty seconds later than `timestamp`
- **THEN** the write is refused with exit 2

#### Scenario: A future start says what to do
- **WHEN** an inline note is recorded with `occurred.start` tomorrow at 09:00
- **THEN** the write is refused with exit 2 and error code `occurred_after_recording`
- **AND** the message says to record it once it has happened
- **AND** the message says not to record a note of it now in its place

#### Scenario: Validate keeps its warning
- **WHEN** `validate` reads a file whose `occurred.start` is later than its `timestamp`
- **THEN** it warns `occurred_after_recording`, without the advice the write refusal gives
