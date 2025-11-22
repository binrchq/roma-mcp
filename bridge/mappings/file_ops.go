package mappings

// FileOpsTools - Tools for file operations (SCP)
var FileOpsTools = map[string]ToolMapping{
	"copy_file_to_resource": {
		Method:      "roma_scp_upload",
		ROMACommand: "scp",
		Description: `[File Operation] Upload a local file to a resource via SCP.

This operates on actual server files, not ROMA resource information.`,
		Parameters: []ParameterDef{
			{
				Name:        "local_path",
				Type:        "string",
				Description: "Local file path",
				Required:    true,
			},
			{
				Name:        "resource_type",
				Type:        "string",
				Description: "Resource type",
				Required:    true,
				Enum:        []string{"linux", "windows"},
			},
			{
				Name:        "identifier",
				Type:        "string",
				Description: "Resource identifier (hostname)",
				Required:    true,
			},
			{
				Name:        "remote_path",
				Type:        "string",
				Description: "Remote file path",
				Required:    true,
			},
		},
		ResponseFormat: "stdout",
	},

	"copy_file_from_resource": {
		Method:      "roma_scp_download",
		ROMACommand: "scp",
		Description: `[File Operation] Download a file from a resource to local via SCP.

This operates on actual server files, not ROMA resource information.`,
		Parameters: []ParameterDef{
			{
				Name:        "resource_type",
				Type:        "string",
				Description: "Resource type",
				Required:    true,
				Enum:        []string{"linux", "windows"},
			},
			{
				Name:        "identifier",
				Type:        "string",
				Description: "Resource identifier (hostname)",
				Required:    true,
			},
			{
				Name:        "remote_path",
				Type:        "string",
				Description: "Remote file path",
				Required:    true,
			},
			{
				Name:        "local_path",
				Type:        "string",
				Description: "Local file path",
				Required:    true,
			},
		},
		ResponseFormat: "stdout",
	},
}

