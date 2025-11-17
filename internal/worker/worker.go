package worker

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/bohdanchukvl/chatwoot-amocrm-golang-bridge/internal/kommo"
	"github.com/bohdanchukvl/chatwoot-amocrm-golang-bridge/internal/cluster"
	"github.com/bohdanchukvl/chatwoot-amocrm-golang-bridge/internal/config"
	"github.com/bohdanchukvl/chatwoot-amocrm-golang-bridge/internal/queue"
	"go.uber.org/zap"
)

type Worker struct {
	queue      queue.Queue
	kommo      *kommo.Client
	cfg        *config.Config
	logger     *zap.SugaredLogger
	ctx        context.Context
	cancel     context.CancelFunc
}

func NewWorker(q queue.Queue, km *kommo.Client, cfg *config.Config, logger *zap.SugaredLogger) *Worker {
	ctx, cancel := context.WithCancel(context.Background())
	return &Worker{
		queue:  q,
		kommo:  km,
		cfg:    cfg,
		logger: logger,
		ctx:    ctx,
		cancel: cancel,
	}
}

func (w *Worker) Start() {
	go w.run()
}

func (w *Worker) Stop() {
	w.cancel()
}

func (w *Worker) run() {
	for {
		select {
		case <-w.ctx.Done():
			return
		default:
			w.processNext()
		}
	}
}

func (w *Worker) processNext() {
	cluster, err := w.queue.Pop(w.ctx)
	if err != nil {
		if errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded) {
			return
		}
		w.logger.Errorw("failed to pop from queue", "error", err)
		time.Sleep(1 * time.Second)
		return
	}

	if cluster == nil {
		time.Sleep(1 * time.Second)
		return
	}

	if err := w.processCluster(cluster); err != nil {
		w.logger.Errorw("failed to process cluster", "cluster_id", cluster.ClusterID, "error", err)
		if w.shouldRetry(err) {
			if retryErr := w.queue.Push(cluster); retryErr != nil {
				w.logger.Errorw("failed to re-queue cluster", "cluster_id", cluster.ClusterID, "error", retryErr)
			} else {
				w.logger.Infow("re-queued cluster for retry", "cluster_id", cluster.ClusterID)
			}
		}
		return
	}

	w.logger.Infow("cluster processed successfully", "cluster_id", cluster.ClusterID)
}

func (w *Worker) shouldRetry(err error) bool {
	if err == nil {
		return false
	}
	errStr := err.Error()
	// Do not retry on invalid filter errors coming from Kommo/AmoCRM
	if contains(errStr, "Invalid filter") || contains(errStr, "status 400") {
		return false
	}
	return !contains(errStr, "validation error") && !contains(errStr, "not found")
}

func contains(s, substr string) bool {
	return len(s) >= len(substr) && (s == substr || len(substr) == 0 || containsSubstring(s, substr))
}

func containsSubstring(s, substr string) bool {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}

func (w *Worker) processCluster(cluster *cluster.ClusteredConversation) error {
	contactID, err := w.kommo.UpsertContact(cluster)
	if err != nil {
		return fmt.Errorf("upsert contact: %w", err)
	}

	var leadID int
	if w.cfg.KommoLeadPipelineID > 0 && w.cfg.KommoLeadStatusID > 0 {
		leadID, err = w.kommo.UpsertLead(contactID, cluster)
		if err != nil {
			w.logger.Warnw("failed to upsert lead", "error", err)
		}
	}

	entityID := contactID
	entityType := "contacts"
	if leadID > 0 {
		entityID = leadID
		entityType = "leads"
	}

	exists, err := w.kommo.NoteExists(entityID, entityType, cluster.ClusterID)
	if err != nil {
		w.logger.Warnw("failed to check note existence", "error", err)
	}

	if !exists {
		if err := w.kommo.AddNote(entityID, entityType, cluster, w.cfg.ChatwootBaseURL); err != nil {
			return fmt.Errorf("add note: %w", err)
		}
	}

	return nil
}

