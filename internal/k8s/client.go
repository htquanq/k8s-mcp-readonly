package k8s

import (
	"fmt"
	"sync"
	"time"

	"k8s.io/apimachinery/pkg/api/meta"
	"k8s.io/client-go/discovery"
	"k8s.io/client-go/discovery/cached/memory"
	"k8s.io/client-go/dynamic"
	"k8s.io/client-go/kubernetes"
	"k8s.io/client-go/rest"
	"k8s.io/client-go/restmapper"
	"k8s.io/client-go/tools/clientcmd"
)

// defaultRequestTimeout bounds every K8s API request (typed, dynamic, and
// discovery clients all share the same rest.Config) so an unresponsive
// API server can't hang a tool call indefinitely.
//
// This is rest.Config.Timeout, which wraps the underlying http.Client and
// applies to the full request/response cycle — including reading the
// response body. get_pod_logs uses this same config for its log stream,
// but it never sets Follow:true and reads through readCappedLogs (capped
// at ~128KB), so a log fetch normally completes in well under 30s. If a
// future feature needs to follow logs indefinitely, it must use a
// separate rest.Config with Timeout unset (or a much higher value) rather
// than raising this default for every other tool.
const defaultRequestTimeout = 30 * time.Second

// ClientFactory creates and caches Kubernetes clientsets per context.
type ClientFactory struct {
	mu              sync.RWMutex
	clients         map[string]kubernetes.Interface
	dynamicClients  map[string]dynamic.Interface
	restConfigs     map[string]*rest.Config
	discoveryCache  map[string]discovery.CachedDiscoveryInterface
	restMapperCache map[string]meta.RESTMapper
}

// NewClientFactory creates a new ClientFactory.
func NewClientFactory() *ClientFactory {
	return &ClientFactory{
		clients:         make(map[string]kubernetes.Interface),
		dynamicClients:  make(map[string]dynamic.Interface),
		restConfigs:     make(map[string]*rest.Config),
		discoveryCache:  make(map[string]discovery.CachedDiscoveryInterface),
		restMapperCache: make(map[string]meta.RESTMapper),
	}
}

// getRESTConfig returns a cached or newly-created REST config for the given context.
// Caller must hold f.mu write lock.
func (f *ClientFactory) getRESTConfig(context string) (*rest.Config, error) {
	if cfg, ok := f.restConfigs[context]; ok {
		return cfg, nil
	}

	loadingRules := clientcmd.NewDefaultClientConfigLoadingRules()
	configOverrides := &clientcmd.ConfigOverrides{}
	if context != "" {
		configOverrides.CurrentContext = context
	}

	kubeConfig := clientcmd.NewNonInteractiveDeferredLoadingClientConfig(loadingRules, configOverrides)

	config, err := kubeConfig.ClientConfig()
	if err != nil {
		return nil, fmt.Errorf("failed to load kubeconfig for context %q: %w", context, err)
	}
	config.Timeout = defaultRequestTimeout

	f.restConfigs[context] = config
	return config, nil
}

// GetClient returns a clientset for the given kubeconfig context.
// If context is empty, the current default context is used.
// Clients are cached after first creation.
func (f *ClientFactory) GetClient(context string) (kubernetes.Interface, error) {
	f.mu.RLock()
	if client, ok := f.clients[context]; ok {
		f.mu.RUnlock()
		return client, nil
	}
	f.mu.RUnlock()

	f.mu.Lock()
	defer f.mu.Unlock()

	// Double-check after acquiring write lock
	if client, ok := f.clients[context]; ok {
		return client, nil
	}

	config, err := f.getRESTConfig(context)
	if err != nil {
		return nil, err
	}

	clientset, err := kubernetes.NewForConfig(config)
	if err != nil {
		return nil, fmt.Errorf("failed to create kubernetes client for context %q: %w", context, err)
	}

	f.clients[context] = clientset
	return clientset, nil
}

// GetDynamicClient returns a dynamic client for the given kubeconfig context.
// Clients are cached after first creation.
func (f *ClientFactory) GetDynamicClient(context string) (dynamic.Interface, error) {
	f.mu.RLock()
	if client, ok := f.dynamicClients[context]; ok {
		f.mu.RUnlock()
		return client, nil
	}
	f.mu.RUnlock()

	f.mu.Lock()
	defer f.mu.Unlock()

	if client, ok := f.dynamicClients[context]; ok {
		return client, nil
	}

	config, err := f.getRESTConfig(context)
	if err != nil {
		return nil, err
	}

	dynClient, err := dynamic.NewForConfig(config)
	if err != nil {
		return nil, fmt.Errorf("failed to create dynamic client for context %q: %w", context, err)
	}

	f.dynamicClients[context] = dynClient
	return dynClient, nil
}

// GetCachedDiscoveryClient returns a memory-cached discovery client for the given context.
// The discovery client is cached per context for reuse across calls.
func (f *ClientFactory) GetCachedDiscoveryClient(context string) (discovery.CachedDiscoveryInterface, error) {
	f.mu.RLock()
	if dc, ok := f.discoveryCache[context]; ok {
		f.mu.RUnlock()
		return dc, nil
	}
	f.mu.RUnlock()

	f.mu.Lock()
	defer f.mu.Unlock()

	if dc, ok := f.discoveryCache[context]; ok {
		return dc, nil
	}

	// Ensure the typed client exists (calls getRESTConfig internally if needed).
	client, ok := f.clients[context]
	if !ok {
		config, err := f.getRESTConfig(context)
		if err != nil {
			return nil, err
		}
		cs, err := kubernetes.NewForConfig(config)
		if err != nil {
			return nil, fmt.Errorf("failed to create kubernetes client for context %q: %w", context, err)
		}
		f.clients[context] = cs
		client = cs
	}

	dc := memory.NewMemCacheClient(client.Discovery())
	f.discoveryCache[context] = dc
	return dc, nil
}

// GetRESTMapper returns a cached REST mapper that lazily discovers API resources.
// The mapper supports Reset() to refresh stale discovery data.
func (f *ClientFactory) GetRESTMapper(context string) (meta.RESTMapper, error) {
	f.mu.RLock()
	if m, ok := f.restMapperCache[context]; ok {
		f.mu.RUnlock()
		return m, nil
	}
	f.mu.RUnlock()

	cachedDisc, err := f.GetCachedDiscoveryClient(context)
	if err != nil {
		return nil, err
	}

	f.mu.Lock()
	defer f.mu.Unlock()

	if m, ok := f.restMapperCache[context]; ok {
		return m, nil
	}

	m := restmapper.NewDeferredDiscoveryRESTMapper(cachedDisc)
	f.restMapperCache[context] = m
	return m, nil
}

// InjectClient pre-populates the cache with a client for the given context key.
// Useful for testing with fake clientsets.
func (f *ClientFactory) InjectClient(context string, client kubernetes.Interface) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.clients[context] = client
}

// InjectDynamicClient pre-populates the cache with a dynamic client for the given context key.
// Useful for testing with fake dynamic clients.
func (f *ClientFactory) InjectDynamicClient(context string, client dynamic.Interface) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.dynamicClients[context] = client
}

// ListContexts returns all available context names from kubeconfig.
func ListContexts() ([]string, error) {
	loadingRules := clientcmd.NewDefaultClientConfigLoadingRules()
	config, err := clientcmd.NewNonInteractiveDeferredLoadingClientConfig(
		loadingRules, &clientcmd.ConfigOverrides{},
	).RawConfig()
	if err != nil {
		return nil, fmt.Errorf("failed to load kubeconfig: %w", err)
	}

	contexts := make([]string, 0, len(config.Contexts))
	for name := range config.Contexts {
		contexts = append(contexts, name)
	}
	return contexts, nil
}
