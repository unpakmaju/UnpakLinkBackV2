package infrastructure

import (
	"context"
	"encoding/json"
	"log"
	"reflect"
	"time"

	"gorm.io/gorm"
)

type OutboxProcessor struct {
	DB         *gorm.DB
	Dispatcher *EventDispatcher
}

func (p *OutboxProcessor) Process(ctx context.Context) error {
	var messages []OutboxMessage

	if err := p.DB.
		Where("(processed_at IS NULL AND (error IS NULL OR error = '')) OR replay = 1").
		Limit(10).
		Find(&messages).Error; err != nil {
		return err
	}

	for _, msg := range messages {
		if err := p.processMessage(ctx, &msg); err != nil {
			now := time.Now().UTC()
			p.DB.Model(&msg).Updates(map[string]any{
				"replay":       0,
				"error":        err.Error(),
				"processed_at": &now,
			})
		}
	}

	return nil
}

func (p *OutboxProcessor) processMessage(
	ctx context.Context,
	msg *OutboxMessage,
) error {

	log.Println("[outbox] Execute:", msg.Type)

	eventType := resolveType(msg.Type)
	eventPtr := reflect.New(eventType)

	if err := json.Unmarshal(
		[]byte(msg.Payload),
		eventPtr.Interface(),
	); err != nil {
		return err
	}

	eventValue := eventPtr.Elem().Interface()

	if err := p.Dispatcher.Dispatch(ctx, eventValue); err != nil {
		return err
	}

	now := time.Now().UTC()
	return p.DB.Model(msg).
		Update("processed_at", &now).Error
}
