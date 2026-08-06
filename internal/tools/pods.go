package tools

import (
	"context"
	"fmt"
	"io"
	"strings"

	"github.com/mark3labs/mcp-go/mcp"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"

	"github.com/vnops/k8s-mcp/internal/k8s"
)

func ListPodsTool() mcp.Tool {
	return mcp.NewTool("list_pods",
		mcp.WithDescription("List pods in a namespace with their status, restarts, and age"),
		mcp.WithString("context", mcp.Description(contextParamDesc)),
		mcp.WithString("namespace", mcp.Required(), mcp.Description("Kubernetes namespace")),
		mcp.WithString("labelSelector", mcp.Description("Label selector (e.g. app=nginx)")),
		mcp.WithString("fieldSelector", mcp.Description("Field selector (e.g. status.phase=Running)")),
		mcp.WithNumber("limit", mcp.Description("Max items to return (default 200)")),
	)
}

func ListPodsHandler(factory *k8s.ClientFactory) func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	return func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		clientset, namespace, _, errResult := requireParams(req, factory, false)
		if errResult != nil {
			return errResult, nil
		}

		limit := getLimit(req)
		opts := metav1.ListOptions{
			LabelSelector: req.GetString("labelSelector", ""),
			FieldSelector: req.GetString("fieldSelector", ""),
			Limit:         limit,
		}

		pods, err := clientset.CoreV1().Pods(namespace).List(ctx, opts)
		if err != nil {
			return mcp.NewToolResultError(fmt.Sprintf("failed to list pods: %v", err)), nil
		}
		pods.Items = applyLimit(pods.Items, limit)

		type podSummary struct {
			Name       string   `json:"name"`
			Phase      string   `json:"phase"`
			Ready      string   `json:"ready"`
			Restarts   int32    `json:"restarts"`
			Age        string   `json:"age"`
			Node       string   `json:"node"`
			IP         string   `json:"ip"`
			Containers []string `json:"containers"`
		}

		summaries := make([]podSummary, 0, len(pods.Items))
		for _, pod := range pods.Items {
			readyCount := 0
			var restarts int32
			containers := make([]string, 0, len(pod.Spec.Containers))
			for _, c := range pod.Spec.Containers {
				containers = append(containers, c.Name)
			}
			for _, cs := range pod.Status.ContainerStatuses {
				if cs.Ready {
					readyCount++
				}
				restarts += cs.RestartCount
			}

			summaries = append(summaries, podSummary{
				Name:       pod.Name,
				Phase:      string(pod.Status.Phase),
				Ready:      fmt.Sprintf("%d/%d", readyCount, len(pod.Spec.Containers)),
				Restarts:   restarts,
				Age:        age(pod.CreationTimestamp.Time),
				Node:       pod.Spec.NodeName,
				IP:         pod.Status.PodIP,
				Containers: containers,
			})
		}

		return marshalJSON(summaries), nil
	}
}

func GetPodTool() mcp.Tool {
	return mcp.NewTool("get_pod",
		mcp.WithDescription("Get full pod spec and status including containers, volumes, and conditions"),
		mcp.WithString("context", mcp.Description(contextParamDesc)),
		mcp.WithString("namespace", mcp.Required(), mcp.Description("Kubernetes namespace")),
		mcp.WithString("name", mcp.Required(), mcp.Description("Pod name")),
	)
}

func GetPodHandler(factory *k8s.ClientFactory) func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	return func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		clientset, namespace, name, errResult := requireParams(req, factory, true)
		if errResult != nil {
			return errResult, nil
		}

		pod, err := clientset.CoreV1().Pods(namespace).Get(ctx, name, metav1.GetOptions{})
		if err != nil {
			return mcp.NewToolResultError(fmt.Sprintf("failed to get pod: %v", err)), nil
		}

		pod.ManagedFields = nil
		return marshalJSON(pod), nil
	}
}

func GetPodLogsTool() mcp.Tool {
	return mcp.NewTool("get_pod_logs",
		mcp.WithDescription("Get logs from a pod. Useful for debugging crashes, errors, and application behavior"),
		mcp.WithString("context", mcp.Description(contextParamDesc)),
		mcp.WithString("namespace", mcp.Required(), mcp.Description("Kubernetes namespace")),
		mcp.WithString("name", mcp.Required(), mcp.Description("Pod name")),
		mcp.WithString("container", mcp.Description("Container name (required for multi-container pods)")),
		mcp.WithNumber("tailLines", mcp.Description("Number of lines from the end of the log to return (default 100)")),
		mcp.WithNumber("sinceSeconds", mcp.Description("Only return logs newer than this many seconds")),
		mcp.WithBoolean("previous", mcp.Description("Return logs from the previous terminated container (useful for crash debugging)")),
	)
}

// readCappedLogs reads a pod log stream into a string, capping the amount of
// memory buffered to maxResponseBytes+1 via io.LimitReader. This guards
// against OOM from unbounded log streams before truncatedResult() ever sees
// the data (io.Copy into a strings.Builder would otherwise buffer the full
// stream first). The +1 lets truncatedResult() detect and flag truncation.
//
// On a mid-stream read error, the data buffered so far is still returned
// alongside the error so callers can surface partial logs instead of
// discarding them outright.
func readCappedLogs(stream io.Reader) (string, error) {
	limited := io.LimitReader(stream, maxResponseBytes+1)
	var sb strings.Builder
	if _, err := io.Copy(&sb, limited); err != nil {
		return sb.String(), err
	}
	return sb.String(), nil
}

func GetPodLogsHandler(factory *k8s.ClientFactory) func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	return func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		clientset, namespace, name, errResult := requireParams(req, factory, true)
		if errResult != nil {
			return errResult, nil
		}

		tailLines := int64(req.GetInt("tailLines", 100))
		opts := &corev1.PodLogOptions{
			TailLines: &tailLines,
		}

		if container := req.GetString("container", ""); container != "" {
			opts.Container = container
		}

		sinceSeconds := int64(req.GetInt("sinceSeconds", 0))
		if sinceSeconds > 0 {
			opts.SinceSeconds = &sinceSeconds
		}

		if req.GetBool("previous", false) {
			opts.Previous = true
		}

		stream, err := clientset.CoreV1().Pods(namespace).GetLogs(name, opts).Stream(ctx)
		if err != nil {
			return mcp.NewToolResultError(fmt.Sprintf("failed to get pod logs: %v", err)), nil
		}
		defer func() { _ = stream.Close() }()

		logText, err := readCappedLogs(stream)
		if err != nil {
			if logText == "" {
				return mcp.NewToolResultError(fmt.Sprintf("failed to read log stream: %v", err)), nil
			}
			// Surface what was captured before the stream failed rather than
			// discarding it; the error is appended as a trailing notice.
			logText = fmt.Sprintf("%s\n(partial: log stream read error: %v)", logText, err)
		}

		if logText == "" {
			logText = "(no logs available)"
		}

		return truncatedResult(logText), nil
	}
}
