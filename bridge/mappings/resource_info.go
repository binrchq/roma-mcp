package mappings

// ResourceInfoTools - Tools for querying ROMA resource management information
// These tools query the ROMA jump server's resource registry, NOT actual server/database data
var ResourceInfoTools = map[string]ToolMapping{
	"list_resources": {
		Method:      "roma_ls",
		ROMACommand: "ls",
		Description: `[ROMA Resource Info] List all resources of a specific type registered in ROMA jump server.

⚠️ IMPORTANT: This queries ROMA's resource registry, NOT actual server/database data!

Use cases:
- User asks "what resources are available", "list resources", "show database resources" → Use this tool
- User asks "what's in the database", "query data" → Use execute_database_query (actual data)

Returns:
- Resource hostnames, IP addresses, ports, usernames, etc.
- Resource metadata (description, creation time)
- Resource connection status

Examples:
- "list database resources" → resource_type="database"
- "show all Linux servers" → resource_type="linux"
- "what routers are available" → resource_type="router"

Note: Returns ROMA registry information, not actual server/database data.`,
		Parameters: []ParameterDef{
			{
				Name:        "resource_type",
				Type:        "string",
				Description: "Resource type: linux, windows, docker, database, router, switch",
				Required:    true,
				Enum:        []string{"linux", "windows", "docker", "database", "router", "switch"},
			},
			{
				Name:        "detailed",
				Type:        "boolean",
				Description: "Show detailed information (uses ls -l)",
				Required:    false,
			},
		},
		Transform: func(args map[string]interface{}) map[string]interface{} {
			return args
		},
		ResponseFormat: "stdout",
	},

	"get_resource_info": {
		Method:      "roma_ls",
		ROMACommand: "ls",
		Description: `[ROMA Resource Info] Get detailed information about a specific resource.

⚠️ IMPORTANT: This queries ROMA's resource configuration, NOT actual server/database data!

Use cases:
- User asks "resource configuration", "connection info" → Use this tool
- User asks "what's in the database" → Use execute_database_query (actual data)

Returns:
- Complete resource configuration (IP, port, username, password, etc.)
- Connection information
- Resource metadata

Examples:
- "links-mysql configuration" → resource_type="database", identifier="links-mysql"
- "server1 connection info" → resource_type="linux", identifier="server1"

Note: Returns ROMA resource configuration, not actual server/database data.`,
		Parameters: []ParameterDef{
			{
				Name:        "resource_type",
				Type:        "string",
				Description: "Resource type: linux, windows, docker, database, router, switch",
				Required:    true,
				Enum:        []string{"linux", "windows", "docker", "database", "router", "switch"},
			},
			{
				Name:        "identifier",
				Type:        "string",
				Description: "Resource identifier (hostname, ID, or name)",
				Required:    true,
			},
		},
		Transform: func(args map[string]interface{}) map[string]interface{} {
			return map[string]interface{}{
				"resource_type": args["resource_type"],
				"detailed":      true,
				"identifier":    args["identifier"],
			}
		},
		ResponseFormat: "stdout",
	},

	"get_current_user": {
		Method:      "roma_whoami",
		ROMACommand: "whoami",
		Description: `[ROMA Resource Info] Get current ROMA user information and role permissions.

This queries ROMA jump server user information, including:
- Username, nickname, email
- User roles and permissions
- Public key information

Note: This is ROMA system user info, not actual server user info.`,
		Parameters:     []ParameterDef{},
		ResponseFormat: "stdout",
	},

	"get_command_history": {
		Method:      "roma_command",
		ROMACommand: "history",
		Description: `[ROMA Resource Info] Get ROMA command history.

This queries command history executed on ROMA jump server, not actual server command history.`,
		Parameters: []ParameterDef{},
		Transform: func(args map[string]interface{}) map[string]interface{} {
			return map[string]interface{}{
				"command": "history",
			}
		},
		ResponseFormat: "stdout",
	},
}
