package dbfs_file

import (
	"fmt"
	"net/http"
	"net/url"
	"testing"

	"github.com/databricks/terraform-provider-databricks/qa"
	"github.com/stretchr/testify/assert"
)

func getBaseDBFSDeleteFixtures(path string, recursive bool) []qa.HTTPFixture {
	return []qa.HTTPFixture{
		{
			Method:   http.MethodPost,
			Resource: "/api/2.0/dbfs/delete",
			ExpectedRequest: dbfsRequest{
				Path:      path,
				Recursive: recursive,
			},
		},
	}
}

func getBaseDBFSFileGetStatusFixtures(path string, isDir bool, isMissing bool) []qa.HTTPFixture {
	if isMissing {
		return []qa.HTTPFixture{
			{
				Method:   http.MethodGet,
				Resource: fmt.Sprintf("/api/2.0/dbfs/get-status?path=%s", url.PathEscape(path)),
				Status:   http.StatusNotFound,
			},
		}
	}
	return []qa.HTTPFixture{
		{
			Method:   http.MethodGet,
			Resource: fmt.Sprintf("/api/2.0/dbfs/get-status?path=%s", url.PathEscape(path)),
			Response: FileInfo{
				Path:     path,
				IsDir:    isDir,
				FileSize: 1024,
			},
		},
	}
}

func getBaseDBFSFileCreateFixtures(path string) []qa.HTTPFixture {
	return []qa.HTTPFixture{
		{
			Method:   http.MethodPost,
			Resource: "/api/2.0/dbfs/create",
			ExpectedRequest: createHandle{
				Path:      path,
				Overwrite: true,
			},
			Response: handleResponse{329874298374132},
		},
		{
			Method:   http.MethodPost,
			Resource: "/api/2.0/dbfs/add-block",
			// Response: DBFSBlockRequest{
			// 	Data:   source,
			// 	Handle: handleId,
			// },
		},
		{
			Method:   http.MethodPost,
			Resource: "/api/2.0/dbfs/close",
			Response: handleResponse{329874298374132},
		},
		{
			Method:   http.MethodGet,
			Resource: fmt.Sprintf("/api/2.0/dbfs/get-status?path=%s", url.PathEscape(path)),
			Response: FileInfo{
				Path:     path,
				IsDir:    false,
				FileSize: 1024,
			},
		},
	}
}

func TestDBFSFileCreate(t *testing.T) {
	randomDir := "/abc"
	path := "/def"
	pathWithDir := randomDir + path

	tests := []struct {
		name          string
		fixtures      []qa.HTTPFixture
		source        string
		path          string
		expectedError string
	}{
		{
			name:     "root path",
			fixtures: getBaseDBFSFileCreateFixtures(path),
			source:   "../../storage/testdata/tf-test-python.py",
			path:     path,
		},
		{
			name:     "nested path",
			fixtures: getBaseDBFSFileCreateFixtures(pathWithDir),
			source:   "../../storage/testdata/tf-test-python.py",
			path:     pathWithDir,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			d, err := qa.ResourceFixture{
				Fixtures: tt.fixtures,
				Resource: ResourceDbfsFile(),
				Create:   true,
				State: map[string]any{
					"source": tt.source,
					"path":   tt.path,
				},
			}.Apply(t)
			if tt.expectedError == "" {
				assert.NoError(t, err)
				assert.Equal(t, tt.path, d.Id())
				assert.Equal(t, tt.source, d.Get("source"))
				assert.Equal(t, tt.path, d.Get("path"))
			} else {
				assert.EqualError(t, err, tt.expectedError)
			}
		})
	}
}

func TestDBFSFileDelete(t *testing.T) {
	path := "/abc"
	d, err := qa.ResourceFixture{
		Fixtures: getBaseDBFSDeleteFixtures(path, false),
		Resource: ResourceDbfsFile(),
		Delete:   true,
		ID:       path,
		State: map[string]any{
			"source": "../../storage/testdata/tf-test-python.py",
			"path":   path,
		},
	}.Apply(t)

	assert.NoError(t, err)
	assert.Equal(t, path, d.Id())
}

func TestDBFSFileRead_IsMissingResource(t *testing.T) {
	path := "/abc"
	qa.ResourceFixture{
		Fixtures: getBaseDBFSFileGetStatusFixtures(path, false, true),
		Resource: ResourceDbfsFile(),
		Read:     true,
		ID:       path,
		Removed:  true,
		State: map[string]any{
			"source": "../../storage/testdata/tf-test-python.py",
			"path":   path,
		},
	}.ApplyNoError(t)
}
