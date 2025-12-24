# gcp-cicdviewer
`gcp-cicdviewer` is a Go library that provides APIs for working with GCP CI/CD–related services such as Cloud Build, Cloud Run Jobs, Cloud Run Services, and Cloud Logging.

It helps you implement CI/CD monitoring features in your application.

---
## Feature

- List Cloud Build build history and retrieve build logs.
- List Cloud Run Jobs and retrieve logs for each execution.
- List Cloud Run Services and retrieve request logs.


---
## Prerequisites
To use this library, you must configure a GCP service account with the required permissions and enable the necessary GCP APIs.

### Authentication

You must set the `GOOGLE_APPLICATION_CREDENTIALS` environment variable to the path of your GCP service account key file in order to access the GCP APIs.

Example:
```bash
export GOOGLE_APPLICATION_CREDENTIALS="/path/to/your/service-account-key.json"
```

### GCP IAM Permissions
The service account used by this library requires the following IAM roles:

- Cloud Build Viewer
- Cloud Run Developer
- Logging Admin


---
## Installation
``` bash
go get github.com/tomo-k-dragon/gcp-cicdviewer
```


---
## Usage
``` go
    import (
        "context"
        buildpb "cloud.google.com/go/cloudbuild/apiv1/v2/cloudbuildpb"
        cicdviewer "github.com/tomo-k-dragon/cicdviewer"
        "github.com/tomo-k-dragon/cicdviewer/types"
    )
    // Example: Get a list of build triggers and retrieve failed builds for a trigger.

	// Set your project information.
	prjId := "your-project-name"
	locations := []string{"asia-northeast1", "us-central1"}

	ctx := context.Background()
	// Create a new CI/CD viewer.
	cicdViewer, _ := cicdviewer.NewViewer(ctx, prjId, locations)

	// Get the list of Cloud Build triggers.
	triggers, _ := cicdViewer.Build().GetBuildTriggers(ctx)

	// Create a query to filter builds.
	query := &types.BuildQuery{
		Filter: types.BuildFilter{
			Status: buildpb.Build_FAILURE,
		},
	}

	// Get failed builds for the specified trigger.
	buildResp, _ := cicdViewer.Build().GetBuildsByTriggerId(ctx, *triggers[0], query)
```


---
## License
MIT License

