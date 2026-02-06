package log

import (
	"encoding/json"
	"time"

	"github.com/google/uuid"
)

// LogLevel represents log severity level
type LogLevel string

const (
	LogLevelDebug LogLevel = "DEBUG"
	LogLevelInfo  LogLevel = "INFO"
	LogLevelWarn  LogLevel = "WARN"
	LogLevelError LogLevel = "ERROR"
	LogLevelFatal LogLevel = "FATAL"
)

// LogEntry represents a log entry
type LogEntry struct {
	ID          uuid.UUID       `json:"id,omitempty"`
	TenantID    uuid.UUID       `json:"tenant_id,omitempty"`
	ServiceName string          `json:"service_name"`
	Level       LogLevel        `json:"level"`
	Message     string          `json:"message"`
	Timestamp   time.Time       `json:"timestamp"`
	TraceID     string          `json:"trace_id,omitempty"`
	SpanID      string          `json:"span_id,omitempty"`
	UserID      *uuid.UUID      `json:"user_id,omitempty"`
	RequestID   string          `json:"request_id,omitempty"`
	Metadata    json.RawMessage `json:"metadata,omitempty"`
	Source      string          `json:"source,omitempty"`
	Host        string          `json:"host,omitempty"`
	Environment string          `json:"environment,omitempty"`
	CreatedAt   time.Time       `json:"created_at,omitempty"`
}

// LogBatch represents a batch of log entries for ingestion
type LogBatch struct {
	Entries []LogEntry `json:"entries"`
}

// LogFilter represents query filters for logs
type LogFilter struct {
	TenantID    *uuid.UUID `json:"tenant_id,omitempty"`
	ServiceName string     `json:"service_name,omitempty"`
	Level       LogLevel   `json:"level,omitempty"`
	MinLevel    LogLevel   `json:"min_level,omitempty"`
	StartTime   *time.Time `json:"start_time,omitempty"`
	EndTime     *time.Time `json:"end_time,omitempty"`
	TraceID     string     `json:"trace_id,omitempty"`
	UserID      *uuid.UUID `json:"user_id,omitempty"`
	RequestID   string     `json:"request_id,omitempty"`
	Search      string     `json:"search,omitempty"`
	Environment string     `json:"environment,omitempty"`
	Page        int        `json:"page,omitempty"`
	PageSize    int        `json:"page_size,omitempty"`
}

// LogQueryResult represents paginated log results
type LogQueryResult struct {
	Entries    []LogEntry `json:"entries"`
	TotalCount int64      `json:"total_count"`
	Page       int        `json:"page"`
	PageSize   int        `json:"page_size"`
	HasMore    bool       `json:"has_more"`
}

// LogStats represents log statistics
type LogStats struct {
	TotalCount    int64              `json:"total_count"`
	LevelCounts   map[LogLevel]int64 `json:"level_counts"`
	ServiceCounts map[string]int64   `json:"service_counts"`
	TimeRange     TimeRange          `json:"time_range"`
}

// TimeRange represents a time range
type TimeRange struct {
	Start time.Time `json:"start"`
	End   time.Time `json:"end"`
}

// AggregationRequest represents a request for log aggregation
type AggregationRequest struct {
	Filter   *LogFilter `json:"filter,omitempty"`
	Interval string     `json:"interval"` // "minute", "hour", "day"
}

// LogAggregation represents aggregated log data
type LogAggregation struct {
	Bucket      time.Time          `json:"bucket"`
	Count       int64              `json:"count"`
	LevelCounts map[LogLevel]int64 `json:"level_counts,omitempty"`
}

// StorageStats represents storage usage statistics
type StorageStats struct {
	TotalSizeBytes int64            `json:"total_size_bytes"`
	EntryCount     int64            `json:"entry_count"`
	ByService      map[string]int64 `json:"by_service"`
	OldestEntry    *time.Time       `json:"oldest_entry,omitempty"`
	NewestEntry    *time.Time       `json:"newest_entry,omitempty"`
}

// LogRetention represents a retention policy
type LogRetention struct {
	ID             uuid.UUID `json:"id,omitempty"`
	TenantID       uuid.UUID `json:"tenant_id,omitempty"`
	RetentionDays  int       `json:"retention_days"`
	MaxSizeGB      int       `json:"max_size_gb"`
	ArchiveEnabled bool      `json:"archive_enabled"`
	ArchivePath    string    `json:"archive_path,omitempty"`
	CreatedAt      time.Time `json:"created_at,omitempty"`
	UpdatedAt      time.Time `json:"updated_at,omitempty"`
}

// LogAlert represents an alert rule
type LogAlert struct {
	ID            uuid.UUID       `json:"id,omitempty"`
	TenantID      uuid.UUID       `json:"tenant_id,omitempty"`
	Name          string          `json:"name"`
	Description   string          `json:"description,omitempty"`
	Enabled       bool            `json:"enabled"`
	Filter        json.RawMessage `json:"filter"`
	Threshold     int             `json:"threshold"`
	WindowMins    int             `json:"window_mins"`
	Severity      string          `json:"severity"`
	Channels      json.RawMessage `json:"channels"`
	LastTriggered *time.Time      `json:"last_triggered,omitempty"`
	CreatedAt     time.Time       `json:"created_at,omitempty"`
	UpdatedAt     time.Time       `json:"updated_at,omitempty"`
}
