package mappings

import "fmt"

// SystemTools - Convenience tools for common system operations
// These are wrappers around execute_command for common tasks
var SystemTools = map[string]ToolMapping{
	"get_disk_usage": {
		Method:      "roma_ln",
		ROMACommand: "ln",
		Description: `[Actual Data Query] Get disk usage information.

Executes "df -h" on the actual server to get real disk usage data.`,
		Parameters: []ParameterDef{
			{
				Name:        "resource_type",
				Type:        "string",
				Description: "Resource type",
				Required:    true,
			},
			{
				Name:        "identifier",
				Type:        "string",
				Description: "Resource identifier",
				Required:    true,
			},
		},
		Transform: func(args map[string]interface{}) map[string]interface{} {
			return map[string]interface{}{
				"resource_type": args["resource_type"],
				"identifier":    args["identifier"],
				"command":       "df -h",
			}
		},
		ResponseFormat: "stdout",
	},

	"get_process_list": {
		Method:      "roma_ln",
		ROMACommand: "ln",
		Description: `[Actual Data Query] Get process list.

Executes "ps aux" on the actual server to get real process data.`,
		Parameters: []ParameterDef{
			{
				Name:        "resource_type",
				Type:        "string",
				Description: "Resource type",
				Required:    true,
			},
			{
				Name:        "identifier",
				Type:        "string",
				Description: "Resource identifier",
				Required:    true,
			},
			{
				Name:        "filter",
				Type:        "string",
				Description: "Process name filter (optional)",
				Required:    false,
			},
		},
		Transform: func(args map[string]interface{}) map[string]interface{} {
			command := "ps aux"
			if filter, ok := args["filter"].(string); ok && filter != "" {
				command = fmt.Sprintf("ps aux | grep %s", filter)
			}
			return map[string]interface{}{
				"resource_type": args["resource_type"],
				"identifier":    args["identifier"],
				"command":       command,
			}
		},
		ResponseFormat: "stdout",
	},

	"get_memory_usage": {
		Method:      "roma_ln",
		ROMACommand: "ln",
		Description: `[Actual Data Query] Get memory usage information.

Executes "free -h" on the actual server to get real memory usage data.`,
		Parameters: []ParameterDef{
			{
				Name:        "resource_type",
				Type:        "string",
				Description: "Resource type",
				Required:    true,
			},
			{
				Name:        "identifier",
				Type:        "string",
				Description: "Resource identifier",
				Required:    true,
			},
		},
		Transform: func(args map[string]interface{}) map[string]interface{} {
			return map[string]interface{}{
				"resource_type": args["resource_type"],
				"identifier":    args["identifier"],
				"command":       "free -h",
			}
		},
		ResponseFormat: "stdout",
	},

	"get_cpu_info": {
		Method:      "roma_ln",
		ROMACommand: "ln",
		Description: `[Actual Data Query] Get CPU information.

Executes "lscpu" on the actual server to get real CPU data.`,
		Parameters: []ParameterDef{
			{
				Name:        "resource_type",
				Type:        "string",
				Description: "Resource type",
				Required:    true,
			},
			{
				Name:        "identifier",
				Type:        "string",
				Description: "Resource identifier",
				Required:    true,
			},
		},
		Transform: func(args map[string]interface{}) map[string]interface{} {
			return map[string]interface{}{
				"resource_type": args["resource_type"],
				"identifier":    args["identifier"],
				"command":       "lscpu",
			}
		},
		ResponseFormat: "stdout",
	},

	"get_network_info": {
		Method:      "roma_ln",
		ROMACommand: "ln",
		Description: `[Actual Data Query] Get network information.

Executes "ip addr show" on the actual server to get real network data.`,
		Parameters: []ParameterDef{
			{
				Name:        "resource_type",
				Type:        "string",
				Description: "Resource type",
				Required:    true,
			},
			{
				Name:        "identifier",
				Type:        "string",
				Description: "Resource identifier",
				Required:    true,
			},
		},
		Transform: func(args map[string]interface{}) map[string]interface{} {
			return map[string]interface{}{
				"resource_type": args["resource_type"],
				"identifier":    args["identifier"],
				"command":       "ip addr show",
			}
		},
		ResponseFormat: "stdout",
	},

	"get_uptime": {
		Method:      "roma_ln",
		ROMACommand: "ln",
		Description: `[Actual Data Query] Get system uptime and load.

Executes "uptime" on the actual server to get real system uptime data.`,
		Parameters: []ParameterDef{
			{
				Name:        "resource_type",
				Type:        "string",
				Description: "Resource type",
				Required:    true,
			},
			{
				Name:        "identifier",
				Type:        "string",
				Description: "Resource identifier",
				Required:    true,
			},
		},
		Transform: func(args map[string]interface{}) map[string]interface{} {
			return map[string]interface{}{
				"resource_type": args["resource_type"],
				"identifier":    args["identifier"],
				"command":       "uptime",
			}
		},
		ResponseFormat: "stdout",
	},

	"get_system_info": {
		Method:      "roma_ln",
		ROMACommand: "ln",
		Description: `[Actual Data Query] Get detailed system information (OS version, kernel, etc.).

Executes "uname -a && cat /etc/os-release" on the actual server to get real system info data.`,
		Parameters: []ParameterDef{
			{
				Name:        "resource_type",
				Type:        "string",
				Description: "Resource type",
				Required:    true,
			},
			{
				Name:        "identifier",
				Type:        "string",
				Description: "Resource identifier",
				Required:    true,
			},
		},
		Transform: func(args map[string]interface{}) map[string]interface{} {
			return map[string]interface{}{
				"resource_type": args["resource_type"],
				"identifier":    args["identifier"],
				"command":       "uname -a && cat /etc/os-release",
			}
		},
		ResponseFormat: "stdout",
	},
}

