package github

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"time"

	"github.com/google/go-github/v53/github"
)

// Workflow represents a GitHub Actions workflow
type Workflow struct {
	ID       int64
	Name     string
	Path     string
	State    string
	URL      string
	BadgeURL string
}

// WorkflowRun represents a GitHub Actions workflow run
type WorkflowRun struct {
	ID         int64
	Name       string
	HeadBranch string
	HeadSHA    string
	Status     string
	Conclusion string
	CreatedAt  time.Time
	UpdatedAt  time.Time
	HTMLURL    string
	WorkflowID int64
}

// ListWorkflows lists all workflows for a repository
func (c *Client) ListWorkflows(ctx context.Context, owner, repo string) ([]*Workflow, error) {
	workflows, _, err := c.client.Actions.ListWorkflows(ctx, owner, repo, &github.ListOptions{
		PerPage: 100,
	})
	if err != nil {
		return nil, fmt.Errorf("failed to list workflows: %w", err)
	}

	result := make([]*Workflow, 0, len(workflows.Workflows))
	for _, w := range workflows.Workflows {
		result = append(result, &Workflow{
			ID:       w.GetID(),
			Name:     w.GetName(),
			Path:     w.GetPath(),
			State:    w.GetState(),
			URL:      w.GetURL(),
			BadgeURL: w.GetBadgeURL(),
		})
	}

	return result, nil
}

// GetWorkflow gets a workflow by ID
func (c *Client) GetWorkflow(ctx context.Context, owner, repo string, workflowID int64) (*Workflow, error) {
	workflow, _, err := c.client.Actions.GetWorkflowByID(ctx, owner, repo, workflowID)
	if err != nil {
		return nil, fmt.Errorf("failed to get workflow: %w", err)
	}

	return &Workflow{
		ID:       workflow.GetID(),
		Name:     workflow.GetName(),
		Path:     workflow.GetPath(),
		State:    workflow.GetState(),
		URL:      workflow.GetURL(),
		BadgeURL: workflow.GetBadgeURL(),
	}, nil
}

// GetWorkflowByName gets a workflow by name
func (c *Client) GetWorkflowByName(ctx context.Context, owner, repo, name string) (*Workflow, error) {
	workflows, err := c.ListWorkflows(ctx, owner, repo)
	if err != nil {
		return nil, err
	}

	for _, w := range workflows {
		if w.Name == name {
			return w, nil
		}
	}

	return nil, fmt.Errorf("workflow '%s' not found", name)
}

// CreateWorkflowDispatch creates a workflow dispatch event
func (c *Client) CreateWorkflowDispatch(ctx context.Context, owner, repo string, workflowID int64, ref string, inputs map[string]interface{}) error {
	_, err := c.client.Actions.CreateWorkflowDispatchEventByID(ctx, owner, repo, workflowID, github.CreateWorkflowDispatchEventRequest{
		Ref:    ref,
		Inputs: inputs,
	})
	if err != nil {
		return fmt.Errorf("failed to create workflow dispatch: %w", err)
	}
	return nil
}

// ListWorkflowRuns lists workflow runs for a repository
func (c *Client) ListWorkflowRuns(ctx context.Context, owner, repo string, branch string) ([]*WorkflowRun, error) {
	opts := &github.ListWorkflowRunsOptions{
		ListOptions: github.ListOptions{
			PerPage: 30,
		},
	}
	if branch != "" {
		opts.Branch = branch
	}

	runs, _, err := c.client.Actions.ListRepositoryWorkflowRuns(ctx, owner, repo, opts)
	if err != nil {
		return nil, fmt.Errorf("failed to list workflow runs: %w", err)
	}

	result := make([]*WorkflowRun, 0, len(runs.WorkflowRuns))
	for _, r := range runs.WorkflowRuns {
		result = append(result, &WorkflowRun{
			ID:         r.GetID(),
			Name:       r.GetName(),
			HeadBranch: r.GetHeadBranch(),
			HeadSHA:    r.GetHeadSHA(),
			Status:     r.GetStatus(),
			Conclusion: r.GetConclusion(),
			CreatedAt:  r.GetCreatedAt().Time,
			UpdatedAt:  r.GetUpdatedAt().Time,
			HTMLURL:    r.GetHTMLURL(),
			WorkflowID: r.GetWorkflowID(),
		})
	}

	return result, nil
}

// GetWorkflowRun gets a workflow run by ID
func (c *Client) GetWorkflowRun(ctx context.Context, owner, repo string, runID int64) (*WorkflowRun, error) {
	run, _, err := c.client.Actions.GetWorkflowRunByID(ctx, owner, repo, runID)
	if err != nil {
		return nil, fmt.Errorf("failed to get workflow run: %w", err)
	}

	return &WorkflowRun{
		ID:         run.GetID(),
		Name:       run.GetName(),
		HeadBranch: run.GetHeadBranch(),
		HeadSHA:    run.GetHeadSHA(),
		Status:     run.GetStatus(),
		Conclusion: run.GetConclusion(),
		CreatedAt:  run.GetCreatedAt().Time,
		UpdatedAt:  run.GetUpdatedAt().Time,
		HTMLURL:    run.GetHTMLURL(),
		WorkflowID: run.GetWorkflowID(),
	}, nil
}

// CancelWorkflowRun cancels a workflow run
func (c *Client) CancelWorkflowRun(ctx context.Context, owner, repo string, runID int64) error {
	_, err := c.client.Actions.CancelWorkflowRunByID(ctx, owner, repo, runID)
	if err != nil {
		return fmt.Errorf("failed to cancel workflow run: %w", err)
	}
	return nil
}

// GetWorkflowRunLogs downloads workflow run logs
func (c *Client) GetWorkflowRunLogs(ctx context.Context, owner, repo string, runID int64) (io.ReadCloser, error) {
	url := fmt.Sprintf("repos/%s/%s/actions/runs/%d/logs", owner, repo, runID)
	req, err := c.client.NewRequest("GET", url, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	// Get the redirect URL
	var redirectURL string
	c.client.Do(ctx, req, func(resp *http.Response, err error) error {
		if err != nil {
			return err
		}
		defer resp.Body.Close()

		if resp.StatusCode == http.StatusFound || resp.StatusCode == http.StatusMovedPermanently {
			redirectURL = resp.Header.Get("Location")
		}
		return nil
	})

	if redirectURL == "" {
		return nil, fmt.Errorf("no redirect URL found for logs")
	}

	// Fetch logs from redirect URL
	logReq, err := http.NewRequestWithContext(ctx, "GET", redirectURL, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create log request: %w", err)
	}

	client := &http.Client{}
	resp, err := client.Do(logReq)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch logs: %w", err)
	}

	if resp.StatusCode != http.StatusOK {
		resp.Body.Close()
		return nil, fmt.Errorf("failed to fetch logs: status %d", resp.StatusCode)
	}

	return resp.Body, nil
}

// ApproveWorkflowRun approves a workflow run (for environments requiring approval)
func (c *Client) ApproveWorkflowRun(ctx context.Context, owner, repo string, runID int64, environmentName string) error {
	// Note: Workflow approval is typically done through deployment API
	// This is a placeholder - actual implementation depends on the specific workflow setup
	// For environments requiring approval, we need to approve the pending deployment

	// First, get the workflow run to find associated deployments
	run, err := c.GetWorkflowRun(ctx, owner, repo, runID)
	if err != nil {
		return err
	}

	// List deployments for this workflow run
	deployments, _, err := c.client.Repositories.ListDeployments(ctx, owner, repo, &github.DeploymentsListOptions{
		SHA: run.HeadSHA,
	})
	if err != nil {
		return fmt.Errorf("failed to list deployments: %w", err)
	}

	if len(deployments) == 0 {
		return fmt.Errorf("no pending deployments found for workflow run %d", runID)
	}

	// Find pending deployments
	for _, deployment := range deployments {
		statuses, _, err := c.client.Repositories.ListDeploymentStatuses(ctx, owner, repo, deployment.GetID(), &github.ListOptions{})
		if err != nil {
			continue
		}

		// Check if there's a pending status that needs approval
		for _, status := range statuses {
			if status.GetState() == "pending" && status.GetEnvironment() == environmentName {
				// Create approved status
				_, _, err := c.client.Repositories.CreateDeploymentStatus(ctx, owner, repo, deployment.GetID(), &github.DeploymentStatusRequest{
					State:       github.String("success"),
					Environment: github.String(environmentName),
					Description: github.String("Approved via githelper"),
				})
				if err != nil {
					return fmt.Errorf("failed to approve deployment: %w", err)
				}
				return nil
			}
		}
	}

	return fmt.Errorf("no pending deployment found for environment '%s'", environmentName)
}
