package main

import (
	"flag"
	"fmt"
	"log"
	"os"
	"os/signal"
	"syscall"
)

var (
	version   = "0.1.0"
	serverURL string
	token     string
)

func main() {
	flag.StringVar(&serverURL, "server", "", "SkillDeploy server URL (e.g., wss://app.skilldeploy.com/ws/agent)")
	flag.StringVar(&token, "token", "", "Agent registration token")
	versionFlag := flag.Bool("version", false, "Print version and exit")
	flag.Parse()

	if *versionFlag {
		fmt.Printf("skilldeploy-agent v%s\n", version)
		os.Exit(0)
	}

	if serverURL == "" {
		serverURL = os.Getenv("SKILLDEPLOY_SERVER")
	}
	if token == "" {
		token = os.Getenv("SKILLDEPLOY_TOKEN")
	}

	if serverURL == "" || token == "" {
		log.Fatal("--server and --token are required (or set SKILLDEPLOY_SERVER and SKILLDEPLOY_TOKEN)")
	}

	log.Printf("SkillDeploy Agent v%s starting...", version)
	log.Printf("Connecting to %s", serverURL)

	// TODO: Initialize agent
	// 1. Connect WebSocket to server
	// 2. Authenticate with token
	// 3. Start heartbeat loop
	// 4. Listen for commands
	// 5. Execute skill install/uninstall/update

	// Wait for shutdown signal
	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)
	<-sigCh

	log.Println("Agent shutting down...")
}
