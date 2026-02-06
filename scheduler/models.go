package scheduler

import (
	"encoding/json"
	"time"

	"github.com/google/uuid"
)

// JobType represents the type of job
type JobType string

const (
	JobTypeCron     JobType = "cron"
	JobTypeOneTime  JobType = "one_time"
	JobTypeInterval JobType = "interval"
)

// JobStatus represents the status of a job
type JobStatus string

const (
	JobStatusActive   JobStatus = "active"
	JobStatusPaused   JobStatus = "paused"
	JobStatusDisabled JobStatus = "disabled"
	JobStatusDeleted  JobStatus = "deleted"
)

// ExecutionStatus represents the status of a job execution
type ExecutionStatus string

const (
	ExecutionStatusPending   ExecutionStatus = "pending"
	ExecutionStatusRunning   ExecutionStatus = "running"
	ExecutionStatusCompleted ExecutionStatus = "completed"
	ExecutionStatusFailed    ExecutionStatus = "failed"
	ExecutionStatusRetrying  ExecutionStatus = "retrying"
	ExecutionStatusCancelled ExecutionStatus = "cancelled"
	ExecutionStatusTimeout   ExecutionStatus = "timeout"
)

// Job represents a scheduled job
type Job struct {
	ID          uuid.UUID       `json:"id"`
	TenantID    uuid.UUID       `json:"tenant_id"`
	Name        string          `json:"name"`
	Description string          `json:"description,omitempty"`
	Type        JobType         `json:"type"`
	Status      JobStatus       `json:"status"`
	Schedule    string          `json:"schedule"`
	Timezone    string          `json:"timezone"`
	Endpoint    string          `json:"endpoint"`
	Method      string          `json:"method"`
	Headers     json.RawMessage `json:"headers,omitempty"`
	Payload     json.RawMessage `json:"payload,omitempty"`
	Timeout     int             `json:"timeout"`
	MaxRetries  int             `json:"max_retries"`
	RetryDelay  int             `json:"retry_delay"`
	Priority    int             `json:"priority"`
	Tags        json.RawMessage `json:"tags,omitempty"`
	Metadata    json.RawMessage `json:"metadata,omitempty"`
	NextRunAt   *time.Time      `json:"next_run_at,omitempty"`
	LastRunAt   *time.Time      `json:"last_run_at,omitempty"`
	RunCount    int64           `json:"run_count"`
	FailCount   int64           `json:"fail_count"`
	CreatedAt   time.Time       `json:"created_at"`
	UpdatedAt   time.Time       `json:"updated_at"`
}

// CreateJobRequest represents a request to create a job
type CreateJobRequest struct {
	Name        string            `json:"name"`
	Description string            `json:"description,omitempty"`
	Type        JobType           `json:"type"`
	Schedule    string            `json:"schedule"`
	Timezone    string            `json:"timezone,omitempty"`
	Endpoint    string            `json:"endpoint"`
	Method      string            `json:"method,omitempty"`
	Headers     map[string]string `json:"headers,omitempty"`
	Payload     interface{}       `json:"payload,omitempty"`
	Timeout     int               `json:"timeout,omitempty"`
	MaxRetries  int               `json:"max_retries,omitempty"`
	RetryDelay  int               `json:"retry_delay,omitempty"`
	Priority    int               `json:"priority,omitempty"`
	Tags        []string          `json:"tags,omitempty"`
	Metadata    map[string]string `json:"metadata,omitempty"`
}

// UpdateJobRequest represents a request to update a job
type UpdateJobRequest struct {
	Name        *string           `json:"name,omitempty"`
	Description *string           `json:"description,omitempty"`
	Schedule    *string           `json:"schedule,omitempty"`
	Timezone    *string           `json:"timezone,omitempty"`
	Endpoint    *string           `json:"endpoint,omitempty"`
	Method      *string           `json:"method,omitempty"`
	Headers     map[string]string `json:"headers,omitempty"`
	Payload     interface{}       `json:"payload,omitempty"`
	Timeout     *int              `json:"timeout,omitempty"`
	MaxRetries  *int              `json:"max_retries,omitempty"`
	RetryDelay  *int              `json:"retry_delay,omitempty"`
	Priority    *int              `json:"priority,omitempty"`
	Tags        []string          `json:"tags,omitempty"`
	Metadata    map[string]string `json:"metadata,omitempty"`
}

// JobFilter represents filters for listing jobs
type JobFilter struct {
	Status   JobStatus `json:"status,omitempty"`
	Type     JobType   `json:"type,omitempty"`
	Name     string    `json:"name,omitempty"`
	Page     int       `json:"page,omitempty"`
	PageSize int       `json:"page_size,omitempty"`
}

// JobListResponse represents a paginated list of jobs
type JobListResponse struct {
	Success bool `json:"success"`
	Data    struct {
		Jobs       []Job `json:"jobs"`
		Page       int   `json:"page"`
		PageSize   int   `json:"page_size"`
		TotalCount int64 `json:"total_count"`
		HasMore    bool  `json:"has_more"`
	} `json:"data"`
}

// JobStats represents job statistics
type JobStats struct {
	TotalJobs     int64               `json:"total_jobs"`
	ActiveJobs    int64               `json:"active_jobs"`
	PausedJobs    int64               `json:"paused_jobs"`
	TotalRuns     int64               `json:"total_runs"`
	SuccessRate   float64             `json:"success_rate"`
	AvgDuration   float64             `json:"avg_duration"`
	JobsByType    map[JobType]int64   `json:"jobs_by_type"`
	JobsByStatus  map[JobStatus]int64 `json:"jobs_by_status"`
	RunsToday     int64               `json:"runs_today"`
	FailuresToday int64               `json:"failures_today"`
}

// JobExecution represents a job execution
type JobExecution struct {
	ID          uuid.UUID       `json:"id"`
	JobID       uuid.UUID       `json:"job_id"`
	TenantID    uuid.UUID       `json:"tenant_id"`
	Status      ExecutionStatus `json:"status"`
	ScheduledAt time.Time       `json:"scheduled_at"`
	StartedAt   *time.Time      `json:"started_at,omitempty"`
	CompletedAt *time.Time      `json:"completed_at,omitempty"`
	Duration    *int64          `json:"duration,omitempty"`
	Attempt     int             `json:"attempt"`
	WorkerID    string          `json:"worker_id,omitempty"`
	Request     json.RawMessage `json:"request,omitempty"`
	Response    json.RawMessage `json:"response,omitempty"`
	StatusCode  *int            `json:"status_code,omitempty"`
	Error       string          `json:"error,omitempty"`
	TraceID     string          `json:"trace_id,omitempty"`
}

// ExecutionFilter represents filters for listing executions
type ExecutionFilter struct {
	JobID     *uuid.UUID      `json:"job_id,omitempty"`
	Status    ExecutionStatus `json:"status,omitempty"`
	StartTime *time.Time      `json:"start_time,omitempty"`
	EndTime   *time.Time      `json:"end_time,omitempty"`
	Page      int             `json:"page,omitempty"`
	PageSize  int             `json:"page_size,omitempty"`
}

// ExecutionListResponse represents a paginated list of executions
type ExecutionListResponse struct {
	Success bool `json:"success"`
	Data    struct {
		Executions []JobExecution `json:"executions"`
		Page       int            `json:"page"`
		PageSize   int            `json:"page_size"`
		TotalCount int64          `json:"total_count"`
		HasMore    bool           `json:"has_more"`
	} `json:"data"`
}

// ExecutionStats represents execution statistics
type ExecutionStats struct {
	TotalExecutions int64                     `json:"total_executions"`
	SuccessfulCount int64                     `json:"successful_count"`
	FailedCount     int64                     `json:"failed_count"`
	CancelledCount  int64                     `json:"cancelled_count"`
	AvgDuration     float64                   `json:"avg_duration"`
	ByStatus        map[ExecutionStatus]int64 `json:"by_status"`
}

// JobHistory represents daily aggregated stats for a job
type JobHistory struct {
	ID            uuid.UUID `json:"id"`
	JobID         uuid.UUID `json:"job_id"`
	TenantID      uuid.UUID `json:"tenant_id"`
	Date          time.Time `json:"date"`
	TotalRuns     int64     `json:"total_runs"`
	SuccessCount  int64     `json:"success_count"`
	FailureCount  int64     `json:"failure_count"`
	TotalDuration int64     `json:"total_duration"`
	AvgDuration   int64     `json:"avg_duration"`
	MinDuration   int64     `json:"min_duration"`
	MaxDuration   int64     `json:"max_duration"`
}

// AggregatedHistoryStats represents aggregated history statistics
type AggregatedHistoryStats struct {
	TotalSuccess  int64   `json:"total_success"`
	TotalFailure  int64   `json:"total_failure"`
	TotalDuration int64   `json:"total_duration"`
	AvgDuration   float64 `json:"avg_duration"`
	MinDuration   int64   `json:"min_duration"`
	MaxDuration   int64   `json:"max_duration"`
	SuccessRate   float64 `json:"success_rate"`
}
