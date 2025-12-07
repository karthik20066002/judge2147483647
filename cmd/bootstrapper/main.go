package main

import (
	"log"
	"os"
)

func main() {
	log.Println("Starting Bootstrapper (PID 1)...")

	jobID := os.Getenv("JOB_ID")
	if jobID == "" {
		log.Fatal("JOB_ID env var missing")
	}

	// 1. Connect to Redis
	// _ := store.NewClient(os.Getenv("REDIS_ADDR"))

	// 2. Fetch Code
	// 3. executor.Run()
	// 4. Report results
}
