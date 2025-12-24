package cloudbuild

import (
	"context"
	"fmt"
	"strings"

	// "fmt"
	prjinfo "github.com/tomo-k-dragon/gcp-cicdviewer/internal/prjinfo"
	"github.com/tomo-k-dragon/gcp-cicdviewer/types"

	cloudbuild "cloud.google.com/go/cloudbuild/apiv1/v2"
	"cloud.google.com/go/cloudbuild/apiv1/v2/cloudbuildpb"
	"google.golang.org/api/iterator"
)

// BuildViewer provides access to the GCP Cloud Build API.
type BuildViewer struct {
	Client      *cloudbuild.Client
	ProjectInfo *prjinfo.ProjectInfo
}

// NewBuildViewer creates and returns a new BuildViewer.
func NewBuildViewer(
	ctx context.Context, prjInfo *prjinfo.ProjectInfo) (*BuildViewer, error) {
	client, err := cloudbuild.NewClient(ctx)
	if err != nil {
		return nil, err
	}
	viewer := &BuildViewer{Client: client, ProjectInfo: prjInfo}
	return viewer, nil
}

// toViewerBuild maps a Cloud Build API Build to the internal Build representation.
func toViewerBuild(pb *cloudbuildpb.Build) *types.Build {
	return &types.Build{
		BuildName: pb.GetId(),
		Status:    pb.GetStatus(),
		TriggerId: pb.GetBuildTriggerId(),
	}
}

// toViewerBuild maps a Cloud Build API Build to the internal Build representation
// used by the ListBuildTriggers API.
func toViewerBuildTrigger(pb *cloudbuildpb.BuildTrigger) *types.BuildTrigger {
	return &types.BuildTrigger{
		Id:           pb.GetId(),
		Name:         pb.Name,
		ResourceName: pb.ResourceName,
		Description:  pb.Description,
	}
}

// getSrcInfoByTriggerId extracts the project ID and location from a trigger ID.
//
// Return:
//   - projectID: the extracted GCP project ID
//   - location:  the extracted GCP location
//   - err:       a non-nil error if the trigger ID format is invalid
//
// The trigger ID is expected to be in the following format:
// "projects/PROJECT_ID/locations/LOCATION/triggers/TRIGGER_ID".
func getSrcInfoByTriggerId(triggerId string) (string, string, error) {
	part := strings.Split(triggerId, "/")
	if len(part) != 6 {
		return "", "", fmt.Errorf("invalid trigger Id format: %s", triggerId)
	}
	return part[1], part[3], nil
}

// getBuildList calls the GCP Cloud Build ListBuilds API and returns a BuildResponse.
//
// Parameters:
//   - ctx:   the context for the API call
//   - req:   the ListBuildsRequest sent to the Cloud Build API
//   - limit: the maximum number of builds to retrieve
//
// Returns:
//   - a BuildResponse converted from the GCP API response
//   - an error if the API call or iteration fails
func (viewer *BuildViewer) getBuildList(ctx context.Context, req *cloudbuildpb.ListBuildsRequest, limit int32) (*types.BuildResponse, error) {
	it := viewer.Client.ListBuilds(ctx, req)
	buildList := []*types.Build{}
	var count int32 = 0
	for {
		resp, err := it.Next()
		if err == iterator.Done {
			break
		}
		if err != nil {
			return nil, err
		}
		buildList = append(buildList, toViewerBuild(resp))
		count++

		if limit <= count {
			break
		}
	}
	// If all API results are consumed, NextPageToken will be empty.
	pageToken := it.PageInfo().Token
	buildResponse := &types.BuildResponse{
		Builds:        buildList,
		NextPageToken: pageToken,
	}
	return buildResponse, nil
}

// makeQueryStr creates a query string for filtering a ListBuildsRequest
// based on the provided BuildFilter.
//
// The BuildFilter supports filtering by build status and trigger ID.
func makeQueryStr(filter types.BuildFilter, ignoreTrigger bool) string {
	queryStr := ""
	if filter.Status != cloudbuildpb.Build_STATUS_UNKNOWN {
		queryStr = fmt.Sprintf("status=%s", filter.Status)
	}
	if ignoreTrigger && filter.Trigger != "" {
		if queryStr != "" {
			queryStr += " "
		}
		queryStr += fmt.Sprintf("trigger_id=\"%s¥\"", filter.Trigger)
	}
	return queryStr
}

// GetBuildList calls the GCP Cloud Build ListBuilds API and returns a BuildResponse.
//
// Parameters:
//   - ctx: the context for the API call.
//   - locations: locations associated with the builds to retrieve.
//     In this version, only a single location is supported; otherwise, an error is returned.
//   - query: the BuildQuery used for the API call.
//
// Returns:
//   - a BuildResponse converted from the GCP API response.
//   - an error if the API call or iteration fails.
func (viewer *BuildViewer) GetBuildList(ctx context.Context, locations []string, query *types.BuildQuery) (*types.BuildResponse, error) {
	if len(locations) != 1 {
		return nil, fmt.Errorf("exactly one location must be specified in this version. (got %d)", len(locations))
	}
	parentStr, err := viewer.ProjectInfo.BuildParentStr(locations[0])
	if err != nil {
		return nil, err
	}
	limit := query.Limit
	req := &cloudbuildpb.ListBuildsRequest{
		Parent:    parentStr,
		ProjectId: viewer.ProjectInfo.ProjectId,
		PageSize:  limit,
		Filter:    makeQueryStr(query.Filter, false),
		PageToken: query.PageToken,
	}
	buildResponse, err := viewer.getBuildList(ctx, req, limit)
	if err != nil {
		return nil, err
	}
	return buildResponse, nil
}

// GetBuildTriggers calls the GCP Cloud Build ListBuildTriggers API and returns build triggers
// for all locations included in the ProjectInfo.
//
// Parameters:
//   - ctx: the context for the API call.
//
// Returns:
//   - a slice of BuildTrigger converted from the GCP API response.
//   - an error if the API call or iteration fails.
func (viewer *BuildViewer) GetBuildTriggers(ctx context.Context) ([]*types.BuildTrigger, error) {
	triggerList := []*types.BuildTrigger{}

	for _, location := range viewer.ProjectInfo.Locations {
		parentStr, err := viewer.ProjectInfo.BuildParentStr(location)
		if err != nil {
			return nil, err
		}
		req := &cloudbuildpb.ListBuildTriggersRequest{
			Parent:    parentStr,
			ProjectId: viewer.ProjectInfo.ProjectId,
		}
		it := viewer.Client.ListBuildTriggers(ctx, req)

		for {
			resp, err := it.Next()

			if err == iterator.Done {
				break
			}
			if err != nil {
				return nil, err
			}
			triggerList = append(triggerList, toViewerBuildTrigger(resp))
		}
	}
	return triggerList, nil
}

// GetBuildsByTriggerId calls GCP Cloud Build ListBuilds API to retrieve builds associated with specified trigger ID.
//
// Parameters:
//   - ctx: the context for the API call.
//   - trigger: the build trigger used for filter builds by trigger ID.
//   - query: the BuildQuery used for the API call.
//
// Returns:
//   - a BuildResponse converted from the GCP API response.
//   - an error if the API call or iteration fails.
func (viewer *BuildViewer) GetBuildsByTriggerId(ctx context.Context, trigger types.BuildTrigger, query *types.BuildQuery) (*types.BuildResponse, error) {
	prjId, loc, err := getSrcInfoByTriggerId(trigger.ResourceName)
	if err != nil {
		return nil, err
	}
	limit := query.Limit
	if limit == 0 {
		limit = 100
	}
	filterStr := fmt.Sprintf("trigger_id=\"%s\"", trigger.Id)
	queryStr := makeQueryStr(query.Filter, true)
	if queryStr != "" {
		filterStr += " " + queryStr
	}
	req := &cloudbuildpb.ListBuildsRequest{
		ProjectId: viewer.ProjectInfo.ProjectId,
		Parent:    fmt.Sprintf("projects/%s/locations/%s", prjId, loc),
		Filter:    filterStr,
		PageSize:  query.Limit,
		PageToken: query.PageToken,
	}

	buildResponse, err := viewer.getBuildList(ctx, req, limit)
	if err != nil {
		return nil, err
	}
	return buildResponse, nil
}
