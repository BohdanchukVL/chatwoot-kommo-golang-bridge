FROM golang:1.23-alpine AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -o /bin/app ./cmd/bridge

FROM gcr.io/distroless/base-debian12
COPY --from=build /bin/app /app
EXPOSE 8080
USER 65532:65532
ENTRYPOINT ["/app"]
