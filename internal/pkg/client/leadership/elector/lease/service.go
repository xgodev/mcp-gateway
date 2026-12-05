// Package lease elects the active replica with the boost Lease elector
// (boost.factory.k8s.leaderelection).
package lease

import (
	"context"

	"github.com/xgodev/boost/factory/contrib/k8s.io/client-go/v0/leaderelection"
	"k8s.io/client-go/kubernetes"

	"github.com/xgodev/mcp-gateway/internal/pkg/domain/service/leadership/elector"
)

// New provides the Lease elector.
// @Provide(index=0)
func New(ctx context.Context, cs *kubernetes.Clientset) (elector.Service, error) {
	return leaderelection.NewElector(ctx, cs)
}
