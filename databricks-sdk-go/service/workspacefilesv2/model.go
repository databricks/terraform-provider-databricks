// Code generated from OpenAPI specs by Databricks SDK Generator. DO NOT EDIT.

package workspacefilesv2

import (
	"fmt"

	"github.com/databricks/databricks-sdk-go/common/types/time"
	"github.com/databricks/databricks-sdk-go/marshal"
)

type ListObjectsRequest struct {
	// Maximum number of objects to return. If unset or 0, defaults to 100.
	// Values above 1000 are lowered to 1000, and negative values return
	// `INVALID_PARAMETER_VALUE`. The service may return fewer objects than this
	// value, even when more pages remain.
	PageSize int `json:"-" url:"page_size,omitempty"`
	// Page token from a previous ListObjects call. Provide this to retrieve the
	// next page. `parent` must match the call that returned the token.
	PageToken string `json:"-" url:"page_token,omitempty"`
	// Absolute path of the directory to list, for example
	// `/Users/user@example.com/project`. A file or notebook returns
	// `INVALID_PARAMETER_VALUE`.
	Parent string `json:"-" url:"parent"`

	ForceSendFields []string `json:"-" url:"-"`
}

func (s *ListObjectsRequest) UnmarshalJSON(b []byte) error {
	return marshal.Unmarshal(b, s)
}

func (s ListObjectsRequest) MarshalJSON() ([]byte, error) {
	return marshal.Marshal(s)
}

// One page of the objects in a workspace directory, and a token for the next
// page.
type ListObjectsResponse struct {
	// Token for the next page. Empty when there are no more objects.
	NextPageToken string `json:"next_page_token,omitempty"`
	// Objects in the directory that the caller can read. The order is not
	// guaranteed.
	Objects []ObjectInfo `json:"objects,omitempty"`

	ForceSendFields []string `json:"-" url:"-"`
}

func (s *ListObjectsResponse) UnmarshalJSON(b []byte) error {
	return marshal.Unmarshal(b, s)
}

func (s ListObjectsResponse) MarshalJSON() ([]byte, error) {
	return marshal.Marshal(s)
}

// An object in a workspace directory, as returned by ListObjects.
type ObjectInfo struct {
	// Time the object was created.
	CreateTime *time.Time `json:"create_time,omitempty"`
	// Additional metadata about the directory. Only set for objects of type
	// `DIRECTORY`.
	DirectoryInfo *ObjectInfoDirectoryInfo `json:"directory_info,omitempty"`
	// Unique identifier of the object.
	ObjectId int64 `json:"object_id,omitempty"`
	// The type of the object.
	ObjectType ObjectType `json:"object_type,omitempty"`
	// Absolute path of the object, for example
	// `/Users/user@example.com/project/notebook`. Starts with `/Workspace` when
	// `parent` does.
	Path string `json:"path"`
	// Time the object was last changed, including a content change, rename, or
	// move.
	UpdateTime *time.Time `json:"update_time,omitempty"`

	ForceSendFields []string `json:"-" url:"-"`
}

func (s *ObjectInfo) UnmarshalJSON(b []byte) error {
	return marshal.Unmarshal(b, s)
}

func (s ObjectInfo) MarshalJSON() ([]byte, error) {
	return marshal.Marshal(s)
}

// Additional metadata about a directory.
type ObjectInfoDirectoryInfo struct {
	// Whether the directory is a Git folder, whose contents are
	// version-controlled by a remote Git repository.
	IsGitFolder bool `json:"is_git_folder,omitempty"`

	ForceSendFields []string `json:"-" url:"-"`
}

func (s *ObjectInfoDirectoryInfo) UnmarshalJSON(b []byte) error {
	return marshal.Unmarshal(b, s)
}

func (s ObjectInfoDirectoryInfo) MarshalJSON() ([]byte, error) {
	return marshal.Marshal(s)
}

// The type of a workspace object.
type ObjectType string

const ObjectTypeAlert ObjectType = `ALERT`

const ObjectTypeBundleDeployment ObjectType = `BUNDLE_DEPLOYMENT`

const ObjectTypeCdpProfileAgents ObjectType = `CDP_PROFILE_AGENTS`

const ObjectTypeCommunityConnector ObjectType = `COMMUNITY_CONNECTOR`

const ObjectTypeDashboard ObjectType = `DASHBOARD`

const ObjectTypeDesignerFile ObjectType = `DESIGNER_FILE`

const ObjectTypeDirectory ObjectType = `DIRECTORY`

const ObjectTypeFile ObjectType = `FILE`

const ObjectTypeLibrary ObjectType = `LIBRARY`

const ObjectTypeMlflowExperiment ObjectType = `MLFLOW_EXPERIMENT`

const ObjectTypeNotebook ObjectType = `NOTEBOOK`

const ObjectTypeSymlink ObjectType = `SYMLINK`

const ObjectTypeTypeUnspecified ObjectType = `TYPE_UNSPECIFIED`

// String representation for [fmt.Print]
func (f *ObjectType) String() string {
	return string(*f)
}

// Set raw string value and validate it against allowed values
func (f *ObjectType) Set(v string) error {
	switch v {
	case `ALERT`, `BUNDLE_DEPLOYMENT`, `CDP_PROFILE_AGENTS`, `COMMUNITY_CONNECTOR`, `DASHBOARD`, `DESIGNER_FILE`, `DIRECTORY`, `FILE`, `LIBRARY`, `MLFLOW_EXPERIMENT`, `NOTEBOOK`, `SYMLINK`, `TYPE_UNSPECIFIED`:
		*f = ObjectType(v)
		return nil
	default:
		return fmt.Errorf(`value "%s" is not one of "ALERT", "BUNDLE_DEPLOYMENT", "CDP_PROFILE_AGENTS", "COMMUNITY_CONNECTOR", "DASHBOARD", "DESIGNER_FILE", "DIRECTORY", "FILE", "LIBRARY", "MLFLOW_EXPERIMENT", "NOTEBOOK", "SYMLINK", "TYPE_UNSPECIFIED"`, v)
	}
}

// Values returns all possible values for ObjectType.
//
// There is no guarantee on the order of the values in the slice.
func (f *ObjectType) Values() []ObjectType {
	return []ObjectType{
		ObjectTypeAlert,
		ObjectTypeBundleDeployment,
		ObjectTypeCdpProfileAgents,
		ObjectTypeCommunityConnector,
		ObjectTypeDashboard,
		ObjectTypeDesignerFile,
		ObjectTypeDirectory,
		ObjectTypeFile,
		ObjectTypeLibrary,
		ObjectTypeMlflowExperiment,
		ObjectTypeNotebook,
		ObjectTypeSymlink,
		ObjectTypeTypeUnspecified,
	}
}

// Type always returns ObjectType to satisfy [pflag.Value] interface
func (f *ObjectType) Type() string {
	return "ObjectType"
}
