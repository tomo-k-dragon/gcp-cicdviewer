package types

import (
	"cloud.google.com/go/cloudbuild/apiv1/v2/cloudbuildpb"
)

// BuildFilter represents filter conditions for listing Cloud Build builds.
type BuildFilter struct {
	// Status filters builds by their status.
	// If STATUS_UNKNOWN is specified, status filtering is not applied.
	Status cloudbuildpb.Build_Status

	// Trigger filters builds by trigger ID.
	// If empty, builds are not filtered by trigger.
	Trigger string
}

// BuildQuery represents query parameters for Cloud Build build listing.
type BuildQuery struct {
	// Filter specifies conditions used to filter builds.
	Filter BuildFilter
	// PageToken is a token for fetching the next page of results.
	PageToken string
	// Limit specifies the maximum number of builds to return.
	// NOTE: This field is currently not supported and is ignored.
	Limit int32
}

// Build represents a simplified Cloud Build build.
type Build struct {
	// BuildName is the full resource name of the build.
	BuildName string
	// Status is the current status of the build.
	Status cloudbuildpb.Build_Status
	// TriggerId is the ID of the trigger that started the build.
	// Empty if the build was not triggered by a trigger.
	TriggerId string
}

// BuildResponse represents a response containing Cloud Build builds.
type BuildResponse struct {
	// Builds is a list of builds returned by the API.
	Builds []*Build
	// NextPageToken is a token to retrieve the next page of results.
	NextPageToken string
}

// BuildTrigger represents a Cloud Build trigger.
type BuildTrigger struct {
	// Id is the trigger ID.
	Id string
	// Name is the display name of the trigger.
	Name string
	// ResourceName is the full resource name of the trigger.
	ResourceName string
	// Description is a human-readable description of the trigger.
	Description string
	// Location is the location where the trigger is defined.
	Location string
}

// BuildTriggerResponse represents a response containing Cloud Build triggers.
type BuildTriggerResponse struct {
	// Triggers is a list of Cloud Build triggers.
	Triggers []*BuildTrigger
	// NextPageToken is a token to retrieve the next page of results.
	NextPageToken string
}
