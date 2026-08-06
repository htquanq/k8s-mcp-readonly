package tools

import (
	"encoding/json"
	"strings"
	"testing"

	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/runtime/schema"
	dynamicfake "k8s.io/client-go/dynamic/fake"
	clienttesting "k8s.io/client-go/testing"

	"github.com/vnops/k8s-mcp/internal/k8s"
)

// newGenericTestFactory creates a ClientFactory with a fake dynamic client
// pre-loaded with a namespaced ConfigMap-shaped object and a cluster-scoped
// Node-shaped object, for exercising list_resource/get_resource against
// known GVRs without depending on discovery/REST-mapper behavior.
func newGenericTestFactory() *k8s.ClientFactory {
	scheme := runtime.NewScheme()
	cmGVR := schema.GroupVersionResource{Group: "", Version: "v1", Resource: "configmaps"}
	nodeGVR := schema.GroupVersionResource{Group: "", Version: "v1", Resource: "nodes"}

	testCM := &unstructured.Unstructured{
		Object: map[string]any{
			"apiVersion": "v1",
			"kind":       "ConfigMap",
			"metadata": map[string]any{
				"name":              "generic-cm",
				"namespace":         "default",
				"creationTimestamp": "2025-01-01T00:00:00Z",
				"managedFields": []any{
					map[string]any{"manager": "controller"},
				},
			},
			"data": map[string]any{"foo": "bar"},
		},
	}

	testNode := &unstructured.Unstructured{
		Object: map[string]any{
			"apiVersion": "v1",
			"kind":       "Node",
			"metadata": map[string]any{
				"name":              "node-1",
				"creationTimestamp": "2025-01-01T00:00:00Z",
			},
		},
	}

	dynClient := dynamicfake.NewSimpleDynamicClientWithCustomListKinds(scheme,
		map[schema.GroupVersionResource]string{
			cmGVR:   "ConfigMapList",
			nodeGVR: "NodeList",
		},
		testCM, testNode,
	)

	factory := k8s.NewClientFactory()
	factory.InjectDynamicClient("", dynClient)
	return factory
}

// --- list_resource ---

func TestListResource_Namespaced(t *testing.T) {
	f := newGenericTestFactory()
	handler := ListResourceHandler(f)

	result := callTool(t, handler, map[string]any{
		"namespace": "default",
		"group":     "",
		"version":   "v1",
		"resource":  "configmaps",
	})
	text := getResultText(t, result)

	var items []map[string]any
	if err := json.Unmarshal([]byte(text), &items); err != nil {
		t.Fatalf("output is not valid JSON array: %v", err)
	}
	if len(items) != 1 || items[0]["name"] != "generic-cm" {
		t.Fatalf("expected generic-cm, got: %s", text)
	}
}

func TestListResource_ClusterScoped(t *testing.T) {
	f := newGenericTestFactory()
	handler := ListResourceHandler(f)

	result := callTool(t, handler, map[string]any{
		"namespace": "",
		"group":     "",
		"version":   "v1",
		"resource":  "nodes",
	})
	text := getResultText(t, result)

	var items []map[string]any
	if err := json.Unmarshal([]byte(text), &items); err != nil {
		t.Fatalf("output is not valid JSON array: %v", err)
	}
	if len(items) != 1 || items[0]["name"] != "node-1" {
		t.Fatalf("expected node-1, got: %s", text)
	}
}

func TestListResource_MissingParams(t *testing.T) {
	f := newGenericTestFactory()
	handler := ListResourceHandler(f)

	if r := callTool(t, handler, map[string]any{"group": "", "resource": "nodes"}); !isError(r) {
		t.Error("expected error for missing version")
	}
	if r := callTool(t, handler, map[string]any{"group": "", "version": "v1"}); !isError(r) {
		t.Error("expected error for missing resource")
	}
}

func TestListResource_Limit(t *testing.T) {
	scheme := runtime.NewScheme()
	podGVR := schema.GroupVersionResource{Group: "", Version: "v1", Resource: "pods"}
	objs := make([]runtime.Object, 0, 5)
	for i := 0; i < 5; i++ {
		objs = append(objs, &unstructured.Unstructured{Object: map[string]any{
			"apiVersion": "v1",
			"kind":       "Pod",
			"metadata": map[string]any{
				"name":      "pod-" + string(rune('a'+i)),
				"namespace": "default",
			},
		}})
	}
	dynClient := dynamicfake.NewSimpleDynamicClientWithCustomListKinds(scheme,
		map[schema.GroupVersionResource]string{podGVR: "PodList"}, objs...)

	factory := k8s.NewClientFactory()
	factory.InjectDynamicClient("", dynClient)
	handler := ListResourceHandler(factory)

	result := callTool(t, handler, map[string]any{
		"namespace": "default", "group": "", "version": "v1", "resource": "pods", "limit": 2,
	})
	text := getResultText(t, result)
	var items []map[string]any
	if err := json.Unmarshal([]byte(text), &items); err != nil {
		t.Fatalf("output is not valid JSON array: %v", err)
	}
	if len(items) != 2 {
		t.Errorf("expected 2 items with limit=2, got %d", len(items))
	}
}

// --- get_resource ---

func TestGetResource_Namespaced(t *testing.T) {
	f := newGenericTestFactory()
	handler := GetResourceHandler(f)

	result := callTool(t, handler, map[string]any{
		"namespace": "default", "group": "", "version": "v1", "resource": "configmaps", "name": "generic-cm",
	})
	text := getResultText(t, result)
	if !strings.Contains(text, "generic-cm") {
		t.Errorf("expected generic-cm in result, got: %s", text)
	}
	if strings.Contains(text, "managedFields") {
		t.Error("expected managedFields to be stripped")
	}
}

func TestGetResource_ClusterScoped(t *testing.T) {
	f := newGenericTestFactory()
	handler := GetResourceHandler(f)

	result := callTool(t, handler, map[string]any{
		"namespace": "", "group": "", "version": "v1", "resource": "nodes", "name": "node-1",
	})
	text := getResultText(t, result)
	if !strings.Contains(text, "node-1") {
		t.Errorf("expected node-1 in result, got: %s", text)
	}
}

func TestGetResource_MissingParams(t *testing.T) {
	f := newGenericTestFactory()
	handler := GetResourceHandler(f)

	if r := callTool(t, handler, map[string]any{"group": "", "resource": "nodes", "name": "node-1"}); !isError(r) {
		t.Error("expected error for missing version")
	}
	if r := callTool(t, handler, map[string]any{"group": "", "version": "v1", "name": "node-1"}); !isError(r) {
		t.Error("expected error for missing resource")
	}
	if r := callTool(t, handler, map[string]any{"group": "", "version": "v1", "resource": "nodes"}); !isError(r) {
		t.Error("expected error for missing name")
	}
}

// --- secrets denylist ---

func TestListResource_SecretsBlocked(t *testing.T) {
	f := newGenericTestFactory()

	reached := false
	dynClient, err := f.GetDynamicClient("")
	if err != nil {
		t.Fatalf("failed to get dynamic client: %v", err)
	}
	if fake, ok := dynClient.(*dynamicfake.FakeDynamicClient); ok {
		fake.PrependReactor("*", "*", func(action clienttesting.Action) (bool, runtime.Object, error) {
			reached = true
			return false, nil, nil
		})
	}

	handler := ListResourceHandler(f)

	cases := []struct {
		name     string
		resource string
		group    string
	}{
		{"core group empty", "secrets", ""},
		{"uppercase", "Secrets", ""},
		{"all caps", "SECRETS", ""},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			result := callTool(t, handler, map[string]any{
				"namespace": "default", "group": c.group, "version": "v1", "resource": c.resource,
			})
			if !isError(result) {
				t.Errorf("expected error for resource=%q, got success", c.resource)
			}
			text := getResultText(t, result)
			if !strings.Contains(text, "not exposed") {
				t.Errorf("expected secrets-blocked message, got: %s", text)
			}
		})
	}

	if reached {
		t.Error("dynamic client was reached — secrets bypass is not closed")
	}
}

func TestGetResource_SecretsBlocked(t *testing.T) {
	f := newGenericTestFactory()

	reached := false
	dynClient, err := f.GetDynamicClient("")
	if err != nil {
		t.Fatalf("failed to get dynamic client: %v", err)
	}
	if fake, ok := dynClient.(*dynamicfake.FakeDynamicClient); ok {
		fake.PrependReactor("*", "*", func(action clienttesting.Action) (bool, runtime.Object, error) {
			reached = true
			return false, nil, nil
		})
	}

	handler := GetResourceHandler(f)

	cases := []struct {
		name     string
		resource string
		group    string
	}{
		{"core group empty", "secrets", ""},
		{"uppercase", "Secrets", ""},
		{"all caps", "SECRETS", ""},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			result := callTool(t, handler, map[string]any{
				"namespace": "default", "group": c.group, "version": "v1", "resource": c.resource, "name": "any-secret",
			})
			if !isError(result) {
				t.Errorf("expected error for resource=%q, got success", c.resource)
			}
			text := getResultText(t, result)
			if !strings.Contains(text, "not exposed") {
				t.Errorf("expected secrets-blocked message, got: %s", text)
			}
		})
	}

	if reached {
		t.Error("dynamic client was reached — secrets bypass is not closed")
	}
}
