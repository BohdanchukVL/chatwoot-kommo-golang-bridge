# Chatwoot–Kommo Bridge

Resilient Go service that syncs Chatwoot conversations to Kommo with debouncing, clustering, and retry mechanisms.

## Overview

This bridge service:
- Listens to Chatwoot webhooks for conversation/message events
- Verifies HMAC signatures
- Normalizes and filters events (only incoming user messages)
- Applies debouncing (10s) and clustering (groups messages within 3 minutes without operator responses)
- Syncs data to Kommo (upsert contacts, optionally create leads, add notes)
- Includes retry logic, circuit breaker, queue (memory/Redis), metrics, and health checks

## Architecture

```
Chatwoot Webhook → HMAC Verify → Normalize → Debounce/Cluster → Queue → Worker → Kommo
```

### Processing Pipeline

1. **Webhook Reception**: POST `/webhooks/chatwoot` receives Chatwoot events
2. **HMAC Verification**: Validates signature using `X-Chatwoot-Signature` header
3. **Event Filtering**: Only processes incoming, non-private, text messages
4. **Normalization**: Converts to `NormalizedMessage` structure
5. **Debouncing**: 10-second delay before clustering (resets on new messages)
6. **Clustering**: Groups messages within 3-minute window without operator responses
7. **Queue**: Idempotent push to queue (memory or Redis)
8. **Worker**: Processes clusters:
   - Upsert contact (match by tg_id or email/phone)
   - Optionally create/update lead
   - Add note with summary and Chatwoot link

## Configuration

Environment variables:

| Variable | Description | Default |
|----------|-------------|---------|
| `APP_PORT` | HTTP server port | `8080` |
| `APP_ENV` | Environment (dev/prod) | `dev` |
| `CHATWOOT_WEBHOOK_SECRET` | HMAC secret for webhook verification | - |
| `CHATWOOT_BASE_URL` | Chatwoot base URL | - |
| `CHATWOOT_API_TOKEN` | Chatwoot API token (for future use) | - |
| `KOMMO_SUBDOMAIN` | Kommo subdomain (e.g., `acme`) | - |
| `KOMMO_ACCESS_TOKEN` | Kommo long-term access token | - |
| `KOMMO_TG_CUSTOM_FIELD_ID` | Contacts custom field ID for Telegram ID | - |
| `KOMMO_LEAD_PIPELINE_ID` | Lead pipeline ID (optional) | - |
| `KOMMO_LEAD_STATUS_ID` | Lead status ID (optional) | - |
| `QUEUE_DRIVER` | Queue driver (memory/redis) | `memory` |
| `REDIS_ADDR` | Redis address | `localhost:6379` |
| `REDIS_PASSWORD` | Redis password | - |
| `REDIS_DB` | Redis database | `0` |
| `DEBOUNCE_WINDOW_SEC` | Debounce window in seconds | `10` |
| `GROUPING_WINDOW_SEC` | Grouping window in seconds | `180` |
| `MAX_TEXT_CONCAT_SIZE` | Maximum text concatenation size | `8000` |

## Local Development

### Prerequisites

- Go 1.22+
- Docker & Docker Compose (for Redis)

### Running with Docker Compose

```bash
docker-compose up
```

This starts:
- Redis on port 6379
- Bridge service on port 8080

### Running Locally

1. Start Redis:
```bash
docker run -d -p 6379:6379 redis:7-alpine
```

2. Create `.env` file (copy from `env.example`):
```bash
cp env.example .env
# Edit .env with your settings
```

3. Run the service (`.env` file is loaded automatically):
```bash
make run
# or
go run ./cmd/bridge
```

**Note:** The service automatically loads environment variables from `.env` file in the project root. No need to use `export` or other commands.

## API Endpoints

### POST /webhooks/chatwoot

Accepts Chatwoot webhook events.

**Headers:**
- `X-Chatwoot-Signature`: HMAC SHA256 signature (optional if secret not set)

**Example:**
```bash
curl -X POST http://localhost:8080/webhooks/chatwoot \
  -H "Content-Type: application/json" \
  -H "X-Chatwoot-Signature: <signature>" \
  -d '{
    "account": {"id": 2, "name": "Test"},
    "content": "Hello",
    "content_type": "text",
    "message_type": "incoming",
    "id": 123,
    "created_at": 1762775344,
    "conversation": {
      "id": 39,
      "channel": "Channel::Telegram",
      "meta": {
        "sender": {
          "id": 23,
          "name": "User",
          "additional_attributes": {
            "language_code": "uk",
            "social_telegram_user_id": 6993585484
          }
        }
      }
    },
    "private": false
  }'
```

**Responses:**
- `202 Accepted`: Webhook accepted and queued
- `400 Bad Request`: Invalid payload
- `401 Unauthorized`: Invalid signature

### GET /healthz

Health check endpoint.

**Response:** `200 OK`

### GET /readyz

Readiness check endpoint. Returns 503 if queue or critical dependencies are unavailable.

**Response:** `200 OK` or `503 Service Unavailable`

### GET /metrics

Prometheus metrics endpoint.

## Using Redis Queue

Set `QUEUE_DRIVER=redis` and configure Redis connection:

```bash
QUEUE_DRIVER=redis
REDIS_ADDR=localhost:6379
REDIS_PASSWORD=
REDIS_DB=0
```

## Kommo Custom Fields

To store Telegram ID in Kommo:

1. Create a custom field in Kommo Contacts (type: numeric recommended)
2. Note the field ID
3. Set `KOMMO_TG_CUSTOM_FIELD_ID` to that ID

The bridge will automatically store `tg_id` in this field when upserting contacts.

## Troubleshooting

### 401 Unauthorized

- Check `CHATWOOT_WEBHOOK_SECRET` matches Chatwoot configuration
- Verify `X-Chatwoot-Signature` header is present and correct

### 429 Rate Limit / 5xx Errors

- The service automatically retries with exponential backoff (up to 5 attempts)
- Circuit breaker activates after 5 consecutive failures
- Check Kommo API limits and status

### Signature Verification Fails

- Ensure secret matches exactly (no trailing spaces)
- Verify HMAC SHA256 algorithm is used
- Check payload is not modified (whitespace, encoding)

### Notes Not Created

- Check if note with same `cluster_id` already exists (idempotency)
- Verify contact/lead ID is valid
- Check Kommo API permissions

## Metrics

Prometheus metrics exposed at `/metrics`:

- `bridge_jobs_ok_total`: Successfully processed jobs
- `bridge_jobs_failed_total`: Failed jobs
- `bridge_job_duration_seconds`: Job processing duration
- `bridge_http_duration_seconds`: HTTP request duration
- `bridge_queue_size`: Current queue size
- `bridge_clusters_total`: Total clusters created

## Testing

Run unit tests:
```bash
make test
# or
go test ./...
```

Run with coverage:
```bash
go test -cover ./...
```

## Building

Build binary:
```bash
go build -o bin/bridge ./cmd/bridge
```

Build Docker image:
```bash
make docker
# or
docker build -t chatwoot-amocrm-bridge:latest .
```

## Security & Compliance

- **HMAC Verification**: All webhooks are verified using HMAC SHA256
- **PII Masking**: Email, phone, and Telegram IDs are masked in logs
- **Secrets**: Use environment variables or secret managers (never commit)
- **GDPR**: This service processes personal data. Ensure compliance with GDPR and local regulations

## License

MIT

## Contributing

1. Fork the repository
2. Create a feature branch
3. Make changes with tests
4. Submit a pull request

