// Package kubernetes provides the cluster clients of the gateway, built by
// boost.factory.k8s from one *rest.Config.
package kubernetes

import (
	"context"

	k8sfact "github.com/xgodev/boost/factory/contrib/k8s.io/client-go/v0"
	"k8s.io/client-go/dynamic"
	"k8s.io/client-go/kubernetes"
	"k8s.io/client-go/rest"
)

// NewConfig provides the cluster config.
// @Provide(index=0)
func NewConfig(ctx context.Context) (*rest.Config, error) { return k8sfact.NewConfig(ctx) }

// NewClientset provides the typed clientset.
// @Provide(index=0)
func NewClientset(cfg *rest.Config) (*kubernetes.Clientset, error) {
	return k8sfact.NewClientsetForConfig(cfg)
}

// NewDynamicClient provides the dynamic client, for custom resources.
// @Provide(index=0)
func NewDynamicClient(cfg *rest.Config) (dynamic.Interface, error) {
	return k8sfact.NewDynamicClientForConfig(cfg)
}
