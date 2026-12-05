package mcp

import (
	"context"
	"encoding/json"
	"fmt"
	"reflect"
	"strings"

	sdk "github.com/modelcontextprotocol/go-sdk/mcp"
)

// CallRead runs the read-only tool name with args, as an MCP call would, and
// returns its structured result: the verb's --json output. isError reports
// an error result, whose value is then {"error": {"code", "message"}}. err
// is a failure to call at all, including naming a tool that is not
// read-only, which never runs. It serves the REST views, so each view's
// value is its tool's by construction.
func (s *Server) CallRead(ctx context.Context, name string, args map[string]any) (value map[string]any, isError bool, err error) {
	var d *Tool
	for i := range toolDefs {
		if toolDefs[i].Name == name {
			d = &toolDefs[i]
		}
	}
	if d == nil || d.Writes || d.Annotations == nil || !d.Annotations.ReadOnlyHint {
		return nil, false, fmt.Errorf("%s is not a read-only tool", name)
	}
	usage := func(msg string) (map[string]any, bool, error) {
		return map[string]any{"error": map[string]any{"code": "usage", "message": msg}}, true, nil
	}
	for _, r := range d.Required {
		if v, ok := args[r]; !ok || v == "" {
			return usage("missing required argument " + r)
		}
	}
	raw, err := json.Marshal(args)
	if err != nil {
		return nil, false, err
	}
	in := reflect.New(reflect.TypeOf(d.Input))
	dec := json.NewDecoder(strings.NewReader(string(raw)))
	dec.DisallowUnknownFields()
	if err := dec.Decode(in.Interface()); err != nil {
		return usage(err.Error())
	}
	res := s.call(ctx, nil, d, in.Elem().Interface())
	return structured(res)
}

// structured reads a tool result back as a JSON object.
func structured(res *sdk.CallToolResult) (map[string]any, bool, error) {
	if res.StructuredContent == nil {
		msg := "no result"
		if len(res.Content) > 0 {
			if tc, ok := res.Content[0].(*sdk.TextContent); ok {
				msg = strings.TrimPrefix(tc.Text, "runtime: ")
			}
		}
		return map[string]any{"error": map[string]any{"code": "runtime", "message": msg}}, true, nil
	}
	b, err := json.Marshal(res.StructuredContent)
	if err != nil {
		return nil, false, err
	}
	var v map[string]any
	if err := json.Unmarshal(b, &v); err != nil {
		return nil, false, err
	}
	return v, res.IsError, nil
}
