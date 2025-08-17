# build stage
FROM golang:1.20-alpine AS builder
WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -o ingest ./

# final
FROM alpine:latest
WORKDIR /root/
COPY --from=builder /app/ingest .
EXPOSE 8080
CMD ["./ingest"]