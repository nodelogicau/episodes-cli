package api

var (
	since      = param{name: "since"}
	until      = param{name: "until"}
	tz         = param{name: "tz"}
	standpoint = param{name: "standpoint"}
	kindP      = param{name: "kind"}
	container  = param{name: "container"}
	limit      = param{name: "limit", kind: integer}
)

// routes is the API: every route here is in openapi.json and nothing else
// is. Each names the read-only MCP tool whose result it serves.
var routes = []route{
	{"/api/v1/episodes", "episode_list", []param{since, until, tz, standpoint, kindP, container,
		{name: "include_withdrawn", kind: boolean}, {name: "after"}, {name: "by"}, limit}},
	{"/api/v1/episodes/{id}", "episode_show", []param{{name: "children", kind: boolean}}},
	{"/api/v1/episodes/{container}/thread", "episode_thread", nil},
	{"/api/v1/query", "episode_query", []param{{name: "text", required: true}, since, until, tz, standpoint, kindP, container, {name: "participant"}, limit}},
	{"/api/v1/validation", "validate", nil},
	{"/api/v1/status", "workspace_status", nil},
}
