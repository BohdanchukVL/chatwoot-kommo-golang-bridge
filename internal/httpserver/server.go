package httpserver

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/prometheus/client_golang/prometheus/promhttp"

	"github.com/bohdanchukvl/chatwoot-amocrm-golang-bridge/internal/chatwoot"
	"github.com/bohdanchukvl/chatwoot-amocrm-golang-bridge/internal/cluster"
	"github.com/bohdanchukvl/chatwoot-amocrm-golang-bridge/internal/config"
	"github.com/bohdanchukvl/chatwoot-amocrm-golang-bridge/internal/metrics"
	"github.com/bohdanchukvl/chatwoot-amocrm-golang-bridge/internal/queue"
	"go.uber.org/zap"
)

type Server struct {
	router         *chi.Mux
	config         *config.Config
	logger         *zap.SugaredLogger
	clusterBuilder *cluster.Builder
	queue          queue.Queue
}

func NewServer(cfg *config.Config, logger *zap.SugaredLogger, builder *cluster.Builder, q queue.Queue) *Server {
	s := &Server{
		router:         chi.NewRouter(),
		config:         cfg,
		logger:         logger,
		clusterBuilder: builder,
		queue:          q,
	}

	s.setupMiddleware()
	s.setupRoutes()

	return s
}

func (s *Server) setupMiddleware() {
	s.router.Use(middleware.RequestID)
	s.router.Use(middleware.RealIP)
	s.router.Use(s.loggingMiddleware)
	s.router.Use(s.metricsMiddleware)
	s.router.Use(middleware.Recoverer)
}

func (s *Server) setupRoutes() {
	s.router.Post("/webhooks/chatwoot", s.handleWebhook)
	s.router.Get("/healthz", s.handleHealth)
	s.router.Get("/readyz", s.handleReady)
	s.router.Get("/metrics", promhttp.Handler().ServeHTTP)
}

func (s *Server) loggingMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		ww := middleware.NewWrapResponseWriter(w, r.ProtoMajor)

		next.ServeHTTP(ww, r)

		s.logger.Infow("request",
			"method", r.Method,
			"path", r.URL.Path,
			"status", ww.Status(),
			"duration_ms", time.Since(start).Milliseconds(),
			"request_id", middleware.GetReqID(r.Context()),
		)
	})
}

func (s *Server) metricsMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		ww := middleware.NewWrapResponseWriter(w, r.ProtoMajor)

		next.ServeHTTP(ww, r)

		duration := time.Since(start).Seconds()
		metrics.HTTPDurationSeconds.WithLabelValues(
			r.Method,
			r.URL.Path,
			fmt.Sprintf("%d", ww.Status()),
		).Observe(duration)
	})
}

func (s *Server) handleWebhook(w http.ResponseWriter, r *http.Request) {
	body, err := readBody(r)
	if err != nil {
		s.logger.Errorw("failed to read body", "error", err)
		http.Error(w, "Bad Request", http.StatusBadRequest)
		return
	}

	signature := r.Header.Get("X-Chatwoot-Signature")
	if err := chatwoot.VerifySignature(body, signature, s.config.ChatwootWebhookSecret); err != nil {
		s.logger.Warnw("invalid signature", "error", err)
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	var payload chatwoot.WebhookPayload
	if err := json.Unmarshal(body, &payload); err != nil {
		s.logger.Errorw("failed to unmarshal payload", "error", err)
		http.Error(w, "Bad Request", http.StatusBadRequest)
		return
	}

	if !chatwoot.ShouldProcess(&payload) {
		s.logger.Debugw("skipping message", "message_type", payload.MessageType, "private", payload.Private)
		w.WriteHeader(http.StatusAccepted)
		return
	}

	normalized, err := chatwoot.Normalize(&payload)
	if err != nil {
		s.logger.Errorw("failed to normalize", "error", err)
		http.Error(w, "Bad Request", http.StatusBadRequest)
		return
	}

	if err := s.clusterBuilder.AddMessage(normalized); err != nil {
		s.logger.Errorw("failed to add message", "error", err)
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		return
	}

	if err := s.clusterBuilder.ScheduleDebounce(normalized.ConversationID, s.config.DebounceWindowSec); err != nil {
		s.logger.Errorw("failed to schedule debounce", "error", err)
	}

	w.WriteHeader(http.StatusAccepted)
}

func (s *Server) handleHealth(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusOK)
	w.Write([]byte("OK"))
}

func (s *Server) handleReady(w http.ResponseWriter, r *http.Request) {
	size, err := s.queue.Size()
	if err != nil {
		s.logger.Errorw("failed to get queue size", "error", err)
		http.Error(w, "Service Unavailable", http.StatusServiceUnavailable)
		return
	}

	metrics.QueueSize.WithLabelValues("main").Set(float64(size))

	w.WriteHeader(http.StatusOK)
	w.Write([]byte("OK"))
}

func (s *Server) Start(ctx context.Context) error {
	srv := &http.Server{
		Addr:    fmt.Sprintf(":%d", s.config.Port),
		Handler: s.router,
	}

	go func() {
		<-ctx.Done()
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		srv.Shutdown(shutdownCtx)
	}()

	s.logger.Infow("starting server", "port", s.config.Port)
	return srv.ListenAndServe()
}

func readBody(r *http.Request) ([]byte, error) {
	if r.Body == nil {
		return nil, fmt.Errorf("body is nil")
	}
	defer r.Body.Close()
	return io.ReadAll(r.Body)
}
