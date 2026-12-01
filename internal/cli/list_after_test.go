// list --after: resume after an episode in recording order (change
// list-after, #39).

package cli

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/nodelogicau/episodes-cli/internal/model"
	"github.com/nodelogicau/episodes-cli/internal/store"
)

// afterIDs runs list --json with args and returns the listed ids in order.
func (e *env) afterIDs(args ...string) []string {
	e.t.Helper()
	var out []string
	for _, it := range e.ok(append([]string{"list"}, args...)...)["episodes"].([]any) {
		out = append(out, it.(map[string]any)["id"].(string))
	}
	return out
}

func rowIDs(rows []map[string]any) []string {
	var out []string
	for _, r := range rows {
		out = append(out, r["id"].(string))
	}
	return out
}

func sameIDs(t *testing.T, what string, got []string, want ...string) {
	t.Helper()
	if strings.Join(got, " ") != strings.Join(want, " ") {
		t.Fatalf("%s:\n got %v\nwant %v", what, got, want)
	}
}

// recall spec: A backfill is not missed, Paging a pass, A cursor that names
// no episode; filters and withdrawn episodes compose.
func TestListAfter(t *testing.T) {
	e := newEnv(t)
	a := e.note("2026-11-07T03:00:00Z")
	b := e.note("2026-11-07T04:00:00Z")
	// A backfill: recorded after b, occurred a week before any of them.
	c := e.note("2026-11-07T05:00:00Z", "--occurred", "2026-11-01T09:00:00+11:00", "--basis", "stated")
	d := e.note("2026-11-07T06:00:00Z")

	sameIDs(t, "after a", e.afterIDs("--after", a), b, c, d)
	sameIDs(t, "after d", e.afterIDs("--after", d))
	sameIDs(t, "explicit --by recorded", e.afterIDs("--after", a, "--by", "recorded"), b, c, d)

	// Paging: each page's last id is the next cursor; a short page ends it.
	var pages [][]string
	for cur := a; ; {
		page := e.afterIDs("--after", cur, "--limit", "2")
		pages = append(pages, page)
		if len(page) < 2 {
			break
		}
		cur = page[len(page)-1]
	}
	if len(pages) != 2 {
		t.Fatalf("pages: %v", pages)
	}
	sameIDs(t, "pages", append(pages[0], pages[1]...), b, c, d)

	// The cursor need not name an episode here.
	ghost := model.NewIDAt(time.Date(2026, 11, 7, 4, 30, 0, 0, time.UTC))
	sameIDs(t, "ghost cursor", e.afterIDs("--after", ghost), c, d)

	// Withdrawn episodes follow --include-withdrawn.
	e.ok("redact", c, "--fields", "content.text", "--reason", "withdrawn", "--now", "2026-11-07T07:00:00Z")
	sameIDs(t, "withdrawn left out", e.afterIDs("--after", a), b, d)
	sameIDs(t, "withdrawn included", e.afterIDs("--after", a, "--include-withdrawn"), b, c, d)

	// Other filters compose; --container orders by id under --after.
	conv, first := e.start("2026-11-07T08:00:00Z")
	second := e.turn(conv, claude, "2026-11-07T08:01:00Z", "--ordinal", "5")["id"].(string)
	third := e.turn(conv, ada, "2026-11-07T08:02:00Z", "--ordinal", "3")["id"].(string)
	sameIDs(t, "kind", e.afterIDs("--after", a, "--kind", "note"), b, d)
	sameIDs(t, "standpoint", e.afterIDs("--after", d, "--standpoint", claude), second)
	sameIDs(t, "container, by ordinal", e.afterIDs("--container", conv), first, third, second)
	sameIDs(t, "container, after", e.afterIDs("--after", first, "--container", conv), second, third)
}

// recall spec: Another order, A legacy cursor.
func TestListAfterRefusals(t *testing.T) {
	e := newEnv(t)
	a := e.note("2026-11-07T03:00:00Z")
	conv, _ := e.start("2026-11-07T04:00:00Z")
	for _, args := range [][]string{
		{"list", "--after", a, "--by", "occurred"},
		{"list", "--after", a, "--by", "ordinal", "--container", conv},
		{"list", "--after", "epi_import-42"},
		{"list", "--after", "epi_" + strings.ToUpper(strings.TrimPrefix(a, "epi_"))},
		{"list", "--after", "not-an-id"},
	} {
		if code, _ := e.fails(2, args...); code != "usage" {
			t.Fatalf("%v: %s", args, code)
		}
	}
}

// recall spec: A legacy episode; --ndjson in both field sets; months before
// the cursor's.
func TestListAfterLegacyNDJSONAndMonths(t *testing.T) {
	e := newEnv(t)
	oct := e.note("2026-10-15T00:00:00Z")
	n1 := e.note("2026-11-07T03:00:00Z")
	n2 := e.note("2026-11-08T03:00:00Z")

	// A legacy episode whose id sorts after every canonical one.
	legacy := "epi_zzz"
	data := strings.ReplaceAll(e.file(n1), n1, legacy)
	path := filepath.Join(e.dir, filepath.FromSlash(store.RelPath(legacy)))
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(data), 0o644); err != nil {
		t.Fatal(err)
	}
	sameIDs(t, "legacy is listed without --after", e.afterIDs("--by", "recorded"), oct, n1, n2, legacy)

	sameIDs(t, "json", e.afterIDs("--after", oct), n1, n2)
	sameIDs(t, "json, cursor in November", e.afterIDs("--after", n1), n2)
	sameIDs(t, "ndjson full", rowIDs(e.listNDJSON("--after", oct)), n1, n2)
	sameIDs(t, "ndjson index", rowIDs(e.listNDJSON("--after", oct, "--fields", "index")), n1, n2)
	sameIDs(t, "ndjson index, cursor in November", rowIDs(e.listNDJSON("--after", n1, "--fields", "index")), n2)
}

// recall spec: Over MCP.
func TestServeListAfter(t *testing.T) {
	e := newEnv(t)
	a := e.note("2026-11-07T03:00:00Z")
	e.note("2026-11-07T04:00:00Z")
	e.note("2026-11-07T05:00:00Z")
	e.note("2026-11-07T06:00:00Z")
	c := e.serve("test-client", false)
	got := c.ok("episode_list", map[string]any{"after": a, "limit": 2})
	want := e.ok("list", "--after", a, "--limit", "2")
	g, _ := json.Marshal(got)
	w, _ := json.Marshal(want)
	if string(g) != string(w) {
		t.Fatalf("episode_list:\n%s\nlist --json:\n%s", g, w)
	}
	if code := c.refused("episode_list", map[string]any{"after": "epi_import-42"}); code != "usage" {
		t.Fatalf("legacy cursor: %s", code)
	}
	if code := c.refused("episode_list", map[string]any{"after": a, "by": "occurred"}); code != "usage" {
		t.Fatalf("by occurred: %s", code)
	}
}
