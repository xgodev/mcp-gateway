// Package kubernetes keeps the McpServer registrations of the cluster in
// the boost resource cache and writes their status subresource.
package kubernetes

import (
	"context"

	k8sfact "github.com/xgodev/boost/factory/contrib/k8s.io/client-go/v0"
	clientfx "github.com/xgodev/boost/fx/modules/factory/contrib/k8s.io/client-go/v0"
	"github.com/xgodev/boost/model/errors"
	"go.uber.org/fx"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	"k8s.io/apimachinery/pkg/api/meta"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/client-go/dynamic"

	"github.com/xgodev/mcp-gateway/internal/pkg/domain/model/entity"
	"github.com/xgodev/mcp-gateway/internal/pkg/domain/repository/mcpserver"
)

type repository struct {
	cache *k8sfact.ResourceCache
}

// New provides the cluster-backed repository over every namespace. The cache
// starts with the app and the start fails when it cannot sync within the
// start timeout.
// @Provide(index=0)
func New(lc fx.Lifecycle, client dynamic.Interface) mcpserver.Repository {
	return &repository{cache: clientfx.NewResourceCache(lc, client, gvr, metav1.NamespaceAll)}
}

func (r *repository) List(context.Context) ([]*entity.McpServer, error) {
	items := r.cache.List()
	out := make([]*entity.McpServer, 0, len(items))
	for _, u := range items {
		o, err := decode(u)
		if err != nil {
			return nil, err
		}
		out = append(out, toEntity(o))
	}
	return out, nil
}

func (r *repository) UpdateStatus(ctx context.Context, bs *entity.McpServer) error {
	var conditions []metav1.Condition
	if u, ok := r.cache.Get(bs.Namespace, bs.Name); ok {
		if o, err := decode(u); err == nil {
			conditions = o.Status.Conditions
		}
	}
	ready := metav1.ConditionFalse
	if bs.Status.Ready {
		ready = metav1.ConditionTrue
	}
	meta.SetStatusCondition(&conditions, metav1.Condition{
		Type:               conditionReady,
		Status:             ready,
		Reason:             string(bs.Status.Reason),
		Message:            bs.Status.Message,
		ObservedGeneration: bs.Status.ObservedGeneration,
	})
	_, err := r.cache.PatchStatus(ctx, bs.Namespace, bs.Name, status{Conditions: conditions})
	switch {
	case err == nil:
		return nil
	case apierrors.IsNotFound(err):
		return errors.NotFoundf("mcpserver %s", bs.Key())
	default:
		return errors.Wrap(err, errors.Internalf("patching status of mcpserver %s", bs.Key()))
	}
}

func (r *repository) Changes() <-chan struct{} { return r.cache.Changes() }

func decode(u *unstructured.Unstructured) (*object, error) {
	var o object
	if err := runtime.DefaultUnstructuredConverter.FromUnstructured(u.Object, &o); err != nil {
		return nil, errors.Wrap(err, errors.Internalf("decoding mcpserver %s/%s", u.GetNamespace(), u.GetName()))
	}
	return &o, nil
}
func toEntity(o *object) *entity.McpServer {
	bs := &entity.McpServer{
		Namespace:  o.Namespace,
		Name:       o.Name,
		Generation: o.Generation,
		CreatedAt:  o.CreationTimestamp.Time,
		Plugin:     o.Spec.Plugin,
		URL:        o.Spec.URL,
		Type:       entity.Type(o.Spec.Type),
	}
	if bs.Type == "" {
		// The CRD defaults type to rest; an object written before the default has none.
		bs.Type = entity.TypeREST
	}
	for _, q := range o.Spec.Queries {
		eq := entity.Query{Name: q.Name, Domain: q.Domain, Question: q.Question, Method: q.Method, Path: q.Path}
		for _, p := range q.Params {
			eq.Params = append(eq.Params, entity.Param{Name: p.Name, Type: p.Type, Required: p.Required, In: entity.Location(p.In), As: p.As})
		}
		bs.Queries = append(bs.Queries, eq)
	}
	if c := meta.FindStatusCondition(o.Status.Conditions, conditionReady); c != nil {
		bs.Status = entity.Status{
			Ready:              c.Status == metav1.ConditionTrue,
			Reason:             entity.Reason(c.Reason),
			Message:            c.Message,
			ObservedGeneration: c.ObservedGeneration,
		}
	}
	return bs
}
