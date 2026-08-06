// Package prompts defines MCP prompt templates that guide an LLM through
// multi-tool debugging workflows against the readonly k8s-mcp tool set.
package prompts

import (
	"context"
	"fmt"

	"github.com/mark3labs/mcp-go/mcp"
)

// DebugCrashingPodPrompt returns the "debug-crashing-pod" prompt definition.
//
// It accepts:
//   - namespace (required): the namespace to investigate
//   - pod (optional): a known pod name. When omitted, the returned message
//     instructs the LLM to first call list_pods to find a non-Running /
//     crash-looping pod before proceeding.
func DebugCrashingPodPrompt() mcp.Prompt {
	return mcp.NewPrompt("debug-crashing-pod",
		mcp.WithPromptDescription("Guides the LLM through diagnosing a crashing or crash-looping pod: "+
			"list_pods (if pod not given) -> get_pod (exit codes/restarts) -> get_pod_logs (previous=true) -> list_events."),
		mcp.WithArgument("namespace",
			mcp.ArgumentDescription("Kubernetes namespace to investigate"),
			mcp.RequiredArgument(),
		),
		mcp.WithArgument("pod",
			mcp.ArgumentDescription("Known pod name. If omitted, the LLM is instructed to find a non-Running pod via list_pods first."),
		),
	)
}

// DebugCrashingPodHandler returns the GetPromptResult for "debug-crashing-pod",
// producing the tool-call chain instructions described above.
func DebugCrashingPodHandler() func(ctx context.Context, req mcp.GetPromptRequest) (*mcp.GetPromptResult, error) {
	return func(ctx context.Context, req mcp.GetPromptRequest) (*mcp.GetPromptResult, error) {
		namespace := req.Params.Arguments["namespace"]
		if namespace == "" {
			return nil, fmt.Errorf("namespace is required")
		}
		pod := req.Params.Arguments["pod"]

		var instructions string
		if pod != "" {
			instructions = fmt.Sprintf(
				"Debug the crashing pod %q in namespace %q by chaining these k8s-mcp tool calls, in order:\n\n"+
					"1. get_pod(namespace=%q, name=%q) — inspect container statuses, restart counts, and exit codes.\n"+
					"2. get_pod_logs(namespace=%q, name=%q, previous=true) — read logs from the last terminated container to find the crash cause.\n"+
					"3. list_events(namespace=%q, fieldSelector=\"involvedObject.name=%s\") — check for scheduling, image pull, or probe failures around the crash.\n\n"+
					"Summarize the root cause and suggest a fix once you've gathered this evidence.",
				pod, namespace, namespace, pod, namespace, pod, namespace, pod,
			)
		} else {
			instructions = fmt.Sprintf(
				"Debug a crashing pod in namespace %q by chaining these k8s-mcp tool calls, in order:\n\n"+
					"1. list_pods(namespace=%q) — find a pod that is not Running (e.g. CrashLoopBackOff, Error, Pending) or has a high restart count.\n"+
					"2. get_pod(namespace=%q, name=<pod>) — inspect that pod's container statuses, restart counts, and exit codes.\n"+
					"3. get_pod_logs(namespace=%q, name=<pod>, previous=true) — read logs from the last terminated container to find the crash cause.\n"+
					"4. list_events(namespace=%q, fieldSelector=\"involvedObject.name=<pod>\") — check for scheduling, image pull, or probe failures around the crash.\n\n"+
					"Summarize the root cause and suggest a fix once you've gathered this evidence.",
				namespace, namespace, namespace, namespace, namespace,
			)
		}

		return mcp.NewGetPromptResult(
			"Debug a crashing/crash-looping pod",
			[]mcp.PromptMessage{
				mcp.NewPromptMessage(mcp.RoleUser, mcp.NewTextContent(instructions)),
			},
		), nil
	}
}
