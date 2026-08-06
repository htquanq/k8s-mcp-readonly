package tools

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"testing"

	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"
	appsv1 "k8s.io/api/apps/v1"
	batchv1 "k8s.io/api/batch/v1"
	corev1 "k8s.io/api/core/v1"
	networkingv1 "k8s.io/api/networking/v1"
	"k8s.io/apimachinery/pkg/api/resource"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/util/intstr"
	"k8s.io/client-go/kubernetes/fake"

	"github.com/vnops/k8s-mcp/internal/k8s"
)

func int32Ptr(i int32) *int32 { return &i }
func strPtr(s string) *string { return &s }

// newTestFactory creates a ClientFactory with a pre-injected fake clientset
// for the empty context key (default context).
func newTestFactory() *k8s.ClientFactory {
	fakeCS := fake.NewClientset(
		// Pod with label for selector tests
		&corev1.Pod{
			ObjectMeta: metav1.ObjectMeta{
				Name:      "test-pod",
				Namespace: "default",
				Labels:    map[string]string{"app": "nginx"},
			},
			Spec: corev1.PodSpec{
				NodeName:   "node-1",
				Containers: []corev1.Container{{Name: "app", Image: "nginx:1.25"}},
			},
			Status: corev1.PodStatus{
				Phase: corev1.PodRunning,
				PodIP: "10.0.0.1",
				ContainerStatuses: []corev1.ContainerStatus{
					{Name: "app", Ready: true, RestartCount: 2},
				},
			},
		},
		&appsv1.Deployment{
			ObjectMeta: metav1.ObjectMeta{Name: "test-deploy", Namespace: "default"},
			Spec: appsv1.DeploymentSpec{
				Replicas: int32Ptr(3),
				Template: corev1.PodTemplateSpec{
					Spec: corev1.PodSpec{
						Containers: []corev1.Container{{Name: "app", Image: "nginx:1.25"}},
					},
				},
			},
			Status: appsv1.DeploymentStatus{
				ReadyReplicas:     3,
				UpdatedReplicas:   3,
				AvailableReplicas: 3,
			},
		},
		&corev1.Service{
			ObjectMeta: metav1.ObjectMeta{Name: "test-svc", Namespace: "default"},
			Spec: corev1.ServiceSpec{
				Type:      corev1.ServiceTypeClusterIP,
				ClusterIP: "10.96.0.1",
				Ports: []corev1.ServicePort{
					{Name: "http", Port: 80, TargetPort: intstr.FromInt32(8080), Protocol: corev1.ProtocolTCP},
				},
				Selector: map[string]string{"app": "test"},
			},
		},
		&corev1.Event{
			ObjectMeta: metav1.ObjectMeta{Name: "test-event", Namespace: "default"},
			Type:       "Warning",
			Reason:     "BackOff",
			Message:    "Back-off restarting failed container",
			InvolvedObject: corev1.ObjectReference{
				Kind: "Pod",
				Name: "test-pod",
			},
			Count: 5,
		},
		&corev1.ConfigMap{
			ObjectMeta: metav1.ObjectMeta{Name: "test-cm", Namespace: "default"},
			Data:       map[string]string{"config.yaml": "key: value", "app.env": "FOO=bar"},
		},
		&batchv1.Job{
			ObjectMeta: metav1.ObjectMeta{Name: "test-job", Namespace: "default"},
			Spec: batchv1.JobSpec{
				Completions: int32Ptr(1),
			},
			Status: batchv1.JobStatus{
				Succeeded: 1,
			},
		},
		&batchv1.CronJob{
			ObjectMeta: metav1.ObjectMeta{Name: "test-cron", Namespace: "default"},
			Spec: batchv1.CronJobSpec{
				Schedule: "*/5 * * * *",
			},
		},
		&networkingv1.Ingress{
			ObjectMeta: metav1.ObjectMeta{Name: "test-ingress", Namespace: "default"},
			Spec: networkingv1.IngressSpec{
				IngressClassName: strPtr("nginx"),
				Rules: []networkingv1.IngressRule{
					{Host: "example.com"},
				},
			},
		},
		&corev1.PersistentVolumeClaim{
			ObjectMeta: metav1.ObjectMeta{Name: "test-pvc", Namespace: "default"},
			Spec: corev1.PersistentVolumeClaimSpec{
				AccessModes:      []corev1.PersistentVolumeAccessMode{corev1.ReadWriteOnce},
				StorageClassName: strPtr("standard"),
				VolumeName:       "pv-1",
			},
			Status: corev1.PersistentVolumeClaimStatus{
				Phase: corev1.ClaimBound,
				Capacity: corev1.ResourceList{
					corev1.ResourceStorage: resource.MustParse("10Gi"),
				},
			},
		},
		&appsv1.StatefulSet{
			ObjectMeta: metav1.ObjectMeta{Name: "test-statefulset", Namespace: "default"},
			Spec: appsv1.StatefulSetSpec{
				Replicas: int32Ptr(2),
				Template: corev1.PodTemplateSpec{
					Spec: corev1.PodSpec{
						Containers: []corev1.Container{{Name: "app", Image: "postgres:16"}},
					},
				},
			},
			Status: appsv1.StatefulSetStatus{
				ReadyReplicas: 2,
			},
		},
		&appsv1.DaemonSet{
			ObjectMeta: metav1.ObjectMeta{Name: "test-daemonset", Namespace: "default"},
			Spec: appsv1.DaemonSetSpec{
				Template: corev1.PodTemplateSpec{
					Spec: corev1.PodSpec{
						Containers: []corev1.Container{{Name: "app", Image: "fluentd:v1"}},
					},
				},
			},
			Status: appsv1.DaemonSetStatus{
				DesiredNumberScheduled: 3,
				CurrentNumberScheduled: 3,
				NumberReady:            3,
			},
		},
	)

	factory := k8s.NewClientFactory()
	factory.InjectClient("", fakeCS)
	return factory
}

// newMultiContextFactory creates a factory with two contexts for context-routing tests.
func newMultiContextFactory() *k8s.ClientFactory {
	factoryA := fake.NewClientset(
		&corev1.Pod{
			ObjectMeta: metav1.ObjectMeta{Name: "pod-in-cluster-a", Namespace: "default"},
			Spec:       corev1.PodSpec{Containers: []corev1.Container{{Name: "app", Image: "a:1"}}},
			Status:     corev1.PodStatus{Phase: corev1.PodRunning},
		},
	)
	factoryB := fake.NewClientset(
		&corev1.Pod{
			ObjectMeta: metav1.ObjectMeta{Name: "pod-in-cluster-b", Namespace: "default"},
			Spec:       corev1.PodSpec{Containers: []corev1.Container{{Name: "app", Image: "b:1"}}},
			Status:     corev1.PodStatus{Phase: corev1.PodRunning},
		},
	)

	factory := k8s.NewClientFactory()
	factory.InjectClient("cluster-a", factoryA)
	factory.InjectClient("cluster-b", factoryB)
	return factory
}

func setupTestServer(factory *k8s.ClientFactory) *server.MCPServer {
	s := server.NewMCPServer("k8s-mcp-test", "1.0.0", server.WithToolCapabilities(true))
	RegisterAll(s, factory)
	return s
}

func callTool(t *testing.T, handler func(context.Context, mcp.CallToolRequest) (*mcp.CallToolResult, error), args map[string]any) *mcp.CallToolResult {
	t.Helper()
	req := mcp.CallToolRequest{}
	req.Params.Arguments = args
	result, err := handler(context.Background(), req)
	if err != nil {
		t.Fatalf("handler returned error: %v", err)
	}
	return result
}

func getResultText(t *testing.T, result *mcp.CallToolResult) string {
	t.Helper()
	if len(result.Content) == 0 {
		t.Fatal("result has no content")
	}
	tc, ok := result.Content[0].(mcp.TextContent)
	if !ok {
		t.Fatalf("content is not TextContent: %T", result.Content[0])
	}
	return tc.Text
}

func isError(result *mcp.CallToolResult) bool {
	return result.IsError
}

// --- List Pods ---

func TestListPods(t *testing.T) {
	f := newTestFactory()
	handler := ListPodsHandler(f)

	t.Run("success", func(t *testing.T) {
		result := callTool(t, handler, map[string]any{"namespace": "default"})
		text := getResultText(t, result)
		if !strings.Contains(text, "test-pod") {
			t.Errorf("expected pod name in result, got: %s", text)
		}
		if !strings.Contains(text, "Running") {
			t.Errorf("expected Running phase in result, got: %s", text)
		}
	})

	t.Run("missing namespace", func(t *testing.T) {
		result := callTool(t, handler, map[string]any{})
		if !isError(result) {
			t.Error("expected error for missing namespace")
		}
	})

	t.Run("empty namespace returns empty list", func(t *testing.T) {
		result := callTool(t, handler, map[string]any{"namespace": "nonexistent"})
		text := getResultText(t, result)
		if text != "[]" {
			t.Errorf("expected empty list, got: %s", text)
		}
	})

	t.Run("labelSelector filters pods", func(t *testing.T) {
		result := callTool(t, handler, map[string]any{"namespace": "default", "labelSelector": "app=nginx"})
		text := getResultText(t, result)
		if !strings.Contains(text, "test-pod") {
			t.Errorf("expected test-pod with app=nginx label, got: %s", text)
		}

		result2 := callTool(t, handler, map[string]any{"namespace": "default", "labelSelector": "app=nonexistent"})
		text2 := getResultText(t, result2)
		if text2 != "[]" {
			t.Errorf("expected empty list for nonexistent label, got: %s", text2)
		}
	})
}

// --- Get Pod ---

func TestGetPod(t *testing.T) {
	f := newTestFactory()
	handler := GetPodHandler(f)

	t.Run("success", func(t *testing.T) {
		result := callTool(t, handler, map[string]any{"namespace": "default", "name": "test-pod"})
		text := getResultText(t, result)
		if !strings.Contains(text, "test-pod") {
			t.Errorf("expected pod name in result, got: %s", text)
		}
	})

	t.Run("not found", func(t *testing.T) {
		result := callTool(t, handler, map[string]any{"namespace": "default", "name": "nonexistent"})
		if !isError(result) {
			t.Error("expected error for nonexistent pod")
		}
	})

	t.Run("missing params", func(t *testing.T) {
		result := callTool(t, handler, map[string]any{"namespace": "default"})
		if !isError(result) {
			t.Error("expected error for missing name")
		}
	})

	t.Run("managedFields stripped", func(t *testing.T) {
		result := callTool(t, handler, map[string]any{"namespace": "default", "name": "test-pod"})
		text := getResultText(t, result)
		if strings.Contains(text, "managedFields") {
			t.Error("expected managedFields to be stripped from output")
		}
	})
}

// --- List Deployments ---

func TestListDeployments(t *testing.T) {
	f := newTestFactory()
	handler := ListDeploymentsHandler(f)

	t.Run("success", func(t *testing.T) {
		result := callTool(t, handler, map[string]any{"namespace": "default"})
		text := getResultText(t, result)
		if !strings.Contains(text, "test-deploy") {
			t.Errorf("expected deployment name in result, got: %s", text)
		}
		if !strings.Contains(text, "3/3") {
			t.Errorf("expected 3/3 ready in result, got: %s", text)
		}
	})

	t.Run("missing namespace", func(t *testing.T) {
		result := callTool(t, handler, map[string]any{})
		if !isError(result) {
			t.Error("expected error for missing namespace")
		}
	})
}

// --- Get Deployment ---

func TestGetDeployment(t *testing.T) {
	f := newTestFactory()
	handler := GetDeploymentHandler(f)

	t.Run("success", func(t *testing.T) {
		result := callTool(t, handler, map[string]any{"namespace": "default", "name": "test-deploy"})
		text := getResultText(t, result)
		if !strings.Contains(text, "test-deploy") {
			t.Errorf("expected deployment name in result, got: %s", text)
		}
	})

	t.Run("not found", func(t *testing.T) {
		result := callTool(t, handler, map[string]any{"namespace": "default", "name": "nonexistent"})
		if !isError(result) {
			t.Error("expected error for nonexistent deployment")
		}
	})

	t.Run("missing params", func(t *testing.T) {
		result := callTool(t, handler, map[string]any{"namespace": "default"})
		if !isError(result) {
			t.Error("expected error for missing name")
		}
	})
}

// --- List Services ---

func TestListServices(t *testing.T) {
	f := newTestFactory()
	handler := ListServicesHandler(f)

	t.Run("success", func(t *testing.T) {
		result := callTool(t, handler, map[string]any{"namespace": "default"})
		text := getResultText(t, result)
		if !strings.Contains(text, "test-svc") {
			t.Errorf("expected service name in result, got: %s", text)
		}
		if !strings.Contains(text, "10.96.0.1") {
			t.Errorf("expected clusterIP in result, got: %s", text)
		}
	})

	t.Run("missing namespace", func(t *testing.T) {
		result := callTool(t, handler, map[string]any{})
		if !isError(result) {
			t.Error("expected error for missing namespace")
		}
	})
}

// --- Get Service ---

func TestGetService(t *testing.T) {
	f := newTestFactory()
	handler := GetServiceHandler(f)

	t.Run("success", func(t *testing.T) {
		result := callTool(t, handler, map[string]any{"namespace": "default", "name": "test-svc"})
		text := getResultText(t, result)
		if !strings.Contains(text, "test-svc") {
			t.Errorf("expected service name in result, got: %s", text)
		}
	})

	t.Run("not found", func(t *testing.T) {
		result := callTool(t, handler, map[string]any{"namespace": "default", "name": "nonexistent"})
		if !isError(result) {
			t.Error("expected error for nonexistent service")
		}
	})

	t.Run("missing params", func(t *testing.T) {
		result := callTool(t, handler, map[string]any{"namespace": "default"})
		if !isError(result) {
			t.Error("expected error for missing name")
		}
	})
}

// --- List Events ---

func TestListEvents(t *testing.T) {
	f := newTestFactory()
	handler := ListEventsHandler(f)

	t.Run("success", func(t *testing.T) {
		result := callTool(t, handler, map[string]any{"namespace": "default"})
		text := getResultText(t, result)
		if !strings.Contains(text, "BackOff") {
			t.Errorf("expected event reason in result, got: %s", text)
		}
	})

	t.Run("zero timestamps render as empty", func(t *testing.T) {
		result := callTool(t, handler, map[string]any{"namespace": "default"})
		text := getResultText(t, result)
		// The test event has zero-value timestamps; they should be empty strings, not "0001-01-01..."
		if strings.Contains(text, "0001-01-01") {
			t.Error("expected zero timestamps to render as empty string, got 0001-01-01")
		}
	})

	t.Run("missing namespace", func(t *testing.T) {
		result := callTool(t, handler, map[string]any{})
		if !isError(result) {
			t.Error("expected error for missing namespace")
		}
	})
}

// --- List ConfigMaps ---

func TestListConfigMaps(t *testing.T) {
	f := newTestFactory()
	handler := ListConfigMapsHandler(f)

	t.Run("success", func(t *testing.T) {
		result := callTool(t, handler, map[string]any{"namespace": "default"})
		text := getResultText(t, result)
		if !strings.Contains(text, "test-cm") {
			t.Errorf("expected configmap name in result, got: %s", text)
		}
	})

	t.Run("data keys are sorted", func(t *testing.T) {
		result := callTool(t, handler, map[string]any{"namespace": "default"})
		text := getResultText(t, result)
		// "app.env" should come before "config.yaml" alphabetically
		appIdx := strings.Index(text, "app.env")
		cfgIdx := strings.Index(text, "config.yaml")
		if appIdx == -1 || cfgIdx == -1 {
			t.Fatalf("expected both keys in output, got: %s", text)
		}
		if appIdx > cfgIdx {
			t.Errorf("expected data keys to be sorted (app.env before config.yaml)")
		}
	})

	t.Run("missing namespace", func(t *testing.T) {
		result := callTool(t, handler, map[string]any{})
		if !isError(result) {
			t.Error("expected error for missing namespace")
		}
	})
}

// --- Get ConfigMap ---

func TestGetConfigMap(t *testing.T) {
	f := newTestFactory()
	handler := GetConfigMapHandler(f)

	t.Run("success", func(t *testing.T) {
		result := callTool(t, handler, map[string]any{"namespace": "default", "name": "test-cm"})
		text := getResultText(t, result)
		if !strings.Contains(text, "config.yaml") {
			t.Errorf("expected configmap data key in result, got: %s", text)
		}
	})

	t.Run("not found", func(t *testing.T) {
		result := callTool(t, handler, map[string]any{"namespace": "default", "name": "nonexistent"})
		if !isError(result) {
			t.Error("expected error for nonexistent configmap")
		}
	})

	t.Run("missing params", func(t *testing.T) {
		result := callTool(t, handler, map[string]any{"namespace": "default"})
		if !isError(result) {
			t.Error("expected error for missing name")
		}
	})
}

// --- List Jobs ---

func TestListJobs(t *testing.T) {
	f := newTestFactory()
	handler := ListJobsHandler(f)

	t.Run("success", func(t *testing.T) {
		result := callTool(t, handler, map[string]any{"namespace": "default"})
		text := getResultText(t, result)
		if !strings.Contains(text, "test-job") {
			t.Errorf("expected job name in result, got: %s", text)
		}
	})

	t.Run("missing namespace", func(t *testing.T) {
		result := callTool(t, handler, map[string]any{})
		if !isError(result) {
			t.Error("expected error for missing namespace")
		}
	})
}

// --- Get Job ---

func TestGetJob(t *testing.T) {
	f := newTestFactory()
	handler := GetJobHandler(f)

	t.Run("success", func(t *testing.T) {
		result := callTool(t, handler, map[string]any{"namespace": "default", "name": "test-job"})
		text := getResultText(t, result)
		if !strings.Contains(text, "test-job") {
			t.Errorf("expected job name in result, got: %s", text)
		}
	})

	t.Run("not found", func(t *testing.T) {
		result := callTool(t, handler, map[string]any{"namespace": "default", "name": "nonexistent"})
		if !isError(result) {
			t.Error("expected error for nonexistent job")
		}
	})

	t.Run("missing params", func(t *testing.T) {
		result := callTool(t, handler, map[string]any{"namespace": "default"})
		if !isError(result) {
			t.Error("expected error for missing name")
		}
	})
}

// --- List CronJobs ---

func TestListCronJobs(t *testing.T) {
	f := newTestFactory()
	handler := ListCronJobsHandler(f)

	t.Run("success", func(t *testing.T) {
		result := callTool(t, handler, map[string]any{"namespace": "default"})
		text := getResultText(t, result)
		if !strings.Contains(text, "test-cron") {
			t.Errorf("expected cronjob name in result, got: %s", text)
		}
	})

	t.Run("missing namespace", func(t *testing.T) {
		result := callTool(t, handler, map[string]any{})
		if !isError(result) {
			t.Error("expected error for missing namespace")
		}
	})
}

// --- Get CronJob ---

func TestGetCronJob(t *testing.T) {
	f := newTestFactory()
	handler := GetCronJobHandler(f)

	t.Run("success", func(t *testing.T) {
		result := callTool(t, handler, map[string]any{"namespace": "default", "name": "test-cron"})
		text := getResultText(t, result)
		if !strings.Contains(text, "test-cron") {
			t.Errorf("expected cronjob name in result, got: %s", text)
		}
		if !strings.Contains(text, "*/5 * * * *") {
			t.Errorf("expected schedule in result, got: %s", text)
		}
	})

	t.Run("not found", func(t *testing.T) {
		result := callTool(t, handler, map[string]any{"namespace": "default", "name": "nonexistent"})
		if !isError(result) {
			t.Error("expected error for nonexistent cronjob")
		}
	})

	t.Run("missing params", func(t *testing.T) {
		result := callTool(t, handler, map[string]any{"namespace": "default"})
		if !isError(result) {
			t.Error("expected error for missing name")
		}
	})

	t.Run("managedFields stripped", func(t *testing.T) {
		result := callTool(t, handler, map[string]any{"namespace": "default", "name": "test-cron"})
		text := getResultText(t, result)
		if strings.Contains(text, "managedFields") {
			t.Error("expected managedFields to be stripped from output")
		}
	})
}

// --- List Ingresses ---

func TestListIngresses(t *testing.T) {
	f := newTestFactory()
	handler := ListIngressesHandler(f)

	t.Run("success", func(t *testing.T) {
		result := callTool(t, handler, map[string]any{"namespace": "default"})
		text := getResultText(t, result)
		if !strings.Contains(text, "test-ingress") {
			t.Errorf("expected ingress name in result, got: %s", text)
		}
		if !strings.Contains(text, "example.com") {
			t.Errorf("expected host in result, got: %s", text)
		}
	})

	t.Run("missing namespace", func(t *testing.T) {
		result := callTool(t, handler, map[string]any{})
		if !isError(result) {
			t.Error("expected error for missing namespace")
		}
	})
}

// --- Get Ingress ---

func TestGetIngress(t *testing.T) {
	f := newTestFactory()
	handler := GetIngressHandler(f)

	t.Run("success", func(t *testing.T) {
		result := callTool(t, handler, map[string]any{"namespace": "default", "name": "test-ingress"})
		text := getResultText(t, result)
		if !strings.Contains(text, "test-ingress") {
			t.Errorf("expected ingress name in result, got: %s", text)
		}
	})

	t.Run("not found", func(t *testing.T) {
		result := callTool(t, handler, map[string]any{"namespace": "default", "name": "nonexistent"})
		if !isError(result) {
			t.Error("expected error for nonexistent ingress")
		}
	})

	t.Run("missing params", func(t *testing.T) {
		result := callTool(t, handler, map[string]any{"namespace": "default"})
		if !isError(result) {
			t.Error("expected error for missing name")
		}
	})
}

// --- Context Routing ---

func TestContextRouting(t *testing.T) {
	f := newMultiContextFactory()
	handler := ListPodsHandler(f)

	t.Run("cluster-a context returns cluster-a pods", func(t *testing.T) {
		result := callTool(t, handler, map[string]any{"namespace": "default", "context": "cluster-a"})
		text := getResultText(t, result)
		if !strings.Contains(text, "pod-in-cluster-a") {
			t.Errorf("expected pod-in-cluster-a, got: %s", text)
		}
		if strings.Contains(text, "pod-in-cluster-b") {
			t.Error("unexpected pod-in-cluster-b in cluster-a context")
		}
	})

	t.Run("cluster-b context returns cluster-b pods", func(t *testing.T) {
		result := callTool(t, handler, map[string]any{"namespace": "default", "context": "cluster-b"})
		text := getResultText(t, result)
		if !strings.Contains(text, "pod-in-cluster-b") {
			t.Errorf("expected pod-in-cluster-b, got: %s", text)
		}
		if strings.Contains(text, "pod-in-cluster-a") {
			t.Error("unexpected pod-in-cluster-a in cluster-b context")
		}
	})
}

// --- E2E: Readonly Permission Enforcement ---

func TestReadonlyEnforcement(t *testing.T) {
	f := newTestFactory()
	mcpSrv := setupTestServer(f)

	t.Run("only readonly tools registered", func(t *testing.T) {
		registeredTools := mcpSrv.ListTools()
		allowedPrefixes := []string{"list_", "get_"}
		for name := range registeredTools {
			valid := false
			for _, prefix := range allowedPrefixes {
				if strings.HasPrefix(name, prefix) {
					valid = true
					break
				}
			}
			if !valid {
				t.Errorf("tool %q does not start with an allowed prefix (list_, get_)", name)
			}
		}
	})

	t.Run("no mutation tools exist", func(t *testing.T) {
		registeredTools := mcpSrv.ListTools()
		mutationPrefixes := []string{"create_", "delete_", "update_", "patch_", "exec_", "apply_", "scale_"}
		for name := range registeredTools {
			for _, prefix := range mutationPrefixes {
				if strings.HasPrefix(name, prefix) {
					t.Errorf("mutation tool found: %s", name)
				}
			}
		}
	})

	t.Run("expected tool count is 29", func(t *testing.T) {
		registeredTools := mcpSrv.ListTools()
		// 22 resource tools (incl. pvcs/statefulsets/daemonsets) + 1 list_contexts +
		// 4 CRD tools + 2 generic dynamic-client tools (list_resource/get_resource) = 29
		expectedCount := 29
		if len(registeredTools) != expectedCount {
			t.Errorf("expected %d tools, got %d", expectedCount, len(registeredTools))
			for name := range registeredTools {
				t.Logf("  tool: %s", name)
			}
		}
	})

	t.Run("all resource tools require namespace param", func(t *testing.T) {
		registeredTools := mcpSrv.ListTools()
		// These tools don't require namespace
		noNamespace := map[string]bool{
			"list_contexts":      true,
			"list_api_groups":    true,
			"list_api_resources": true,
			// list_resource/get_resource take an optional namespace: empty
			// means cluster-scoped (e.g. nodes), matching kubectl semantics.
			"list_resource": true,
			"get_resource":  true,
		}
		for name, st := range registeredTools {
			if noNamespace[name] {
				continue
			}
			tool := st.Tool
			schema := tool.InputSchema
			_, hasNamespace := schema.Properties["namespace"]
			if !hasNamespace {
				t.Errorf("tool %q missing namespace property", name)
				continue
			}

			required := false
			for _, r := range schema.Required {
				if r == "namespace" {
					required = true
					break
				}
			}
			if !required {
				t.Errorf("tool %q has namespace but it's not required", name)
			}
		}
	})

	t.Run("all resource tools have optional context param", func(t *testing.T) {
		registeredTools := mcpSrv.ListTools()
		for name, st := range registeredTools {
			if name == "list_contexts" {
				continue // list_contexts is the discovery tool itself
			}
			tool := st.Tool
			schema := tool.InputSchema
			_, hasContext := schema.Properties["context"]
			if !hasContext {
				t.Errorf("tool %q missing context property", name)
			}
		}
	})
}

// --- JSON output format ---

func TestJSONOutputFormat(t *testing.T) {
	f := newTestFactory()

	t.Run("list tools return valid JSON arrays", func(t *testing.T) {
		handlers := map[string]func(context.Context, mcp.CallToolRequest) (*mcp.CallToolResult, error){
			"list_pods":         ListPodsHandler(f),
			"list_deployments":  ListDeploymentsHandler(f),
			"list_services":     ListServicesHandler(f),
			"list_events":       ListEventsHandler(f),
			"list_configmaps":   ListConfigMapsHandler(f),
			"list_jobs":         ListJobsHandler(f),
			"list_cronjobs":     ListCronJobsHandler(f),
			"list_ingresses":    ListIngressesHandler(f),
			"list_pvcs":         ListPVCsHandler(f),
			"list_statefulsets": ListStatefulSetsHandler(f),
			"list_daemonsets":   ListDaemonSetsHandler(f),
		}

		for name, handler := range handlers {
			t.Run(name, func(t *testing.T) {
				result := callTool(t, handler, map[string]any{"namespace": "default"})
				text := getResultText(t, result)
				var arr []json.RawMessage
				if err := json.Unmarshal([]byte(text), &arr); err != nil {
					t.Errorf("output is not valid JSON array: %v\nOutput: %s", err, text)
				}
			})
		}
	})

	t.Run("get tools return valid JSON objects", func(t *testing.T) {
		handlers := map[string]struct {
			handler func(context.Context, mcp.CallToolRequest) (*mcp.CallToolResult, error)
			args    map[string]any
		}{
			"get_pod":         {GetPodHandler(f), map[string]any{"namespace": "default", "name": "test-pod"}},
			"get_deployment":  {GetDeploymentHandler(f), map[string]any{"namespace": "default", "name": "test-deploy"}},
			"get_service":     {GetServiceHandler(f), map[string]any{"namespace": "default", "name": "test-svc"}},
			"get_configmap":   {GetConfigMapHandler(f), map[string]any{"namespace": "default", "name": "test-cm"}},
			"get_job":         {GetJobHandler(f), map[string]any{"namespace": "default", "name": "test-job"}},
			"get_cronjob":     {GetCronJobHandler(f), map[string]any{"namespace": "default", "name": "test-cron"}},
			"get_ingress":     {GetIngressHandler(f), map[string]any{"namespace": "default", "name": "test-ingress"}},
			"get_pvc":         {GetPVCHandler(f), map[string]any{"namespace": "default", "name": "test-pvc"}},
			"get_statefulset": {GetStatefulSetHandler(f), map[string]any{"namespace": "default", "name": "test-statefulset"}},
			"get_daemonset":   {GetDaemonSetHandler(f), map[string]any{"namespace": "default", "name": "test-daemonset"}},
		}

		for name, tc := range handlers {
			t.Run(name, func(t *testing.T) {
				result := callTool(t, tc.handler, tc.args)
				text := getResultText(t, result)
				var obj map[string]any
				if err := json.Unmarshal([]byte(text), &obj); err != nil {
					t.Errorf("output is not valid JSON object: %v\nOutput: %s", err, text)
				}
			})
		}
	})
}

// --- List limit param ---

// TestListPodsLimit verifies the optional "limit" param caps the number of
// items returned, backstopped client-side since the fake clientset used
// here (unlike a real API server) does not honor ListOptions.Limit.
func TestListPodsLimit(t *testing.T) {
	extraPods := make([]runtime.Object, 0, 6)
	for i := 0; i < 6; i++ {
		extraPods = append(extraPods, &corev1.Pod{
			ObjectMeta: metav1.ObjectMeta{
				Name:      fmt.Sprintf("limit-pod-%d", i),
				Namespace: "limit-ns",
			},
			Spec:   corev1.PodSpec{Containers: []corev1.Container{{Name: "app", Image: "nginx:1.25"}}},
			Status: corev1.PodStatus{Phase: corev1.PodRunning},
		})
	}
	fakeCS := fake.NewClientset(extraPods...)
	factory := k8s.NewClientFactory()
	factory.InjectClient("", fakeCS)

	handler := ListPodsHandler(factory)

	t.Run("limit=3 caps results", func(t *testing.T) {
		result := callTool(t, handler, map[string]any{"namespace": "limit-ns", "limit": 3})
		text := getResultText(t, result)
		var items []json.RawMessage
		if err := json.Unmarshal([]byte(text), &items); err != nil {
			t.Fatalf("output is not valid JSON array: %v", err)
		}
		if len(items) != 3 {
			t.Errorf("expected 3 items with limit=3, got %d", len(items))
		}
	})

	t.Run("default limit returns all 6", func(t *testing.T) {
		result := callTool(t, handler, map[string]any{"namespace": "limit-ns"})
		text := getResultText(t, result)
		var items []json.RawMessage
		if err := json.Unmarshal([]byte(text), &items); err != nil {
			t.Fatalf("output is not valid JSON array: %v", err)
		}
		if len(items) != 6 {
			t.Errorf("expected 6 items with default limit, got %d", len(items))
		}
	})
}
