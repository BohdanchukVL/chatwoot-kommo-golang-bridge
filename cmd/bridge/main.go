package main

import (
	"context"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"github.com/redis/go-redis/v9"

	"github.com/bohdanchukvl/chatwoot-amocrm-golang-bridge/internal/cluster"
	"github.com/bohdanchukvl/chatwoot-amocrm-golang-bridge/internal/config"
	"github.com/bohdanchukvl/chatwoot-amocrm-golang-bridge/internal/httpserver"
	"github.com/bohdanchukvl/chatwoot-amocrm-golang-bridge/internal/kommo"
	"github.com/bohdanchukvl/chatwoot-amocrm-golang-bridge/internal/log"
	"github.com/bohdanchukvl/chatwoot-amocrm-golang-bridge/internal/queue"
	"github.com/bohdanchukvl/chatwoot-amocrm-golang-bridge/internal/worker"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		panic(err)
	}

	logger, err := log.New(cfg.Env)
	if err != nil {
		panic(err)
	}
	defer logger.Sync()

	logger.Infow("loaded configuration", "queue_driver", cfg.QueueDriver, "crm_provider", "kommo")

	var clusterStore cluster.ClusterStore
	var q queue.Queue

	queueDriver := strings.ToLower(strings.TrimSpace(cfg.QueueDriver))
	if queueDriver == "redis" {
		rdb := redis.NewClient(&redis.Options{
			Addr:     cfg.RedisAddr,
			Password: cfg.RedisPassword,
			DB:       cfg.RedisDB,
		})

		clusterStore = cluster.NewRedisStore(rdb)
		q = queue.NewRedisQueue(rdb)
		logger.Info("using Redis for queue and cluster store")
	} else {
		clusterStore = cluster.NewMemoryStore()
		q = queue.NewMemoryQueue()
		logger.Info("using in-memory queue and cluster store")
	}

	clusterBuilder := cluster.NewBuilder(clusterStore, cluster.BuilderConfig{
		GroupingWindowSec: cfg.GroupingWindowSec,
		MaxTextConcatSize: cfg.MaxTextConcatSize,
	})

	kommoClient := kommo.NewClient(kommo.Config{
		BaseURL:          cfg.KommoBaseURL(),
		ClientID:         "",
		ClientSecret:     "",
		RedirectURI:      "",
		AccessToken:      cfg.KommoAccessToken,
		RefreshToken:     "",
		TGCustomFieldID:  cfg.KommoTGCustomFieldID,
		LeadPipelineID:   cfg.KommoLeadPipelineID,
		LeadStatusID:     cfg.KommoLeadStatusID,
		UseLongTermToken: true,
	})

	w := worker.NewWorker(q, kommoClient, cfg, logger)
	w.Start()

	go func() {
		ticker := time.NewTicker(5 * time.Second)
		defer ticker.Stop()
		for range ticker.C {
			conversations, err := clusterStore.GetActiveConversations()
			if err != nil {
				logger.Errorw("failed to get active conversations", "error", err)
				continue
			}

			for _, convID := range conversations {
				shouldFlush, err := clusterBuilder.ShouldFlush(convID)
				if err != nil {
					logger.Errorw("failed to check flush", "conversation_id", convID, "error", err)
					continue
				}

				if shouldFlush {
					messages, err := clusterStore.GetMessages(convID, cfg.GroupingWindowSec)
					if err != nil {
						logger.Errorw("failed to get messages", "conversation_id", convID, "error", err)
						continue
					}

					if len(messages) == 0 {
						clusterBuilder.ClearCluster(convID)
						clusterStore.ClearDebounceTimer(convID)
						continue
					}

					accountID := messages[0].AccountID
					cluster, err := clusterBuilder.BuildCluster(convID, accountID)
					if err != nil {
						logger.Errorw("failed to build cluster", "conversation_id", convID, "error", err)
						continue
					}

					if err := q.Push(cluster); err != nil {
						logger.Errorw("failed to push cluster", "error", err)
						continue
					}

					clusterBuilder.ClearCluster(convID)
					clusterStore.ClearDebounceTimer(convID)
					logger.Infow("cluster flushed", "cluster_id", cluster.ClusterID)
				}
			}
		}
	}()

	server := httpserver.NewServer(cfg, logger, clusterBuilder, q)

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, os.Interrupt, syscall.SIGTERM)

	go func() {
		<-sigChan
		logger.Info("shutting down...")
		cancel()
		w.Stop()
	}()

	if err := server.Start(ctx); err != nil {
		logger.Errorw("server error", "error", err)
		os.Exit(1)
	}
	logger.Info("server stopped gracefully")
}
