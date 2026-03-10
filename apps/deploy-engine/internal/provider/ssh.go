package provider

import (
	"context"
	"fmt"
)

// SSHConfig holds SSH connection parameters.
type SSHConfig struct {
	Host       string `json:"host"`
	Port       int    `json:"port"`
	Username   string `json:"username"`
	AuthType   string `json:"auth_type"` // "password" | "key"
	Password   string `json:"password,omitempty"`
	PrivateKey string `json:"private_key,omitempty"`
}

// SSHProvider handles SSH-based deployments.
type SSHProvider struct{}

func NewSSHProvider() *SSHProvider {
	return &SSHProvider{}
}

// Deploy connects to a remote machine via SSH and installs skills.
func (p *SSHProvider) Deploy(ctx context.Context, config SSHConfig, skills []SkillPayload) (*DeployResult, error) {
	// TODO: Implementation
	// 1. Establish SSH connection
	// 2. Pre-flight checks (OS, Node.js, disk space)
	// 3. Install Claude Code if not present
	// 4. Install selected skills
	// 5. Verify installation
	return nil, fmt.Errorf("not implemented")
}

// PreflightCheck verifies the target machine is ready for deployment.
func (p *SSHProvider) PreflightCheck(ctx context.Context, config SSHConfig) (*PreflightResult, error) {
	// TODO: Check OS, Node.js version, disk space, etc.
	return nil, fmt.Errorf("not implemented")
}
