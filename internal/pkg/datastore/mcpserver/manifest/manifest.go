// Package manifest is the wire shape of a McpServer, as in deployments/crd,
// shared by every repository that reads it (cluster or files).
package manifest

import (
	"k8s.io/apimachinery/pkg/api/meta"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"

	"github.com/xgodev/mcp-gateway/internal/pkg/domain/model/entity"
)

const (
	// Group, Version and Kind name the resource.
	Group   = "gateway.xgodev.io"
	Version = "v1alpha1"
	Kind    = "McpServer"
	// ConditionReady is the condition gw-mcp reads.
	ConditionReady = "Ready"
)

// Object is a McpServer.
type Object struct {
	metav1.TypeMeta   `json:",inline"`
	metav1.ObjectMeta `json:"metadata,omitempty"`
	Spec              Spec   `json:"spec"`
	Status            Status `json:"status,omitempty"`
}

// Spec is what the service registers.
type Spec struct {
	Plugin      string  `json:"plugin"`
	Domain      string  `json:"domain,omitempty"`
	Description string  `json:"description,omitempty"`
	URL         string  `json:"url"`
	Type        string  `json:"type,omitempty"`
	Queries     []Query `json:"queries,omitempty"`
}

// Query is one query of a rest registration.
type Query struct {
	Name     string  `json:"name"`
	Question string  `json:"question,omitempty"`
	Method   string  `json:"method,omitempty"`
	Path     string  `json:"path,omitempty"`
	Params   []Param `json:"params,omitempty"`
}

// Param is one input of a query.
type Param struct {
	Name     string `json:"name"`
	Type     string `json:"type,omitempty"`
	Required bool   `json:"required,omitempty"`
	In       string `json:"in,omitempty"`
	As       string `json:"as,omitempty"`
}

// Status is what the gateway writes back.
type Status struct {
	Conditions []metav1.Condition `json:"conditions,omitempty"`
}

// ToEntity converts o to the domain entity, with the status of its Ready condition.
func ToEntity(o *Object) *entity.McpServer {
	bs := &entity.McpServer{
		Namespace:   o.Namespace,
		Name:        o.Name,
		Generation:  o.Generation,
		CreatedAt:   o.CreationTimestamp.Time,
		Plugin:      o.Spec.Plugin,
		Domain:      o.Spec.Domain,
		Description: o.Spec.Description,
		URL:         o.Spec.URL,
		Type:        entity.Type(o.Spec.Type),
	}
	if bs.Type == "" {
		// The CRD defaults type to rest; an object written before the default has none.
		bs.Type = entity.TypeREST
	}
	for _, q := range o.Spec.Queries {
		eq := entity.Query{Name: q.Name, Question: q.Question, Method: q.Method, Path: q.Path}
		for _, p := range q.Params {
			eq.Params = append(eq.Params, entity.Param{Name: p.Name, Type: p.Type, Required: p.Required, In: entity.Location(p.In), As: p.As})
		}
		bs.Queries = append(bs.Queries, eq)
	}
	if c := meta.FindStatusCondition(o.Status.Conditions, ConditionReady); c != nil {
		bs.Status = entity.Status{
			Ready:              c.Status == metav1.ConditionTrue,
			Reason:             entity.Reason(c.Reason),
			Message:            c.Message,
			ObservedGeneration: c.ObservedGeneration,
		}
	}
	return bs
}
