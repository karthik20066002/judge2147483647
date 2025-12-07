package types

// Job represents the payload submitted by the client.
type Job struct {
	ID         string                 `json:"id"`
	Code       string                 `json:"code"`
	Language   string                 `json:"language"`
	Stdin      []string               `json:"stdin"`
	Limits     ResourceLimits         `json:"limits"`
	WebhookURL string                 `json:"webhook_url"`
}

type ResourceLimits struct {
	MemoryMB int     `json:"memory"`
	CPUCores float64 `json:"cpu"`
	Timeout  int     `json:"timeout"` // in ms
}

type ExecutionResult struct {
	JobID   string   `json:"id"`
	Status  string   `json:"status"`
	Stdout  []string `json:"stdout"`
	Stderr  string   `json:"stderr"`
	Metrics Metrics  `json:"metrics"`
}

type Metrics struct {
	ExecTimeMs int64 `json:"exec_time_ms"`
	MemPeakKB  int64 `json:"mem_peak_kb"`
}
