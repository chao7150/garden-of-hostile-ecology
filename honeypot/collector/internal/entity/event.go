package entity

import "time"

type ConnectionEvent struct {
	ID         string            `json:"id"`
	Timestamp  time.Time         `json:"timestamp"`
	SourceIP   string            `json:"source_ip"`
	SourcePort int               `json:"source_port"`
	Protocol   string            `json:"protocol"`
	Payload    []byte            `json:"payload"`
	Metadata   map[string]string `json:"metadata"`
}
