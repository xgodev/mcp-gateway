package kubernetes

import (
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime/schema"
)

const (
	group    = "gateway.xgodev.io"
	version  = "v1alpha1"
	resource = "mcpservers"
	// conditionReady is the condition gw-mcp reads.
	conditionReady = "Ready"
)

// gvr is the resource the cache lists and watches.
var gvr = schema.GroupVersionResource{Group: group, Version: version, Resource: resource}

// object is the wire shape of a McpServer, as in deployments/crd.
type object struct {
	metav1.TypeMeta   `json:",inline"`
	metav1.ObjectMeta `json:"metadata,omitempty"`
	Spec              spec   `json:"spec"`
	Status            status `json:"status,omitempty"`
}

type spec struct {
	Plugin  string  `json:"plugin"`
	URL     string  `json:"url"`
	Type    string  `json:"type,omitempty"`
	Queries []query `json:"queries,omitempty"`
}

type query struct {
	Name     string  `json:"name"`
	Domain   string  `json:"domain,omitempty"`
	Question string  `json:"question,omitempty"`
	Method   string  `json:"method,omitempty"`
	Path     string  `json:"path,omitempty"`
	Params   []param `json:"params,omitempty"`
}

type param struct {
	Name     string `json:"name"`
	Type     string `json:"type,omitempty"`
	Required bool   `json:"required,omitempty"`
	In       string `json:"in,omitempty"`
	As       string `json:"as,omitempty"`
}

type status struct {
	Conditions []metav1.Condition `json:"conditions,omitempty"`
}
