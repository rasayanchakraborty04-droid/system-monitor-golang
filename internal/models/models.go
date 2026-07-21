package models

// HealthResponse represents the response for the health check endpoint
type HealthResponse struct {
	Status string `json:"status"`
}

// SystemMetrics represents all system information we want to expose
type SystemMetrics struct {
	Hostname     string  `json:"hostname"`
	OS           string  `json:"os"`
	Architecture string  `json:"architecture"`
	CPUUsage     float64 `json:"cpu_usage"`
	MemoryUsage  float64 `json:"memory_usage"`
	DiskUsage    float64 `json:"disk_usage"`
	Uptime       uint64  `json:"uptime"`
	Timestamp    string  `json:"timestamp"`
}

// ProjectInfo represents information about the project
type ProjectInfo struct {
	Name        string `json:"name"`
	Version     string `json:"version"`
	Description string `json:"description"`
	Author      string `json:"author"`
}
