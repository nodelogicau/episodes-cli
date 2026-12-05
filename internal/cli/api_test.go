package cli

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/nodelogicau/episodes-cli/internal/api"
	"github.com/nodelogicau/episodes-cli/internal/store"
)

// apiServer serves e's workspace as serve --mcp --api --http does.
func (e *env) apiServer(token string, useMCP, useAPI bool) string {
	e.t.Helper()
	ws, err := store.Discover(e.dir)
	if err != nil {
		e.t.Fatal(err)
	}
	a := &app{getenv: os.Getenv}
	srv := a.newMCPServer(ws, "", "", "", false, true)
	var apiH http.Handler
	if useAPI {
		apiH = api.Handler(srv.CallRead, "test")
	}
	ts := httptest.NewServer(httpMux(srv, token, useMCP, apiH))
	e.t.Cleanup(ts.Close)
	return ts.URL
}

type apiResp struct {
	status int
	header http.Header
	body   []byte
}

func (r apiResp) value(t *testing.T) any {
	t.Helper()
	var v any
	if err := json.Unmarshal(r.body, &v); err != nil {
		t.Fatalf("body is not JSON: %v\n%s", err, r.body)
	}
	return v
}

func (r apiResp) code(t *testing.T) string {
	t.Helper()
	m, _ := r.value(t).(map[string]any)
	e, _ := m["error"].(map[string]any)
	c, _ := e["code"].(string)
	return c
}

func apiGet(t *testing.T, method, u string, header map[string]string) apiResp {
	t.Helper()
	req, err := http.NewRequest(method, u, nil)
	if err != nil {
		t.Fatal(err)
	}
	for k, v := range header {
		if k == "Host" {
			req.Host = v
			continue
		}
		req.Header.Set(k, v)
	}
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = res.Body.Close() }()
	b, _ := io.ReadAll(res.Body)
	return apiResp{res.StatusCode, res.Header, b}
}

// apiEnv has two notes, a conversation of two turns, and an email.
func apiEnv(t *testing.T) (*env, map[string]string) {
	t.Helper()
	e := newEnv(t)
	n := e.inlineNote("2026-11-01T09:00:00+11:00", "budget review with Bob")
	e.inlineNote("2026-11-02T09:00:00+11:00", "a walk")
	c, turn := e.start("2026-11-03T10:00:00+11:00")
	e.turn(c, "https://example.com/bob", "2026-11-03T10:01:00+11:00")
	if r := e.email(ada, "m1@example.com", "2026-11-07T14:30:00+11:00"); r.code != 0 {
		t.Fatalf("email: %+v", r)
	}
	return e, map[string]string{"note": n, "container": c, "turn": turn}
}

func TestAPIViewsEqualCLI(t *testing.T) {
	e, ids := apiEnv(t)
	base := e.apiServer("", true, true)
	cases := []struct {
		path string
		cli  []string
	}{
		{"/api/v1/episodes", []string{"list"}},
		{"/api/v1/episodes?kind=note", []string{"list", "--kind", "note"}},
		{"/api/v1/episodes?since=2026-11-02&tz=Australia/Melbourne", []string{"list", "--since", "2026-11-02", "--tz", "Australia/Melbourne"}},
		{"/api/v1/episodes?by=recorded&limit=2", []string{"list", "--by", "recorded", "--limit", "2"}},
		{"/api/v1/episodes?after=" + ids["note"], []string{"list", "--after", ids["note"]}},
		{"/api/v1/episodes/" + ids["note"], []string{"show", ids["note"]}},
		{"/api/v1/episodes/" + ids["container"] + "?children=true", []string{"show", ids["container"], "--children"}},
		{"/api/v1/episodes/" + ids["container"] + "/thread", []string{"thread", ids["container"]}},
		{"/api/v1/query?text=" + url.QueryEscape("budget walk"), []string{"query", "budget walk"}},
		{"/api/v1/query?text=m1%40example.com", []string{"query", "m1@example.com"}},
		{"/api/v1/validation", []string{"validate"}},
		{"/api/v1/status", []string{"workspace"}},
	}
	for _, c := range cases {
		r := apiGet(t, http.MethodGet, base+c.path, nil)
		if r.status != http.StatusOK || !strings.HasPrefix(r.header.Get("Content-Type"), "application/json") {
			t.Errorf("%s: %d %s", c.path, r.status, r.body)
			continue
		}
		cli := e.run(c.cli...)
		var want any
		if err := json.Unmarshal([]byte(cli.out), &want); err != nil {
			t.Fatalf("%v: %v %s", c.cli, err, cli.err)
		}
		if got := r.value(t); !reflect.DeepEqual(got, want) {
			t.Errorf("%s differs from %v\n got: %s\nwant: %s", c.path, c.cli, r.body, cli.out)
		}
	}
}

func TestAPIErrors(t *testing.T) {
	e, ids := apiEnv(t)
	base := e.apiServer("", true, true)
	cases := []struct {
		path, code string
		status     int
		mentions   string
	}{
		{"/api/v1/episodes?knd=note", "usage", 400, "knd"},
		{"/api/v1/episodes?kind=a&kind=b", "usage", 400, "kind"},
		{"/api/v1/episodes?limit=-1", "usage", 400, "limit"},
		{"/api/v1/episodes?include_withdrawn=1", "usage", 400, "include_withdrawn"},
		{"/api/v1/episodes?since=yesterday", "usage", 400, ""},
		{"/api/v1/query", "usage", 400, "text"},
		{"/api/v1/episodes/" + strings.Replace(ids["note"], ids["note"][len(ids["note"])-4:], "0000", 1), "not_found", 404, ""},
		{"/api/v1/nothing", "not_found", 404, "/api/v1/nothing"},
	}
	for _, c := range cases {
		r := apiGet(t, http.MethodGet, base+c.path, nil)
		if r.status != c.status || r.code(t) != c.code || !strings.Contains(string(r.body), c.mentions) {
			t.Errorf("%s: %d %s; want %d %s naming %q", c.path, r.status, r.body, c.status, c.code, c.mentions)
		}
	}
	before := e.snapshot()
	r := apiGet(t, http.MethodPost, base+"/api/v1/episodes", nil)
	if r.status != http.StatusMethodNotAllowed || r.header.Get("Allow") != "GET, HEAD" || r.code(t) != "method_not_allowed" {
		t.Errorf("POST: %d %v %s", r.status, r.header, r.body)
	}
	if e.snapshot() != before {
		t.Error("a refused POST changed the workspace")
	}
}

func TestAPIRefusesWritingTools(t *testing.T) {
	e := newEnv(t)
	ws, err := store.Discover(e.dir)
	if err != nil {
		t.Fatal(err)
	}
	srv := (&app{getenv: os.Getenv}).newMCPServer(ws, "", "", "", false, true)
	before := e.snapshot()
	if _, _, err := srv.CallRead(t.Context(), "episode_record_inline", map[string]any{"text": "x", "standpoint": ada}); err == nil {
		t.Error("CallRead ran a writing tool")
	}
	if e.snapshot() != before {
		t.Error("the workspace changed")
	}
}

func TestAPICaching(t *testing.T) {
	e, _ := apiEnv(t)
	base := e.apiServer("", true, true)
	u := base + "/api/v1/episodes"
	a := apiGet(t, http.MethodGet, u, nil)
	etag := a.header.Get("ETag")
	if etag == "" || a.header.Get("Cache-Control") != "no-cache" {
		t.Fatalf("headers: %v", a.header)
	}
	if b := apiGet(t, http.MethodGet, u, nil); string(b.body) != string(a.body) || b.header.Get("ETag") != etag {
		t.Error("the same view of an unchanged workspace differs")
	}
	if r := apiGet(t, http.MethodGet, u, map[string]string{"If-None-Match": etag}); r.status != http.StatusNotModified || len(r.body) != 0 {
		t.Errorf("revalidate: %d %q", r.status, r.body)
	}
	if r := apiGet(t, http.MethodHead, u, nil); r.status != http.StatusOK || len(r.body) != 0 || r.header.Get("ETag") != etag {
		t.Errorf("HEAD: %d %v", r.status, r.header)
	}
	e.inlineNote("2026-11-08T09:00:00+11:00", "another")
	if r := apiGet(t, http.MethodGet, u, map[string]string{"If-None-Match": etag}); r.status != http.StatusOK || r.header.Get("ETag") == etag {
		t.Errorf("after a write: %d %s", r.status, r.header.Get("ETag"))
	}
}

func TestAPIAuthAndEnablement(t *testing.T) {
	e, _ := apiEnv(t)
	base := e.apiServer("s3cret", true, true)
	r := apiGet(t, http.MethodGet, base+"/api/v1/status", nil)
	if r.status != http.StatusUnauthorized || r.code(t) != "unauthorized" || r.header.Get("WWW-Authenticate") == "" {
		t.Errorf("no token: %d %v %s", r.status, r.header, r.body)
	}
	if r := apiGet(t, http.MethodGet, base+"/api/v1/status", map[string]string{"Authorization": "Bearer s3cret", "Host": "episodes.example"}); r.status != http.StatusOK {
		t.Errorf("token, proxied Host: %d %s", r.status, r.body)
	}
	if r := apiGet(t, http.MethodGet, base+"/healthz", nil); r.status != http.StatusOK {
		t.Errorf("healthz: %d", r.status)
	}
	if r := apiGet(t, http.MethodGet, e.apiServer("", true, true)+"/api/v1/status", map[string]string{"Host": "evil.example"}); r.status != http.StatusForbidden || r.code(t) != "forbidden" {
		t.Errorf("rebinding: %d %s", r.status, r.body)
	}
	if r := apiGet(t, http.MethodGet, e.apiServer("", true, false)+"/api/v1/status", nil); r.status != http.StatusNotFound {
		t.Errorf("without --api: %d", r.status)
	}
	apiOnly := e.apiServer("", false, true)
	if r := apiGet(t, http.MethodPost, apiOnly+"/mcp", nil); r.status != http.StatusNotFound {
		t.Errorf("/mcp without --mcp: %d", r.status)
	}
	if r := apiGet(t, http.MethodGet, apiOnly+"/api/v1/status", nil); r.status != http.StatusOK {
		t.Errorf("--api alone: %d %s", r.status, r.body)
	}
}

func TestAPIDocumentMatchesRoutes(t *testing.T) {
	e := newEnv(t)
	r := apiGet(t, http.MethodGet, e.apiServer("", false, true)+"/api/v1/openapi.json", nil)
	doc, _ := r.value(t).(map[string]any)
	if doc["openapi"] != "3.1.0" || doc["info"].(map[string]any)["version"] != "test" {
		t.Errorf("document: %v", doc["info"])
	}
	var paths []string
	for p, op := range doc["paths"].(map[string]any) {
		paths = append(paths, p)
		if op.(map[string]any)["get"] == nil {
			t.Errorf("%s has no get", p)
		}
	}
	want := api.Routes()
	slices.Sort(paths)
	slices.Sort(want)
	if !slices.Equal(paths, want) {
		t.Errorf("document paths %v\nroutes %v", paths, want)
	}
}
