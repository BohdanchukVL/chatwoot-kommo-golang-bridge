package queue

import (
	"context"

	"github.com/bohdanchukvl/chatwoot-amocrm-golang-bridge/internal/cluster"
)

type Queue interface {
	Push(cluster *cluster.ClusteredConversation) error
	Pop(ctx context.Context) (*cluster.ClusteredConversation, error)
	Size() (int, error)
}

