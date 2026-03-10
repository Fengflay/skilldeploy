package provider

import (
	"context"
	"fmt"
)

// AgentProvider manages agent-based deployments.
type AgentProvider struct {
	// TODO: WebSocket connection manager
}

func NewAgentProvider() *AgentProvider {
	return &AgentProvider{}
}

// PushSkills sends skill installation commands to a connected agent.
func (p *AgentProvider) PushSkills(ctx context.Context, agentID string, skills []SkillPayload) (*DeployResult, error) {
	// TODO: Send install command via WebSocket
	return nil, fmt.Errorf("not implemented")
}

// GetAgentStatus returns the current status of a connected agent.
func (p *AgentProvider) GetAgentStatus(ctx context.Context, agentID string) (*AgentStatus, error) {
	// TODO: Query agent status
	return nil, fmt.Errorf("not implemented")
}
