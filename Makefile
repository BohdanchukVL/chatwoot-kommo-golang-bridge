run:
\tAPP_PORT=8080 go run ./cmd/bridge

test:
\tgo test ./...

docker:
\tdocker build -t chatwoot-amocrm-golang-bridge:latest .
