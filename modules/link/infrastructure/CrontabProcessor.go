package infrastructure

import (
	domainLink "UnpakSiamida/modules/link/domain"
	"context"
	"time"

	"github.com/redis/go-redis/v9"
	"gorm.io/gorm"
)

type CrontabProcessor struct {
	DB    *gorm.DB
	Redis *redis.Client
}

func (p *CrontabProcessor) Process(ctx context.Context) error {
	var messages []domainLink.Link

	now := time.Now().UTC()

	if err := p.DB.
		Where("status != ? AND end_access IS NOT NULL AND UNIX_TIMESTAMP(CONVERT_TZ(now(), @@session.time_zone, '+07:00')) >= UNIX_TIMESTAMP(end_access)", "archive").
		Limit(10).
		Find(&messages).Error; err != nil {
		return err
	}

	for _, msg := range messages {
		if err := p.DB.Model(&msg).Updates(map[string]any{
			"status":     "archive",
			"updated_at": now,
		}).Error; err == nil && p.Redis != nil && msg.ShortUrl != "" {
			cacheCtx, cancel := context.WithTimeout(ctx, 500*time.Millisecond)
			_ = p.Redis.Del(cacheCtx, cacheKey(msg.ShortUrl)).Err()
			cancel()
		}
	}

	return nil
}
