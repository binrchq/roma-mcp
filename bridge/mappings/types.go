package mappings

// ToolMapping maps MCP tools to ROMA commands
type ToolMapping struct {
	// ROMA information
	Method      string // "roma_command", "roma_ln", etc.
	ROMACommand string // ROMA command (ls, ln, whoami, etc.)

	// Tool description
	Description string
	Parameters  []ParameterDef

	// Parameter transformation function (optional)
	// Transforms MCP parameters to ROMA command parameters
	Transform func(args map[string]interface{}) map[string]interface{}

	// Response format (optional)
	ResponseFormat string // "stdout", "json", etc.
}

// ParameterDef defines a tool parameter
type ParameterDef struct {
	Name        string
	Type        string // "string", "number", "boolean", "object", "array"
	Description string
	Required    bool
	Enum        []string // Enum values (optional)
}

