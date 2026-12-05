// Package resty forwards a query to its service over HTTP/JSON.
package resty

import (
	"context"
	"net/http"

	"github.com/go-resty/resty/v2"
	"github.com/xgodev/boost/model/errors"

	"github.com/xgodev/mcp-gateway/internal/pkg/domain/model/entity"
	"github.com/xgodev/mcp-gateway/internal/pkg/domain/service/query/forwarder"
)

// maxErrorBody caps how much of a failed answer goes into the error.
const maxErrorBody = 512

type service struct {
	client *resty.Client
}

// New provides the forwarder over the resty client "queryForwarder".
// @Provide(index=0)
// @Inject(index=0, name=queryForwarder, plugins=[log, otel])
func New(client *resty.Client) forwarder.Service {
	return &service{client: client}
}

func (s *service) Forward(ctx context.Context, name string, call entity.Call) ([]byte, error) {
	req := s.client.R().
		SetContext(ctx).
		SetHeader("Accept", "application/json").
		SetHeaders(call.Header)
	if call.Body != nil {
		req.SetHeader("Content-Type", "application/json").SetBody(call.Body)
	}
	resp, err := req.Execute(call.Method, call.URL)
	if err != nil {
		return nil, errors.Wrap(err, errors.Internalf("calling query %q at %s", name, call.URL))
	}
	body := resp.Body()
	if resp.IsSuccess() {
		return body, nil
	}
	why := string(body)
	if len(why) > maxErrorBody {
		why = why[:maxErrorBody]
	}
	switch resp.StatusCode() {
	case http.StatusNotFound:
		return nil, errors.NotFoundf("query %q at %s: %s", name, call.URL, why)
	case http.StatusBadRequest, http.StatusUnprocessableEntity:
		return nil, errors.BadRequestf("query %q: %s", name, why)
	default:
		return nil, errors.Internalf("query %q at %s answered %d: %s", name, call.URL, resp.StatusCode(), why)
	}
}
