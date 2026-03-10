package provider

// SkillPayload represents a skill to be deployed.
type SkillPayload struct {
	Name      string `json:"name"`
	Version   string `json:"version"`
	ContentMD string `json:"content_md"`
}

// DeployResult holds the result of a deployment operation.
type DeployResult struct {
	Success      bool   `json:"success"`
	Message      string `json:"message"`
	SkillsCount  int    `json:"skills_count"`
	ErrorMessage string `json:"error_message,omitempty"`
}

// PreflightResult holds pre-deployment check results.
type PreflightResult struct {
	Ready        bool     `json:"ready"`
	OS           string   `json:"os"`
	Arch         string   `json:"arch"`
	NodeVersion  string   `json:"node_version"`
	HasClaude    bool     `json:"has_claude"`
	DiskFreeGB   float64  `json:"disk_free_gb"`
	Issues       []string `json:"issues,omitempty"`
}

// AgentStatus represents a connected agent's current state.
type AgentStatus struct {
	AgentID         string        `json:"agent_id"`
	Connected       bool          `json:"connected"`
	Hostname        string        `json:"hostname"`
	Platform        string        `json:"platform"`
	InstalledSkills []SkillInfo   `json:"installed_skills"`
	LastHeartbeat   string        `json:"last_heartbeat"`
}

// SkillInfo represents an installed skill's basic info.
type SkillInfo struct {
	Name    string `json:"name"`
	Version string `json:"version"`
}
