package scheduler

import (
	"context"

	"github.com/ComputerSocietyVITC/judge2147483647.git/internal/orchestrator/swarm"
	"github.com/ComputerSocietyVITC/judge2147483647.git/pkg/store"
)

type Dispatcher struct {
	store       store.RedisStore
	swarmClient *swarm.Client
}

// Start runs the polling loop.
func (d *Dispatcher) Start(ctx context.Context) {
	// TODO: Loop: BRPOP queue:pending -> swarmClient.CreateTask
}
