package executor

// ApplyLimits enforces soft limits via setrlimit.
func ApplyLimits(memMB int, cpuCores float64) error {
	// TODO: syscall.Setrlimit for RLIMIT_AS, RLIMIT_CPU, etc.
	return nil
}
