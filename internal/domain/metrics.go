package domain

import "time"

type Metrics struct {
	Timestamp           time.Time  `json:"timestamp"`
	CurrentConnections  int32      `json:"current_connections"`
	ResidentMemoryMB      int32      `json:"resident_memory_mb"`
}