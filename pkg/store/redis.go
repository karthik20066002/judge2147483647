package store

import (
	"context"

	"github.com/ComputerSocietyVITC/judge2147483647.git/pkg/types"
)

// RedisStore defines the interface for state management.
type RedisStore interface {
	EnqueueJob(ctx context.Context, jobID string) error
	SaveJob(ctx context.Context, job *types.Job) error
	GetJob(ctx context.Context, jobID string) (*types.Job, error)
	MarkJobComplete(ctx context.Context, result *types.ExecutionResult) error
}

type Client struct {
	// TODO: Add redis.Client
}

func NewClient(addr string) *Client {
	return &Client{}
}
