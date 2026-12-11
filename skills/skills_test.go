package skills

import (
	"bytes"
	"strings"
	"testing"
)

func TestRenderStampsVersionAndMarker(t *testing.T) {
	out := string(Core().Render("v0.2.1"))
	if !strings.Contains(out, "\n  version: \"0.2.1\"\n") {
		t.Errorf("version not stamped:\n%s", out[:400])
	}
	head, body, ok := splitFrontmatter([]byte(out))
	if !ok {
		t.Fatal("frontmatter not found")
	}
	if !strings.HasPrefix(string(body), Marker("0.2.1")+"\n") {
		t.Errorf("marker not first body line: %q", string(body[:120]))
	}
	if !strings.Contains(string(head), "name: episodes") {
		t.Error("frontmatter lost")
	}
	if !HasMarker([]byte(out)) || HasMarker(Core().Raw()) {
		t.Error("HasMarker wrong")
	}
	if NormaliseVersion("") != "dev" || NormaliseVersion("v1.2.3") != "1.2.3" {
		t.Error("NormaliseVersion")
	}
}

func TestBodyEqualMasksVersions(t *testing.T) {
	a, b := Core().Render("0.2.1"), Core().Render("0.3.0-5-gabc")
	if bytes.Equal(a, b) {
		t.Fatal("renders should differ by version")
	}
	if !BodyEqual(a, b) {
		t.Error("BodyEqual should ignore version")
	}
	if !BodyEqual(a, Core().Raw()) {
		t.Error("rendered body must equal the committed file apart from version/marker")
	}
	changed := bytes.Replace(b, []byte("## The loop"), []byte("## The loop!"), 1)
	if BodyEqual(a, changed) {
		t.Error("real body change must be detected")
	}
}

func TestRenderIdempotent(t *testing.T) {
	once := Core().Render("1.0.0")
	// Rendering output that already has a marker must not double it.
	twice := (&Skill{Name: CoreName, raw: once}).Render("1.0.0")
	if !bytes.Equal(once, twice) {
		t.Errorf("not idempotent:\n%s\n---\n%s", once[:300], twice[:300])
	}
}

func TestCRLFInputIsNormalised(t *testing.T) {
	crlf := bytes.ReplaceAll(Core().Render("1.0.0"), []byte("\n"), []byte("\r\n"))
	if !HasMarker(crlf) {
		t.Error("HasMarker should tolerate CRLF")
	}
	if !BodyEqual(crlf, Core().Render("2.0.0")) {
		t.Error("BodyEqual should tolerate CRLF")
	}
	out := (&Skill{Name: CoreName, raw: crlf}).Render("3.0.0")
	if bytes.Contains(out, []byte("\r")) || !bytes.Contains(out, []byte("version: \"3.0.0\"")) {
		t.Errorf("CRLF embed should render as LF with stamp:\n%s", out[:200])
	}
}

func TestCursorRule(t *testing.T) {
	out := string(Core().RenderCursorRule("1.2.3"))
	want := "---\ndescription: \"" + Core().Description() + "\"\nalwaysApply: false\n---\n<!-- installed by episodes 1.2.3; regenerate with: episodes skill install --harness cursor -->\n\nYou keep a person's record of what happened"
	if !strings.HasPrefix(out, want) {
		t.Errorf("cursor rule shape:\n%s", out[:300])
	}
	if Core().Description() == "" || strings.Contains(Core().Description(), "\n") {
		t.Errorf("description: %q", Core().Description())
	}
	if !HasMarker([]byte(out)) || !BodyEqual([]byte(out), Core().RenderCursorRule("9.9.9")) {
		t.Error("marker/mask for cursor variant")
	}
	if strings.Contains(out, "name: episodes") {
		t.Error("skill frontmatter leaked into cursor rule")
	}
}

func TestAgentsSectionAndSplice(t *testing.T) {
	sec := RenderAgentsSection("1.0.0")
	s := string(sec)
	if !strings.HasPrefix(s, SectionStart("1.0.0")+"\n## episodes — recording what happened\n") || !strings.HasSuffix(s, "\n"+SectionEnd+"\n") {
		t.Fatalf("section shape:\n%s ... %s", s[:200], s[len(s)-80:])
	}
	if !strings.Contains(s, "\n### The loop\n") || strings.Contains(s, "\n## The loop\n") {
		t.Error("headings not demoted")
	}
	// A '#' inside the fenced diagram must not be touched.
	if !strings.Contains(s, "workspace_status                  # which workspace, whose defaults") {
		t.Error("fenced content altered")
	}
	// Create.
	out, err := SpliceSection(nil, sec)
	if err != nil || string(out) != s {
		t.Errorf("create: %v", err)
	}
	// Append after user content.
	user := "# My project\n\nBuild with make.\n"
	out, err = SpliceSection([]byte(user), sec)
	if err != nil || !strings.HasPrefix(string(out), user+"\n"+SectionStart("1.0.0")) {
		t.Errorf("append:\n%s", out)
	}
	// Replace in place, surroundings byte-identical.
	above, below := "# Above\n\nkeep me\n\n", "\n# Below\n\nand me\n"
	file := above + string(RenderAgentsSection("0.1.0")) + below
	out, err = SpliceSection([]byte(file), RenderAgentsSection("2.0.0"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(string(out), above) || !strings.HasSuffix(string(out), below) || !strings.Contains(string(out), "installed by episodes 2.0.0") || strings.Contains(string(out), "0.1.0") {
		t.Errorf("replace:\n%s", out)
	}
	start, end, ok, broken := FindSection(out)
	if !ok || broken || string(out[start:end]) != string(RenderAgentsSection("2.0.0")) {
		t.Error("FindSection bounds")
	}
	if !BodyEqual(out[start:end], sec) {
		t.Error("sections from different versions should be body-equal")
	}
	// Broken markers.
	brokenFile := above + SectionStart("1.0.0") + "\nhalf\n"
	if _, err := SpliceSection([]byte(brokenFile), sec); err == nil {
		t.Error("broken section should be refused")
	}
	if _, _, _, b := FindSection([]byte(brokenFile)); !b {
		t.Error("FindSection should flag broken")
	}
}

func TestSetShape(t *testing.T) {
	if got := strings.Join(Names(), ","); got != "episodes" {
		t.Fatalf("set order: %s", got)
	}
	for _, sk := range Set() {
		if sk.FrontmatterName() != sk.Name {
			t.Errorf("%s: frontmatter name %q differs from its directory", sk.Name, sk.FrontmatterName())
		}
		if sk.Description() == "" || strings.Contains(sk.Description(), "\n") {
			t.Errorf("%s: description %q", sk.Name, sk.Description())
		}
		out := sk.Render("v0.2.1")
		if !strings.Contains(string(out), "\n  version: \"0.2.1\"\n") || !strings.Contains(string(out), "\n---\n"+Marker("0.2.1")+"\n") {
			t.Errorf("%s: version or marker missing", sk.Name)
		}
		if !BodyEqual(out, sk.Raw()) || !BodyEqual(out, sk.Render("9.9.9")) {
			t.Errorf("%s: body must equal the committed file apart from version", sk.Name)
		}
	}
	if _, ok := ByName("nope"); ok {
		t.Error("ByName should miss an unknown skill")
	}
}

// The skill teaches what skill-distribution's content requirements name.
// Each phrase anchors one rule, so a rewrite that drops a rule fails here.
func TestSkillTeaches(t *testing.T) {
	body := string(Core().Body())
	for rule, phrase := range map[string]string{
		"nothing before it happens":      "**Nothing is recorded before it happens.**",
		"no rewording a refusal":         "**Do not reword the write until it passes**",
		"log once it has happened":       "it can be logged once it has happened",
		"plans belong to intentions":     "belongs to intentions",
		"acts only on request":           "**Only on an explicit request.**",
		"via is the asking turn":         "**`via` is the turn that asked.**",
		"open end":                       "**An act still going on has no end.**",
		"only their own acts":            "**Only their own acts.**",
		"asked-for note of the future":   "A note the person asks for may be about\nthe future",
		"notes only when asked":          "Write a note only when the person asks",
		"redact what the request covers": "Redact what the request covers, and nothing more",
		"never the request itself":       "**Never the request itself**",
		"no episode is not evidence":     "**No episode is not evidence.**",
		"judgements are claims":          "a judgement is a claim\n  for particulars",
		"CLI takes --json":               "Always pass `--json`",
		"exit codes":                     "`5` no workspace",
	} {
		if !strings.Contains(body, phrase) {
			t.Errorf("%s: body lacks %q", rule, phrase)
		}
	}
	if n := strings.Count(body, "\n"); n > 300 {
		t.Errorf("skill is %d lines; keep it under 300", n)
	}
}
