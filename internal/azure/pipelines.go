package azure

import "fmt"

// ListPipelines returns all pipeline definitions in the configured project.
func (c *Client) ListPipelines() ([]Pipeline, error) {
	var resp PipelinesResponse
	if err := c.get("/pipelines", &resp); err != nil {
		return nil, fmt.Errorf("listing pipelines: %w", err)
	}
	return resp.Value, nil
}

// ListRuns returns the most recent runs for the given pipeline.
// Azure DevOps returns runs in descending order (newest first).
func (c *Client) ListRuns(pipelineID int) ([]PipelineRun, error) {
	var resp PipelineRunsResponse
	path := fmt.Sprintf("/pipelines/%d/runs", pipelineID)
	if err := c.get(path, &resp); err != nil {
		return nil, fmt.Errorf("listing runs for pipeline %d: %w", pipelineID, err)
	}
	return resp.Value, nil
}

// GetRun returns the details of a single pipeline run.
func (c *Client) GetRun(pipelineID, runID int) (*PipelineRun, error) {
	var run PipelineRun
	path := fmt.Sprintf("/pipelines/%d/runs/%d", pipelineID, runID)
	if err := c.get(path, &run); err != nil {
		return nil, fmt.Errorf("getting run %d for pipeline %d: %w", runID, pipelineID, err)
	}
	return &run, nil
}
