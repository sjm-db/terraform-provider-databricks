package workspace

import (
	"testing"

	"github.com/databricks/terraform-provider-databricks/qa"
)

func TestDataSourceWorkspaceFilePaths(t *testing.T) {
	qa.ResourceFixture{
		Fixtures: []qa.HTTPFixture{
			{
				Method:   "GET",
				Resource: "/api/2.0/workspace/list?path=%2Fa%2Fb%2Fc",
				Response: ObjectList{
					Objects: []ObjectStatus{
						{
							ObjectID:   987,
							ObjectType: Directory,
							Path:       "/a/b/c/d",
						},
					},
				},
			},
			{
				Method:   "GET",
				Resource: "/api/2.0/workspace/list?path=%2Fa%2Fb%2Fc%2Fd",
				Response: ObjectList{
					Objects: []ObjectStatus{
						{
							ObjectID:   988,
							ObjectType: Notebook,
							Language:   Python,
							Path:       "/a/b/c/d/notebook.py",
						},
						{
							ObjectID:   989,
							ObjectType: File,
							Path:       "/a/b/c/d/data.json",
						},
						{
							ObjectID:   990,
							ObjectType: Notebook,
							Language:   SQL,
							Path:       "/a/b/c/d/query.sql",
						},
					},
				},
			},
		},
		Read:        true,
		NonWritable: true,
		Resource:    DataSourceWorkspaceFilePaths(),
		ID:          ".",
		State: map[string]any{
			"path":      "/a/b/c",
			"recursive": true,
		},
	}.ApplyAndExpectData(t, map[string]any{
		"path":      "/a/b/c",
		"recursive": true,
		"workspace_file_path_list": []any{
			map[string]any{
				"path":        "/a/b/c/d/notebook.py",
				"object_type": "NOTEBOOK",
			},
			map[string]any{
				"path":        "/a/b/c/d/data.json",
				"object_type": "FILE",
			},
			map[string]any{
				"path":        "/a/b/c/d/query.sql",
				"object_type": "NOTEBOOK",
			},
		},
	})
}

func TestDataSourceWorkspaceFilePaths_NoRecursive(t *testing.T) {
	qa.ResourceFixture{
		Fixtures: []qa.HTTPFixture{
			{
				Method:   "GET",
				Resource: "/api/2.0/workspace/list?path=%2Fa%2Fb%2Fc",
				Response: ObjectList{
					Objects: []ObjectStatus{
						{
							ObjectID:   988,
							ObjectType: Notebook,
							Language:   Python,
							Path:       "/a/b/c/notebook.py",
						},
						{
							ObjectID:   989,
							ObjectType: File,
							Path:       "/a/b/c/config.yaml",
						},
						{
							ObjectID:   990,
							ObjectType: Directory,
							Path:       "/a/b/c/subdir",
						},
					},
				},
			},
		},
		Read:        true,
		NonWritable: true,
		Resource:    DataSourceWorkspaceFilePaths(),
		ID:          ".",
		State: map[string]any{
			"path":      "/a/b/c",
			"recursive": false,
		},
	}.ApplyAndExpectData(t, map[string]any{
		"path":      "/a/b/c",
		"recursive": false,
		"workspace_file_path_list": []any{
			map[string]any{
				"path":        "/a/b/c/notebook.py",
				"object_type": "NOTEBOOK",
			},
			map[string]any{
				"path":        "/a/b/c/config.yaml",
				"object_type": "FILE",
			},
		},
	})
}

func TestDataSourceWorkspaceFilePaths_OnlyFiles(t *testing.T) {
	qa.ResourceFixture{
		Fixtures: []qa.HTTPFixture{
			{
				Method:   "GET",
				Resource: "/api/2.0/workspace/list?path=%2Ffiles",
				Response: ObjectList{
					Objects: []ObjectStatus{
						{
							ObjectID:   991,
							ObjectType: File,
							Path:       "/files/document.txt",
						},
						{
							ObjectID:   992,
							ObjectType: File,
							Path:       "/files/data.csv",
						},
					},
				},
			},
		},
		Read:        true,
		NonWritable: true,
		Resource:    DataSourceWorkspaceFilePaths(),
		ID:          ".",
		State: map[string]any{
			"path":      "/files",
			"recursive": false,
		},
	}.ApplyAndExpectData(t, map[string]any{
		"path":      "/files",
		"recursive": false,
		"workspace_file_path_list": []any{
			map[string]any{
				"path":        "/files/document.txt",
				"object_type": "FILE",
			},
			map[string]any{
				"path":        "/files/data.csv",
				"object_type": "FILE",
			},
		},
	})
}

func TestDataSourceWorkspaceFilePaths_FilterOutRepos(t *testing.T) {
	qa.ResourceFixture{
		Fixtures: []qa.HTTPFixture{
			{
				Method:   "GET",
				Resource: "/api/2.0/workspace/list?path=%2Fworkspace",
				Response: ObjectList{
					Objects: []ObjectStatus{
						{
							ObjectID:   993,
							ObjectType: File,
							Path:       "/workspace/config.json",
						},
						{
							ObjectID:   994,
							ObjectType: Repo,
							Path:       "/workspace/my-repo",
						},
						{
							ObjectID:   995,
							ObjectType: Notebook,
							Language:   Python,
							Path:       "/workspace/notebook.py",
						},
					},
				},
			},
		},
		Read:        true,
		NonWritable: true,
		Resource:    DataSourceWorkspaceFilePaths(),
		ID:          ".",
		State: map[string]any{
			"path":      "/workspace",
			"recursive": false,
		},
	}.ApplyAndExpectData(t, map[string]any{
		"path":      "/workspace",
		"recursive": false,
		"workspace_file_path_list": []any{
			map[string]any{
				"path":        "/workspace/config.json",
				"object_type": "FILE",
			},
			map[string]any{
				"path":        "/workspace/notebook.py",
				"object_type": "NOTEBOOK",
			},
		},
	})
}
