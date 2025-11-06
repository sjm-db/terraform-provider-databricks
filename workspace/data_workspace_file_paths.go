package workspace

import (
	"context"

	"github.com/databricks/terraform-provider-databricks/common"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

// DataSourceWorkspaceFilePaths lists all workspace files (including notebooks) in a given path
func DataSourceWorkspaceFilePaths() common.Resource {
	return common.Resource{
		Read: func(ctx context.Context, d *schema.ResourceData, m *common.DatabricksClient) error {
			path := d.Get("path").(string)
			recursive := d.Get("recursive").(bool)
			objectList, err := NewNotebooksAPI(ctx, m).List(path, recursive, false)
			if err != nil {
				return err
			}
			d.SetId(path)
			var workspaceFilePathList []map[string]string
			for _, v := range objectList {
				// Include both FILE and NOTEBOOK types (but not directories or repos)
				if v.ObjectType == File || v.ObjectType == Notebook {
					workspaceFilePathMap := map[string]string{}
					workspaceFilePathMap["path"] = v.Path
					workspaceFilePathMap["object_type"] = v.ObjectType
					workspaceFilePathList = append(workspaceFilePathList, workspaceFilePathMap)
				}
			}
			// nolint
			d.Set("workspace_file_path_list", workspaceFilePathList)
			return nil
		},
		Schema: map[string]*schema.Schema{
			"path": {
				Type:     schema.TypeString,
				Required: true,
				ForceNew: true,
			},
			"recursive": {
				Type:     schema.TypeBool,
				Required: true,
				ForceNew: true,
			},
			"workspace_file_path_list": {
				Type:     schema.TypeSet,
				Computed: true,
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"path": {
							Type:     schema.TypeString,
							Optional: true,
						},
						"object_type": {
							Type:     schema.TypeString,
							Optional: true,
						},
					},
				},
				Set: PathListHash,
			},
		},
	}
}
