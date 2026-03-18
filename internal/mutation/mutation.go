package mutation

import (
	"math/rand"

	"event-chaos-tester/internal/config"
	"event-chaos-tester/internal/generator"
)

// Apply runs all mutations against the event slice in order.
func Apply(events []generator.Event, mutations []config.Mutation) []generator.Event {
	for _, m := range mutations {
		switch m.Type {
		case "duplicate_event":
			events = applyDuplicate(events, m.Probability)
		case "remove_field":
			events = applyRemoveField(events, m.Field, m.Probability)
		}
	}
	return events
}

// applyDuplicate appends a copy of each event with the given probability.
func applyDuplicate(events []generator.Event, probability float64) []generator.Event {
	result := make([]generator.Event, 0, len(events))
	for _, e := range events {
		result = append(result, e)
		if rand.Float64() < probability {
			result = append(result, copyEvent(e))
		}
	}
	return result
}

// applyRemoveField deletes the named field from an event's payload with the given probability.
func applyRemoveField(events []generator.Event, field string, probability float64) []generator.Event {
	for i := range events {
		if rand.Float64() < probability {
			delete(events[i].Payload, field)
		}
	}
	return events
}

// copyEvent makes a shallow copy of an event with a fresh payload map so mutations
// on the duplicate don't affect the original.
func copyEvent(e generator.Event) generator.Event {
	newPayload := make(map[string]any, len(e.Payload))
	for k, v := range e.Payload {
		newPayload[k] = v
	}
	return generator.Event{Key: e.Key, Payload: newPayload}
}
