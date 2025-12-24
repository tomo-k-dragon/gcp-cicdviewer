package prjinfo

import (
	"errors"
	"fmt"
)

// ProjectInfo has information about a GCP project for API call.
type ProjectInfo struct {
	ProjectId string
	Locations []string
}

// BuildParentStr builds a parent resource string for GCP API calls.
//
// Parameters:
//   - location: the location used to build the parent string.
//     The location must be included in ProjectInfo.Locations.
//     The special value "-" represents all locations.
//
// Returns:
//   - a parent resource string in the format "projects/{project}/locations/{location}".
//   - an error if the specified location is not valid.
func (prj *ProjectInfo) BuildParentStr(location string) (string, error) {
	targetLocation := ""
	if location == "-" {
		targetLocation = location
	} else {
		for _, l := range prj.Locations {
			if location == l {
				targetLocation = l
				break
			}
		}
	}

	if targetLocation == "" {
		msg := fmt.Sprintf("Not exists such location. %s", location)
		return "", errors.New(msg)
	}

	parent := fmt.Sprintf("projects/%s/locations/%s", prj.ProjectId, targetLocation)
	return parent, nil
}
