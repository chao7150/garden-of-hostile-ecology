package console

import (
	"context"
	"fmt"
	"github.com/chao/garden-of-hostile-ecology/honeypot/collector/internal/entity"
)

type ConsoleRepository struct{}

func NewConsoleRepository() *ConsoleRepository {
	return &ConsoleRepository{}
}

func (r *ConsoleRepository) Store(ctx context.Context, event *entity.ConnectionEvent) error {
	fmt.Printf("[EVENT RECORDED]\n")
	fmt.Printf("  Time: %s\n", event.Timestamp.Format("2006-01-02 15:04:05"))
	fmt.Printf("  From: %s:%d\n", event.SourceIP, event.SourcePort)
	fmt.Printf("  Protocol: %s\n", event.Protocol)
	fmt.Printf("  Payload size: %d bytes\n", len(event.Payload))
	if len(event.Payload) > 0 {
		fmt.Printf("  Payload (hex): %x\n", event.Payload)
		// 人間に読める形式（printable characters）を表示
		fmt.Printf("  Payload (text): %q\n", string(event.Payload))
	}
	fmt.Printf("-------------------\n")
	return nil
}
