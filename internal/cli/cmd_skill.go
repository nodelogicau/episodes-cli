package cli

import (
	"bytes"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/spf13/cobra"

	"github.com/nodelogicau/episodes-cli/internal/apperr"
	skill "github.com/nodelogicau/episodes-cli/skills"
)

type targetKind int

const (
	kindSkillFile targetKind = iota
	kindCursorRule
	kindAgentsSection
)

// preset describes where and in what shape a harness reads the skills. In
// project and user, "{skill}" stands for each skill's name; a preset without
// it (agents-md) holds the whole set in one place.
type preset struct {
	name    string
	project string // relative to cwd
	user    string // relative to $HOME; "" = no user variant
	kind    targetKind
	note    string
}

var presets = []preset{
	{"claude", ".claude/skills/{skill}/SKILL.md", ".claude/skills/{skill}/SKILL.md", kindSkillFile, "Claude Code (also read by GitHub Copilot)"},
	{"copilot", ".github/skills/{skill}/SKILL.md", ".copilot/skills/{skill}/SKILL.md", kindSkillFile, "GitHub Copilot"},
	{"agents", ".agents/skills/{skill}/SKILL.md", ".agents/skills/{skill}/SKILL.md", kindSkillFile, "vendor-neutral Agent Skills location (read by Copilot)"},
	{"cursor", ".cursor/rules/{skill}.mdc", "", kindCursorRule, "Cursor project rule"},
	{"agents-md", "AGENTS.md", "", kindAgentsSection, "section in AGENTS.md (Codex, Jules, Gemini CLI, Cursor, Copilot, …)"},
}

func forSkill(tmpl, name string) string { return strings.ReplaceAll(tmpl, "{skill}", name) }

// copilotLocations are the project paths GitHub Copilot loads a skill from;
// installing one skill to more than one loads it twice.
func copilotLocations(name string) []string {
	return []string{forSkill(".claude/skills/{skill}/SKILL.md", name), forSkill(".github/skills/{skill}/SKILL.md", name), forSkill(".agents/skills/{skill}/SKILL.md", name)}
}

// skillsByName resolves --skill values (none = the whole set); an unknown
// name is a usage error.
func skillsByName(names []string) ([]*skill.Skill, error) {
	if len(names) == 0 {
		return skill.Set(), nil
	}
	var out []*skill.Skill
	seen := map[string]bool{}
	for _, n := range names {
		sk, ok := skill.ByName(n)
		if !ok {
			return nil, usageErr("unknown --skill %q; one of %s", n, strings.Join(skill.Names(), "|"))
		}
		if !seen[n] {
			seen[n] = true
			out = append(out, sk)
		}
	}
	return out, nil
}

func presetByName(name string) (preset, bool) {
	for _, p := range presets {
		if p.name == name {
			return p, true
		}
	}
	return preset{}, false
}

func presetNames() string {
	names := make([]string, len(presets))
	for i, p := range presets {
		names[i] = p.name
	}
	return strings.Join(names, "|")
}

func renderFor(kind targetKind, sk *skill.Skill) []byte {
	switch kind {
	case kindCursorRule:
		return sk.RenderCursorRule(version)
	case kindAgentsSection:
		return skill.RenderAgentsSection(version)
	}
	return sk.Render(version)
}

func (a *app) skillCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "skill",
		Short: "Show or install the agent-facing skill embedded in this binary",
		Long: `The episodes skill teaches an agent the tools and the discipline of keeping a
person's record of what happened: record only what has happened, never
interpret, act only on an explicit request, and redact only what was asked.
It ships inside the binary, stamped with this version, so the skill and the
verbs cannot drift. Neither subcommand needs a workspace. MCP clients receive
the same text as the server's instructions.

Harness presets (--harness):
  claude     .claude/skills/episodes/SKILL.md   (default; Claude Code, also read by Copilot)
  copilot    .github/skills/episodes/SKILL.md   (GitHub Copilot)
  agents     .agents/skills/episodes/SKILL.md   (vendor-neutral; read by Copilot)
  cursor     .cursor/rules/episodes.mdc         (Cursor rule)
  agents-md  one bounded section in AGENTS.md
             (Codex, Jules, Gemini CLI, Cursor, Copilot, …)

GitHub Copilot reads all three skills directories — install to exactly one.`,
	}
	cmd.AddCommand(a.skillShowCmd(), a.skillInstallCmd())
	return cmd
}

func (a *app) skillShowCmd() *cobra.Command {
	var harness string
	cmd := &cobra.Command{
		Use:   "show [--harness <preset>]",
		Short: "Print the skill to stdout (exactly what install would write)",
		Args:  cobra.NoArgs,
		RunE: a.run(func(cmd *cobra.Command, args []string) error {
			p, ok := presetByName(harness)
			if !ok {
				return usageErr("unknown --harness %q; one of %s", harness, presetNames())
			}
			out := map[string]any{"version": skill.NormaliseVersion(version), "harness": p.name}
			sk := skill.Core()
			content := renderFor(p.kind, sk)
			out["content"] = string(content)
			return a.emit(out, func(w io.Writer) {
				_, _ = w.Write(content)
			})
		}),
	}
	cmd.Flags().StringVar(&harness, "harness", "claude", "preset to render: "+presetNames())
	return cmd
}

type target struct {
	harness string
	skill   *skill.Skill // nil for agents-md: the section holds the whole set
	path    string
	kind    targetKind
	user    bool
}

func (a *app) skillInstallCmd() *cobra.Command {
	var user, force, check bool
	var dir, file string
	var harnesses []string
	var names []string // the set has one skill; --skill returns with a second
	cmd := &cobra.Command{
		Use:   "install [--harness <preset>]... [--user | --dir <path>] [--file <path>] [--force] [--check]",
		Short: "Write the skill where a harness loads it (Claude Code project by default)",
		Long: `Writes the skill for each selected preset (see 'episodes skill --help').
--dir writes it to <path>/SKILL.md.
A file this tool did not write (no marker line) is never overwritten without
--force. For agents-md only a marker-bounded section of the file is owned;
everything else in AGENTS.md is left byte-for-byte as it was.
--check compares without writing and exits 4 on drift, ignoring the stamped
version — use it in CI.`,
		Args: cobra.NoArgs,
		RunE: a.run(func(cmd *cobra.Command, args []string) error {
			targets, err := resolveTargets(harnesses, names, user, dir, file)
			if err != nil {
				return err
			}
			v := skill.NormaliseVersion(version)
			var results []map[string]any
			var warnings []string
			failed := false
			for _, t := range targets {
				res := map[string]any{"path": t.path, "harness": t.harness, "version": v}
				if t.skill != nil {
					res["skill"] = t.skill.Name
				}
				if check {
					status, err := checkTarget(t)
					if err != nil {
						return err
					}
					res["status"] = status
					if status != "ok" {
						failed = true
					}
				} else {
					outcome, err := installTarget(t, force)
					if err != nil {
						return err
					}
					res[outcome] = true
					warnings = append(warnings, duplicateWarnings(t)...)
				}
				results = append(results, res)
			}
			out := map[string]any{"targets": results, "version": v}
			if len(results) == 1 { // the single-target shape: --dir, or one skill for one preset
				for k, val := range results[0] {
					out[k] = val
				}
			}
			if warnings == nil {
				warnings = []string{}
			}
			if !check {
				out["warnings"] = warnings
			}
			if err := a.emit(out, func(w io.Writer) {
				for _, r := range results {
					what := "skills"
					if name, ok := r["skill"].(string); ok {
						what = name + " skill"
					}
					switch {
					case check:
						fmt.Fprintf(w, "%s (%s): %s\n", r["path"], r["harness"], r["status"])
					case r["created"] == true:
						fmt.Fprintf(w, "Installed %s (episodes %s, %s) at %s\n", what, v, r["harness"], r["path"])
					case r["updated"] == true:
						fmt.Fprintf(w, "Updated %s (episodes %s, %s) at %s\n", what, v, r["harness"], r["path"])
					default:
						fmt.Fprintf(w, "Already up to date: %s (%s) at %s\n", what, r["harness"], r["path"])
					}
				}
				for _, wmsg := range warnings {
					fmt.Fprintf(w, "warning: %s\n", wmsg)
				}
			}); err != nil {
				return err
			}
			if check && failed {
				return checkFailed()
			}
			return nil
		}),
	}
	cmd.Flags().StringArrayVar(&harnesses, "harness", nil, "preset(s) to install: "+presetNames()+" (default claude; repeatable)")
	cmd.Flags().BoolVar(&user, "user", false, "install to the preset's personal location under $HOME")
	cmd.Flags().StringVar(&dir, "dir", "", "install SKILL.md into <dir> (cannot combine with --harness/--user)")
	cmd.Flags().StringVar(&file, "file", "", "with --harness agents-md: the file to hold the section (default AGENTS.md)")
	cmd.Flags().BoolVar(&force, "force", false, "replace a skill file not written by episodes")
	cmd.Flags().BoolVar(&check, "check", false, "verify the installed skill without writing; exit 4 on drift")
	return cmd
}

func resolveTargets(harnesses, names []string, user bool, dir, file string) ([]target, error) {
	sks, err := skillsByName(names)
	if err != nil {
		return nil, err
	}
	if dir != "" {
		if len(harnesses) > 0 || user {
			return nil, usageErr("--dir cannot be combined with --harness or --user")
		}
		if file != "" {
			return nil, usageErr("--file is only valid with --harness agents-md")
		}
		if len(names) > 1 {
			return nil, usageErr("--dir writes one skill; name at most one --skill")
		}
		sk := skill.Core()
		if len(names) == 1 {
			sk = sks[0]
		}
		p, err := filepath.Abs(filepath.Join(dir, "SKILL.md"))
		if err != nil {
			return nil, err
		}
		return []target{{harness: "dir", skill: sk, path: p, kind: kindSkillFile}}, nil
	}
	if len(harnesses) == 0 {
		harnesses = []string{"claude"}
	}
	hasAgentsMD := false
	for _, h := range harnesses {
		if h == "agents-md" {
			hasAgentsMD = true
		}
	}
	if file != "" && !hasAgentsMD {
		return nil, usageErr("--file is only valid with --harness agents-md")
	}
	var out []target
	seen := map[string]bool{}
	for _, h := range harnesses {
		p, ok := presetByName(h)
		if !ok {
			return nil, usageErr("unknown --harness %q; one of %s", h, presetNames())
		}
		if seen[h] {
			continue
		}
		seen[h] = true
		if user && p.user == "" {
			return nil, usageErr("--harness %s has no personal (--user) location", p.name)
		}
		if p.kind == kindAgentsSection {
			if len(names) > 0 {
				return nil, usageErr("--skill cannot be combined with --harness agents-md: the section always holds every skill")
			}
			rel := filepath.FromSlash(p.project)
			if file != "" {
				rel = file
			}
			abs, err := filepath.Abs(rel)
			if err != nil {
				return nil, err
			}
			out = append(out, target{harness: p.name, path: abs, kind: p.kind})
			continue
		}
		for _, sk := range sks {
			rel := filepath.FromSlash(forSkill(p.project, sk.Name))
			if user {
				home, err := os.UserHomeDir()
				if err != nil {
					return nil, err
				}
				rel = filepath.Join(home, filepath.FromSlash(forSkill(p.user, sk.Name)))
			}
			abs, err := filepath.Abs(rel)
			if err != nil {
				return nil, err
			}
			out = append(out, target{harness: p.name, skill: sk, path: abs, kind: p.kind, user: user})
		}
	}
	return out, nil
}

// installTarget writes one target and reports created|updated|unchanged.
func installTarget(t target, force bool) (string, error) {
	rendered := renderFor(t.kind, t.skill)
	existing, err := os.ReadFile(t.path)
	exists := err == nil
	if err != nil && !os.IsNotExist(err) {
		return "", err
	}
	var next []byte
	switch t.kind {
	case kindAgentsSection:
		if exists {
			start, end, ok, broken := skill.FindSection(existing)
			if broken {
				return "", &ExitError{Code: apperr.ExitRuntime, ErrCode: "conflict", Err: fmt.Errorf("%s: %v", t.path, skill.ErrBrokenSection)}
			}
			if ok && bytes.Equal(existing[start:end], rendered) {
				return "unchanged", nil
			}
		}
		spliced, err := skill.SpliceSection(existing, rendered)
		if err != nil {
			return "", err
		}
		next = spliced
	default:
		if exists && bytes.Equal(existing, rendered) {
			return "unchanged", nil
		}
		if exists && !skill.HasMarker(existing) && !force {
			return "", &ExitError{Code: apperr.ExitRuntime, ErrCode: "conflict", Err: fmt.Errorf("%s exists and was not written by episodes; pass --force to replace it", t.path)}
		}
		next = rendered
	}
	if err := os.MkdirAll(filepath.Dir(t.path), 0o755); err != nil {
		return "", err
	}
	if err := writeAtomicFile(t.path, next); err != nil {
		return "", err
	}
	if exists {
		return "updated", nil
	}
	return "created", nil
}

// checkTarget reports ok|missing|differs|foreign without writing.
func checkTarget(t target) (string, error) {
	rendered := renderFor(t.kind, t.skill)
	existing, err := os.ReadFile(t.path)
	if os.IsNotExist(err) {
		return "missing", nil
	}
	if err != nil {
		return "", err
	}
	if t.kind == kindAgentsSection {
		start, end, ok, broken := skill.FindSection(existing)
		switch {
		case broken:
			return "foreign", nil
		case !ok:
			return "missing", nil
		case !skill.BodyEqual(existing[start:end], rendered):
			return "differs", nil
		}
		return "ok", nil
	}
	switch {
	case !skill.HasMarker(existing):
		return "foreign", nil
	case !skill.BodyEqual(existing, rendered):
		return "differs", nil
	}
	return "ok", nil
}

// duplicateWarnings names other Copilot-readable project locations that
// already hold a episodes skill, so the user does not load it twice.
func duplicateWarnings(t target) []string {
	if t.user || t.kind != kindSkillFile || t.harness == "dir" {
		return nil
	}
	var others []string
	locs := copilotLocations(t.skill.Name)
	for _, loc := range locs {
		abs, err := filepath.Abs(filepath.FromSlash(loc))
		if err != nil || abs == t.path {
			continue
		}
		if _, err := os.Stat(abs); err == nil {
			others = append(others, loc)
		}
	}
	sort.Strings(others)
	if len(others) == 0 {
		return nil
	}
	return []string{fmt.Sprintf("GitHub Copilot also reads %s; it will load the %s skill more than once — keep one of %s", strings.Join(others, " and "), t.skill.Name, strings.Join(locs, ", "))}
}

func writeAtomicFile(path string, data []byte) error {
	tmp, err := os.CreateTemp(filepath.Dir(path), "."+filepath.Base(path)+".*.tmp")
	if err != nil {
		return err
	}
	name := tmp.Name()
	if _, err := tmp.Write(data); err != nil {
		_ = tmp.Close()
		_ = os.Remove(name)
		return err
	}
	if err := tmp.Close(); err != nil {
		_ = os.Remove(name)
		return err
	}
	return os.Rename(name, path)
}
