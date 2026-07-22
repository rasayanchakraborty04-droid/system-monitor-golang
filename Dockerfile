# ---------- Build Stage ----------
FROM golang:1.21-alpine AS builder

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN CGO_ENABLED=0 GOOS=linux go build -o system-monitor-api ./cmd

# ---------- Runtime Stage ----------
FROM alpine:latest

RUN apk --no-cache add ca-certificates

WORKDIR /root/

COPY --from=builder /app/system-monitor-api .

EXPOSE 8080

ENV PORT=8080
ENV GIN_MODE=release

CMD ["./system-monitor-api"]