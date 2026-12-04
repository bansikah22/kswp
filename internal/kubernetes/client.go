package kubernetes

import (
	"fmt"
	"os"

	"k8s.io/client-go/kubernetes"
	"k8s.io/client-go/rest"
	"k8s.io/client-go/tools/clientcmd"
)

type Client interface {
	Clientset() kubernetes.Interface
}

type client struct {
	clientset kubernetes.Interface
}

func (c *client) Clientset() kubernetes.Interface {
	return c.clientset
}

func NewClient() (Client, error) {
	var config *rest.Config
	var err error

	if kubeConfigPath := os.Getenv("KUBECONFIG"); kubeConfigPath != "" {
		loadingRules := clientcmd.NewDefaultClientConfigLoadingRules()
		loadingRules.ExplicitPath = kubeConfigPath
		config, err = clientcmd.NewNonInteractiveDeferredLoadingClientConfig(
			loadingRules,
			&clientcmd.ConfigOverrides{},
		).ClientConfig()
		if err != nil {
			return nil, fmt.Errorf("failed to load explicit KUBECONFIG %q: %w", kubeConfigPath, err)
		}
		return newClient(config)
	}

	loadingRules := clientcmd.NewDefaultClientConfigLoadingRules()
	config, err = clientcmd.NewNonInteractiveDeferredLoadingClientConfig(
		loadingRules,
		&clientcmd.ConfigOverrides{},
	).ClientConfig()
	if err == nil {
		return newClient(config)
	}

	config, err = rest.InClusterConfig()
	if err != nil {
		return nil, fmt.Errorf("failed to load Kubernetes configuration: %w", err)
	}

	return newClient(config)
}

func newClient(config *rest.Config) (Client, error) {
	clientset, err := kubernetes.NewForConfig(config)
	if err != nil {
		return nil, err
	}

	return &client{clientset: clientset}, nil
}
