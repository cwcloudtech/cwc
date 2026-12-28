package ai

import "cwc/utils"

func init() {
	AiCmd.AddCommand(utils.UnavailableCmd("agent", "Send a prompt to an AI agent backed by MCP server tools", "it needs a MCP server on your computer"))
	AiCmd.AddCommand(utils.UnavailableCmd("mcp", "Start the cwc MCP server", "it listens on a port of your computer"))
	AiCmd.AddCommand(utils.UnavailableCmd("web-agent", "Start AI agent HTTP API", "it listens on a port of your computer"))
}
