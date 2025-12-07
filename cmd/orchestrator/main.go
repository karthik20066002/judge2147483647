package main

import (
	"log"

	"github.com/ComputerSocietyVITC/judge2147483647.git/internal/orchestrator/api"
	"github.com/ComputerSocietyVITC/judge2147483647.git/pkg/store"
)

func main() {
	log.Println("Starting Orchestrator...")
	
	// 1. Init Redis
	redisStore := store.NewClient("localhost:6379")

	// 2. Start API Server
	server := api.NewServer(redisStore)
	if err := server.Start("8080"); err != nil {
		log.Fatalf("Server failed: %v", err)
	}
}
