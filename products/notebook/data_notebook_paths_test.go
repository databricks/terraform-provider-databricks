package notebook

import (
	"testing"

	"github.com/databricks/terraform-provider-databricks/qa"
	"github.com/databricks/terraform-provider-databricks/workspace"
)

func TestDataSourceNotebookPaths(t *testing.T) {
	qa.ResourceFixture{
		Fixtures: []qa.HTTPFixture{
			{
				Method:   "GET",
				Resource: "/api/2.0/workspace/list?path=%2Fa%2Fb%2Fc",
				Response: workspace.ObjectList{
					Objects: []workspace.ObjectStatus{
						{
							ObjectID:   987,
							ObjectType: workspace.Directory,
							Path:       "/a/b/c/d",
						},
					},
				},
			},
			{
				Method:   "GET",
				Resource: "/api/2.0/workspace/list?path=%2Fa%2Fb%2Fc%2Fd",
				Response: workspace.ObjectList{
					Objects: []workspace.ObjectStatus{
						{
							ObjectID:   988,
							ObjectType: workspace.Notebook,
							Language:   workspace.Python,
							Path:       "/a/b/c/d/e",
						},
						{
							ObjectID:   989,
							ObjectType: workspace.Notebook,
							Language:   workspace.SQL,
							Path:       "/a/b/c/d/f",
						},
					},
				},
			},
		},
		Read:        true,
		NonWritable: true,
		Resource:    DataSourceNotebookPaths(),
		ID:          ".",
		State: map[string]any{
			"path":      "/a/b/c",
			"recursive": true,
		},
	}.ApplyNoError(t)
}

func TestDataSourceNotebookPaths_NoRecursive(t *testing.T) {
	qa.ResourceFixture{
		Fixtures: []qa.HTTPFixture{
			{
				Method:   "GET",
				Resource: "/api/2.0/workspace/list?path=%2Fa%2Fb%2Fc",
				Response: workspace.ObjectList{
					Objects: []workspace.ObjectStatus{
						{
							ObjectID:   988,
							ObjectType: workspace.Notebook,
							Language:   workspace.Python,
							Path:       "/a/b/c/d/e",
						},
						{
							ObjectID:   989,
							ObjectType: workspace.Notebook,
							Language:   workspace.SQL,
							Path:       "/a/b/c/d/f",
						},
					},
				},
			},
		},
		Read:        true,
		NonWritable: true,
		Resource:    DataSourceNotebookPaths(),
		ID:          ".",
		State: map[string]any{
			"path":      "/a/b/c",
			"recursive": false,
		},
	}.ApplyNoError(t)
}
