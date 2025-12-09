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

// NewClient initializes the Docker client using environment configuration.
func NewClient() (*Client, error) {
	cli, err := client.NewClientWithOpts(client.FromEnv, client.WithAPIVersionNegotiation())
	if err != nil {
		return nil, err
	}
	return &Client{dockerCli: cli}, nil
}

// Close releases the Docker client resources safely.
func (c *Client) Close() error {
	if c == nil || c.dockerCli == nil {
		return nil
	}
	return c.dockerCli.Close()
}

// CreateTask provisions a one-shot Swarm service for executing a user job.
// Returns the Swarm Service ID.
func (c *Client) CreateTask(ctx context.Context, jobID string, image string, cpuLimitNano int64, memLimitBytes int64) (string, error) {

	user := "1001" // non-root user inside runner

	env := []string{
		fmt.Sprintf("JOB_ID=%s", jobID),
		"REDIS_ADDR=redis:6379",
	}

	taskSpec := swarm.TaskSpec{
		ContainerSpec: &swarm.ContainerSpec{
			Image:    image,
			User:     user,
			ReadOnly: true,
			Env:      env,
			Mounts: []mount.Mount{
				{
					Type:   mount.TypeTmpfs,
					Target: "/tmp", // Only writable directory inside the sandbox
					// Limit tmpfs to 25% of the total container memory.
					// This prevents /tmp usage from starving the application runtime.
					TmpfsOptions: &mount.TmpfsOptions{
						SizeBytes: memLimitBytes / 4,
					},
				},
			},
		},

		Resources: &swarm.ResourceRequirements{
			Limits: &swarm.Limit{
				NanoCPUs:    cpuLimitNano,
				MemoryBytes: memLimitBytes,
			},
		},

		RestartPolicy: &swarm.RestartPolicy{
			Condition: swarm.RestartPolicyConditionNone,
		},

		Networks: []swarm.NetworkAttachmentConfig{
			{Target: "restricted_overlay"},
		},
	}

	spec := swarm.ServiceSpec{
		Annotations: swarm.Annotations{
			Name: fmt.Sprintf("job-%s", jobID),
		},
		TaskTemplate: taskSpec,
		Mode: swarm.ServiceMode{
			Replicated: &swarm.ReplicatedService{
				Replicas: uint64Ptr(1),
			},
		},
	}

	resp, err := c.dockerCli.ServiceCreate(ctx, spec, types.ServiceCreateOptions{})
	if err != nil {
		return "", fmt.Errorf("creating swarm service: %w", err)
	}

	return resp.ID, nil
}

func uint64Ptr(i uint64) *uint64 {
	return &i
}