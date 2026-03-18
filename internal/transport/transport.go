package transport

import "event-chaos-tester/internal/generator"

// Transport is the interface all output backends implement.
type Transport interface {
	Send(event generator.Event) error
}
