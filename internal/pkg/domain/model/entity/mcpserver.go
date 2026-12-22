// Package entity holds the gateway's domain entities.
package entity

import "time"

// Reason tells why a McpServer is or is not ready.
type Reason string

const (
	// ReasonRegistered is a valid registration, served by gw-mcp.
	ReasonRegistered Reason = "Registered"
	// ReasonInvalidURL is a registration whose url is not an http(s) URL with a host.
	ReasonInvalidURL Reason = "InvalidURL"
	// ReasonInvalidCatalog is a registration without plugin or queries, or repeating a name.
	ReasonInvalidCatalog Reason = "InvalidCatalog"
	// ReasonDuplicatePlugin is a plugin an older valid registration already has, when either is type mcp.
	ReasonDuplicatePlugin Reason = "DuplicatePlugin"
	// ReasonDuplicateQuery is a query name an older valid registration already has.
	ReasonDuplicateQuery Reason = "DuplicateQuery"
	// ReasonInvalidRoute is a query whose method, path or params do not make a valid call.
	ReasonInvalidRoute Reason = "InvalidRoute"
)

// Type is how gw-mcp serves a registration.
type Type string

const (
	// TypeMCP is a service that speaks MCP itself: gw-mcp proxies /<plugin> to its url.
	TypeMCP Type = "mcp"
	// TypeREST is a service that only speaks REST: gw-mcp serves list_queries and
	// run_query and calls each query at <url><path> (default POST <url>/queries/<name>).
	TypeREST Type = "rest"
)

// McpServer is the registration of one plugin's service: where it answers,
// how, and, for TypeREST, which queries it answers.
type McpServer struct {
	Namespace  string
	Name       string
	Generation int64
	CreatedAt  time.Time
	Plugin     string
	// Domain is the business domain of the queries (TypeREST).
	Domain string
	// Description is what the queries are about, told to whoever connects to the plugin.
	Description string
	URL         string
	Type        Type
	Queries     []Query
	Status      Status
}

// Key identifies the registration in the cluster: namespace/name.
func (b *McpServer) Key() string {
	return b.Namespace + "/" + b.Name
}

// Query is one business question a service answers, and the HTTP call that
// answers it. Method and Path are empty when the service follows the default
// route: POST /queries/<name>.
type Query struct {
	Name     string
	Question string
	Method   string
	Path     string
	Params   []Param
}

// HTTPMethod is the method gw-mcp calls the query with: Method, or POST.
func (q Query) HTTPMethod() string {
	if q.Method == "" {
		return "POST"
	}
	return q.Method
}

// HTTPPath is the route added to the service url: Path, or /queries/<name>.
// A {param} in it takes the value of that path param.
func (q Query) HTTPPath() string {
	if q.Path == "" {
		return "/queries/" + q.Name
	}
	return q.Path
}

// Location is where a param goes in the call.
type Location string

const (
	// LocationPath fills the {param} of the path.
	LocationPath Location = "path"
	// LocationQuery goes in the query string.
	LocationQuery Location = "query"
	// LocationBody goes in the JSON body.
	LocationBody Location = "body"
	// LocationHeader goes in a header.
	LocationHeader Location = "header"
)

// Param is one input of a query. In and As are empty when the param goes in
// the body under its own name.
type Param struct {
	Name     string
	Type     string
	Required bool
	In       Location
	As       string
}

// Location is where the param goes: In, or the body.
func (p Param) Location() Location {
	if p.In == "" {
		return LocationBody
	}
	return p.In
}

// Key is the param's name in the service: As, or Name.
func (p Param) Key() string {
	if p.As == "" {
		return p.Name
	}
	return p.As
}

// Call is the HTTP request that answers a query. A nil Body sends no body.
type Call struct {
	Method string
	URL    string
	Header map[string]string
	Body   map[string]any
}

// Status is the gateway's verdict on a registration.
type Status struct {
	Ready              bool
	Reason             Reason
	Message            string
	ObservedGeneration int64
}

// Domain is one business domain of a plugin and what it has.
type Domain struct {
	Name        string
	Description string
}

// Serving tells whether gw-mcp serves the registration: the controller found
// it valid in its current generation.
func (b *McpServer) Serving() bool {
	return b.Status.Ready && b.Status.ObservedGeneration == b.Generation
}
