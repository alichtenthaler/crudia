FROM golang:1.25-alpine AS builder

WORKDIR /src

COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-s -w" -o /api ./cmd/api

FROM alpine:3.21

RUN apk add --no-cache ca-certificates \
    && adduser -D -u 65532 appuser

COPY --from=builder /api /app/api

USER appuser

EXPOSE 8080

ENV GIN_MODE=release

ENTRYPOINT ["/app/api"]
