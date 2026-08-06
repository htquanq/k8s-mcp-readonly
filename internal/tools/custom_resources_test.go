package tools

import (
	"encoding/json"
	"strings"
	"testing"

	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/runtime/schema"
	dynamicfake "k8s.io/client-go/dynamic/fake"
	"k8s.io/client-go/kubernetes/fake"
	clienttesting "k8s.io/client-go/testing"

	"github.com/vnops/k8s-mcp/internal/k8s"
)

// newCRDTestFactory creates a ClientFactory with both a fake clientset (for discovery)
// and a fake dynamic client pre-loaded with test CRD objects.
func newCRDTestFactory() *k8s.ClientFactory {
	fakeCS := fake.NewClientset()

	// Register CRD resources in the fake discovery
	fakeCS.Resources = []*metav1.APIResourceList{
		{
			GroupVersion: "cert-manager.io/v1",
			APIResources: []metav1.APIResource{
				{Name: "certificates", Kind: "Certificate", Namespaced: true, Verbs: metav1.Verbs{"list", "get", "watch"}},
				{Name: "issuers", Kind: "Issuer", Namespaced: true, Verbs: metav1.Verbs{"list", "get", "watch"}},
				{Name: "certificates/status", Kind: "Certificate", Namespaced: true, Verbs: metav1.Verbs{"get", "patch"}},
			},
		},
		{
			GroupVersion: "argoproj.io/v1alpha1",
			APIResources: []metav1.APIResource{
				{Name: "applications", Kind: "Application", Namespaced: true, Verbs: metav1.Verbs{"list", "get", "watch", "create", "delete"}},
			},
		},
		{
			GroupVersion: "v1",
			APIResources: []metav1.APIResource{
				{Name: "pods", Kind: "Pod", Namespaced: true, Verbs: metav1.Verbs{"list", "get"}},
			},
		},
		{
			GroupVersion: "apps/v1",
			APIResources: []metav1.APIResource{
				{Name: "deployments", Kind: "Deployment", Namespaced: true, Verbs: metav1.Verbs{"list", "get"}},
			},
		},
		{
			// Resource with only write verbs — should be filtered from list_api_resources
			GroupVersion: "writeonly.io/v1",
			APIResources: []metav1.APIResource{
				{Name: "writeonly", Kind: "WriteOnly", Namespaced: true, Verbs: metav1.Verbs{"create", "delete"}},
				{Name: "readable", Kind: "Readable", Namespaced: true, Verbs: metav1.Verbs{"list", "get", "create"}},
			},
		},
	}

	// Create fake dynamic client with test objects
	scheme := runtime.NewScheme()
	certGVR := schema.GroupVersionResource{Group: "cert-manager.io", Version: "v1", Resource: "certificates"}

	testCert := &unstructured.Unstructured{
		Object: map[string]any{
			"apiVersion": "cert-manager.io/v1",
			"kind":       "Certificate",
			"metadata": map[string]any{
				"name":              "test-cert",
				"namespace":         "default",
				"creationTimestamp": "2025-01-01T00:00:00Z",
				"managedFields": []any{
					map[string]any{"manager": "controller"},
				},
			},
			"spec": map[string]any{
				"secretName": "test-cert-tls",
				"issuerRef": map[string]any{
					"name": "letsencrypt",
					"kind": "ClusterIssuer",
				},
			},
			"status": map[string]any{
				"conditions": []any{
					map[string]any{
						"type":   "Ready",
						"status": "True",
					},
				},
			},
		},
	}

	dynClient := dynamicfake.NewSimpleDynamicClientWithCustomListKinds(scheme,
		map[schema.GroupVersionResource]string{
			certGVR: "CertificateList",
		},
		testCert,
	)

	factory := k8s.NewClientFactory()
	factory.InjectClient("", fakeCS)
	factory.InjectDynamicClient("", dynClient)
	return factory
}

// --- TestListAPIGroups ---

func TestListAPIGroups(t *testing.T) {
	f := newCRDTestFactory()
	handler := ListAPIGroupsHandler(f)

	t.Run("returns CRD groups and filters builtins", func(t *testing.T) {
		result := callTool(t, handler, map[string]any{})
		text := getResultText(t, result)

		var groups []map[string]any
		if err := json.Unmarshal([]byte(text), &groups); err != nil {
			t.Fatalf("failed to parse JSON: %v", err)
		}

		// Should contain CRD groups
		found := map[string]bool{}
		for _, g := range groups {
			found[g["name"].(string)] = true
		}

		if !found["cert-manager.io"] {
			t.Error("expected cert-manager.io in groups")
		}
		if !found["argoproj.io"] {
			t.Error("expected argoproj.io in groups")
		}

		// Should NOT contain built-in groups
		if found["apps"] {
			t.Error("built-in group 'apps' should be filtered out")
		}
		if found[""] {
			t.Error("core group should be filtered out")
		}
	})

	t.Run("output is valid JSON array", func(t *testing.T) {
		result := callTool(t, handler, map[string]any{})
		text := getResultText(t, result)
		var arr []json.RawMessage
		if err := json.Unmarshal([]byte(text), &arr); err != nil {
			t.Errorf("output is not valid JSON array: %v", err)
		}
	})
}

// --- TestListAPIResources ---

func TestListAPIResources(t *testing.T) {
	f := newCRDTestFactory()
	handler := ListAPIResourcesHandler(f)

	t.Run("returns resources for group", func(t *testing.T) {
		result := callTool(t, handler, map[string]any{"group": "cert-manager.io"})
		text := getResultText(t, result)

		var resources []map[string]any
		if err := json.Unmarshal([]byte(text), &resources); err != nil {
			t.Fatalf("failed to parse JSON: %v", err)
		}

		// Should include certificates but not sub-resources
		foundCerts := false
		for _, r := range resources {
			name := r["name"].(string)
			if name == "certificates" {
				foundCerts = true
				if r["kind"] != "Certificate" {
					t.Errorf("expected kind=Certificate, got %v", r["kind"])
				}
				if r["namespaced"] != true {
					t.Errorf("expected namespaced=true, got %v", r["namespaced"])
				}
			}
			if strings.Contains(name, "/") {
				t.Errorf("sub-resource %q should be filtered out", name)
			}
		}
		if !foundCerts {
			t.Error("expected certificates resource")
		}
	})

	t.Run("filters out resources without list or get verbs", func(t *testing.T) {
		result := callTool(t, handler, map[string]any{"group": "writeonly.io"})
		text := getResultText(t, result)

		var resources []map[string]any
		if err := json.Unmarshal([]byte(text), &resources); err != nil {
			t.Fatalf("failed to parse JSON: %v", err)
		}

		for _, r := range resources {
			if r["name"] == "writeonly" {
				t.Error("resource with only create/delete verbs should be filtered out")
			}
		}
		// readable should still be present
		foundReadable := false
		for _, r := range resources {
			if r["name"] == "readable" {
				foundReadable = true
			}
		}
		if !foundReadable {
			t.Error("expected readable resource (has list/get verbs)")
		}
	})

	t.Run("missing group returns error", func(t *testing.T) {
		result := callTool(t, handler, map[string]any{})
		if !isError(result) {
			t.Error("expected error for missing group")
		}
		text := getResultText(t, result)
		if !strings.Contains(text, "group is required") {
			t.Errorf("expected 'group is required' in error, got: %s", text)
		}
	})

	t.Run("unknown group returns error", func(t *testing.T) {
		result := callTool(t, handler, map[string]any{"group": "nonexistent.io"})
		if !isError(result) {
			t.Error("expected error for unknown group")
		}
		text := getResultText(t, result)
		if !strings.Contains(text, "not found") {
			t.Errorf("expected 'not found' in error, got: %s", text)
		}
	})

	t.Run("output is valid JSON array", func(t *testing.T) {
		result := callTool(t, handler, map[string]any{"group": "cert-manager.io"})
		text := getResultText(t, result)
		var arr []json.RawMessage
		if err := json.Unmarshal([]byte(text), &arr); err != nil {
			t.Errorf("output is not valid JSON array: %v", err)
		}
	})
}

// --- TestListCustomResources ---

func TestListCustomResources(t *testing.T) {
	f := newCRDTestFactory()
	handler := ListCustomResourcesHandler(f)

	t.Run("success with explicit group and version", func(t *testing.T) {
		result := callTool(t, handler, map[string]any{
			"namespace": "default",
			"resource":  "certificates",
			"group":     "cert-manager.io",
			"version":   "v1",
		})
		text := getResultText(t, result)

		var items []map[string]any
		if err := json.Unmarshal([]byte(text), &items); err != nil {
			t.Fatalf("failed to parse JSON: %v", err)
		}
		if len(items) != 1 {
			t.Fatalf("expected 1 item, got %d", len(items))
		}
		item := items[0]
		if item["name"] != "test-cert" {
			t.Errorf("expected name=test-cert, got %v", item["name"])
		}
		if item["kind"] != "Certificate" {
			t.Errorf("expected kind=Certificate, got %v", item["kind"])
		}
		if item["apiVersion"] != "cert-manager.io/v1" {
			t.Errorf("expected apiVersion=cert-manager.io/v1, got %v", item["apiVersion"])
		}
		if item["age"] == nil || item["age"] == "" {
			t.Error("expected non-empty age field")
		}
		// Verify conditions are extracted
		if item["conditions"] == nil {
			t.Error("expected conditions to be present in summary")
		}
	})

	t.Run("empty namespace returns empty list", func(t *testing.T) {
		result := callTool(t, handler, map[string]any{
			"namespace": "nonexistent",
			"resource":  "certificates",
			"group":     "cert-manager.io",
			"version":   "v1",
		})
		text := getResultText(t, result)
		if text != "[]" {
			t.Errorf("expected empty list, got: %s", text)
		}
	})

	t.Run("missing namespace returns error", func(t *testing.T) {
		result := callTool(t, handler, map[string]any{"resource": "certificates"})
		if !isError(result) {
			t.Error("expected error for missing namespace")
		}
		text := getResultText(t, result)
		if !strings.Contains(text, "namespace is required") {
			t.Errorf("expected 'namespace is required' in error, got: %s", text)
		}
	})

	t.Run("missing resource returns error", func(t *testing.T) {
		result := callTool(t, handler, map[string]any{"namespace": "default"})
		if !isError(result) {
			t.Error("expected error for missing resource")
		}
		text := getResultText(t, result)
		if !strings.Contains(text, "resource is required") {
			t.Errorf("expected 'resource is required' in error, got: %s", text)
		}
	})

	t.Run("output is valid JSON array", func(t *testing.T) {
		result := callTool(t, handler, map[string]any{
			"namespace": "default",
			"resource":  "certificates",
			"group":     "cert-manager.io",
			"version":   "v1",
		})
		text := getResultText(t, result)
		var arr []json.RawMessage
		if err := json.Unmarshal([]byte(text), &arr); err != nil {
			t.Errorf("output is not valid JSON array: %v", err)
		}
	})
}

// --- TestGetCustomResource ---

func TestGetCustomResource(t *testing.T) {
	f := newCRDTestFactory()
	handler := GetCustomResourceHandler(f)

	t.Run("success", func(t *testing.T) {
		result := callTool(t, handler, map[string]any{
			"namespace": "default",
			"resource":  "certificates",
			"name":      "test-cert",
			"group":     "cert-manager.io",
			"version":   "v1",
		})
		text := getResultText(t, result)

		var obj map[string]any
		if err := json.Unmarshal([]byte(text), &obj); err != nil {
			t.Fatalf("output is not valid JSON object: %v", err)
		}

		// Verify key fields
		meta := obj["metadata"].(map[string]any)
		if meta["name"] != "test-cert" {
			t.Errorf("expected name=test-cert, got %v", meta["name"])
		}
		if !strings.Contains(text, "letsencrypt") {
			t.Errorf("expected issuerRef in result, got: %s", text)
		}
	})

	t.Run("managedFields stripped", func(t *testing.T) {
		result := callTool(t, handler, map[string]any{
			"namespace": "default",
			"resource":  "certificates",
			"name":      "test-cert",
			"group":     "cert-manager.io",
			"version":   "v1",
		})
		text := getResultText(t, result)
		if strings.Contains(text, "managedFields") {
			t.Error("expected managedFields to be stripped from output")
		}
	})

	t.Run("not found", func(t *testing.T) {
		result := callTool(t, handler, map[string]any{
			"namespace": "default",
			"resource":  "certificates",
			"name":      "nonexistent",
			"group":     "cert-manager.io",
			"version":   "v1",
		})
		if !isError(result) {
			t.Error("expected error for nonexistent resource")
		}
		text := getResultText(t, result)
		if !strings.Contains(text, "not found") && !strings.Contains(text, "nonexistent") {
			t.Errorf("expected descriptive error for not found, got: %s", text)
		}
	})

	t.Run("missing name returns error", func(t *testing.T) {
		result := callTool(t, handler, map[string]any{"namespace": "default", "resource": "certificates"})
		if !isError(result) {
			t.Error("expected error for missing name")
		}
		text := getResultText(t, result)
		if !strings.Contains(text, "name is required") {
			t.Errorf("expected 'name is required' in error, got: %s", text)
		}
	})

	t.Run("output is valid JSON object", func(t *testing.T) {
		result := callTool(t, handler, map[string]any{
			"namespace": "default",
			"resource":  "certificates",
			"name":      "test-cert",
			"group":     "cert-manager.io",
			"version":   "v1",
		})
		text := getResultText(t, result)
		var obj map[string]any
		if err := json.Unmarshal([]byte(text), &obj); err != nil {
			t.Errorf("output is not valid JSON object: %v", err)
		}
	})
}

// --- TestResolveGVR ---

func TestResolveGVR(t *testing.T) {
	t.Run("direct with group and version", func(t *testing.T) {
		f := newCRDTestFactory()
		gvr, err := resolveGVR(f, "", "certificates", "cert-manager.io", "v1")
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if gvr.Group != "cert-manager.io" || gvr.Version != "v1" || gvr.Resource != "certificates" {
			t.Errorf("unexpected GVR: %v", gvr)
		}
	})

	t.Run("group without version discovers preferred v1", func(t *testing.T) {
		f := newCRDTestFactory()
		gvr, err := resolveGVR(f, "", "certificates", "cert-manager.io", "")
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if gvr.Group != "cert-manager.io" || gvr.Resource != "certificates" {
			t.Errorf("unexpected GVR: %v", gvr)
		}
		if gvr.Version != "v1" {
			t.Errorf("expected version=v1, got %q", gvr.Version)
		}
	})

	t.Run("unknown group returns error", func(t *testing.T) {
		f := newCRDTestFactory()
		_, err := resolveGVR(f, "", "certificates", "nonexistent.io", "")
		if err == nil {
			t.Error("expected error for unknown group")
		}
		if !strings.Contains(err.Error(), "not found") {
			t.Errorf("expected 'not found' in error, got: %v", err)
		}
	})
}

// --- TestCheckBlockedResource ---

func TestCheckBlockedResource(t *testing.T) {
	cases := []struct {
		resource string
		blocked  bool
	}{
		{"secrets", true},
		{"Secrets", true},
		{"SECRETS", true},
		{"SeCrEtS", true},
		{"certificates", false},
		{"secret", false}, // singular is not the plural resource name
	}
	for _, c := range cases {
		err := checkBlockedResource(c.resource)
		if c.blocked && err == nil {
			t.Errorf("checkBlockedResource(%q) = nil, expected error", c.resource)
		}
		if !c.blocked && err != nil {
			t.Errorf("checkBlockedResource(%q) = %v, expected nil", c.resource, err)
		}
	}
}

// --- TestResolveGVR_SecretsBlocked ---

func TestResolveGVR_SecretsBlocked(t *testing.T) {
	f := newCRDTestFactory()
	for _, resource := range []string{"secrets", "Secrets", "SECRETS"} {
		for _, group := range []string{"", "core"} {
			_, err := resolveGVR(f, "", resource, group, "")
			if err == nil {
				t.Errorf("resolveGVR(resource=%q, group=%q) = nil error, want blocked error", resource, group)
			} else if !strings.Contains(err.Error(), "not exposed") {
				t.Errorf("resolveGVR(resource=%q, group=%q) error = %v, want secrets-blocked message", resource, group, err)
			}
		}
	}
}

// TestResolveGVR_NoBuiltinFallback ensures that when no CRD group matches a
// plural resource name (e.g. "pods", which only exists in the builtin core
// group), resolveGVR refuses to fall back to the builtin match instead of
// erroring. This is the fix for the Secrets bypass: previously an empty
// crdGVRs list silently fell back to the unfiltered (builtin-inclusive) list.
func TestResolveGVR_NoBuiltinFallback(t *testing.T) {
	f := newCRDTestFactory()
	_, err := resolveGVR(f, "", "pods", "", "")
	if err == nil {
		t.Fatal("expected error resolving builtin-only resource via CRD tool, got nil")
	}
	if !strings.Contains(err.Error(), "not a CRD") {
		t.Errorf("expected 'not a CRD' in error, got: %v", err)
	}
}

// --- TestListCustomResources_SecretsBlocked ---

func TestListCustomResources_SecretsBlocked(t *testing.T) {
	f := newCRDTestFactory()

	// Instrument the fake dynamic client to fail the test if any call reaches it.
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

	handler := ListCustomResourcesHandler(f)

	cases := []struct {
		name     string
		resource string
		group    string
	}{
		{"no group", "secrets", ""},
		{"empty group explicit", "secrets", ""},
		{"core group", "secrets", "core"},
		{"uppercase", "Secrets", ""},
		{"all caps", "SECRETS", ""},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			result := callTool(t, handler, map[string]any{
				"namespace": "default",
				"resource":  c.resource,
				"group":     c.group,
			})
			if !isError(result) {
				t.Errorf("expected error for resource=%q group=%q, got success", c.resource, c.group)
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

// --- TestGetCustomResource_SecretsBlocked ---

func TestGetCustomResource_SecretsBlocked(t *testing.T) {
	f := newCRDTestFactory()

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

	handler := GetCustomResourceHandler(f)

	cases := []struct {
		name     string
		resource string
		group    string
	}{
		{"no group", "secrets", ""},
		{"core group", "secrets", "core"},
		{"uppercase", "Secrets", ""},
		{"all caps", "SECRETS", ""},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			result := callTool(t, handler, map[string]any{
				"namespace": "default",
				"resource":  c.resource,
				"name":      "any-secret",
				"group":     c.group,
			})
			if !isError(result) {
				t.Errorf("expected error for resource=%q group=%q, got success", c.resource, c.group)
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

// --- TestStripUnstructuredManagedFields ---

func TestStripUnstructuredManagedFields(t *testing.T) {
	t.Run("removes managedFields", func(t *testing.T) {
		obj := map[string]any{
			"metadata": map[string]any{
				"name": "test",
				"managedFields": []any{
					map[string]any{"manager": "controller"},
				},
			},
		}
		stripUnstructuredManagedFields(obj)
		meta := obj["metadata"].(map[string]any)
		if _, ok := meta["managedFields"]; ok {
			t.Error("expected managedFields to be removed")
		}
		if meta["name"] != "test" {
			t.Error("expected other metadata fields to be preserved")
		}
	})

	t.Run("no-op when no metadata", func(t *testing.T) {
		obj := map[string]any{"spec": map[string]any{}}
		stripUnstructuredManagedFields(obj) // should not panic
	})

	t.Run("no-op when no managedFields", func(t *testing.T) {
		obj := map[string]any{
			"metadata": map[string]any{"name": "test"},
		}
		stripUnstructuredManagedFields(obj)
		meta := obj["metadata"].(map[string]any)
		if meta["name"] != "test" {
			t.Error("expected metadata to be unchanged")
		}
	})
}
