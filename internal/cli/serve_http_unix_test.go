//go:build unix

package cli

import (
	"bytes"
	"os"
	"regexp"
	"strings"
	"sync"
	"syscall"
	"testing"
	"time"
)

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
