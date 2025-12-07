package executor

import (
	"context"

	"github.com/ComputerSocietyVITC/judge2147483647.git/pkg/types"
)

// Run executes the user code as a child process.
func Run(ctx context.Context, cmd []string, limits types.ResourceLimits) (*types.ExecutionResult, error) {
	// TODO: os.StartProcess, capture pipes, wait
	return &types.ExecutionResult{}, nil
}
