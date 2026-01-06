package logging

import (
	"context"
	"fmt"
	"strings"

	prjinfo "github.com/tomo-k-dragon/gcp-cicdviewer/internal/prjinfo"
	"github.com/tomo-k-dragon/gcp-cicdviewer/types"

	logging "cloud.google.com/go/logging/apiv2"
	loggingpb "cloud.google.com/go/logging/apiv2/loggingpb"
	iterator "google.golang.org/api/iterator"
	ltype "google.golang.org/genproto/googleapis/logging/type"
)

// LoggingViewer provides access to the GCP Cloud Logging API.
type LoggingViewer struct {
	Client      *logging.Client
	ProjectInfo *prjinfo.ProjectInfo
}

// NewLoggingViewer creates and returns new LoggingViewer.
func NewLoggingViewer(ctx context.Context, prjInfo *prjinfo.ProjectInfo) (*LoggingViewer, error) {
	c, err := logging.NewClient(ctx)
	if err != nil {
		return nil, err
	}
	viewer := &LoggingViewer{Client: c, ProjectInfo: prjInfo}
	return viewer, nil
}

// toViewerLog maps a Cloud Logging API LogEntry to the internal LogEntry representation.
func toViewerLog(pb *loggingpb.LogEntry) *types.LogEntry {
	return &types.LogEntry{
		Payload:   pb.GetTextPayload(),
		Severity:  pb.GetSeverity(),
		Timestamp: pb.GetTimestamp().AsTime(),
		Trace:     pb.GetTrace(),
	}
}

// toViewerHttpLog maps a Cloud Logging LogEntry to the internal HttpLogEntry representation.
func toViewerHttpLog(pb *loggingpb.LogEntry) *types.HttpLogEntry {
	return &types.HttpLogEntry{
		Method:    pb.HttpRequest.GetRequestMethod(),
		Url:       pb.HttpRequest.GetRequestUrl(),
		Status:    pb.HttpRequest.GetStatus(),
		RemoteIp:  pb.HttpRequest.GetRemoteIp(),
		ServerIp:  pb.HttpRequest.GetServerIp(),
		Trace:     pb.GetTrace(),
		Timestamp: pb.GetTimestamp().AsTime(),
	}
}

// getLog calls GCP Cloud Logging API and returns LogResponse.
//
// Parameters:
//   - ctx: the context for the API call.
//   - req: the ListLogEntriesRequest sent to the Cloud Logging API.
//
// Returns:
//   - a LogResponse converted from the GCP API response.
func (viewer *LoggingViewer) getLog(ctx context.Context, req *loggingpb.ListLogEntriesRequest) (*types.LogResponse, error) {
	it := viewer.Client.ListLogEntries(ctx, req)
	logList := []*types.LogEntry{}

	for {
		resp, err := it.Next()
		if err == iterator.Done {
			break
		}
		if err != nil {
			return nil, err
		}
		logList = append(logList, toViewerLog(resp))
	}
	logResponse := &types.LogResponse{
		NextPageToken: it.PageInfo().Token,
		Logs:          logList,
	}
	return logResponse, nil
}

// get HttpLog calls GCP Cloud Logging API and returns HttpLogResponse.
//
// Parameters:
//   - ctx: the context for the API call.
//   - req: the ListLogEntriesRequest sent to the Cloud Logging API.
//
// Returns:
//   - a HttpLogResponse converted from the GCP API response.
func (viewer *LoggingViewer) getHttpLog(ctx context.Context, req *loggingpb.ListLogEntriesRequest, limit int32) (*types.HttpLogResponse, error) {
	it := viewer.Client.ListLogEntries(ctx, req)
	logList := []*types.HttpLogEntry{}
	for {
		resp, err := it.Next()
		if err == iterator.Done {
			break
		}
		if err != nil {
			return nil, err
		}
		logList = append(logList, toViewerHttpLog(resp))
		if len(logList) >= int(limit) {
			break
		}
	}
	response := &types.HttpLogResponse{
		Logs:          logList,
		NextPageToken: it.PageInfo().Token,
	}
	return response, nil
}

// GetBuildLog calls the GCP Cloud Logging ListLogEntries API and returns a LogResponse.
// The API request is filtered by the specified build ID.
//
// Parameters:
//   - ctx: the context for the API call.
//   - buildId: build ID to retrieve Log.
//   - query: the LogQuery used to filter log entries.
//
// Returns:
//   - a LogResponse converted from the GCP API response.
//   - an error if the API call or iteration fails.
func (viewer *LoggingViewer) GetBuildLog(ctx context.Context, buildId string, query *types.LogQuery) (*types.LogResponse, error) {
	filter := fmt.Sprintf("resource.type = build resource.labels.build_id=%s", buildId)
	filter += " " + makeLogQueryStr(query)
	req := &loggingpb.ListLogEntriesRequest{
		ResourceNames: []string{fmt.Sprintf("projects/%s", viewer.ProjectInfo.ProjectId)},
		Filter:        filter,
	}
	logList, err := viewer.getLog(ctx, req)
	if err != nil {
		return nil, err
	}
	return logList, nil
}

// GetJobExecutionLog calls Cloud Logging API and returns a LogResponse.
// The API request is filtered by specified execution name.
//
// Parameters:
//
//	ctx: the context for the API call.
//	execName: Execution Name used to retrieve logs.
//	query: LogQuery used to filter log entries.
//
// Returns:
//   - a LogResponse converted from Cloud Logging API response.
//   - an error if the API call or iteration fails.
func (viewer *LoggingViewer) GetJobExecutionLog(ctx context.Context, execName string, query *types.LogQuery) (*types.LogResponse, error) {
	prjId, loc, exec, err := extractJobInfo(execName)
	if err != nil {
		return nil, err
	}
	filter := fmt.Sprintf(`
				resource.type="cloud_run_job" 
				resource.labels.location="%s"
				labels."run.googleapis.com/execution_name"="%s"`, loc, exec)
	filter += " " + makeLogQueryStr(query)
	req := &loggingpb.ListLogEntriesRequest{
		ResourceNames: []string{"projects/" + prjId},
		Filter:        filter,
	}
	logList, err := viewer.getLog(ctx, req)
	if err != nil {
		return nil, err
	}
	return logList, nil
}

// GetServiceLog calls Cloud Logging API and returns LogResponse.
// The API request is filtered by specified service Id.
//
// Parameters:
//   - ctx: the context for the API call.
//   - serviceId: service ID used to retrieve logs.
//
// service ID is expected to be in following format:
// projects/PRJ_NAME/locations/LOC/services/SERVICE_NAME
//
// Returns:
//   - a LogResponse converted from Cloud Logging API response.
//   - an error if the API call or iteration fails.
func (viewer *LoggingViewer) GetServiceLog(ctx context.Context, serviceId string) (*types.LogResponse, error) {
	prjId, locName, serviceName, err := extractServiceInfo(serviceId)
	if err != nil {
		return nil, err
	}
	filter :=
		fmt.Sprintf(`resource.type="cloud_run_revision" resource.labels.service_name="%s" resource.labels.location="%s"`, serviceName, locName)
	req := &loggingpb.ListLogEntriesRequest{
		ResourceNames: []string{"projects/" + prjId},
		Filter:        filter,
	}
	logList, err := viewer.getLog(ctx, req)
	if err != nil {
		return nil, err
	}
	return logList, nil
}

// makeLogQueryStr returns a log filter query string for logs.
//
// Parameters:
//   - query: LogQuery to make filter statement.
//
// if severity is not specified, the filter defaults to severity >= DEFAULT.
//
// Returns:
//   - a query string for the API call.
func makeLogQueryStr(query *types.LogQuery) string {
	severity := query.Filter.Severity
	trace := query.Filter.Trace

	queryStr := fmt.Sprintf("severity>=%s", ltype.LogSeverity_name[int32(severity)])
	if trace != "" {
		queryStr += fmt.Sprintf(" trace=\"%s\"", trace)
	}
	return queryStr
}

// makeHttpRequestQueryStr returns a log filter query string for http request logs.
//
// Parameters:
//   - serviceName: the service name used to filter http request logs.
//   - location: the location used to filter http request logs.
//   - filter: the HttpLogFilter used to filter http request logs.
//
// Returns:
//   - a query string for the API call.
func makeHttpRequestQueryStr(serviceName string, location string, filter types.HttpLogFilter) string {
	qStr := fmt.Sprintf(`resource.type="cloud_run_revision" resource.labels.service_name="%s" resource.labels.location="%s"`, serviceName, location)
	if filter.Method != "" {
		qStr += fmt.Sprintf(" httpRequest.requestMethod=%s", filter.Method)
	} else {
		qStr += " httpRequest.requestMethod!=\"\""
	}
	if filter.Status != 0 {
		qStr += fmt.Sprintf(" httpRequest.status=%d", filter.Status)
	}
	if !filter.StartTime.IsZero() {
		qStr += fmt.Sprintf(" timestamp>=\"%s\"", filter.StartTime.Format("2006-01-02T15:04:05.000-0700"))
	}
	if !filter.EndTime.IsZero() {
		qStr += fmt.Sprintf(" timestamp<=\"%s\"", filter.EndTime.Format("2006-01-02T15:04:05.000-0700"))
	}
	return qStr
}

// GetServiceRequestLog calls Cloud Logging ListLogEntries API and returns HttpLogResponse.
//
// Parameters:
//   - ctx: the context for the API call.
//   - serviceId: service ID used to retrieve http request logs.
//   - query: the HttpLogQuery used to retrieve http request logs.
//
// serviceId is expected to be in following format:
// projects/PRJ_NAME/locations/LOC/services/SERVICE_NAME
//
// Returns:
//   - a HttpLogResponse converted from Cloud Logging API response.
//   - an error if the API call or iteration fails.
func (viewer *LoggingViewer) GetServiceRequestLog(ctx context.Context, serviceId string, query *types.HttpLogQuery) (*types.HttpLogResponse, error) {
	prjId, locName, serviceName, err := extractServiceInfo(serviceId)
	if err != nil {
		return nil, err
	}
	filter := makeHttpRequestQueryStr(serviceName, locName, query.Filter)
	limit := query.Limit
	if limit <= 0 {
		limit = 500
	}
	req := &loggingpb.ListLogEntriesRequest{
		ResourceNames: []string{"projects/" + prjId},
		Filter:        filter,
		OrderBy:       "timestamp desc",
		PageSize:      limit,
	}
	logResp, err := viewer.getHttpLog(ctx, req, limit)
	if err != nil {
		return nil, err
	}
	return logResp, nil
}

// GetTraceLog calls the Cloud Logging API and returns a LogResponse associated with specified service ID and trace ID.
//
// Parameters:
//   - ctx: the context for the API call.
//   - serviceId: the service ID used to retrieve logs.
//   - query: the LogQuery used to retrieve logs.
//
// The LogQuery.Filter.Trace field is required. if it is empty, this method returns an error.
//
// Returns:
//
//	a LogResponse associated with specified seviceID and trace ID.
//	an error if API call or iteration fails.
func (viewer *LoggingViewer) GetTraceLog(ctx context.Context, serviceId string, query *types.LogQuery) (*types.LogResponse, error) {
	prjId, locName, serviceName, err := extractServiceInfo(serviceId)
	if err != nil {
		return nil, err
	}
	trace := query.Filter.Trace
	if trace == "" {
		return nil, fmt.Errorf("Trace of LogQuery.Filter is required.")
	}
	filter :=
		fmt.Sprintf(`
			resource.type="cloud_run_revision" 
			resource.labels.service_name="%s" 
			resource.labels.location="%s" 
			httpRequest.requestMethod="" 
			Trace="%s"`,
			serviceName, locName, trace)
	req := &loggingpb.ListLogEntriesRequest{
		ResourceNames: []string{"projects/" + prjId},
		Filter:        filter,
	}
	logResp, err := viewer.getLog(ctx, req)
	if err != nil {
		return nil, err
	}
	return logResp, nil
}

// extractServiceInfo extracts the project ID and location name and service name from a service ID.
//
// Parameters:
//   - serviceId: the service ID that is expected to be in following format:
//
// projects/PRJ_NAME/locations/LOC/services/SERVICE_NAME
func extractServiceInfo(serviceId string) (string, string, string, error) {
	part := strings.Split(serviceId, "/")
	if len(part) != 6 {
		return "", "", "", fmt.Errorf("invalid service id: %s", serviceId)
	}
	return part[1], part[3], part[5], nil
}

// extractJobInfo extracts project ID and location name and job name
// Parameters:
// executionName: the job name used to retrieve logs.
// executionName is expected to be in following format:
// projects/PRJ_NAME/locations/LOC/jobs/JOB_NAME/executions/EXEC_ID.
func extractJobInfo(executionName string) (string, string, string, error) {
	part := strings.Split(executionName, "/")
	if len(part) != 8 {
		return "", "", "", fmt.Errorf("invalid service id: %s", executionName)
	}
	return part[1], part[3], part[7], nil
}
