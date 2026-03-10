package main

import (
	"fmt"
	"log"
	"net/http"
	"os"

	"github.com/gorilla/mux"
	"github.com/rs/cors"
	"github.com/skilldeploy/deploy-engine/internal/api"
)

func main() {
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	r := mux.NewRouter()

	// Health check
	r.HandleFunc("/api/v1/health", api.HealthCheck).Methods("GET")

	// Deploy endpoints
	r.HandleFunc("/api/v1/deploy/ssh", api.DeploySSH).Methods("POST")
	r.HandleFunc("/api/v1/deploy/docker", api.DeployDocker).Methods("POST")
	r.HandleFunc("/api/v1/deploy/agent-push", api.DeployAgentPush).Methods("POST")
	r.HandleFunc("/api/v1/deploy/{id}", api.GetDeployment).Methods("GET")
	r.HandleFunc("/api/v1/deploy/{id}/logs", api.StreamDeployLogs).Methods("GET")

	// Agent endpoints
	r.HandleFunc("/api/v1/agents/verify", api.VerifyAgent).Methods("POST")
	r.HandleFunc("/api/v1/agents/{id}/status", api.GetAgentStatus).Methods("GET")

	// WebSocket endpoints
	r.HandleFunc("/ws/agent", api.HandleAgentWS)
	r.HandleFunc("/ws/deploy/{id}", api.HandleDeployWS)

	handler := cors.New(cors.Options{
		AllowedOrigins:   []string{"http://localhost:3000"},
		AllowedMethods:   []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowedHeaders:   []string{"*"},
		AllowCredentials: true,
	}).Handler(r)

	addr := fmt.Sprintf(":%s", port)
	log.Printf("Deploy engine starting on %s", addr)
	log.Fatal(http.ListenAndServe(addr, handler))
}
