package services

import (
	"context"
	"log"

	"real-time-communication-analytics-platform/config"

	"github.com/segmentio/kafka-go"
)

// KafkaService handles Kafka operations
type KafkaService struct {
	writer *kafka.Writer
	config *config.Config
}

// NewKafkaService creates a new Kafka service
func NewKafkaService(cfg *config.Config) *KafkaService {
	writer := &kafka.Writer{
		Addr:     kafka.TCP(cfg.Kafka.Addr),
		Topic:    cfg.Kafka.Topic,
		Balancer: &kafka.LeastBytes{},
	}

	log.Printf("Kafka writer initialized for topic: %s", cfg.Kafka.Topic)

	return &KafkaService{
		writer: writer,
		config: cfg,
	}
}

// GetWriter returns the Kafka writer
func (s *KafkaService) GetWriter() *kafka.Writer {
	return s.writer
}

// Close closes the Kafka writer
func (s *KafkaService) Close() error {
	return s.writer.Close()
}

// WriteMessage writes a message to Kafka
func (s *KafkaService) WriteMessage(ctx context.Context, key, value []byte) error {
	return s.writer.WriteMessages(ctx, kafka.Message{
		Key:   key,
		Value: value,
	})
}

// GetTopic returns the Kafka topic
func (s *KafkaService) GetTopic() string {
	return s.config.Kafka.Topic
}
