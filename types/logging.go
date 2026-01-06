package types

import (
	"time"

	ltype "google.golang.org/genproto/googleapis/logging/type"
)

// LogEntry represents a simplified Cloud Logging log entry.
type LogEntry struct {
	// Payload is the log message body.
	Payload string
	// Severity indicates the severity level of the log entry.
	Severity ltype.LogSeverity
	// Timestamp is the time when the log entry was generated.
	Timestamp time.Time
	// Trace is the trace ID associated with the log entry.
	// Empty if the log entry is not associated with a trace.
	Trace string
}

// HttpLogEntry represents an HTTP request log entry from Cloud Run.
type HttpLogEntry struct {
	// Method is the HTTP request method (e.g. GET, POST).
	Method string
	// Url is the requested URL path.
	Url string
	// Status is the HTTP response status code.
	Status int32
	// RemoteIp is the IP address of the client.
	RemoteIp string
	// ServerIp is the IP address of the server handling the request.
	ServerIp string
	// Trace is the trace ID associated with the request.
	// Empty if the request is not associated with a trace.
	Trace string
	// Timestamp is the time when the request was handled.
	Timestamp time.Time
}

// LogFilter represents filter conditions for querying logs.
type LogFilter struct {
	// Severity filters logs by severity level.
	// Logs with severity greater than or equal to this value are returned.
	Severity ltype.LogSeverity
	// Trace filters logs by trace ID.
	// If empty, logs are not filtered by trace.
	Trace string
}

// LogQuery represents query parameters for log retrieval.
type LogQuery struct {
	// Filter specifies conditions used to filter logs.
	Filter LogFilter
	// PageToken is a token for fetching the next page of results.
	PageToken string
}

// HttpLogFilter represents filter conditions for HTTP request logs.
type HttpLogFilter struct {
	// Method filters logs by HTTP request method.
	// If empty, all methods are included.
	Method string
	// Status filters logs by HTTP response status code.
	// If zero, status filtering is not applied.
	Status int32
	// StartTime filters logs by the log timestamp.
	// Only logs emitted at or after this time are included.
	StartTime time.Time
	// EndTime filters logs by the log timestamp.
	// Only logs emitted before this time are included.
	EndTime time.Time
}

// HttpLogQuery represents query parameters for HTTP request log retrieval.
type HttpLogQuery struct {
	// Filter specifies conditions used to filter HTTP request logs.
	Filter HttpLogFilter
	// PageToken is a token for fetching the next page of results.
	PageToken string
	// Limit specifies the maximum number of log entries to return.
	Limit int32
}

// LogResponse represents a response containing log entries.
type LogResponse struct {
	// Logs is a list of log entries returned by the API.
	Logs []*LogEntry
	// NextPageToken is a token to retrieve the next page of results.
	NextPageToken string
}

// HttpLogResponse represents a response containing HTTP request log entries.
type HttpLogResponse struct {
	// Logs is a list of HTTP request log entries.
	Logs []*HttpLogEntry
	// NextPageToken is a token to retrieve the next page of results.
	NextPageToken string
}
