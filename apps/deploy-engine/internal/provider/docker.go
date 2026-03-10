package provider

import (
	"context"
	"fmt"
)

// DockerConfig holds Docker generation parameters.
type DockerConfig struct {
	BaseImage string `json:"base_image"`
	Registry  string `json:"registry,omitempty"`
	Tag       string `json:"tag,omitempty"`
}

// DockerProvider handles Docker-based deployments.
type DockerProvider struct{}

func NewDockerProvider() *DockerProvider {
	return &DockerProvider{}
}

// GenerateDockerfile creates a Dockerfile with the selected skills baked in.
func (p *DockerProvider) GenerateDockerfile(ctx context.Context, skills []SkillPayload) (string, error) {
	// TODO: Generate Dockerfile content
	return "", fmt.Errorf("not implemented")
}

// GenerateCompose creates a docker-compose.yml with the full stack.
func (p *DockerProvider) GenerateCompose(ctx context.Context, config DockerConfig, skills []SkillPayload) (string, error) {
	// TODO: Generate docker-compose.yml content
	return "", fmt.Errorf("not implemented")
}
