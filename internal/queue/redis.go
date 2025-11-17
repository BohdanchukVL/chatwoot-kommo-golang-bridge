package queue

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/bohdanchukvl/chatwoot-amocrm-golang-bridge/internal/cluster"
	"github.com/redis/go-redis/v9"
)

type RedisQueue struct {
	client *redis.Client
	key    string
	seen   map[string]bool
}

func NewRedisQueue(client *redis.Client) *RedisQueue {
	return &RedisQueue{
		client: client,
		key:    "bridge:queue",
		seen:   make(map[string]bool),
	}
}

func (q *RedisQueue) Push(cluster *cluster.ClusteredConversation) error {
	if q.seen[cluster.ClusterID] {
		return nil
	}

	data, err := json.Marshal(cluster)
	if err != nil {
		return fmt.Errorf("marshal cluster: %w", err)
	}

	err = q.client.LPush(context.Background(), q.key, data).Err()
	if err != nil {
		return fmt.Errorf("lpush: %w", err)
	}

	q.seen[cluster.ClusterID] = true
	return nil
}

func (q *RedisQueue) Pop(ctx context.Context) (*cluster.ClusteredConversation, error) {
	data, err := q.client.BRPop(ctx, 0, q.key).Result()
	if err == redis.Nil {
		return nil, nil
	}
	if errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("brpop: %w", err)
	}

	if len(data) < 2 {
		return nil, fmt.Errorf("invalid data from redis")
	}

	var cluster cluster.ClusteredConversation
	if err := json.Unmarshal([]byte(data[1]), &cluster); err != nil {
		return nil, fmt.Errorf("unmarshal cluster: %w", err)
	}

	delete(q.seen, cluster.ClusterID)
	return &cluster, nil
}

func (q *RedisQueue) Size() (int, error) {
	val, err := q.client.LLen(context.Background(), q.key).Result()
	if err != nil {
		return 0, err
	}
	return int(val), nil
}

