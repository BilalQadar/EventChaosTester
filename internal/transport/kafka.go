package transport

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/segmentio/kafka-go"

	"event-chaos-tester/internal/generator"
)

// KafkaTransport writes events to a Kafka topic.
type KafkaTransport struct {
	writer *kafka.Writer
}

// NewKafka creates a KafkaTransport that writes to the given brokers and topic.
// The writer uses LeastBytes balancer and synchronous writes (Async: false) so
// every Send returns only after the broker has acknowledged the message.
func NewKafka(brokers []string, topic string) *KafkaTransport {
	w := &kafka.Writer{
		Addr:         kafka.TCP(brokers...),
		Topic:        topic,
		Balancer:     &kafka.LeastBytes{},
		Async:        false,
		RequiredAcks: kafka.RequireOne,
	}
	return &KafkaTransport{writer: w}
}

func (k *KafkaTransport) Send(event generator.Event) error {
	payload, err := json.Marshal(event.Payload)
	if err != nil {
		return fmt.Errorf("failed to marshal payload: %w", err)
	}

	key, err := json.Marshal(event.Key)
	if err != nil {
		return fmt.Errorf("failed to marshal key: %w", err)
	}

	return k.writer.WriteMessages(context.Background(), kafka.Message{
		Key:   key,
		Value: payload,
	})
}

func (k *KafkaTransport) Close() error {
	return k.writer.Close()
}
