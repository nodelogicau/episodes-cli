// serve --mcp: the reference tool set over MCP (change add-mcp-server, #32).

package cli

import (
	"context"
	"crypto/subtle"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	sdk "github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/spf13/cobra"

	"github.com/nodelogicau/episodes-cli/internal/api"
	"github.com/nodelogicau/episodes-cli/internal/mcp"
	"github.com/nodelogicau/episodes-cli/internal/prov"
	"github.com/nodelogicau/episodes-cli/internal/store"
)

// EnvHTTPToken is the bearer token an HTTP server requires.
const EnvHTTPToken = "EPISODES_HTTP_TOKEN"

// shutdownGrace is how long calls in flight may run after SIGTERM.
const shutdownGrace = 30 * time.Second

func (a *app) serveCmd() *cobra.Command {
	var useMCP, useAPI, conversation bool
	var author, harness, mdl, httpAddr, tokenFile string
	cmd := &cobra.Command{
		Use:   "serve [--mcp] [--api] [--author A] [--harness H] [--model M] [--conversation-tools] [--http ADDR [--http-token-file F]]",
		Short: "Serve this workspace to an MCP client over stdio or HTTP: the format's reference tool set",
		Long: `Run a Model Context Protocol server, bound to one workspace (found as
every verb finds it), over stdio, or over Streamable HTTP with --http. It
exposes the Episodes Format's reference tool set, one tool per verb:
episode_record_inline, episode_record_ref, act_attest, episode_observe,
episode_redact, episode_show, episode_list, episode_query, episode_thread,
validate and workspace_status. A tool runs its verb, so its result is the
verb's --json output and its refusals are the verb's.

The author, harness and clock are bound here, and no tool takes them: the
author from --author, then $` + prov.EnvAuthor + `, then defaults.source.author; the
harness from --harness, then $` + prov.EnvHarness + `, then defaults.source.harness,
then the client's name. A writing tool may pass model. $` + EnvNow + ` is ignored:
every timestamp and id comes from the clock.

conversation_start and conversation_turn are listed only with
--conversation-tools. A harness should record turns from its own transcript,
through a hook calling the conversation verbs, not by a model re-typing them.

Resources episode://{id} and episode://{id}/thread read as show and thread,
and subscribers are told when observe or redact changes one. Over stdio,
stdout carries only the protocol; diagnostics go to stderr.

HTTP: --http ADDR (host:port; ":8080" means every interface) serves MCP
Streamable HTTP at /mcp. Every session shares the workspace, one call at a
time. Each request to /mcp must carry "Authorization: Bearer <token>", the
token read from --http-token-file (trimmed) or else $` + EnvHTTPToken + `; never
from a flag value. With no token, the server listens only on loopback
(127.0.0.1, ::1 or localhost) and refuses any other address. GET /healthz
answers {"status":"ok","version":...} without the token, for readiness
probes; every other path is 404. A session whose client gives no name is
recorded with the harness "http". Over HTTP, hash_file and content_file
must lie inside the workspace root once symlinks are evaluated. On SIGTERM
or SIGINT the server stops accepting connections, lets calls in flight
finish for up to 30s, and exits 0. TLS is left to a proxy in front.

REST: --api (which needs --http) also serves read-only REST views under
/api/v1/ on the same listener — episodes, one episode, a thread, query,
validation and status — each the result of the matching read-only tool, as
plain GET resources for a client that needs no model. GET
/api/v1/openapi.json describes them. --api works with or without --mcp. The
token guards /api/ as it guards /mcp; without a token, /api/ answers only
requests addressed to loopback. An episodes-cli extension, not part of the
Episodes Format.

  EPISODES_HTTP_TOKEN=... episodes serve --mcp --http :8080 --workspace /data`,
		Args: cobra.NoArgs,
		RunE: a.run(func(cmd *cobra.Command, args []string) error {
			if !useMCP && !useAPI {
				return usageErr("serve needs --mcp or --api")
			}
			if useAPI && httpAddr == "" {
				return usageErr("--api needs --http")
			}
			if tokenFile != "" && httpAddr == "" {
				return usageErr("--http-token-file requires --http")
			}
			var token string
			if httpAddr != "" {
				var err error
				if token, err = a.httpToken(tokenFile); err != nil {
					return err
				}
				if err := checkHTTPAddr(httpAddr, token); err != nil {
					return err
				}
			}
			ws, err := a.openWorkspace()
			if err != nil {
				return err
			}
			if a.getenv(EnvNow) != "" {
				fmt.Fprintf(a.stderr, "episodes serve: %s is ignored; timestamps and ids come from the clock\n", EnvNow)
			}
			srv := a.newMCPServer(ws, author, harness, mdl, conversation, httpAddr != "")
			ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
			defer stop()
			if httpAddr != "" {
				ln, err := net.Listen("tcp", httpAddr)
				if err != nil {
					return err
				}
				need := "a token is required"
				if token == "" {
					need = "no token (loopback only)"
				}
				var apiH http.Handler
				var paths []string
				if useMCP {
					paths = append(paths, "/mcp")
				}
				if useAPI {
					apiH = api.Handler(srv.CallRead, version)
					paths = append(paths, "/api/v1/")
				}
				at := make([]string, len(paths))
				for i, p := range paths {
					at[i] = ln.Addr().String() + p
				}
				fmt.Fprintf(a.stderr, "episodes %s serving %s over HTTP at %s (found by %s); %s\n", version, ws.Root, strings.Join(at, " and "), ws.FoundBy, need)
				return serveHTTPWith(ctx, ln, srv, httpMux(srv, token, useMCP, apiH))
			}
			fmt.Fprintf(a.stderr, "episodes %s serving %s over stdio (found by %s)\n", version, ws.Root, ws.FoundBy)
			return srv.Run(ctx, &sdk.StdioTransport{})
		}),
	}
	cmd.Flags().BoolVar(&useMCP, "mcp", false, "speak MCP: over stdio, or over HTTP with --http")
	cmd.Flags().BoolVar(&useAPI, "api", false, "serve the read-only REST views under /api/v1/ (needs --http)")
	cmd.Flags().StringVar(&httpAddr, "http", "", "serve MCP Streamable HTTP at host:port/mcp instead of stdio")
	cmd.Flags().StringVar(&tokenFile, "http-token-file", "", "a file holding the bearer token for --http (default: $"+EnvHTTPToken+")")
	cmd.Flags().StringVar(&author, "author", "", "source.author for every write (default: $"+prov.EnvAuthor+", then defaults.source.author)")
	cmd.Flags().StringVar(&harness, "harness", "", "source.harness for every write (default: $"+prov.EnvHarness+", then defaults.source.harness, then the client's name)")
	cmd.Flags().StringVar(&mdl, "model", "", "source.model when a call gives none (default: $"+prov.EnvModel+", then defaults.source.model)")
	cmd.Flags().BoolVar(&conversation, "conversation-tools", false, "also list conversation_start and conversation_turn")
	return cmd
}

// newMCPServer binds a server to ws: attribution resolved once (design D4),
// and each call run in-process with EPISODES_NOW hidden (D3).
func (a *app) newMCPServer(ws *store.Workspace, author, harness, mdl string, conversation, remote bool) *mcp.Server {
	src := prov.Resolve(ws.Config.Defaults.Source.Source(), prov.Explicit{Author: author, Harness: harness, Model: mdl})
	getenv := a.getenv
	hide := func(k string) string {
		if k == EnvNow {
			return ""
		}
		return getenv(k)
	}
	return mcp.New(mcp.Options{
		Root: ws.Root, Version: version, Author: src.Author, Harness: src.Harness, Model: src.Model,
		ConversationTools: conversation, Remote: remote,
		Run: func(args []string, stdout, stderr io.Writer) int {
			return ExecuteWith(Options{Getenv: hide}, args, strings.NewReader(""), stdout, stderr, func() bool { return true })
		},
	})
}

// httpToken is the bearer token: the file's trimmed contents, else
// $EPISODES_HTTP_TOKEN. An empty token is none.
func (a *app) httpToken(file string) (string, error) {
	if file != "" {
		b, err := os.ReadFile(file)
		if err != nil {
			return "", usageErr("--http-token-file: %v", err)
		}
		if t := strings.TrimSpace(string(b)); t != "" {
			return t, nil
		}
	}
	return strings.TrimSpace(a.getenv(EnvHTTPToken)), nil
}

// checkHTTPAddr refuses a malformed address, and a tokenless one off
// loopback.
func checkHTTPAddr(addr, token string) error {
	host, _, err := net.SplitHostPort(addr)
	if err != nil {
		return usageErr("--http: %v", err)
	}
	if token != "" {
		return nil
	}
	if ip := net.ParseIP(host); host == "localhost" || (ip != nil && ip.IsLoopback()) {
		return nil
	}
	return usageErr("--http %s: a token is required off loopback; set $%s or --http-token-file, or listen on 127.0.0.1", addr, EnvHTTPToken)
}

// httpHandler routes /mcp, behind the token, and /healthz; anything else is
// 404.
func httpHandler(srv *mcp.Server, token string) http.Handler {
	return httpMux(srv, token, true, nil)
}

// httpMux routes /mcp when useMCP, the REST views under /api/ when apiH is
// set, both behind the token, and /healthz; anything else is 404.
func httpMux(srv *mcp.Server, token string, useMCP bool, apiH http.Handler) http.Handler {
	mux := http.NewServeMux()
	if useMCP {
		h := sdk.NewStreamableHTTPHandler(func(*http.Request) *sdk.Server { return srv.SDK() }, nil)
		mux.Handle("/mcp", bearer(token, h))
	}
	if apiH != nil {
		mux.Handle("/api/", api.Guard(token, apiH))
	}
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]string{"status": "ok", "version": version})
	})
	mux.Handle("/", http.NotFoundHandler())
	return mux
}

// bearer lets a request through only with Authorization: Bearer <token>,
// compared in constant time. An empty token lets every request through.
func bearer(token string, next http.Handler) http.Handler {
	if token == "" {
		return next
	}
	want := []byte(token)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		got := r.Header.Get("Authorization")
		scheme, cred, ok := strings.Cut(got, " ")
		if !ok || !strings.EqualFold(scheme, "Bearer") || subtle.ConstantTimeCompare([]byte(strings.TrimSpace(cred)), want) != 1 {
			w.Header().Set("WWW-Authenticate", `Bearer realm="episodes"`)
			http.Error(w, "unauthorized", http.StatusUnauthorized)
			return
		}
		next.ServeHTTP(w, r)
	})
}

// serveHTTP serves on ln until ctx ends, then shuts down: no new
// connections, calls in flight finish within shutdownGrace, sessions are
// closed, and it returns nil.
func serveHTTP(ctx context.Context, ln net.Listener, srv *mcp.Server, token string) error {
	return serveHTTPWith(ctx, ln, srv, httpHandler(srv, token))
}

// serveHTTPWith is serveHTTP for a handler already built.
func serveHTTPWith(ctx context.Context, ln net.Listener, srv *mcp.Server, h http.Handler) error {
	hs := &http.Server{Handler: h, ReadHeaderTimeout: 10 * time.Second}
	errc := make(chan error, 1)
	go func() { errc <- hs.Serve(ln) }()
	select {
	case err := <-errc:
		return err
	case <-ctx.Done():
	}
	sctx, cancel := context.WithTimeout(context.Background(), shutdownGrace)
	defer cancel()
	hs.SetKeepAlivesEnabled(false)
	done := make(chan error, 1)
	go func() { done <- hs.Shutdown(sctx) }()
	_ = srv.Drain(sctx)
	// Give the responses to drained calls a moment to be written before
	// closing the sessions whose streams would hold Shutdown open.
	select {
	case err := <-done:
		return shutdownErr(err)
	case <-time.After(250 * time.Millisecond):
	}
	srv.CloseSessions()
	if err := <-done; err != nil {
		_ = hs.Close()
	}
	return shutdownErr(<-errc)
}

func shutdownErr(err error) error {
	if err == nil || errors.Is(err, http.ErrServerClosed) || errors.Is(err, context.DeadlineExceeded) {
		return nil
	}
	return err
}
