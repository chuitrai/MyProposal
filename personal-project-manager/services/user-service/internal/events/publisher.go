package events

import (
	"context"
	"encoding/json"
	"log"
	"os"
	"time"

	"github.com/segmentio/kafka-go"
)

// LogPublisher: implement EventPublisher, chỉ log event ra console (dùng cho dev/test)
type LogPublisher struct{}

func (l *LogPublisher) Publish(event interface{}) error {
	b, err := json.Marshal(event)
	if err != nil {
		return err
	}
	log.Printf("[EVENT] %s", string(b))
	return nil
}

// KafkaPublisher: implement EventPublisher cho Kafka thực tế
type KafkaPublisher struct {
	writer *kafka.Writer
	topic  string
}

// NewKafkaPublisher khởi tạo publisher với broker và topic từ biến môi trường
func NewKafkaPublisher() *KafkaPublisher {
	broker := os.Getenv("KAFKA_BROKER")
	topic := os.Getenv("KAFKA_TOPIC")
	writer := kafka.NewWriter(kafka.WriterConfig{
		Brokers:  []string{broker},
		Topic:    topic,
		Balancer: &kafka.LeastBytes{},
	})
	return &KafkaPublisher{writer: writer, topic: topic}
}

func (k *KafkaPublisher) Publish(event interface{}) error {
	b, err := json.Marshal(event)
	if err != nil {
		return err
	}
	msg := kafka.Message{
		Key:   []byte(time.Now().Format(time.RFC3339Nano)),
		Value: b,
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	return k.writer.WriteMessages(ctx, msg)
}

// Giải thích:
// - LogPublisher dùng cho dev/test, chỉ log event ra console
// - KafkaPublisher là ví dụ cho production, có thể mở rộng cho RabbitMQ, Redis, ...
// - Có thể inject EventPublisher vào service để publish event khi có sự kiện domain

// Close đóng kết nối Kafka writer
func (k *KafkaPublisher) Close() error {
	return k.writer.Close()
}

// Giải thích:
// - Định nghĩa các struct sự kiện giúp chuẩn hóa giao tiếp giữa các service (event-driven)
// - Có thể mở rộng thêm các event khác: user banned, role changed, ...
// - Interface EventPublisher giúp dễ test/mock, dễ tích hợp các hệ thống message broker
