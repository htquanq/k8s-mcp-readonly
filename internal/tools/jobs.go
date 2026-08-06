package tools

import (
	"context"
	"fmt"

	"github.com/mark3labs/mcp-go/mcp"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"

	"github.com/vnops/k8s-mcp/internal/k8s"
)

func ListJobsTool() mcp.Tool {
	return mcp.NewTool("list_jobs",
		mcp.WithDescription("List jobs in a namespace with completions and status"),
		mcp.WithString("context", mcp.Description(contextParamDesc)),
		mcp.WithString("namespace", mcp.Required(), mcp.Description("Kubernetes namespace")),
		mcp.WithString("labelSelector", mcp.Description("Label selector (e.g. app=nginx)")),
		mcp.WithNumber("limit", mcp.Description("Max items to return (default 200)")),
	)
}

func ListJobsHandler(factory *k8s.ClientFactory) func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	return func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		clientset, namespace, _, errResult := requireParams(req, factory, false)
		if errResult != nil {
			return errResult, nil
		}

		limit := getLimit(req)
		opts := metav1.ListOptions{
			LabelSelector: req.GetString("labelSelector", ""),
			Limit:         limit,
		}

		jobs, err := clientset.BatchV1().Jobs(namespace).List(ctx, opts)
		if err != nil {
			return mcp.NewToolResultError(fmt.Sprintf("failed to list jobs: %v", err)), nil
		}
		jobs.Items = applyLimit(jobs.Items, limit)

		type jobSummary struct {
			Name        string `json:"name"`
			Completions string `json:"completions"`
			Succeeded   int32  `json:"succeeded"`
			Failed      int32  `json:"failed"`
			Active      int32  `json:"active"`
			Age         string `json:"age"`
		}

		summaries := make([]jobSummary, 0, len(jobs.Items))
		for _, j := range jobs.Items {
			completions := "N/A"
			if j.Spec.Completions != nil {
				completions = fmt.Sprintf("%d/%d", j.Status.Succeeded, *j.Spec.Completions)
			}
			summaries = append(summaries, jobSummary{
				Name:        j.Name,
				Completions: completions,
				Succeeded:   j.Status.Succeeded,
				Failed:      j.Status.Failed,
				Active:      j.Status.Active,
				Age:         age(j.CreationTimestamp.Time),
			})
		}

		return marshalJSON(summaries), nil
	}
}

func GetJobTool() mcp.Tool {
	return mcp.NewTool("get_job",
		mcp.WithDescription("Get full job spec and status"),
		mcp.WithString("context", mcp.Description(contextParamDesc)),
		mcp.WithString("namespace", mcp.Required(), mcp.Description("Kubernetes namespace")),
		mcp.WithString("name", mcp.Required(), mcp.Description("Job name")),
	)
}

func GetJobHandler(factory *k8s.ClientFactory) func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	return func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		clientset, namespace, name, errResult := requireParams(req, factory, true)
		if errResult != nil {
			return errResult, nil
		}

		job, err := clientset.BatchV1().Jobs(namespace).Get(ctx, name, metav1.GetOptions{})
		if err != nil {
			return mcp.NewToolResultError(fmt.Sprintf("failed to get job: %v", err)), nil
		}

		job.ManagedFields = nil
		return marshalJSON(job), nil
	}
}

func ListCronJobsTool() mcp.Tool {
	return mcp.NewTool("list_cronjobs",
		mcp.WithDescription("List cronjobs in a namespace with schedule and last run time"),
		mcp.WithString("context", mcp.Description(contextParamDesc)),
		mcp.WithString("namespace", mcp.Required(), mcp.Description("Kubernetes namespace")),
		mcp.WithString("labelSelector", mcp.Description("Label selector (e.g. app=nginx)")),
		mcp.WithNumber("limit", mcp.Description("Max items to return (default 200)")),
	)
}

func ListCronJobsHandler(factory *k8s.ClientFactory) func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	return func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		clientset, namespace, _, errResult := requireParams(req, factory, false)
		if errResult != nil {
			return errResult, nil
		}

		limit := getLimit(req)
		opts := metav1.ListOptions{
			LabelSelector: req.GetString("labelSelector", ""),
			Limit:         limit,
		}

		cronjobs, err := clientset.BatchV1().CronJobs(namespace).List(ctx, opts)
		if err != nil {
			return mcp.NewToolResultError(fmt.Sprintf("failed to list cronjobs: %v", err)), nil
		}
		cronjobs.Items = applyLimit(cronjobs.Items, limit)

		type cronSummary struct {
			Name         string `json:"name"`
			Schedule     string `json:"schedule"`
			Suspend      bool   `json:"suspend"`
			Active       int    `json:"active"`
			LastSchedule string `json:"lastSchedule,omitempty"`
			Age          string `json:"age"`
		}

		summaries := make([]cronSummary, 0, len(cronjobs.Items))
		for _, cj := range cronjobs.Items {
			lastSchedule := ""
			if cj.Status.LastScheduleTime != nil {
				lastSchedule = cj.Status.LastScheduleTime.Format("2006-01-02T15:04:05Z")
			}
			suspend := false
			if cj.Spec.Suspend != nil {
				suspend = *cj.Spec.Suspend
			}
			summaries = append(summaries, cronSummary{
				Name:         cj.Name,
				Schedule:     cj.Spec.Schedule,
				Suspend:      suspend,
				Active:       len(cj.Status.Active),
				LastSchedule: lastSchedule,
				Age:          age(cj.CreationTimestamp.Time),
			})
		}

		return marshalJSON(summaries), nil
	}
}

func GetCronJobTool() mcp.Tool {
	return mcp.NewTool("get_cronjob",
		mcp.WithDescription("Get full cronjob spec including schedule, concurrency policy, and job template"),
		mcp.WithString("context", mcp.Description(contextParamDesc)),
		mcp.WithString("namespace", mcp.Required(), mcp.Description("Kubernetes namespace")),
		mcp.WithString("name", mcp.Required(), mcp.Description("CronJob name")),
	)
}

func GetCronJobHandler(factory *k8s.ClientFactory) func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	return func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		clientset, namespace, name, errResult := requireParams(req, factory, true)
		if errResult != nil {
			return errResult, nil
		}

		cronjob, err := clientset.BatchV1().CronJobs(namespace).Get(ctx, name, metav1.GetOptions{})
		if err != nil {
			return mcp.NewToolResultError(fmt.Sprintf("failed to get cronjob: %v", err)), nil
		}

		cronjob.ManagedFields = nil
		return marshalJSON(cronjob), nil
	}
}
