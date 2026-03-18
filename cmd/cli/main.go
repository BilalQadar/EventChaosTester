package main

import (
	"flag"
	"fmt"
	"os"
	"strings"

	"event-chaos-tester/internal/config"
	"event-chaos-tester/internal/emitter"
	"event-chaos-tester/internal/generator"
	"event-chaos-tester/internal/mutation"
	"event-chaos-tester/internal/transport"
)

func main() {
	configPath := flag.String("config", "rules/rules.json", "path to config file")
	transportMode := flag.String("transport", "memory", "transport to use: memory or kafka")
	brokers := flag.String("brokers", "localhost:9092", "comma-separated Kafka broker addresses (kafka transport only)")
	flag.Parse()

	cfg, err := config.Load(*configPath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "error loading config: %v\n", err)
		os.Exit(1)
	}

	count := cfg.Emit.Count
	if count == 0 {
		count = len(cfg.Fixtures)
	}

	// Generate
	events := make([]generator.Event, 0, count)
	for i := 0; i < count; i++ {
		e, err := generator.Generate(cfg)
		if err != nil {
			fmt.Fprintf(os.Stderr, "error generating event %d: %v\n", i+1, err)
			os.Exit(1)
		}
		events = append(events, e)
	}

	// Mutate
	events = mutation.Apply(events, cfg.Mutations)

	fmt.Printf("emitting %d events (topic=%s mode=%s transport=%s)\n",
		len(events), cfg.Topic, cfg.Emit.Mode, *transportMode)

	// Build transport
	var t transport.Transport
	switch *transportMode {
	case "kafka":
		kt := transport.NewKafka(strings.Split(*brokers, ","), cfg.Topic)
		defer kt.Close()
		t = kt
	default:
		t = transport.NewMemory()
	}

	// Emit
	if err := emitter.Emit(events, cfg.Emit, t); err != nil {
		fmt.Fprintf(os.Stderr, "error emitting events: %v\n", err)
		os.Exit(1)
	}
}
