package kubernetes

import (
	"k8s.io/apimachinery/pkg/runtime/schema"

	"github.com/xgodev/mcp-gateway/internal/pkg/datastore/mcpserver/manifest"
	"github.com/xgodev/mcp-gateway/internal/pkg/domain/model/entity"
)

const (
	resource = "mcpservers"
	// conditionReady is the condition gw-mcp reads.
	conditionReady = manifest.ConditionReady
)

// gvr is the resource the cache lists and watches.
var gvr = schema.GroupVersionResource{Group: manifest.Group, Version: manifest.Version, Resource: resource}

type (
	object = manifest.Object
	status = manifest.Status
)

func toEntity(o *object) *entity.McpServer { return manifest.ToEntity(o) }
