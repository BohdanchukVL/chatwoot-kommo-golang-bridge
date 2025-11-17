package config

import (
	"strings"
	"time"

	"github.com/joho/godotenv"
	"github.com/kelseyhightower/envconfig"
)

type Config struct {
	Port int    `envconfig:"APP_PORT" default:"8080"`
	Env  string `envconfig:"APP_ENV" default:"dev"`

	ChatwootWebhookSecret string `envconfig:"CHATWOOT_WEBHOOK_SECRET"`
	ChatwootBaseURL       string `envconfig:"CHATWOOT_BASE_URL"`
	ChatwootAPIToken      string `envconfig:"CHATWOOT_API_TOKEN"`

	// Kommo налаштування
	KommoSubdomain       string `envconfig:"KOMMO_SUBDOMAIN"`
	KommoAccessToken     string `envconfig:"KOMMO_ACCESS_TOKEN"`
	KommoTGCustomFieldID int    `envconfig:"KOMMO_TG_CUSTOM_FIELD_ID"`
	KommoLeadPipelineID  int    `envconfig:"KOMMO_LEAD_PIPELINE_ID"`
	KommoLeadStatusID    int    `envconfig:"KOMMO_LEAD_STATUS_ID"`

	QueueDriver   string `envconfig:"QUEUE_DRIVER" default:"memory"`
	RedisAddr     string `envconfig:"REDIS_ADDR" default:"localhost:6379"`
	RedisPassword string `envconfig:"REDIS_PASSWORD"`
	RedisDB       int    `envconfig:"REDIS_DB" default:"0"`

	DebounceWindowSec int `envconfig:"DEBOUNCE_WINDOW_SEC" default:"10"`
	GroupingWindowSec int `envconfig:"GROUPING_WINDOW_SEC" default:"180"`

	MaxTextConcatSize int `envconfig:"MAX_TEXT_CONCAT_SIZE" default:"8000"`
}

func Load() (*Config, error) {
	if err := godotenv.Overload(); err != nil {
		_ = err
	}

	var cfg Config
	if err := envconfig.Process("", &cfg); err != nil {
		return nil, err
	}

	cfg.QueueDriver = strings.TrimSpace(strings.ToLower(cfg.QueueDriver))
	if cfg.QueueDriver == "" {
		cfg.QueueDriver = "memory"
	}

	return &cfg, nil
}

func (c *Config) DebounceWindow() time.Duration {
	return time.Duration(c.DebounceWindowSec) * time.Second
}

func (c *Config) GroupingWindow() time.Duration {
	return time.Duration(c.GroupingWindowSec) * time.Second
}

func (c *Config) KommoBaseURL() string {
	if c.KommoSubdomain != "" {
		return "https://" + c.KommoSubdomain + ".kommo.com"
	}
	return ""
}
