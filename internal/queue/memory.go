package queue

import (
	"context"
	"sync"

	"github.com/bohdanchukvl/chatwoot-amocrm-golang-bridge/internal/cluster"
)

type MemoryQueue struct {
	mu      sync.Mutex
	items   []*cluster.ClusteredConversation
	seen    map[string]bool
}

func NewMemoryQueue() *MemoryQueue {
	return &MemoryQueue{
		items: make([]*cluster.ClusteredConversation, 0),
		seen:  make(map[string]bool),
	}
}

func (q *MemoryQueue) Push(cluster *cluster.ClusteredConversation) error {
	q.mu.Lock()
	defer q.mu.Unlock()

	if q.seen[cluster.ClusterID] {
		return nil
	}

	q.items = append(q.items, cluster)
	q.seen[cluster.ClusterID] = true
	return nil
}

func (q *MemoryQueue) Pop(ctx context.Context) (*cluster.ClusteredConversation, error) {
	q.mu.Lock()
	defer q.mu.Unlock()

	select {
	case <-ctx.Done():
		return nil, nil
	default:
	}

	if len(q.items) == 0 {
		return nil, nil
	}

	item := q.items[0]
	q.items = q.items[1:]
	delete(q.seen, item.ClusterID)
	return item, nil
}

func (q *MemoryQueue) Size() (int, error) {
	q.mu.Lock()
	defer q.mu.Unlock()

	return len(q.items), nil
}

