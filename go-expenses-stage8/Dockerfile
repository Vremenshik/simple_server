# Этап 1: сборка Go-бинарника
FROM golang:alpine AS builder
ENV GOTOOLCHAIN=auto
WORKDIR /app
# Сначала зависимости (кэш слоёв)
COPY go.mod go.sum ./
RUN go mod download
# Исходники
COPY . .
# Чистый Go (modernc.org/sqlite) без CGO
RUN CGO_ENABLED=0 GOOS=linux go build -o /app/server .

# Этап 2: минимальный runtime
FROM alpine:latest
RUN apk --no-cache add ca-certificates tzdata
WORKDIR /app
COPY --from=builder /app/server .
COPY --from=builder /app/web/templates ./web/templates
COPY --from=builder /app/migrations ./migrations
COPY --from=builder /app/expenses.db ./expenses.db
EXPOSE 8080
CMD ["./server"]