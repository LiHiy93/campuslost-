package kafka

import (
	"github.com/segmentio/kafka-go"
)

func NewConsumer(broker, topic, groupID string) *kafka.Reader {
	return kafka.NewReader(kafka.ReaderConfig{
		Brokers:     []string{broker},
		Topic:       topic,
		GroupID:     groupID,
		MinBytes:    1,
		MaxBytes:    1e6,
		StartOffset: kafka.FirstOffset, // читать с начала, если нет committed offset
	})
}
