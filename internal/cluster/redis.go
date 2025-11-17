package cluster

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"
	"github.com/bohdanchukvl/chatwoot-amocrm-golang-bridge/internal/chatwoot"
)

type RedisStore struct {
	client *redis.Client
	ctx    context.Context
}

func NewRedisStore(client *redis.Client) *RedisStore {
	return &RedisStore{
		client: client,
		ctx:    context.Background(),
	}
}

func (s *RedisStore) AddMessage(conversationID int, msg *chatwoot.NormalizedMessage) error {
	key := fmt.Sprintf("conv:%d:buffer", conversationID)

	data, err := json.Marshal(msg)
	if err != nil {
		return fmt.Errorf("marshal message: %w", err)
	}

	err = s.client.LPush(s.ctx, key, data).Err()
	if err != nil {
		return fmt.Errorf("lpush: %w", err)
	}

	ttl := 5 * time.Minute
	err = s.client.Expire(s.ctx, key, ttl).Err()
	if err != nil {
		return fmt.Errorf("expire: %w", err)
	}

	return nil
}

func (s *RedisStore) GetMessages(conversationID int, windowSec int) ([]*chatwoot.NormalizedMessage, error) {
	key := fmt.Sprintf("conv:%d:buffer", conversationID)

	dataList, err := s.client.LRange(s.ctx, key, 0, -1).Result()
	if err != nil {
		return nil, fmt.Errorf("lrange: %w", err)
	}

	cutoff := time.Now().Unix() - int64(windowSec)
	messages := make([]*chatwoot.NormalizedMessage, 0)

	for _, data := range dataList {
		var msg chatwoot.NormalizedMessage
		if err := json.Unmarshal([]byte(data), &msg); err != nil {
			continue
		}

		if msg.CreatedAt >= cutoff {
			messages = append(messages, &msg)
		}
	}

	return messages, nil
}

func (s *RedisStore) ClearBuffer(conversationID int) error {
	key := fmt.Sprintf("conv:%d:buffer", conversationID)
	return s.client.Del(s.ctx, key).Err()
}

func (s *RedisStore) SetDebounceTimer(conversationID int, durationSec int) error {
	key := fmt.Sprintf("conv:%d:debounce", conversationID)
	expiresAt := time.Now().Unix() + int64(durationSec)

	return s.client.Set(s.ctx, key, expiresAt, time.Duration(durationSec+5)*time.Second).Err()
}

func (s *RedisStore) GetDebounceTimer(conversationID int) (int64, error) {
	key := fmt.Sprintf("conv:%d:debounce", conversationID)

	val, err := s.client.Get(s.ctx, key).Int64()
	if err == redis.Nil {
		return 0, nil
	}
	if err != nil {
		return 0, err
	}

	return val, nil
}

func (s *RedisStore) ClearDebounceTimer(conversationID int) error {
	key := fmt.Sprintf("conv:%d:debounce", conversationID)
	return s.client.Del(s.ctx, key).Err()
}

func (s *RedisStore) GetActiveConversations() ([]int, error) {
	pattern := "conv:*:debounce"
	conversations := make([]int, 0)
	var cursor uint64

	for {
		var keys []string
		var err error
		keys, cursor, err = s.client.Scan(s.ctx, cursor, pattern, 100).Result()
		if err != nil {
			return nil, err
		}

		for _, key := range keys {
			ttl, err := s.client.TTL(s.ctx, key).Result()
			if err != nil || ttl <= 0 {
				continue
			}

			var convID int
			if _, err := fmt.Sscanf(key, "conv:%d:debounce", &convID); err == nil {
				conversations = append(conversations, convID)
			}
		}

		if cursor == 0 {
			break
		}
	}

	return conversations, nil
}

