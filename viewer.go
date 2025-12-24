// Package gcp_cicdviewer provides a unified interface to access GCP CI/CD related APIs,
// including Cloud Build, Cloud Run Jobs, Cloud Run Services, and Cloud Logging.
package cicdviewer

import (
	"context"

	build "github.com/tomo-k-dragon/gcp-cicdviewer/internal/cloudbuild"
	run "github.com/tomo-k-dragon/gcp-cicdviewer/internal/cloudrun"
	logging "github.com/tomo-k-dragon/gcp-cicdviewer/internal/logging"
	prjinfo "github.com/tomo-k-dragon/gcp-cicdviewer/internal/prjinfo"
	"github.com/tomo-k-dragon/gcp-cicdviewer/types"
)

// CicdViewer provides access to GCP CI/CD related viewers.
type CicdViewer interface {
	// Build returns a viewer for Cloud Build APIs.
	Build() BuildViewer
	// Job returns a viewer for Cloud Run Jobs APIs.
	Job() JobViewer
	// Service returns a viewer for Cloud Run Services APIs.
	Service() ServiceViewer
	// Logging returns a viewer for Cloud Logging APIs.
	Logging() LoggingViewer
}

// BuildViewer provides access to Cloud Build related operations.
type BuildViewer interface {
	// getBuildList calls the GCP Cloud Build ListBuilds API and returns a BuildResponse.
	GetBuildList(context.Context, []string, *types.BuildQuery) (*types.BuildResponse, error)
	// GetBuildsByTriggerId calls GCP Cloud Build ListBuilds API to retrieve builds associated with specified trigger ID.
	GetBuildsByTriggerId(context.Context, types.BuildTrigger, *types.BuildQuery) (*types.BuildResponse, error)
	// GetBuildTriggers calls the GCP Cloud Build ListBuildTriggers API and returns build triggers
	GetBuildTriggers(context.Context) ([]*types.BuildTrigger, error)
}

// JobViewer provides access to Cloud Run Jobs and executions.
type JobViewer interface {
	// GetJobList calls the GCP Cloud Run ListJobs API and returns a slice of Jobs for all locations included in the ProjectInfo.
	GetJobList(context.Context) ([]*types.Job, error)
	// GetExecutionList calls GCP Cloud Run ListJobExecution API and returns a slice of Execution that associated with job ID.
	GetExecutionList(context.Context, string, *types.ExecutionQuery) (*types.ExecutionResponse, error)
}

// ServiceViewer provides access to Cloud Run Services.
type ServiceViewer interface {
	// getServiceList calls GCP Cloud Run ListServices API and returns a slice of Service.
	GetServiceList(context.Context) ([]*types.Service, error)
}

// LoggingViewer provides access to Cloud Logging APIs.
type LoggingViewer interface {
	// GetBuildLog calls the GCP Cloud Logging ListLogEntries API and returns a LogResponse.
	GetBuildLog(context.Context, string, *types.LogQuery) (*types.LogResponse, error)
	// GetJobExecutionLog calls Cloud Logging API and returns a LogResponse.
	GetJobExecutionLog(context.Context, string, *types.LogQuery) (*types.LogResponse, error)
	// GetServiceRequestLog calls Cloud Logging ListLogEntries API and returns HttpLogResponse.
	GetServiceRequestLog(context.Context, string, *types.HttpLogQuery) (*types.HttpLogResponse, error)
	// GetTraceLog calls the Cloud Logging API and returns a LogResponse associated with specified service ID and trace ID.
	GetTraceLog(context.Context, string, *types.LogQuery) (*types.LogResponse, error)
}

// cicdViewer is the default implementation of CicdViewer.
type cicdViewer struct {
	build   BuildViewer
	job     JobViewer
	service ServiceViewer
	logging LoggingViewer
}

func (v *cicdViewer) Build() BuildViewer {
	return v.build
}

func (v *cicdViewer) Job() JobViewer {
	return v.job
}

func (v *cicdViewer) Service() ServiceViewer {
	return v.service
}

func (v *cicdViewer) Logging() LoggingViewer {
	return v.logging
}

// NewViewer creates a new CicdViewer for the specified GCP project.
//
// projectId specifies the GCP project ID.
// locations specifies locations associated with the project.
func NewViewer(ctx context.Context, projectId string, locations []string) (CicdViewer, error) {
	prjInfo := &prjinfo.ProjectInfo{ProjectId: projectId, Locations: locations}
	buildViewer, err := build.NewBuildViewer(ctx, prjInfo)
	if err != nil {
		return nil, err
	}
	jobViewer, err := run.NewJobViewer(ctx, prjInfo)
	if err != nil {
		return nil, err
	}
	serviceViewer, err := run.NewServiceViewer(ctx, prjInfo)
	if err != nil {
		return nil, err
	}
	loggingViewer, err := logging.NewLoggingViewer(ctx, prjInfo)
	if err != nil {
		return nil, err
	}
	return &cicdViewer{build: buildViewer, job: jobViewer, service: serviceViewer, logging: loggingViewer}, nil
}
