package cloudrun

import (
	"context"
	"fmt"

	prjinfo "github.com/tomo-k-dragon/gcp-cicdviewer/internal/prjinfo"
	"github.com/tomo-k-dragon/gcp-cicdviewer/types"

	cloudrun "cloud.google.com/go/run/apiv2"
	"cloud.google.com/go/run/apiv2/runpb"
	"google.golang.org/api/iterator"
)

// JobViewer provides access to the GCP Cloud Run Jobs API.
type JobViewer struct {
	JobClient       *cloudrun.JobsClient
	ExecutionClient *cloudrun.ExecutionsClient
	Project         *prjinfo.ProjectInfo
}

// NewJobViewer creates and returns new JobViewer.
func NewJobViewer(ctx context.Context, prjInfo *prjinfo.ProjectInfo) (*JobViewer, error) {
	jobClient, err := cloudrun.NewJobsClient(ctx)
	if err != nil {
		return nil, err
	}
	excClient, err := cloudrun.NewExecutionsClient(ctx)
	if err != nil {
		return nil, err
	}

	viewer := &JobViewer{
		JobClient:       jobClient,
		ExecutionClient: excClient,
		Project:         prjInfo,
	}
	return viewer, nil
}

// toViewerJob maps Cloud Run API job to the internal Job representation.
func toViewerJob(pb *runpb.Job) *types.Job {
	return &types.Job{
		Name: pb.GetName(),
	}
}

// toViewerJobExecution maps a Cloud Run API job exectuion to the internal job execution representation.
func toViewerJobExecution(pb *runpb.Execution) *types.JobExecution {
	return &types.JobExecution{
		JobName:        pb.GetJob(),
		ExecName:       pb.GetName(),
		StartTime:      pb.GetStartTime().AsTime(),
		EndTime:        pb.GetCompletionTime().AsTime(),
		SucceededCount: int(pb.GetSucceededCount()),
		FailedCount:    int(pb.GetFailedCount()),
	}
}

// GetJobList calls the GCP Cloud Run ListJobs API and returns a slice of Jobs for all locations included in the ProjectInfo.
//
// Parameters:
//   - ctx: the context for the API call.
//
// Returns:
//   - a slice of Job converted from GCP API response.
//   - an error if the API call or iteration fails.
func (viewer JobViewer) GetJobList(ctx context.Context) ([]*types.Job, error) {
	jobList := []*types.Job{}

	for _, loc := range viewer.Project.Locations {
		// Cloud Job doesn't support global region.
		if loc == "global" {
			continue
		}

		parentStr, err := viewer.Project.BuildParentStr(loc)
		if err != nil {
			fmt.Println(err.Error())
			return nil, err
		}
		it := viewer.JobClient.ListJobs(ctx, &runpb.ListJobsRequest{
			Parent: parentStr,
		})

		for {
			resp, err := it.Next()
			if err == iterator.Done {
				break
			}
			if err != nil {
				return nil, err
			}
			jobList = append(jobList, toViewerJob(resp))
		}
	}
	return jobList, nil
}

// GetExecutionList calls GCP Cloud Run ListJobExecution API and returns a slice of Execution that associated with job ID.
//
// Parameters:
//   - ctx: the context for the API call.
//   - jobId: job ID used for filtering API call.
//   - query: ExecutionQuery used for the API call.
func (viewer *JobViewer) GetExecutionList(ctx context.Context, jobId string, query *types.ExecutionQuery) (*types.ExecutionResponse, error) {
	limit := query.Limit
	if limit <= 0 {
		limit = 100
	}
	status := query.Filter.Status
	req := &runpb.ListExecutionsRequest{
		Parent:    jobId,
		PageSize:  limit,
		PageToken: query.PageToken,
	}
	it := viewer.ExecutionClient.ListExecutions(ctx, req)
	excList := []*types.JobExecution{}
	for {
		resp, err := it.Next()

		if err == iterator.Done {
			break
		}
		if err != nil {
			return nil, err
		}
		if status == types.ExecutionStatusSuccess && resp.FailedCount > 0 {
			continue
		}
		if status == types.ExecutionStatusFailure && resp.FailedCount == 0 {
			continue
		}
		excList = append(excList, toViewerJobExecution(resp))
		if len(excList) >= int(limit) {
			break
		}
	}
	excResponse := &types.ExecutionResponse{
		Executions:    excList,
		NextPageToken: it.PageInfo().Token,
	}
	return excResponse, nil
}
