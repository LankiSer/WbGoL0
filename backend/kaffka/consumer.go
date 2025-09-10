package kaffka

import (
	"context"
	"encoding/json"
	"log"
	"strings"
	"time"

	"l0/backend/database"

	"github.com/segmentio/kafka-go"
)

// ConsumeJSON валидирует входной JSON, сохраняет его в БД и обновляет кэш
func ConsumeJSON(ctx context.Context, db *database.DB, raw []byte, cacheSet func(string, []byte)) error {
	var tmp map[string]any
	if err := json.Unmarshal(raw, &tmp); err != nil {
		return err
	}
	id, _ := tmp["order_uid"].(string)
	if id == "" {
		return nil
	}
	if err := database.SaveOrderJSON(ctx, db, id, raw); err != nil {
		return err
	}
	cacheSet(id, raw)
	return nil
}

// RunConsumer запускает консьюмера Kafka и передаёт сообщения в обработчик
func RunConsumer(ctx context.Context, brokersCSV, topic, groupID string, handler func([]byte) error) error {
	brokers := strings.Split(brokersCSV, ",")
	r := kafka.NewReader(kafka.ReaderConfig{
		Brokers:        brokers,
		GroupID:        groupID,
		Topic:          topic,
		MinBytes:       1,
		MaxBytes:       10e6,
		CommitInterval: time.Second,
	})
	go func() {
		<-ctx.Done()
		_ = r.Close()
	}()
	for {
		m, err := r.ReadMessage(ctx)
		if err != nil {
			return err
		}
		if err := handler(m.Value); err != nil {
			log.Println("handler error:", err)
		}
	}
}
