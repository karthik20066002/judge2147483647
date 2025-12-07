package store

import "fmt"

// Key generation helpers to ensure consistency between Orchestrator and Bootstrapper.

func GetJobKey(uuid string) string {
	return fmt.Sprintf("job:%s", uuid)
}

func GetPendingQueue() string {
	return "queue:pending"
}

func GetProcessingQueue() string {
	return "queue:processing" // Used for crash recovery 
}
