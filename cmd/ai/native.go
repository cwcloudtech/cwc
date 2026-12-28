//go:build !js

package ai

import (
	"cwc/cmd/ai/agent"
	"cwc/cmd/ai/mcp"
	"cwc/cmd/ai/web_agent"
)

func init() {
	AiCmd.AddCommand(agent.AgentCmd)
	AiCmd.AddCommand(mcp.McpCmd)
	AiCmd.AddCommand(web_agent.WebAgentCmd)
}
