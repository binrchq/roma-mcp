package mappings

// GetAllTools combines all tool mappings into a single map
func GetAllTools() map[string]ToolMapping {
	allTools := make(map[string]ToolMapping)

	// Add resource info tools
	for k, v := range ResourceInfoTools {
		allTools[k] = v
	}

	// Add data query tools
	for k, v := range DataQueryTools {
		allTools[k] = v
	}

	// Add file operation tools
	for k, v := range FileOpsTools {
		allTools[k] = v
	}

	// Add system tools
	for k, v := range SystemTools {
		allTools[k] = v
	}

	return allTools
}
