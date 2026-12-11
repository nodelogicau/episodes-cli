package cli

import (
	"context"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"testing"

	sdk "github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/nodelogicau/episodes-cli/internal/store"
	skill "github.com/nodelogicau/episodes-cli/skills"
)

// skill-distribution: show, install, presets, ownership and --check.
// Ported from intentions-cli's TestSkillShowAndInstall, for a set of one.
func TestSkillShowAndInstall(t *testing.T) {
	work := t.TempDir()
	cwd, _ := os.Getwd()
	_ = os.Chdir(work)
	defer func() { _ = os.Chdir(cwd) }()
	t.Setenv("HOME", filepath.Join(work, "home"))
	t.Setenv("USERPROFILE", filepath.Join(work, "home")) // os.UserHomeDir on Windows

	js := func(args ...string) (map[string]any, int) {
		t.Helper()
		r := execute(t, "", append(args, "--json")...)
		if r.out == "" {
			return nil, r.code
		}
		return r.json(t), r.code
	}
	errOf := func(args ...string) (string, int) {
		t.Helper()
		r := execute(t, "", append(args, "--json")...)
		return r.err, r.code
	}

	// show needs no workspace and renders the embedded skill.
	show := execute(t, "", "skill", "show")
	if show.code != 0 || !strings.HasPrefix(show.out, "---\n") || !strings.Contains(show.out, "name: episodes") {
		t.Fatalf("show: %d %q", show.code, show.out)
	}
	if sj, _ := js("skill", "show"); sj["content"] != show.out || sj["version"] != "dev" {
		t.Errorf("show json: %v", sj["version"])
	}

	// Fresh install; idempotent reinstall; check.
	target := filepath.Join(work, ".claude", "skills", "episodes", "SKILL.md")
	r, code := js("skill", "install")
	if code != 0 || r["created"] != true || !samePath(r["path"].(string), target) || r["harness"] != "claude" {
		t.Fatalf("install: %d %v", code, r)
	}
	if b, _ := os.ReadFile(target); string(b) != show.out {
		t.Error("installed content differs from show")
	}
	if r, code = js("skill", "install"); code != 0 || r["unchanged"] != true {
		t.Errorf("reinstall: %v", r)
	}
	if r, code = js("skill", "install", "--check"); code != 0 || r["status"] != "ok" {
		t.Errorf("check: %d %v", code, r)
	}

	// A foreign file is protected; --force replaces it; a drifted own file is updated.
	_ = os.WriteFile(target, []byte("# mine\n"), 0o644)
	if msg, code := errOf("skill", "install"); code != 1 || !strings.Contains(msg, "--force") {
		t.Errorf("foreign: %d %s", code, msg)
	}
	if r, code = js("skill", "install", "--check"); code != 4 || r["status"] != "foreign" {
		t.Errorf("check foreign: %d %v", code, r)
	}
	if r, code = js("skill", "install", "--force"); code != 0 || r["updated"] != true {
		t.Errorf("force: %v", r)
	}
	b, _ := os.ReadFile(target)
	_ = os.WriteFile(target, []byte(strings.Replace(string(b), "## The loop", "## The loop!", 1)), 0o644)
	if r, code = js("skill", "install", "--check"); code != 4 || r["status"] != "differs" {
		t.Errorf("check differs: %d %v", code, r)
	}
	if r, code = js("skill", "install"); code != 0 || r["updated"] != true {
		t.Errorf("update own: %v", r)
	}
	_ = os.Remove(target)
	if r, code = js("skill", "install", "--check"); code != 4 || r["status"] != "missing" {
		t.Errorf("check missing: %d %v", code, r)
	}
	js("skill", "install")

	// Presets: copilot, agents (user), cursor, agents-md, several at once, --dir.
	if _, code = js("skill", "install", "--harness", "copilot"); code != 0 {
		t.Error("copilot")
	}
	if b, err := os.ReadFile(filepath.Join(work, ".github", "skills", "episodes", "SKILL.md")); err != nil || string(b) != show.out {
		t.Error("copilot target missing or different from the claude preset's")
	}
	js("skill", "install", "--harness", "agents", "--user")
	if _, err := os.Stat(filepath.Join(work, "home", ".agents", "skills", "episodes", "SKILL.md")); err != nil {
		t.Error("agents user target missing")
	}
	js("skill", "install", "--harness", "cursor")
	c, _ := os.ReadFile(filepath.Join(work, ".cursor", "rules", "episodes.mdc"))
	if !strings.Contains(string(c), "alwaysApply: false") || !strings.Contains(string(c), "regenerate with: episodes skill install --harness cursor -->") {
		t.Errorf("cursor rule shape:\n%s", c)
	}
	_ = os.WriteFile(filepath.Join(work, "AGENTS.md"), []byte("# Project\n\nBuild with make.\n"), 0o644)
	js("skill", "install", "--harness", "agents-md")
	am, _ := os.ReadFile(filepath.Join(work, "AGENTS.md"))
	if !strings.HasPrefix(string(am), "# Project\n\nBuild with make.\n\n<!-- episodes:skill:start") ||
		!strings.Contains(string(am), "\n## episodes — recording what happened\n") ||
		!strings.HasSuffix(string(am), "<!-- episodes:skill:end -->\n") {
		t.Errorf("agents-md splice:\n%s", am)
	}
	if sec := execute(t, "", "skill", "show", "--harness", "agents-md"); !strings.HasPrefix(sec.out, "<!-- episodes:skill:start") || !strings.HasSuffix(sec.out, "<!-- episodes:skill:end -->\n") {
		t.Errorf("show agents-md: %q", sec.out)
	}
	js("skill", "install", "--harness", "agents-md", "--file", "GEMINI.md")
	if _, err := os.Stat(filepath.Join(work, "GEMINI.md")); err != nil {
		t.Error("--file target missing")
	}
	_ = os.WriteFile(filepath.Join(work, "BROKEN.md"), []byte("<!-- episodes:skill:start — installed by episodes dev; regenerate with: episodes skill install --harness agents-md -->\nhalf\n"), 0o644)
	if _, code := errOf("skill", "install", "--harness", "agents-md", "--file", "BROKEN.md"); code != 1 {
		t.Errorf("broken markers: exit %d", code)
	}
	if multi, _ := js("skill", "install", "--harness", "claude", "--harness", "cursor"); len(multi["targets"].([]any)) != 2 {
		t.Errorf("multi targets: %v", multi["targets"])
	}
	js("skill", "install", "--dir", filepath.Join(work, "tmp", "skills"))
	if _, err := os.Stat(filepath.Join(work, "tmp", "skills", "SKILL.md")); err != nil {
		t.Error("dir target missing")
	}

	// Conflicting flags write nothing.
	for _, args := range [][]string{
		{"--user", "--dir", "x"},
		{"--harness", "cursor", "--user"},
		{"--file", "AGENTS.md"},
		{"--harness", "nope"},
		{"--skill", "episodes"},
	} {
		if _, code := errOf(append([]string{"skill", "install"}, args...)...); code != 2 {
			t.Errorf("%v: exit %d", args, code)
		}
	}
	if _, err := os.Stat(filepath.Join(work, "x")); err == nil {
		t.Error("a refused install wrote x")
	}

	// Copilot duplicate warning: .claude and .github already hold the skill.
	w, _ := js("skill", "install", "--harness", "agents")
	if ws, _ := w["warnings"].([]any); len(ws) == 0 {
		t.Error("expected a duplicate-location warning")
	}
}

// samePath compares two paths after resolving symlinks (macOS temp dirs live
// under /private).
func samePath(a, b string) bool {
	ra, _ := filepath.EvalSymlinks(a)
	rb, _ := filepath.EvalSymlinks(b)
	return ra != "" && ra == rb
}

// The skill names tools and maps them to verbs: its "On the command line"
// table names exactly the tools serve --mcp --conversation-tools registers,
// and each verb it names exists.
func TestSkillMappingCoversServer(t *testing.T) {
	body := string(skill.Core().Body())
	i := strings.Index(body, "## On the command line")
	if i < 0 {
		t.Fatal("skill has no On the command line section")
	}
	row := regexp.MustCompile("(?m)^\\| `([a-z_]+)` \\| `episodes ([a-z ]+)` \\|$")
	var mapped []string
	for _, m := range row.FindAllStringSubmatch(body[i:], -1) {
		mapped = append(mapped, m[1])
		if r := execute(t, "", append(strings.Fields(m[2]), "--help")...); r.code != 0 {
			t.Errorf("%s: verb %q does not exist", m[1], m[2])
		}
	}
	sort.Strings(mapped)
	served := newEnv(t).serve("test-client", true).tools()
	if strings.Join(mapped, ",") != strings.Join(served, ",") {
		t.Errorf("mapping %v\nserver  %v", mapped, served)
	}
}

// mcp-server: instructions and the episodes-discipline prompt carry the skill.
// (Identity over HTTP and stdio is TestServeHTTPMatchesStdio's.)
func TestServeInstructionsCarryTheSkill(t *testing.T) {
	e := newEnv(t)
	c := e.serve("test-client", false)
	ins := c.cs.InitializeResult().Instructions
	ws, _ := store.Discover(e.dir)
	for _, want := range []string{ws.Root, "Nothing is recorded before it happens", "## On the command line", "no tool takes them"} {
		if !strings.Contains(ins, want) {
			t.Errorf("instructions lack %q", want)
		}
	}
	if strings.Contains(ins, "name: episodes") || strings.Contains(ins, "<!-- installed by") {
		t.Error("instructions carry the skill's frontmatter or marker")
	}
	p, err := c.cs.GetPrompt(context.Background(), &sdk.GetPromptParams{Name: "episodes-discipline"})
	if err != nil || len(p.Messages) != 1 {
		t.Fatalf("prompt: %v %v", err, p)
	}
	if tc, ok := p.Messages[0].Content.(*sdk.TextContent); !ok || tc.Text != ins {
		t.Error("prompt text differs from instructions")
	}
	if conv := e.serve("test-client", true).cs.InitializeResult().Instructions; conv != ins {
		t.Error("instructions depend on --conversation-tools")
	}
}
