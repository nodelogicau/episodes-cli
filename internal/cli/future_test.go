package cli

import (
	"strings"
	"testing"
)

// The advice a write refused for a future occurred.start carries
// (occurred-time, Nothing is recorded before it happens).
const futureAdvice = "record it once it has happened, and don't record a note of it now in its place"

func TestFutureStartRefusalAdvises(t *testing.T) {
	const now, tomorrow = "2026-11-07T14:24:00+11:00", "2026-11-08T09:00:00+11:00"
	e := newEnv(t)

	for name, args := range map[string][]string{
		"record inline": {"record", "inline", "--kind", "note", "--standpoint", ada, "--text", "dentist", "--occurred", tomorrow, "--basis", "stated", "--now", now},
		"act":           {"act", "--occurred", tomorrow, "--basis", "stated", "--now", now},
	} {
		code, msg := e.fails(2, args...)
		if code != "refused" || !strings.Contains(msg, "occurred_after_recording") || !strings.Contains(msg, futureAdvice) {
			t.Errorf("%s: %s %q", name, code, msg)
		}
	}

	m, code := e.importRun(importLines(noteRec(map[string]any{
		"occurred": map[string]any{"start": "2026-11-22T09:00:00+11:00", "basis": "stated"},
	})))
	if l := lineAt(m, 1); code != 2 || l["code"] != "refused" || !strings.Contains(l["message"].(string), futureAdvice) {
		t.Errorf("import: exit %d, %v", code, l)
	}

	// validate's warning on a file already written keeps its text.
	id := idAt(at("2026-11-07T03:24:40Z"))
	e.put(id, handMade(id, ""))
	body := strings.Replace(e.file(id), "2026-11-07T14:24:00+11:00", "2026-11-09T14:24:00+11:00", 1)
	e.put(id, body)
	rep, _ := e.validate("2026-11-10T00:00:00Z")
	f := finding(rep, "occurred_after_recording")
	if f == nil {
		t.Fatalf("validate: no occurred_after_recording in %v", rep)
	}
	if strings.Contains(f["message"].(string), futureAdvice) {
		t.Errorf("validate warning carries the advice: %v", f)
	}
}

func TestServeFutureStartRefusalAdvises(t *testing.T) {
	e := newEnv(t)
	c := e.serve("claude-code", false)
	m, isErr, err := c.call("episode_record_inline", map[string]any{
		"kind": "note", "standpoint": ada, "text": "dentist",
		"occurred": "2099-01-01T09:00:00Z", "basis": "stated",
	})
	if err != nil || !isErr {
		t.Fatalf("not refused: %v %v", err, m)
	}
	er, _ := m["error"].(map[string]any)
	if er["code"] != "refused" || !strings.Contains(er["message"].(string), futureAdvice) {
		t.Fatalf("tool error: %v", er)
	}
}
