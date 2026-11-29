package cli

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
	"syscall"
	"testing"
	"time"

	sdk "github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/nodelogicau/episodes-cli/internal/mcp"
	"github.com/nodelogicau/episodes-cli/internal/store"
)

// httpServer serves e's workspace over HTTP, as serve --mcp --http does,
// from an httptest server.
func (e *env) httpServer(token string, flags ...string) string {
	e.t.Helper()
	ws, err := store.Discover(e.dir)
	if err != nil {
		e.t.Fatal(err)
	}
	harness := ""
	for i := 0; i+1 < len(flags); i += 2 {
		if flags[i] == "--harness" {
			harness = flags[i+1]
		}
	}
	a := &app{getenv: os.Getenv}
	ts := httptest.NewServer(httpHandler(a.newMCPServer(ws, "", harness, "", false, true), token))
	e.t.Cleanup(ts.Close)
	return ts.URL
}

// withToken adds a bearer token to every request.
type withToken struct {
	token string
	next  http.RoundTripper
}

func (w withToken) RoundTrip(r *http.Request) (*http.Response, error) {
	r = r.Clone(r.Context())
	r.Header.Set("Authorization", "Bearer "+w.token)
	return w.next.RoundTrip(r)
}

// httpClient connects an MCP client named name to the server at url.
func httpClient(t *testing.T, url, name, token string) (*client, error) {
	t.Helper()
	hc := &http.Client{Transport: http.DefaultTransport}
	if token != "" {
		hc.Transport = withToken{token, http.DefaultTransport}
	}
	cl := sdk.NewClient(&sdk.Implementation{Name: name, Version: "1"}, nil)
	cs, err := cl.Connect(context.Background(), &sdk.StreamableClientTransport{Endpoint: url + "/mcp", HTTPClient: hc, MaxRetries: -1}, nil)
	if err != nil {
		return nil, err
	}
	t.Cleanup(func() { _ = cs.Close() })
	return &client{t: t, cs: cs}, nil
}

func mustHTTPClient(t *testing.T, url, name, token string) *client {
	t.Helper()
	c, err := httpClient(t, url, name, token)
	if err != nil {
		t.Fatal(err)
	}
	return c
}

// http-transport 3.1: one session over HTTP equals stdio.
func TestServeHTTPMatchesStdio(t *testing.T) {
	e := newEnv(t)
	e.ok("record", "inline", "--kind=note", "--standpoint="+ada, "--text=hello")
	stdio := e.serve("claude-code", false)
	h := mustHTTPClient(t, e.httpServer(""), "claude-code", "")
	if got, want := strings.Join(h.tools(), ","), strings.Join(stdio.tools(), ","); got != want {
		t.Fatalf("tools over HTTP %s, over stdio %s", got, want)
	}
	if h.cs.InitializeResult().Instructions != stdio.cs.InitializeResult().Instructions {
		t.Fatal("instructions differ")
	}
	got, want := mustJSON(h.ok("episode_list", nil)), mustJSON(stdio.ok("episode_list", nil))
	if got != want {
		t.Fatalf("episode_list over HTTP %s, over stdio %s", got, want)
	}
	if cli := mustJSON(e.ok("list")); got != cli {
		t.Fatalf("episode_list %s, list --json %s", got, cli)
	}
}

// 3.2: the token.
func TestServeHTTPToken(t *testing.T) {
	e := newEnv(t)
	url := e.httpServer("s3cret")
	for _, auth := range []string{"", "Bearer wrong", "Basic s3cret", "Bearer s3cret-and-more"} {
		req, _ := http.NewRequest("POST", url+"/mcp", strings.NewReader(`{"jsonrpc":"2.0","id":1,"method":"initialize","params":{"protocolVersion":"2025-06-18","capabilities":{},"clientInfo":{"name":"x","version":"1"}}}`))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Accept", "application/json, text/event-stream")
		if auth != "" {
			req.Header.Set("Authorization", auth)
		}
		res, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		_ = res.Body.Close()
		if res.StatusCode != http.StatusUnauthorized || res.Header.Get("Mcp-Session-Id") != "" {
			t.Fatalf("%q: %d, session %q", auth, res.StatusCode, res.Header.Get("Mcp-Session-Id"))
		}
	}
	if _, err := httpClient(t, url, "x", "wrong"); err == nil {
		t.Fatal("a wrong token connected")
	}
	if n := len(mustHTTPClient(t, url, "x", "s3cret").tools()); n == 0 {
		t.Fatal("no tools with the right token")
	}

	// The file, trimmed, wins over the environment; an empty file is none.
	t.Setenv(EnvHTTPToken, "from-env")
	a := &app{getenv: os.Getenv}
	f := filepath.Join(t.TempDir(), "token")
	_ = os.WriteFile(f, []byte("  from-file\n"), 0o600)
	if tok, _ := a.httpToken(f); tok != "from-file" {
		t.Fatalf("file token %q", tok)
	}
	if tok, _ := a.httpToken(""); tok != "from-env" {
		t.Fatalf("env token %q", tok)
	}
	_ = os.WriteFile(f, []byte(" \n"), 0o600)
	if tok, _ := a.httpToken(f); tok != "from-env" {
		t.Fatalf("empty file token %q", tok)
	}
	t.Setenv(EnvHTTPToken, " ")
	if tok, _ := a.httpToken(""); tok != "" {
		t.Fatalf("blank env token %q", tok)
	}
}

// 3.3: tokenless off loopback refuses to start; flags are checked.
func TestServeHTTPRefusals(t *testing.T) {
	e := newEnv(t)
	t.Setenv(EnvHTTPToken, "")
	for _, args := range [][]string{
		{"serve", "--mcp", "--http", ":0"},
		{"serve", "--mcp", "--http", "0.0.0.0:0"},
		{"serve", "--mcp", "--http", "example.com:0"},
		{"serve", "--mcp", "--http", "no-port"},
		{"serve", "--mcp", "--http-token-file", "/dev/null"},
		{"serve", "--mcp", "--http", "127.0.0.1:0", "--http-token-file", filepath.Join(e.dir, "missing")},
	} {
		r := execute(t, "", append(args, "--workspace", e.dir, "--json")...)
		if r.code != 2 || r.out != "" || r.errCode(t) != "usage" {
			t.Fatalf("%v: %+v", args, r)
		}
		if host := args[3]; strings.HasSuffix(host, ":0") && !strings.HasPrefix(host, "127.") && !strings.Contains(r.err, "token is required off loopback") {
			t.Fatalf("%v: %s", args, r.err)
		}
	}
	// No workspace over HTTP fails before listening.
	t.Setenv(store.EnvWorkspace, "")
	t.Chdir(t.TempDir())
	if r := execute(t, "", "serve", "--mcp", "--http", "127.0.0.1:0", "--json"); r.code != 5 || r.out != "" {
		t.Fatalf("no workspace: %+v", r)
	}
}

// 3.4: /healthz and unknown paths.
func TestServeHTTPHealth(t *testing.T) {
	e := newEnv(t)
	url := e.httpServer("s3cret")
	res, err := http.Get(url + "/healthz")
	if err != nil {
		t.Fatal(err)
	}
	body, _ := io.ReadAll(res.Body)
	_ = res.Body.Close()
	var m map[string]any
	if res.StatusCode != 200 || json.Unmarshal(body, &m) != nil || len(m) != 2 || m["status"] != "ok" || m["version"] != version {
		t.Fatalf("healthz: %d %s", res.StatusCode, body)
	}
	for _, p := range []string{"/", "/mcp/", "/healthz/x", "/episodes"} {
		res, err := http.Get(url + p)
		if err != nil {
			t.Fatal(err)
		}
		_ = res.Body.Close()
		if res.StatusCode != 404 {
			t.Fatalf("%s: %d", p, res.StatusCode)
		}
	}
}

// 3.5 and 3.6: two sessions, concurrent records, each its own harness, and
// a nameless session gets "http".
func TestServeHTTPSessions(t *testing.T) {
	t.Setenv("EPISODES_HARNESS", "")
	e := newEnv(t)
	url := e.httpServer("")
	names := []string{"executive", "connector"}
	var wg sync.WaitGroup
	var mu sync.Mutex
	harness := map[string]int{}
	for _, name := range names {
		c := mustHTTPClient(t, url, name, "")
		for i := 0; i < 10; i++ {
			wg.Add(1)
			go func(i int) {
				defer wg.Done()
				m := c.ok("episode_record_inline", map[string]any{"kind": "note", "standpoint": ada, "text": fmt.Sprintf("%s %d", name, i)})
				h, _ := m["episode"].(map[string]any)["source"].(map[string]any)["harness"].(string)
				mu.Lock()
				harness[h]++
				mu.Unlock()
			}(i)
		}
	}
	wg.Wait()
	if harness["executive"] != 10 || harness["connector"] != 10 {
		t.Fatalf("harnesses %v", harness)
	}
	if eps, _ := e.ok("list")["episodes"].([]any); len(eps) != 20 {
		t.Fatalf("%d episodes", len(eps))
	}
	if r := e.run("validate"); r.code != 0 {
		t.Fatalf("validate: %+v", r)
	}

	nameless := mustHTTPClient(t, url, "", "")
	m := nameless.ok("episode_record_inline", map[string]any{"kind": "note", "standpoint": ada, "text": "x"})
	if h := m["episode"].(map[string]any)["source"].(map[string]any)["harness"]; h != mcp.RemoteHarness {
		t.Fatalf("nameless harness %v", h)
	}
	// A bound harness still wins.
	m = mustHTTPClient(t, e.httpServer("", "--harness", "hook"), "", "").ok("episode_record_inline", map[string]any{"kind": "note", "standpoint": ada, "text": "y"})
	if h := m["episode"].(map[string]any)["source"].(map[string]any)["harness"]; h != "hook" {
		t.Fatalf("bound harness %v", h)
	}
	// Over stdio a nameless client leaves the harness unset.
	m = e.serve("", false).ok("episode_record_inline", map[string]any{"kind": "note", "standpoint": ada, "text": "z"})
	if h, ok := m["episode"].(map[string]any)["source"].(map[string]any)["harness"]; ok {
		t.Fatalf("stdio nameless harness %v", h)
	}
}

// 3.7: files the server reads stay inside the workspace over HTTP.
func TestServeHTTPFiles(t *testing.T) {
	e := newEnv(t)
	outside := t.TempDir()
	secret := filepath.Join(outside, "secret.txt")
	_ = os.WriteFile(secret, []byte("secret\n"), 0o644)
	_ = os.MkdirAll(filepath.Join(e.dir, "inbox"), 0o755)
	_ = os.WriteFile(filepath.Join(e.dir, "inbox", "doc.txt"), []byte("hello\n"), 0o644)
	if err := os.Symlink(secret, filepath.Join(e.dir, "inbox", "link")); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(outside, filepath.Join(e.dir, "inbox", "dirlink")); err != nil {
		t.Fatal(err)
	}
	rel, _ := filepath.Rel(e.dir, secret)
	c := mustHTTPClient(t, e.httpServer(""), "x", "")
	ref := func(file string) map[string]any {
		return map[string]any{"kind": "document", "standpoint": ada, "ref": "drive:" + file, "media_type": "text/plain",
			"hash_file": file, "occurred": "2026-11-07", "basis": "stated"}
	}
	before := e.snapshot()
	for _, f := range []string{secret, rel, "inbox/link", "inbox/dirlink/secret.txt", "inbox/dirlink/missing.txt", "/etc/passwd"} {
		if code := c.refused("episode_record_ref", ref(f)); code != "usage" {
			t.Fatalf("hash_file %s: %s", f, code)
		}
	}
	if e.snapshot() != before {
		t.Fatal("a refused hash_file wrote")
	}

	// Inside the root it is hashed as over stdio.
	m := c.ok("episode_record_ref", ref("inbox/doc.txt"))
	stdio := e.serve("x", false).ok("episode_record_ref", map[string]any{"kind": "document", "standpoint": ada, "ref": "drive:other", "media_type": "text/plain",
		"hash_file": "inbox/doc.txt", "occurred": "2026-11-07", "basis": "stated"})
	hash := func(m map[string]any) any { return m["episode"].(map[string]any)["content"].(map[string]any)["hash"] }
	if hash(m) == nil || mustJSON(hash(m)) != mustJSON(hash(stdio)) {
		t.Fatalf("hash over HTTP %v, over stdio %v", hash(m), hash(stdio))
	}
	id := m["id"]
	before = e.snapshot()
	for _, f := range []string{secret, rel, "inbox/link"} {
		if code := c.refused("episode_observe", map[string]any{"id": id, "content_file": f}); code != "usage" {
			t.Fatalf("content_file %s: %s", f, code)
		}
	}
	if e.snapshot() != before {
		t.Fatal("a refused content_file wrote")
	}
	if obs := c.ok("episode_observe", map[string]any{"id": id, "content_file": filepath.Join(e.dir, "inbox", "doc.txt")}); !strings.Contains(mustJSON(obs), "available") {
		t.Fatalf("observe inside: %v", obs)
	}
	// A missing file inside the root is the verb's own refusal, as over stdio.
	if m, _, _ := c.call("episode_observe", map[string]any{"id": id, "content_file": "inbox/none.txt"}); !strings.Contains(mustJSON(m), "no such file") {
		t.Fatalf("missing inside: %v", m)
	}
}

// 3.8: shutdown lets a write in flight finish.
func TestServeHTTPShutdownDuringWrite(t *testing.T) {
	e := newEnv(t)
	started := make(chan struct{})
	var once sync.Once
	srv := mcp.New(mcp.Options{Root: e.dir, Version: version, Author: ada, Remote: true,
		Run: func(args []string, stdout, stderr io.Writer) int {
			if args[0] == "record" {
				once.Do(func() { close(started) })
				time.Sleep(300 * time.Millisecond)
			}
			return Execute(args, strings.NewReader(""), stdout, stderr, func() bool { return true })
		}})
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	served := make(chan error, 1)
	go func() { served <- serveHTTP(ctx, ln, srv, "") }()
	c := mustHTTPClient(t, "http://"+ln.Addr().String(), "x", "")
	type out struct {
		m     map[string]any
		isErr bool
		err   error
	}
	called := make(chan out, 1)
	go func() {
		m, isErr, err := c.call("episode_record_inline", map[string]any{"kind": "note", "standpoint": ada, "text": "in flight"})
		called <- out{m, isErr, err}
	}()
	<-started
	cancel()
	select {
	case err := <-served:
		if err != nil {
			t.Fatalf("serveHTTP: %v", err)
		}
	case <-time.After(10 * time.Second):
		t.Fatal("shutdown did not finish")
	}
	if o := <-called; o.err != nil || o.isErr {
		t.Fatalf("call in flight: %+v", o)
	}
	if eps, _ := e.ok("list")["episodes"].([]any); len(eps) != 1 {
		t.Fatalf("%d episodes", len(eps))
	}
	if r := e.run("validate"); r.code != 0 {
		t.Fatalf("validate: %+v", r)
	}
}

// syncBuffer is a bytes.Buffer safe to read while the server writes.
type syncBuffer struct {
	mu sync.Mutex
	b  bytes.Buffer
}

func (s *syncBuffer) Write(p []byte) (int, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.b.Write(p)
}

func (s *syncBuffer) String() string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.b.String()
}

// 3.3 and 3.8 through the command: tokenless loopback serves, the startup
// line, and SIGTERM exits 0.
func TestServeHTTPCommand(t *testing.T) {
	t.Setenv(EnvHTTPToken, "")
	e := newEnv(t)
	var out bytes.Buffer
	var errb syncBuffer
	exited := make(chan int, 1)
	go func() {
		exited <- Execute([]string{"serve", "--mcp", "--http", "127.0.0.1:0", "--workspace", e.dir}, strings.NewReader(""), &out, &errb, func() bool { return true })
	}()
	re := regexp.MustCompile(`over HTTP at (127\.0\.0\.1:\d+)/mcp`)
	var addr string
	for deadline := time.Now().Add(5 * time.Second); addr == "" && time.Now().Before(deadline); time.Sleep(10 * time.Millisecond) {
		if m := re.FindStringSubmatch(errb.String()); m != nil {
			addr = m[1]
		}
	}
	if addr == "" {
		t.Fatalf("no startup line: %q", errb.String())
	}
	line := errb.String()
	for _, want := range []string{version, e.dir, "no token"} {
		if !strings.Contains(line, want) {
			t.Fatalf("startup line %q lacks %q", line, want)
		}
	}
	c := mustHTTPClient(t, "http://"+addr, "x", "")
	c.ok("episode_record_inline", map[string]any{"kind": "note", "standpoint": ada, "text": "x"})
	if err := syscall.Kill(os.Getpid(), syscall.SIGTERM); err != nil {
		t.Fatal(err)
	}
	select {
	case code := <-exited:
		if code != 0 {
			t.Fatalf("exit %d: %s", code, errb.String())
		}
	case <-time.After(10 * time.Second):
		t.Fatal("SIGTERM did not stop the server")
	}
	if out.Len() != 0 {
		t.Fatalf("stdout: %q", out.String())
	}
}
