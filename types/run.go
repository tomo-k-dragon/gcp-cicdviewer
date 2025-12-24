package types

import "time"

// ExecutionStatus represents the execution result status of a Cloud Run Job.
type ExecutionStatus string

const (
	// ExecutionStatusSuccess indicates that the execution completed successfully.
	ExecutionStatusSuccess ExecutionStatus = "SUCCESS"
	// ExecutionStatusFailure indicates that the execution failed.
	ExecutionStatusFailure ExecutionStatus = "FAILURE"
)

// ExecutionFilter represents filter conditions for querying job executions.
type ExecutionFilter struct {
	// Status filters executions by their result status.
	// If empty, executions are not filtered by status.
	Status ExecutionStatus
}

// ExecutionQuery represents query parameters for job execution listing.
type ExecutionQuery struct {
	// Filter specifies conditions used to filter executions.
	Filter ExecutionFilter
	// PageToken is a token for fetching the next page of results.
	PageToken string
	// Limit specifies the maximum number of executions to return.
	Limit int32
}

// Job represents a Cloud Run Job.
type Job struct {
	// Name is the full resource name of the job.
	Name string
	// Uid is the unique identifier of the job.
	Uid string
}

// JobExecution represents a single execution of a Cloud Run Job.
type JobExecution struct {
	// JobName is the name of the job associated with this execution.
	JobName string
	// ExecName is the name of the execution.
	ExecName string
	// StartTime is the time when the execution started.
	StartTime time.Time
	// EndTime is the time when the execution finished.
	EndTime time.Time
	// SucceededCount is the number of successfully completed tasks.
	SucceededCount int
	// FailedCount is the number of failed tasks.
	FailedCount int
}

// ExecutionResponse represents a response containing job executions.
type ExecutionResponse struct {
	// Executions is a list of job executions.
	Executions []*JobExecution
	// NextPageToken is a token to retrieve the next page of results.
	NextPageToken string
}

// Service represents a Cloud Run service.
type Service struct {
	// Name is the full resource name of the service.
	Name string
}
