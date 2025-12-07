package swarm

import (
	"context"
	"fmt"

	"github.com/docker/docker/api/types"
	"github.com/docker/docker/api/types/mount"
	"github.com/docker/docker/api/types/swarm"
	"github.com/docker/docker/client"
)

type Client struct {
	dockerCli *client.Client
}

// NewClient initializes the Docker client
func NewClient() (*Client, error) {
	cli, err := client.NewClientWithOpts(client.FromEnv, client.WithAPIVersionNegotiation())
	if err != nil {
		return nil, err
	}
	return &Client{dockerCli: cli}, nil
}

// CreateTask spawns a service with runsc runtime and security constraints.
func (c *Client) CreateTask(ctx context.Context, jobID string, image string, cpuLimitNano int64, memLimitBytes int64) error {

	// Security Constraints
	user := "1001" // Unprivileged execution user

	// Prepare Environment Variables
	env := []string{
		fmt.Sprintf("JOB_ID=%s", jobID),
		"REDIS_ADDR=redis:6379",
	}

	// Task Template with Security Constraints
	taskTemplate := swarm.TaskTemplate{
		ContainerSpec: &swarm.ContainerSpec{
			Image:    image,
			User:     user,
			ReadOnly: true, // Read-only root filesystem (enforced by Swarm)
			Env:      env,
			Mounts: []mount.Mount{
				{
					Type:   mount.TypeTmpfs,
					Target: "/tmp", // Only writable directory inside the sandbox
				},
			},
			// NOTE: gVisor runtime itself is enforced at the daemon level
			// via "default-runtime": "runsc" in daemon.json.
		},

		Resources: &swarm.ResourceRequirements{
			Limits: &swarm.Limit{
				NanoCPUs:    cpuLimitNano,
				MemoryBytes: memLimitBytes,
			},
		},

		// Ensure EXACTLY one execution. No retries.
		RestartPolicy: &swarm.RestartPolicy{
			Condition: swarm.RestartPolicyConditionNone,
		},

		Networks: []swarm.NetworkAttachmentConfig{
			{
				Target: "restricted_overlay", 
				// IMPORTANT:
				// This network MUST be created manually on the Swarm manager:
				//   docker network create --driver overlay --attachable restricted_overlay
			},
		},
	}

	spec := swarm.ServiceSpec{
		Annotations: swarm.Annotations{
			Name: fmt.Sprintf("job-%s", jobID),
		},
		TaskTemplate: taskTemplate,

		// One-off execution means exactly 1 replica
		Mode: swarm.ServiceMode{
			Replicated: &swarm.ReplicatedService{
				Replicas: uint64Ptr(1),
			},
		},
	}

	_, err := c.dockerCli.ServiceCreate(ctx, spec, types.ServiceCreateOptions{})
	return err
}

// Helper to pass uint64 pointer
func uint64Ptr(i uint64) *uint64 {
	return &i
}
