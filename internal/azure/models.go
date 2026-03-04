package azure

import "time"

// Pipeline represents an Azure DevOps pipeline definition.
type Pipeline struct {
	ID       int    `json:"id"`
	Name     string `json:"name"`
	Revision int    `json:"revision"`
	Links    struct {
		Self struct {
			Href string `json:"href"`
		} `json:"self"`
		Web struct {
			Href string `json:"href"`
		} `json:"web"`
	} `json:"_links"`
}

// PipelinesResponse is the top-level response when listing pipelines.
type PipelinesResponse struct {
	Count int        `json:"count"`
	Value []Pipeline `json:"value"`
}

// RunState represents the current state of a pipeline run.
type RunState string

const (
	RunStateUnknown    RunState = "unknown"
	RunStateInProgress RunState = "inProgress"
	RunStateCanceling  RunState = "canceling"
	RunStateCompleted  RunState = "completed"
)

// RunResult represents the result of a completed pipeline run.
type RunResult string

const (
	RunResultUnknown   RunResult = "unknown"
	RunResultSucceeded RunResult = "succeeded"
	RunResultFailed    RunResult = "failed"
	RunResultCanceled  RunResult = "canceled"
)

// PipelineRef is a lightweight reference to a pipeline, embedded in a run.
type PipelineRef struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
}

// PipelineRun represents a single run of an Azure DevOps pipeline.
type PipelineRun struct {
	ID         int          `json:"id"`
	Name       string       `json:"name"`
	State      RunState     `json:"state"`
	Result     RunResult    `json:"result"`
	CreatedDate time.Time   `json:"createdDate"`
	FinishedDate *time.Time `json:"finishedDate"`
	Pipeline   PipelineRef  `json:"pipeline"`
	Resources  struct {
		Repositories map[string]struct {
			RefName string `json:"refName"`
		} `json:"repositories"`
	} `json:"resources"`
	Links struct {
		Self struct {
			Href string `json:"href"`
		} `json:"self"`
		Web struct {
			Href string `json:"href"`
		} `json:"web"`
	} `json:"_links"`
}

// PipelineRunsResponse is the top-level response when listing pipeline runs.
type PipelineRunsResponse struct {
	Count int           `json:"count"`
	Value []PipelineRun `json:"value"`
}
