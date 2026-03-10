package api

import (
	"encoding/json"
	"net/http"

	"github.com/gorilla/mux"
)

type HealthResponse struct {
	Status  string `json:"status"`
	Version string `json:"version"`
}

func HealthCheck(w http.ResponseWriter, r *http.Request) {
	json.NewEncoder(w).Encode(HealthResponse{
		Status:  "ok",
		Version: "0.1.0",
	})
}

// --- Deploy Handlers (stubs) ---

func DeploySSH(w http.ResponseWriter, r *http.Request) {
	// TODO: Implement SSH deployment
	http.Error(w, "not implemented", http.StatusNotImplemented)
}

func DeployDocker(w http.ResponseWriter, r *http.Request) {
	// TODO: Implement Docker config generation
	http.Error(w, "not implemented", http.StatusNotImplemented)
}

func DeployAgentPush(w http.ResponseWriter, r *http.Request) {
	// TODO: Implement agent push deployment
	http.Error(w, "not implemented", http.StatusNotImplemented)
}

func GetDeployment(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	_ = vars["id"]
	// TODO: Get deployment status
	http.Error(w, "not implemented", http.StatusNotImplemented)
}

func StreamDeployLogs(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	_ = vars["id"]
	// TODO: SSE log streaming
	http.Error(w, "not implemented", http.StatusNotImplemented)
}

// --- Agent Handlers (stubs) ---

func VerifyAgent(w http.ResponseWriter, r *http.Request) {
	// TODO: Verify agent connection
	http.Error(w, "not implemented", http.StatusNotImplemented)
}

func GetAgentStatus(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	_ = vars["id"]
	// TODO: Get agent status
	http.Error(w, "not implemented", http.StatusNotImplemented)
}

// --- WebSocket Handlers (stubs) ---

func HandleAgentWS(w http.ResponseWriter, r *http.Request) {
	// TODO: WebSocket handler for agent connections
	http.Error(w, "not implemented", http.StatusNotImplemented)
}

func HandleDeployWS(w http.ResponseWriter, r *http.Request) {
	// TODO: WebSocket handler for real-time deploy logs
	http.Error(w, "not implemented", http.StatusNotImplemented)
}
