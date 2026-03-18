package generator

import (
	"fmt"
	"math/rand"

	"event-chaos-tester/internal/config"
)

type Event struct {
	Key     any
	Payload map[string]any
}

// Generate picks a random fixture and builds an event from it.
func Generate(cfg *config.Config) (Event, error) {
	fixture := cfg.Fixtures[rand.Intn(len(cfg.Fixtures))]

	key, err := resolveValue(cfg.Key.Name, cfg.Key.Kind, nil, fixture)
	if err != nil {
		return Event{}, fmt.Errorf("key resolution failed: %w", err)
	}

	payload := make(map[string]any, len(cfg.Payload))
	for _, field := range cfg.Payload {
		val, err := resolveValue(field.Name, field.Kind, field.Value, fixture)
		if err != nil {
			if field.Required {
				return Event{}, fmt.Errorf("required field %q: %w", field.Name, err)
			}
			continue
		}
		payload[field.Name] = val
	}

	return Event{Key: key, Payload: payload}, nil
}

func resolveValue(name, kind string, staticVal any, fixture config.Fixture) (any, error) {
	switch kind {
	case "fixture":
		val, ok := fixture[name]
		if !ok {
			return nil, fmt.Errorf("field %q not found in fixture", name)
		}
		return val, nil
	case "random_string":
		return randomString(8), nil
	case "static":
		if staticVal == nil {
			return nil, fmt.Errorf("static field %q has no value", name)
		}
		return staticVal, nil
	default:
		return nil, fmt.Errorf("unknown kind %q", kind)
	}
}

const letters = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"

func randomString(n int) string {
	b := make([]byte, n)
	for i := range b {
		b[i] = letters[rand.Intn(len(letters))]
	}
	return string(b)
}
