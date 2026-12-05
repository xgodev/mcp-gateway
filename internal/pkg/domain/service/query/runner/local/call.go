package local

import (
	"fmt"
	"net/url"
	"strings"

	"github.com/xgodev/mcp-gateway/internal/pkg/domain/model/entity"
)

// build is the HTTP call that answers q with params, at the service whose
// base URL is base. Each param goes where q says, under its Key; a param
// that was not given goes nowhere. GET and DELETE send no body; the other
// methods send a JSON object, {} when no param goes in it. Values in the
// path, query string and headers are written with fmt.Sprint; the path ones
// are escaped. q must have passed the validator.
func build(base string, q entity.Query, params map[string]any) entity.Call {
	method := q.HTTPMethod()
	path := q.HTTPPath()
	query := url.Values{}
	call := entity.Call{Method: method, Header: map[string]string{}}
	if method != "GET" && method != "DELETE" {
		call.Body = map[string]any{}
	}
	for _, p := range q.Params {
		v, ok := params[p.Name]
		if !ok {
			continue
		}
		switch p.Location() {
		case entity.LocationPath:
			path = strings.ReplaceAll(path, "{"+p.Name+"}", url.PathEscape(fmt.Sprint(v)))
		case entity.LocationQuery:
			query.Set(p.Key(), fmt.Sprint(v))
		case entity.LocationHeader:
			call.Header[p.Key()] = fmt.Sprint(v)
		case entity.LocationBody:
			call.Body[p.Key()] = v
		}
	}
	call.URL = strings.TrimRight(base, "/") + path
	if len(query) > 0 {
		call.URL += "?" + query.Encode()
	}
	return call
}
