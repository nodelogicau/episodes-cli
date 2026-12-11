// Package skills embeds the agent-facing skill set so the binary can show and
// install it for several harnesses. (Copied from intentions-cli, whose set
// has two skills; episodes has one, and a shared module is deferred.) Each skills/<name>/SKILL.md is the
// canonical copy of one skill; every variant shares its body and differs only
// in the wrapper (SKILL.md frontmatter, Cursor .mdc frontmatter, or an
// AGENTS.md section). The binary stamps its own version into each at render
// time.
package skills

import (
	"bytes"
	"embed"
	"errors"
	"regexp"
	"strings"
)

//go:embed episodes/SKILL.md
var files embed.FS

// CoreName is the skill shown and installed when none is named.
const CoreName = "episodes"

// order is the set, core first. A new skill joins by adding its directory to
// the embed line above and its name here.
var order = []string{CoreName}

// sectionTitles head each skill inside the AGENTS.md section; the first is
// the section's own heading.
var sectionTitles = map[string]string{
	CoreName: "## episodes — recording what happened",
}

// Skill is one embedded skill.
type Skill struct {
	Name string
	raw  []byte
}

var set = func() []*Skill {
	out := make([]*Skill, len(order))
	for i, n := range order {
		data, err := files.ReadFile(n + "/SKILL.md")
		if err != nil {
			panic(err)
		}
		out[i] = &Skill{Name: n, raw: data}
	}
	return out
}()

// Set returns every embedded skill, core first.
func Set() []*Skill { return set }

// Names returns the set's names in order.
func Names() []string { return append([]string(nil), order...) }

// ByName returns the named skill.
func ByName(name string) (*Skill, bool) {
	for _, s := range set {
		if s.Name == name {
			return s, true
		}
	}
	return nil, false
}

// Core returns the episodes skill.
func Core() *Skill { return set[0] }

var (
	versionLine = regexp.MustCompile(`(?m)^(\s+version: ).*$`)
	descLine    = regexp.MustCompile(`(?m)^description: (.*)$`)
	nameLine    = regexp.MustCompile(`(?m)^name: (.*)$`)
	// markerLine matches the single-line ownership marker of SKILL.md and
	// .mdc variants, whatever preset hint it carries.
	markerLine = regexp.MustCompile(`(?m)^<!-- installed by episodes [^;\n]*; regenerate with: episodes skill install[^>\n]*-->\n?`)
	// sectionStart / sectionEnd bound the region owned inside AGENTS.md.
	sectionStart = regexp.MustCompile(`(?m)^<!-- episodes:skill:start — installed by episodes [^;\n]*; regenerate with: episodes skill install --harness agents-md -->\n`)
	sectionEnd   = regexp.MustCompile(`(?m)^<!-- episodes:skill:end -->\n?`)
	headingLine  = regexp.MustCompile(`^(#{1,5}) `)
)

// ErrBrokenSection is returned when a start marker has no matching end marker.
var ErrBrokenSection = errors.New("AGENTS.md has an episodes start marker but no end marker; fix or remove it by hand")

// Raw returns the embedded skill as committed, with line endings normalised
// to LF (a Windows checkout with autocrlf would otherwise embed CRLF).
func (s *Skill) Raw() []byte { return normalise(s.raw) }

func normalise(data []byte) []byte {
	return bytes.ReplaceAll(append([]byte(nil), data...), []byte("\r\n"), []byte("\n"))
}

// NormaliseVersion strips a leading "v" and maps empty to "dev".
func NormaliseVersion(v string) string {
	v = strings.TrimPrefix(strings.TrimSpace(v), "v")
	if v == "" {
		return "dev"
	}
	return v
}

// Marker is the ownership line written after the frontmatter of a SKILL.md.
func Marker(version string) string { return markerFor(version, "") }

func markerFor(version, hint string) string {
	return "<!-- installed by episodes " + NormaliseVersion(version) + "; regenerate with: episodes skill install" + hint + " -->"
}

// SectionStart is the opening marker of the AGENTS.md section.
func SectionStart(version string) string {
	return "<!-- episodes:skill:start — installed by episodes " + NormaliseVersion(version) + "; regenerate with: episodes skill install --harness agents-md -->"
}

// SectionEnd is the closing marker of the AGENTS.md section.
const SectionEnd = "<!-- episodes:skill:end -->"

// Body returns the skill without its frontmatter or any marker.
func (s *Skill) Body() []byte {
	_, body, ok := splitFrontmatter(markerLine.ReplaceAll(s.Raw(), nil))
	if !ok {
		return s.Raw()
	}
	return body
}

// Description returns the frontmatter description, verbatim.
func (s *Skill) Description() string { return frontmatterField(s.Raw(), descLine) }

// FrontmatterName returns the frontmatter name, verbatim.
func (s *Skill) FrontmatterName() string { return frontmatterField(s.Raw(), nameLine) }

func frontmatterField(data []byte, re *regexp.Regexp) string {
	head, _, ok := splitFrontmatter(data)
	if !ok {
		return ""
	}
	m := re.FindSubmatch(head)
	if m == nil {
		return ""
	}
	return strings.TrimSpace(string(m[1]))
}

// Render returns the SKILL.md variant: metadata.version stamped and the
// marker inserted immediately after the frontmatter's closing ---.
func (s *Skill) Render(version string) []byte {
	v := NormaliseVersion(version)
	out := markerLine.ReplaceAll(s.Raw(), nil)
	head, body, ok := splitFrontmatter(out)
	if !ok {
		return out
	}
	head = versionLine.ReplaceAll(head, []byte(`${1}"`+v+`"`))
	var b bytes.Buffer
	b.Write(head)
	b.WriteString(Marker(v))
	b.WriteByte('\n')
	b.Write(body)
	return b.Bytes()
}

// RenderCursorRule returns the Cursor .mdc variant: description +
// alwaysApply frontmatter, the marker (naming the preset), then the body.
func (s *Skill) RenderCursorRule(version string) []byte {
	var b bytes.Buffer
	b.WriteString("---\ndescription: " + quoteYAML(s.Description()) + "\nalwaysApply: false\n---\n")
	b.WriteString(markerFor(version, " --harness cursor"))
	b.WriteByte('\n')
	b.Write(s.Body())
	return b.Bytes()
}

// RenderAgentsSection returns the region installed into AGENTS.md: start
// marker, then each skill of the set under its heading — the core's body
// demoted one level, every later skill's two, so it nests beneath the core —
// and the end marker. AGENTS.md has no progressive disclosure, so the whole
// set travels in the one section.
func RenderAgentsSection(version string) []byte { return renderAgentsSection(version, set) }

func renderAgentsSection(version string, skills []*Skill) []byte {
	var b bytes.Buffer
	b.WriteString(SectionStart(version))
	b.WriteByte('\n')
	for i, s := range skills {
		if i > 0 {
			if !bytes.HasSuffix(b.Bytes(), []byte("\n")) {
				b.WriteByte('\n')
			}
			b.WriteByte('\n')
		}
		b.WriteString(sectionTitles[s.Name] + "\n\n")
		levels := 1
		if i > 0 {
			levels = 2
		}
		b.Write(demoteHeadings(s.Body(), levels))
	}
	if !bytes.HasSuffix(b.Bytes(), []byte("\n")) {
		b.WriteByte('\n')
	}
	b.WriteString("\n" + SectionEnd + "\n")
	return b.Bytes()
}

// demoteHeadings adds levels to every Markdown heading outside fenced code.
func demoteHeadings(body []byte, levels int) []byte {
	lines := strings.Split(string(body), "\n")
	inFence := false
	prefix := strings.Repeat("#", levels)
	for i, l := range lines {
		trimmed := strings.TrimLeft(l, " ")
		if strings.HasPrefix(trimmed, "```") || strings.HasPrefix(trimmed, "~~~") {
			inFence = !inFence
			continue
		}
		if !inFence && headingLine.MatchString(l) {
			lines[i] = prefix + l
		}
	}
	return []byte(strings.Join(lines, "\n"))
}

func quoteYAML(s string) string {
	return `"` + strings.ReplaceAll(strings.ReplaceAll(s, `\`, `\\`), `"`, `\"`) + `"`
}

// splitFrontmatter splits "---\n...\n---\n" from the rest. head includes the
// closing delimiter line.
func splitFrontmatter(data []byte) (head, body []byte, ok bool) {
	if !bytes.HasPrefix(data, []byte("---\n")) {
		return nil, data, false
	}
	idx := bytes.Index(data[4:], []byte("\n---\n"))
	if idx < 0 {
		return nil, data, false
	}
	end := 4 + idx + len("\n---\n")
	return data[:end], data[end:], true
}

// HasMarker reports whether data was written by `skill install` (a SKILL.md
// or .mdc marker line, or an AGENTS.md section start).
func HasMarker(data []byte) bool {
	d := normalise(data)
	return markerLine.Match(d) || sectionStart.Match(d)
}

// FindSection locates the owned region in an AGENTS.md-style file. ok is
// false when there is no start marker; broken is true when a start marker
// has no end marker.
func FindSection(data []byte) (start, end int, ok, broken bool) {
	loc := sectionStart.FindIndex(data)
	if loc == nil {
		return 0, 0, false, false
	}
	rel := sectionEnd.FindIndex(data[loc[0]:])
	if rel == nil {
		return loc[0], 0, true, true
	}
	return loc[0], loc[0] + rel[1], true, false
}

// SpliceSection returns data with section installed: created when data is
// empty, appended after a blank line when no markers exist, or replacing
// exactly the bounded region. Bytes outside the region are untouched.
func SpliceSection(data, section []byte) ([]byte, error) {
	data = normalise(data)
	start, end, ok, broken := FindSection(data)
	switch {
	case broken:
		return nil, ErrBrokenSection
	case !ok:
		if len(bytes.TrimSpace(data)) == 0 {
			return append([]byte(nil), section...), nil
		}
		var b bytes.Buffer
		b.Write(data)
		if !bytes.HasSuffix(data, []byte("\n")) {
			b.WriteByte('\n')
		}
		if !bytes.HasSuffix(b.Bytes(), []byte("\n\n")) {
			b.WriteByte('\n')
		}
		b.Write(section)
		return b.Bytes(), nil
	default:
		var b bytes.Buffer
		b.Write(data[:start])
		b.Write(section)
		b.Write(data[end:])
		return b.Bytes(), nil
	}
}

// Mask replaces the stamped frontmatter version with a placeholder and drops
// marker lines (or stamps them with X for section markers), so renders from
// different binaries — and the committed file itself — compare equal.
// Ownership is checked separately via HasMarker.
func Mask(data []byte) []byte {
	out := versionLine.ReplaceAll(normalise(data), []byte(`${1}"X"`))
	out = markerLine.ReplaceAll(out, nil)
	return sectionStart.ReplaceAll(out, []byte(SectionStart("X")+"\n"))
}

// BodyEqual reports whether a and b are the same skill apart from version.
func BodyEqual(a, b []byte) bool { return bytes.Equal(Mask(a), Mask(b)) }
