package api

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"reflect"
	"testing"
)

// TestStatusesAndArguments drives the handler with a fake caller: each error
// code maps to its status, a failed call is a server fault, and the query
// becomes the tool's typed arguments.
func TestStatusesAndArguments(t *testing.T) {
	var gotTool string
	var gotArgs map[string]any
	reply := func(code string) Caller {
		return func(_ context.Context, tool string, args map[string]any) (map[string]any, bool, error) {
			gotTool, gotArgs = tool, args
			switch code {
			case "":
				return map[string]any{"ok": true}, false, nil
			case "call failed":
				return nil, false, errors.New("broken pipe")
			}
			return map[string]any{"error": map[string]any{"code": code, "message": "m"}}, true, nil
		}
	}
	for code, status := range map[string]int{"": 200, "usage": 400, "invalid": 400, "not_found": 404, "refused": 500, "runtime": 500, "call failed": 500} {
		rec := httptest.NewRecorder()
		Handler(reply(code), "v").ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/v1/status", nil))
		if rec.Code != status {
			t.Errorf("%q: status %d, want %d", code, rec.Code, status)
		}
		if code == "call failed" {
			var body map[string]map[string]string
			_ = json.Unmarshal(rec.Body.Bytes(), &body)
			if body["error"]["code"] != "runtime" {
				t.Errorf("a failed call: %s", rec.Body)
			}
		}
	}
	rec := httptest.NewRecorder()
	Handler(reply(""), "v").ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/v1/episodes?kind=note&limit=5&include_withdrawn=true", nil))
	if gotTool != "episode_list" || !reflect.DeepEqual(gotArgs, map[string]any{"kind": "note", "limit": 5, "include_withdrawn": true}) {
		t.Errorf("list: %s %v", gotTool, gotArgs)
	}
	Handler(reply(""), "v").ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/v1/episodes/ep_1/thread", nil))
	if gotTool != "episode_thread" || !reflect.DeepEqual(gotArgs, map[string]any{"container": "ep_1"}) {
		t.Errorf("thread: %s %v", gotTool, gotArgs)
	}
	rec = httptest.NewRecorder()
	Handler(reply(""), "v").ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/v1/query", nil))
	if rec.Code != http.StatusBadRequest {
		t.Errorf("query without text: %d", rec.Code)
	}
}

func TestGuard(t *testing.T) {
	ok := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusTeapot) })
	cases := []struct {
		token, auth, host string
		want              int
	}{
		{"s3cret", "", "127.0.0.1", 401},
		{"s3cret", "Bearer nope", "127.0.0.1", 401},
		{"s3cret", "Bearer s3cret", "episodes.example", 418},
		{"", "", "127.0.0.1:8080", 418},
		{"", "", "[::1]:8080", 418},
		{"", "", "localhost", 418},
		{"", "", "evil.example", 403},
	}
	for _, c := range cases {
		r := httptest.NewRequest(http.MethodGet, "/api/v1/status", nil)
		r.Host = c.host
		if c.auth != "" {
			r.Header.Set("Authorization", c.auth)
		}
		rec := httptest.NewRecorder()
		Guard(c.token, ok).ServeHTTP(rec, r)
		if rec.Code != c.want {
			t.Errorf("%+v: %d", c, rec.Code)
		}
	}
}
