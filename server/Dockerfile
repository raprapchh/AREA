FROM golang:1.24-alpine AS builder
ARG BUILD_DATE=2025-09-28-05

WORKDIR /app

# Install build-time tools and tzdata (to copy zoneinfo into final image)
RUN apk add --no-cache git ca-certificates tzdata

COPY go.mod go.sum ./

RUN go mod download

COPY . .

RUN CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo -o main ./cmd/main.go

FROM alpine:latest

RUN apk add --no-cache tzdata ca-certificates && update-ca-certificates
ENV TZ=Europe/Paris

RUN adduser -D -s /bin/sh appuser

WORKDIR /root/

COPY --from=builder /app/main .

RUN chown -R appuser:appuser /root/

USER appuser

EXPOSE 8080

HEALTHCHECK --interval=30s --timeout=3s --start-period=5s --retries=3 \
  CMD wget --no-verbose --tries=1 --spider http://localhost:8080/about.json || exit 1

CMD ["./main"]
