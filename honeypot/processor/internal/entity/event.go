package entity

import "time"

// Collector側のentityと構造を合わせる
type ConnectionEvent struct {
	Timestamp   time.Time `json:"timestamp"`
	Protocol    string    `json:"protocol"`
	SourceIP    string    `json:"source_ip"`
	SourcePort  int       `json:"source_port"`
	Payload     []byte    `json:"payload"`
	PayloadText string    `json:"payload_text,omitempty"` // 読みやすさのためのデコード済みテキスト
}
