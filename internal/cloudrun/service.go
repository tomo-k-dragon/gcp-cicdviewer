package cloudrun

import (
	"context"

	prjinfo "github.com/tomo-k-dragon/gcp-cicdviewer/internal/prjinfo"
	"github.com/tomo-k-dragon/gcp-cicdviewer/types"

	cloudrun "cloud.google.com/go/run/apiv2"
	"cloud.google.com/go/run/apiv2/runpb"
	"google.golang.org/api/iterator"
)

// ServiceViewer provides access to the GCP Cloud Run Service API.
type ServiceViewer struct {
	Client      *cloudrun.ServicesClient
	ProjectInfo *prjinfo.ProjectInfo
}

// NewServiceViewer creates and returns new ServiceViewer.
func NewServiceViewer(ctx context.Context, prjInfo *prjinfo.ProjectInfo) (*ServiceViewer, error) {
	client, err := cloudrun.NewServicesClient(ctx)
	if err != nil {
		return nil, err
	}

	viewer := &ServiceViewer{
		Client:      client,
		ProjectInfo: prjInfo,
	}
	return viewer, nil
}

// toService maps Cloud Run API service to the internal service representation.
func toService(pb *runpb.Service) *types.Service {
	return &types.Service{
		Name: pb.GetName(),
	}
}

// getServiceList calls GCP Cloud Run ListServices API and returns a slice of Service.
//
// Parameters:
//   - ctx: the context for the API call.
//   - req: the ListServiceRequest sent to the Cloud Run API.
//
// Returns:
//   - a slice of ListService.
//   - an error if the API call or iteration fails.
func (viewer *ServiceViewer) getServiceList(ctx context.Context, req *runpb.ListServicesRequest) ([]*types.Service, error) {
	it := viewer.Client.ListServices(ctx, req)
	serviceList := []*types.Service{}
	for {
		resp, err := it.Next()
		if err == iterator.Done {
			break
		}
		if err != nil {
			return nil, err
		}
		serviceList = append(serviceList, toService(resp))

	}
	return serviceList, nil
}

// GetServiceList calls the GCP Cloud Run ListServices API and returns a slice of Service for all locations.
//
// Parameters:
//   - ctx: the context for the API call.
//
// Returns:
//   - a slice of ListService.
//   - an error if the API call or iteration fails.
func (viewer *ServiceViewer) GetServiceList(ctx context.Context) ([]*types.Service, error) {
	serviceList := []*types.Service{}
	for _, loc := range viewer.ProjectInfo.Locations {
		// Cloud Job doesn't support global region.
		if loc == "global" {
			continue
		}
		parentStr, err := viewer.ProjectInfo.BuildParentStr(loc)
		if err != nil {
			return nil, err
		}
		req := &runpb.ListServicesRequest{
			Parent: parentStr,
		}
		sList, err := viewer.getServiceList(ctx, req)
		if err != nil {
			return nil, err
		}
		serviceList = append(serviceList, sList...)
	}
	return serviceList, nil
}
