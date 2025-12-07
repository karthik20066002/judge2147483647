package reaper

import (
	"context"

	"github.com/ComputerSocietyVITC/judge2147483647.git/pkg/store"
)

// Reaper mitigates 'Zombie Jobs' by checking queue:processing.
type Reaper struct {
	store store.RedisStore
}

func (r *Reaper) Run(ctx context.Context) {
	// TODO: Scan processing queue, check timeout, verify Swarm task exists
}
