//go:build integration

// This file exercises the CRD discovery + dynamic client tools end-to-end
// against a real (embedded) API server via controller-runtime's envtest.
//
// It is excluded from normal `go test ./...` runs via the "integration"
// build tag because it requires the envtest binaries (etcd + kube-apiserver)
// to be present locally (KUBEBUILDER_ASSETS, typically installed via
// setup-envtest). Run it explicitly with:
//
//	go test ./internal/tools/ -tags integration -v -count=1
package tools

import (
	"context"
	"encoding/json"
	"os"
	"strings"
	"testing"
	"time"

	apiextensionsv1 "k8s.io/apiextensions-apiserver/pkg/apis/apiextensions/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	"k8s.io/apimachinery/pkg/runtime/schema"
	"k8s.io/client-go/dynamic"
	"k8s.io/client-go/kubernetes"
	"k8s.io/client-go/rest"
	"sigs.k8s.io/controller-runtime/pkg/envtest"

	"github.com/vnops/k8s-mcp/internal/k8s"
)

// widgetCRD defines a small made-up CRD (example.com/v1, kind Widget,
// plural widgets, namespaced) purely to exercise CRD discovery and the
// dynamic-client tools against a real API server.
func widgetCRD() *apiextensionsv1.CustomResourceDefinition {
	preserveUnknown := true
	schemaProps := apiextensionsv1.JSONSchemaProps{
		Type: "object",
		Properties: map[string]apiextensionsv1.JSONSchemaProps{
			"spec": {
				Type:                   "object",
				XPreserveUnknownFields: &preserveUnknown,
			},
			"status": {
				Type:                   "object",
				XPreserveUnknownFields: &preserveUnknown,
			},
		},
	}

	return &apiextensionsv1.CustomResourceDefinition{
		ObjectMeta: metav1.ObjectMeta{Name: "widgets.example.com"},
		Spec: apiextensionsv1.CustomResourceDefinitionSpec{
			Group: "example.com",
			Names: apiextensionsv1.CustomResourceDefinitionNames{
				Plural:   "widgets",
				Singular: "widget",
				Kind:     "Widget",
				ListKind: "WidgetList",
			},
			Scope: apiextensionsv1.NamespaceScoped,
			Versions: []apiextensionsv1.CustomResourceDefinitionVersion{
				{
					Name:    "v1",
					Served:  true,
					Storage: true,
					Schema: &apiextensionsv1.CustomResourceValidation{
						OpenAPIV3Schema: &schemaProps,
					},
				},
			},
		},
	}
}

// TestIntegration_CRDToolChain starts an embedded API server via envtest,
// installs the Widget CRD, creates an instance, and exercises the CRD tool
// chain: list_api_groups -> list_api_resources -> list_custom_resources ->
// get_custom_resource.
func TestIntegration_CRDToolChain(t *testing.T) {
	if os.Getenv("KUBEBUILDER_ASSETS") == "" {
		t.Skip("KUBEBUILDER_ASSETS not set — envtest binaries (etcd, kube-apiserver) " +
			"not available; install via `setup-envtest use 1.30.x` and re-run with " +
			"KUBEBUILDER_ASSETS set to enable this test")
	}

	testEnv := &envtest.Environment{
		CRDs: []*apiextensionsv1.CustomResourceDefinition{widgetCRD()},
	}

	cfg, err := testEnv.Start()
	if err != nil {
		t.Skipf("envtest environment failed to start (likely missing binaries): %v", err)
	}
	t.Cleanup(func() {
		if err := testEnv.Stop(); err != nil {
			t.Logf("warning: failed to stop envtest environment: %v", err)
		}
	})

	clientset, dynClient := clientsFromConfig(t, cfg)

	factory := k8s.NewClientFactory()
	factory.InjectClient("", clientset)
	factory.InjectDynamicClient("", dynClient)

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	// Create a Widget instance directly via the dynamic client.
	widgetGVR := schema.GroupVersionResource{Group: "example.com", Version: "v1", Resource: "widgets"}
	widget := &unstructured.Unstructured{
		Object: map[string]any{
			"apiVersion": "example.com/v1",
			"kind":       "Widget",
			"metadata": map[string]any{
				"name":      "w1",
				"namespace": "default",
			},
			"spec": map[string]any{"size": "large"},
		},
	}
	if _, err := dynClient.Resource(widgetGVR).Namespace("default").Create(ctx, widget, metav1.CreateOptions{}); err != nil {
		t.Fatalf("failed to create widget: %v", err)
	}

	// 1. list_api_groups should surface example.com
	groupsResult := callTool(t, ListAPIGroupsHandler(factory), map[string]any{})
	groupsText := getResultText(t, groupsResult)
	if !strings.Contains(groupsText, "example.com") {
		t.Fatalf("expected example.com in list_api_groups output, got: %s", groupsText)
	}

	// 2. list_api_resources(group=example.com) should surface widgets
	resResult := callTool(t, ListAPIResourcesHandler(factory), map[string]any{"group": "example.com"})
	resText := getResultText(t, resResult)
	if !strings.Contains(resText, "widgets") {
		t.Fatalf("expected widgets in list_api_resources output, got: %s", resText)
	}

	// 3. list_custom_resources(namespace=default, resource=widgets)
	listResult := callTool(t, ListCustomResourcesHandler(factory), map[string]any{
		"namespace": "default",
		"resource":  "widgets",
	})
	listText := getResultText(t, listResult)
	var items []map[string]any
	if err := json.Unmarshal([]byte(listText), &items); err != nil {
		t.Fatalf("list_custom_resources output not valid JSON: %v\n%s", err, listText)
	}
	if len(items) != 1 || items[0]["name"] != "w1" {
		t.Fatalf("expected 1 widget named w1, got: %s", listText)
	}

	// 4. get_custom_resource(namespace=default, resource=widgets, name=w1)
	getResult := callTool(t, GetCustomResourceHandler(factory), map[string]any{
		"namespace": "default",
		"resource":  "widgets",
		"name":      "w1",
	})
	getText := getResultText(t, getResult)
	if !strings.Contains(getText, "\"name\": \"w1\"") {
		t.Fatalf("expected widget w1 spec in get_custom_resource output, got: %s", getText)
	}
	if !strings.Contains(getText, "large") {
		t.Fatalf("expected spec.size=large in get_custom_resource output, got: %s", getText)
	}
}

// clientsFromConfig builds a typed clientset + dynamic client directly from
// the envtest rest.Config, bypassing ClientFactory's kubeconfig-file loading
// (envtest provides an in-memory config, not a kubeconfig file/context).
func clientsFromConfig(t *testing.T, cfg *rest.Config) (kubernetes.Interface, dynamic.Interface) {
	t.Helper()
	clientset, err := kubernetes.NewForConfig(cfg)
	if err != nil {
		t.Fatalf("failed to build clientset: %v", err)
	}
	dynClient, err := dynamic.NewForConfig(cfg)
	if err != nil {
		t.Fatalf("failed to build dynamic client: %v", err)
	}
	return clientset, dynClient
}
