// Package mcp serves a workspace over the Model Context Protocol, exposing
// the Episodes Format's Reference Tool Set (change add-mcp-server, #32).
//
// A tool runs its verb in-process through a Runner (design D1): the verb's
// --json output is the result and its error envelope the refusal, so the
// two cannot drift. This package never imports internal/cli; serve passes
// the Runner in.
package mcp

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"strings"
	"sync"

	sdk "github.com/modelcontextprotocol/go-sdk/mcp"

	skill "github.com/nodelogicau/episodes-cli/skills"
)

// Runner runs the CLI with args and returns its exit code, as cli.Execute
// does, with the server's environment applied.
type Runner func(args []string, stdout, stderr io.Writer) int

// Options bind a server when it starts (design D4).
type Options struct {
	Root    string // the workspace root, passed as --workspace to every call
	Version string
	// Author, Harness and Model are the resolved source. An empty harness
	// falls back to the connected client's name.
	Author, Harness, Model string
	// ConversationTools lists conversation_start and conversation_turn
	// (design D9).
	ConversationTools bool
	// Remote marks a server reached over HTTP (change http-transport): files
	// it reads must lie inside Root, and a nameless client's harness is
	// RemoteHarness.
	Remote bool
	Run    Runner
}

// RemoteHarness is source.harness for a remote session whose handshake
// names no client, so a remote write is never the person's own.
const RemoteHarness = "http"

// Server is one workspace served over MCP.
type Server struct {
	o   Options
	mu  sync.Mutex // one call at a time (design D7)
	srv *sdk.Server

	// gm guards the shutdown gate: calls in flight, and whether new ones
	// are refused.
	gm       sync.Mutex
	inflight int
	closing  bool
	idle     chan struct{}
}

// New builds a server with its tools and resources registered.
func New(o Options) *Server {
	s := &Server{o: o}
	s.srv = sdk.NewServer(&sdk.Implementation{Name: "episodes", Version: o.Version}, &sdk.ServerOptions{
		Instructions:       s.Instructions(),
		SubscribeHandler:   func(context.Context, *sdk.SubscribeRequest) error { return nil },
		UnsubscribeHandler: func(context.Context, *sdk.UnsubscribeRequest) error { return nil },
	})
	for i := range toolDefs {
		d := &toolDefs[i]
		if d.Conversation && !o.ConversationTools {
			continue
		}
		d.add(s, d)
	}
	s.addResources()
	s.srv.AddPrompt(&sdk.Prompt{Name: PromptName, Description: "The episodes discipline: record only what has happened, never interpret, act only on an explicit request, redact only what was asked."},
		func(context.Context, *sdk.GetPromptRequest) (*sdk.GetPromptResult, error) {
			return &sdk.GetPromptResult{Description: "episodes discipline", Messages: []*sdk.PromptMessage{{Role: "user", Content: &sdk.TextContent{Text: s.Instructions()}}}}, nil
		})
	return s
}

// SDK is the underlying server, for tests that connect in memory.
func (s *Server) SDK() *sdk.Server { return s.srv }

// Run serves until the client disconnects or ctx ends.
func (s *Server) Run(ctx context.Context, t sdk.Transport) error { return s.srv.Run(ctx, t) }

// PromptName is the prompt that carries the same text as instructions.
const PromptName = "episodes-discipline"

// Instructions is the text sent at initialize and by the prompt: a header
// binding the workspace, then the embedded skill's body (change
// add-episodes-skill). The skill names tools, so no command-to-tool
// preamble is needed.
func (s *Server) Instructions() string {
	return "This server is bound to the Episodes workspace at " + s.o.Root + ". " +
		"Every result equals the CLI's --json output for the same verb. " +
		"The author, harness and clock are bound by this server: no tool takes them. " +
		"Everything you write lands as YAML files for a person to review through git.\n\n" +
		strings.TrimLeft(string(skill.Core().Body()), "\n")
}

// exec runs one verb under the lock and returns its streams and exit code.
// Once Shutdown has begun, it refuses to start another.
func (s *Server) exec(args []string) (stdout, stderr []byte, code int) {
	if !s.enter() {
		return nil, []byte(`{"error":{"code":"runtime","message":"the server is shutting down"}}`), 1
	}
	defer s.leave()
	s.mu.Lock()
	defer s.mu.Unlock()
	var out, errb bytes.Buffer
	code = s.o.Run(args, &out, &errb)
	return out.Bytes(), errb.Bytes(), code
}

func (s *Server) enter() bool {
	s.gm.Lock()
	defer s.gm.Unlock()
	if s.closing {
		return false
	}
	s.inflight++
	return true
}

func (s *Server) leave() {
	s.gm.Lock()
	defer s.gm.Unlock()
	s.inflight--
	if s.inflight == 0 && s.idle != nil {
		close(s.idle)
		s.idle = nil
	}
}

// Drain refuses new calls and waits for those in flight to finish, or for
// ctx to end.
func (s *Server) Drain(ctx context.Context) error {
	s.gm.Lock()
	s.closing = true
	var wait chan struct{}
	if s.inflight > 0 {
		wait = make(chan struct{})
		s.idle = wait
	}
	s.gm.Unlock()
	if wait == nil {
		return nil
	}
	select {
	case <-wait:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

// CloseSessions closes every session, so that no stream holds a transport
// open.
func (s *Server) CloseSessions() {
	for ss := range s.srv.Sessions() {
		_ = ss.Close()
	}
}

// verbArgs is a verb's full argument list: the verb, its flags, the bound
// workspace and --json, attribution for a writer, then -- and positionals
// (design D2).
func (s *Server) verbArgs(req *sdk.CallToolRequest, d *Tool, b built) []string {
	args := append([]string{}, d.Verb...)
	args = append(args, b.flags...)
	args = append(args, "--workspace="+s.o.Root, "--json")
	if d.Writes {
		if s.o.Author != "" {
			args = append(args, "--author="+s.o.Author)
		}
		if h := s.harness(req); h != "" {
			args = append(args, "--harness="+h)
		}
		if !b.set["model"] && s.o.Model != "" {
			args = append(args, "--model="+s.o.Model)
		}
	}
	if len(b.pos) > 0 {
		args = append(args, "--")
		args = append(args, b.pos...)
	}
	return args
}

// harness is the bound harness, else the connected client's name, else,
// for a remote server, RemoteHarness.
func (s *Server) harness(req *sdk.CallToolRequest) string {
	if s.o.Harness != "" {
		return s.o.Harness
	}
	if req != nil && req.Session != nil {
		if p := req.Session.InitializeParams(); p != nil && p.ClientInfo != nil {
			if n := strings.TrimSpace(p.ClientInfo.Name); n != "" {
				return n
			}
		}
	}
	if s.o.Remote {
		return RemoteHarness
	}
	return ""
}

// result turns a verb's run into a tool result (design D1).
func result(stdout, stderr []byte, code int) *sdk.CallToolResult {
	var env struct {
		Error *struct {
			Code    string `json:"code"`
			Message string `json:"message"`
		} `json:"error"`
	}
	if code != 0 && json.Unmarshal(stderr, &env) == nil && env.Error != nil {
		return &sdk.CallToolResult{
			IsError:           true,
			Content:           []sdk.Content{&sdk.TextContent{Text: env.Error.Code + ": " + env.Error.Message}},
			StructuredContent: map[string]any{"error": map[string]any{"code": env.Error.Code, "message": env.Error.Message}},
		}
	}
	var m map[string]any
	if err := json.Unmarshal(stdout, &m); err != nil {
		msg := strings.TrimSpace(string(stderr))
		if msg == "" {
			msg = "no result"
		}
		return &sdk.CallToolResult{IsError: true, Content: []sdk.Content{&sdk.TextContent{Text: "runtime: " + msg}}}
	}
	// A verdict with its report on stdout and no error envelope, such as
	// validate's exit 4, is a result.
	return &sdk.CallToolResult{
		Content:           []sdk.Content{&sdk.TextContent{Text: strings.TrimSpace(string(stdout))}},
		StructuredContent: m,
	}
}

// call runs a tool: build its arguments, run its verb, notify subscribers.
func (s *Server) call(ctx context.Context, req *sdk.CallToolRequest, d *Tool, in any) *sdk.CallToolResult {
	b, err := build(in, s.o.Root, s.o.Remote)
	if err != nil {
		return &sdk.CallToolResult{IsError: true, Content: []sdk.Content{&sdk.TextContent{Text: "usage: " + err.Error()}},
			StructuredContent: map[string]any{"error": map[string]any{"code": "usage", "message": err.Error()}}}
	}
	out, errb, code := s.exec(s.verbArgs(req, d, b))
	res := result(out, errb, code)
	if d.Notify && !res.IsError && len(b.pos) == 1 {
		s.notify(ctx, b.pos[0])
	}
	return res
}
