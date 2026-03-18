package transport

import (
	"encoding/json"
	"fmt"

	"event-chaos-tester/internal/generator"
)

// MemoryTransport prints events to stdout. Useful for local testing before Kafka is wired up.
type MemoryTransport struct{}

func NewMemory() *MemoryTransport {
	return &MemoryTransport{}
}

func (m *MemoryTransport) Send(event generator.Event) error {
	b, err := json.Marshal(event.Payload)
	if err != nil {
		return fmt.Errorf("failed to marshal payload: %w", err)
	}
	fmt.Printf("key=%v payload=%s\n", event.Key, b)
	return nil
}
