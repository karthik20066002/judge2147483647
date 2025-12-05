package swarm

import "context"

type Client struct {
	// TODO: Add docker client
}

// CreateTask spawns a service with runsc runtime.
func (c *Client) CreateTask(ctx context.Context, jobID string, image string) error {
	// TODO: Docker Service Create with Env: JOB_ID
	return nil
}
