package mappings

import "strings"

// DataQueryTools - Tools for querying actual server/database data
// These tools execute commands/queries on actual resources, NOT ROMA resource info
var DataQueryTools = map[string]ToolMapping{
	"execute_database_query": {
		Method:      "roma_ln",
		ROMACommand: "ln",
		Description: `[Actual Data Query] Execute SQL query on a database resource to get actual database data.

⚠️ IMPORTANT: This queries actual database data, NOT ROMA resource information!

Use cases:
- User asks "what's in the database", "show databases", "query table data" → Use this tool
- User asks "what database resources are available" → Use list_resources (ROMA resource info)

Supported SQL queries:
- Show databases: SHOW databases;
- Show tables: SHOW tables;
- Show table structure: DESCRIBE table_name; or SHOW CREATE TABLE table_name;
- Query data: SELECT * FROM table_name LIMIT 10;
- Any SQL statement (supports multiple statements separated by semicolons)

Examples:
- "links-mysql what databases" → resource_type="database", identifier="links-mysql", query="SHOW databases;"
- "query users table" → resource_type="database", identifier="links-mysql", query="SELECT * FROM users LIMIT 10;"
- "show table structure" → resource_type="database", identifier="links-mysql", query="DESCRIBE users;"

Note: identifier must be a registered database resource name in ROMA (e.g., links-mysql).`,
		Parameters: []ParameterDef{
			{
				Name:        "resource_type",
				Type:        "string",
				Description: "Resource type, must be 'database'",
				Required:    true,
				Enum:        []string{"database"},
			},
			{
				Name:        "identifier",
				Type:        "string",
				Description: "Database resource identifier (hostname, ID, or name)",
				Required:    true,
			},
			{
				Name:        "query",
				Type:        "string",
				Description: "SQL query statement. Can contain multiple statements separated by semicolons",
				Required:    true,
			},
		},
		Transform: func(args map[string]interface{}) map[string]interface{} {
			return map[string]interface{}{
				"resource_type": args["resource_type"],
				"identifier":    args["identifier"],
				"command":       args["query"],
			}
		},
		ResponseFormat: "stdout",
	},

	"execute_command": {
		Method:      "roma_ln",
		ROMACommand: "ln",
		Description: `[Actual Data Query] Execute arbitrary shell command on a resource to get actual server/database data.

⚠️ IMPORTANT: This queries actual server/database data, NOT ROMA resource information!

Use cases:
- User asks "what's on the server", "execute command", "check logs" → Use this tool
- User asks "what resources are available" → Use list_resources (ROMA resource info)

This is the most flexible tool, can execute any Linux/Unix command.

Examples:
- Check system logs: "journalctl -p err -b" or "dmesg | grep -i error"
- Check disk errors: "dmesg | grep -i 'disk\|sda\|sdb'" or "smartctl -a /dev/sda"
- View system logs: "journalctl -n 100" or "tail -n 100 /var/log/messages"
- Check disk space: "df -h"
- Check memory: "free -h"
- Check processes: "ps aux | grep nginx"
- Combine commands: "dmesg | grep -i error && journalctl -p err -b | tail -20"

Note: Commands are executed via shell, supports pipes, redirections, etc.`,
		Parameters: []ParameterDef{
			{
				Name:        "resource_type",
				Type:        "string",
				Description: "Resource type",
				Required:    true,
				Enum:        []string{"linux", "windows", "docker", "database", "router", "switch"},
			},
			{
				Name:        "identifier",
				Type:        "string",
				Description: "Resource identifier (hostname, ID, or name)",
				Required:    true,
			},
			{
				Name: "command",
				Type: "string",
				Description: `Shell command to execute. Can be any command, supports pipes, redirections, etc.

Examples:
- "journalctl -p err -b" - View system error logs
- "dmesg | grep -i error" - View kernel errors
- "df -h && free -h" - Check disk and memory
- "ps aux | grep nginx" - Find nginx process
- "cat /var/log/syslog | grep -i error | tail -50" - View recent error logs`,
				Required: true,
			},
		},
		ResponseFormat: "stdout",
	},

	"execute_commands": {
		Method:      "roma_ln",
		ROMACommand: "ln",
		Description: `[Actual Data Query] Execute one or more commands on a resource to get actual server/database data.

This tool automatically combines multiple commands to complete tasks.

Use cases:
- User says "check system log errors and disk errors" → Execute "journalctl -p err -b && dmesg | grep -i 'disk\|error'"
- User says "check system status" → Execute "uptime && free -h && df -h"
- User says "check if service is running" → Execute "systemctl status nginx && ps aux | grep nginx"

This tool automatically joins commands with && or uses pipes as needed.`,
		Parameters: []ParameterDef{
			{
				Name:        "resource_type",
				Type:        "string",
				Description: "Resource type",
				Required:    true,
				Enum:        []string{"linux", "windows", "docker", "database", "router", "switch"},
			},
			{
				Name:        "identifier",
				Type:        "string",
				Description: "Resource identifier (hostname, ID, or name)",
				Required:    true,
			},
			{
				Name:        "commands",
				Type:        "array",
				Description: "List of commands to execute. Will be automatically joined with &&",
				Required:    true,
			},
		},
		Transform: func(args map[string]interface{}) map[string]interface{} {
			commands, ok := args["commands"].([]interface{})
			if !ok {
				if cmd, ok := args["commands"].(string); ok {
					return map[string]interface{}{
						"resource_type": args["resource_type"],
						"identifier":    args["identifier"],
						"command":       cmd,
					}
				}
			}

			cmdStrs := make([]string, 0, len(commands))
			for _, cmd := range commands {
				if cmdStr, ok := cmd.(string); ok {
					cmdStrs = append(cmdStrs, cmdStr)
				}
			}

			combinedCmd := strings.Join(cmdStrs, " && ")
			return map[string]interface{}{
				"resource_type": args["resource_type"],
				"identifier":    args["identifier"],
				"command":       combinedCmd,
			}
		},
		ResponseFormat: "stdout",
	},
}

