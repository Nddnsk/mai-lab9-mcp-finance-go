package finance

import _ "embed"

// ToolDefinitions is the Cloud.ru tool catalog used to construct MCP schemas.
//
//go:embed mcp_tools.json
var ToolDefinitions []byte
