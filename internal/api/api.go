// Package api serves the read-only REST views under /api/v1/: the MCP
// read-only tools' results as plain GET resources, for a client that needs no
// model. Each view runs its tool in-process, so its value is the tool's, which
// is the verb's --json output. It is an episodes-cli extension, not part of
// the Episodes Format.
//
// Conventions, shared with the other memory stores' servers: bodies are the
// tools' JSON; errors are {"error": {"code", "message"}} with the CLI's
// codes; each response carries an ETag hashed from its body and revalidates
// with If-None-Match; only GET and HEAD are allowed; query parameters are
// strict; /api/v1/openapi.json describes the routes.
package api

import (
	"bytes"
	"context"
	"crypto/sha256"
	"crypto/subtle"
	_ "embed"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net"
	"net/http"
	"net/url"
	"slices"
	"strconv"
	"strings"
)

//go:embed openapi.json
var openapiDoc []byte

// Caller calls a read-only tool in-process and returns its structured
// result; isError marks an error result, {"error": {"code", "message"}}. A
// non-nil error is a failure to call at all.
type Caller func(ctx context.Context, tool string, args map[string]any) (value map[string]any, isError bool, err error)

type kind int

const (
	text kind = iota
	boolean
	integer
)

// param is one query parameter: its name in the URL, the tool argument it
// fills (the same name when arg is empty), its kind, and whether it may
// repeat (filling a list) or is required.
type param struct {
	name     string
	arg      string
	kind     kind
	repeat   bool
	required bool
}

func (p param) argName() string {
	if p.arg != "" {
		return p.arg
	}
	return p.name
}

// route is one view: a path pattern whose wildcards fill tool arguments of
// the same name, the tool it calls, and the query parameters it accepts.
type route struct {
	pattern string
	tool    string
	params  []param
}

// openapiPath is served from the embedded document, not the route table.
const openapiPath = "/api/v1/openapi.json"

// Handler serves every route under /api/, calling tools through call.
// version fills in the document's info.version.
func Handler(call Caller, version string) http.Handler {
	mux := http.NewServeMux()
	for _, rt := range routes {
		mux.HandleFunc(rt.pattern, func(w http.ResponseWriter, r *http.Request) {
			if !allowed(w, r) {
				return
			}
			q, err := strict(r.URL.RawQuery, rt.params)
			if err != nil {
				writeErr(w, http.StatusBadRequest, "usage", err.Error())
				return
			}
			args := arguments(rt, q, r.PathValue)
			v, isErr, err := call(r.Context(), rt.tool, args)
			if err != nil {
				writeErr(w, http.StatusInternalServerError, "runtime", err.Error())
				return
			}
			if isErr {
				code, msg := errorOf(v)
				writeErr(w, statusOf(code), code, msg)
				return
			}
			writeJSON(w, r, v)
		})
	}
	doc := document(version)
	mux.HandleFunc(openapiPath, func(w http.ResponseWriter, r *http.Request) {
		if !allowed(w, r) {
			return
		}
		if _, err := strict(r.URL.RawQuery, nil); err != nil {
			writeErr(w, http.StatusBadRequest, "usage", err.Error())
			return
		}
		writeJSON(w, r, doc)
	})
	mux.HandleFunc("/api/", func(w http.ResponseWriter, r *http.Request) {
		writeErr(w, http.StatusNotFound, "not_found", "no such view: "+r.URL.Path)
	})
	return mux
}

// arguments builds the tool's arguments from the path and the (already
// checked) query.
func arguments(rt route, q url.Values, path func(string) string) map[string]any {
	args := map[string]any{}
	for _, seg := range strings.Split(rt.pattern, "/") {
		if strings.HasPrefix(seg, "{") && strings.HasSuffix(seg, "}") {
			name := strings.Trim(seg, "{}")
			args[name] = path(name)
		}
	}
	for _, p := range rt.params {
		vs, ok := q[p.name]
		if !ok {
			continue
		}
		switch {
		case p.repeat:
			args[p.argName()] = vs
		case p.kind == boolean:
			args[p.argName()] = vs[0] == "true"
		case p.kind == integer:
			n, _ := strconv.Atoi(vs[0])
			args[p.argName()] = n
		default:
			args[p.argName()] = vs[0]
		}
	}
	return args
}

// errorOf reads an error result's code and message; a malformed one is a
// runtime fault.
func errorOf(v map[string]any) (code, message string) {
	e, _ := v["error"].(map[string]any)
	code, _ = e["code"].(string)
	message, _ = e["message"].(string)
	if code == "" {
		return "runtime", "malformed error result"
	}
	return code, message
}

// statusOf maps an error code to its HTTP status.
func statusOf(code string) int {
	switch code {
	case "usage", "invalid":
		return http.StatusBadRequest
	case "not_found":
		return http.StatusNotFound
	}
	return http.StatusInternalServerError
}

// writeErr writes the JSON error body every view uses.
func writeErr(w http.ResponseWriter, status int, code, message string) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(map[string]any{"error": map[string]string{"code": code, "message": message}})
}

// Guard puts h behind the server's token. With a token, a request without
// "Authorization: Bearer <token>" gets a JSON 401, compared in constant time
// over hashes so the lengths leak nothing. Without one, the server listens
// only on loopback, so a request whose Host is not loopback was steered
// there by DNS rebinding, and gets 403.
func Guard(token string, h http.Handler) http.Handler {
	if token == "" {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			host := r.Host
			if hh, _, err := net.SplitHostPort(host); err == nil {
				host = hh
			}
			switch strings.ToLower(strings.Trim(host, "[]")) {
			case "127.0.0.1", "::1", "localhost":
				h.ServeHTTP(w, r)
				return
			}
			writeErr(w, http.StatusForbidden, "forbidden", "a server without a token answers only requests addressed to loopback")
		})
	}
	want := sha256.Sum256([]byte(token))
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		got := ""
		if scheme, cred, ok := strings.Cut(r.Header.Get("Authorization"), " "); ok && strings.EqualFold(scheme, "Bearer") {
			got = strings.TrimSpace(cred)
		}
		sum := sha256.Sum256([]byte(got))
		if got == "" || subtle.ConstantTimeCompare(sum[:], want[:]) != 1 {
			w.Header().Set("WWW-Authenticate", `Bearer realm="episodes"`)
			writeErr(w, http.StatusUnauthorized, "unauthorized", "a bearer token is required")
			return
		}
		h.ServeHTTP(w, r)
	})
}

// document is the embedded OpenAPI document with info.version filled in.
func document(version string) any {
	var doc map[string]any
	if err := json.Unmarshal(openapiDoc, &doc); err != nil {
		panic(fmt.Sprintf("api: embedded openapi.json: %v", err))
	}
	if info, ok := doc["info"].(map[string]any); ok && version != "" {
		info["version"] = version
	}
	return doc
}

func allowed(w http.ResponseWriter, r *http.Request) bool {
	if r.Method == http.MethodGet || r.Method == http.MethodHead {
		return true
	}
	w.Header().Set("Allow", "GET, HEAD")
	writeErr(w, http.StatusMethodNotAllowed, "method_not_allowed", r.Method+" is not allowed; the API is read-only")
	return false
}

// strict parses raw against the declared parameters: an unknown name, a
// non-repeatable one given twice, a missing required one, or a value of the
// wrong kind is refused.
func strict(raw string, params []param) (url.Values, error) {
	q, err := url.ParseQuery(raw)
	if err != nil {
		return nil, fmt.Errorf("malformed query: %v", err)
	}
	byName := map[string]param{}
	for _, p := range params {
		byName[p.name] = p
	}
	names := make([]string, 0, len(q))
	for n := range q {
		names = append(names, n)
	}
	slices.Sort(names)
	for _, n := range names {
		p, ok := byName[n]
		if !ok {
			return nil, fmt.Errorf("unknown parameter %q", n)
		}
		vs := q[n]
		if len(vs) > 1 && !p.repeat {
			return nil, fmt.Errorf("parameter %q given %d times; it takes one value", n, len(vs))
		}
		for _, v := range vs {
			switch p.kind {
			case boolean:
				if v != "true" && v != "false" {
					return nil, fmt.Errorf("parameter %q must be true or false, got %q", n, v)
				}
			case integer:
				if i, err := strconv.Atoi(v); err != nil || i < 0 {
					return nil, fmt.Errorf("parameter %q must be a non-negative integer, got %q", n, v)
				}
			}
		}
	}
	for _, p := range params {
		if p.required && q.Get(p.name) == "" {
			return nil, fmt.Errorf("parameter %q is required", p.name)
		}
	}
	return q, nil
}

// writeJSON renders v compactly and serves it with an ETag hashed from the
// body, answering a matching If-None-Match with 304.
func writeJSON(w http.ResponseWriter, r *http.Request, v any) {
	var b bytes.Buffer
	enc := json.NewEncoder(&b)
	enc.SetEscapeHTML(false)
	if err := enc.Encode(v); err != nil {
		writeErr(w, http.StatusInternalServerError, "runtime", err.Error())
		return
	}
	sum := sha256.Sum256(b.Bytes())
	etag := `"` + hex.EncodeToString(sum[:16]) + `"`
	h := w.Header()
	h.Set("ETag", etag)
	h.Set("Cache-Control", "no-cache")
	if matches(r.Header.Get("If-None-Match"), etag) {
		w.WriteHeader(http.StatusNotModified)
		return
	}
	h.Set("Content-Type", "application/json; charset=utf-8")
	h.Set("Content-Length", strconv.Itoa(b.Len()))
	w.WriteHeader(http.StatusOK)
	if r.Method != http.MethodHead {
		_, _ = w.Write(b.Bytes())
	}
}

// matches reports whether an If-None-Match header names etag. Comparison is
// weak, as RFC 9110 requires for If-None-Match.
func matches(header, etag string) bool {
	for _, t := range strings.Split(header, ",") {
		t = strings.TrimPrefix(strings.TrimSpace(t), "W/")
		if t == "*" || t == etag {
			return true
		}
	}
	return false
}

// Routes lists every path the API serves, for checking the document.
func Routes() []string {
	out := []string{openapiPath}
	for _, rt := range routes {
		out = append(out, rt.pattern)
	}
	return out
}

// Tools lists the tool each route calls, for checking they are read-only.
func Tools() []string {
	var out []string
	for _, rt := range routes {
		out = append(out, rt.tool)
	}
	return out
}
