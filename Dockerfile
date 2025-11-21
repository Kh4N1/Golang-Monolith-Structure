# Dockerfile - Production build with auto swagger and protobuf generation
FROM golang:1.25-alpine AS builder

WORKDIR /src

# Install system dependencies (protobuf compiler)
RUN apk add --no-cache protobuf protobuf-dev

# Install Go tools: swag and protoc plugins
RUN go install github.com/swaggo/swag/cmd/swag@latest && \
    go install google.golang.org/protobuf/cmd/protoc-gen-go@latest && \
    go install google.golang.org/grpc/cmd/protoc-gen-go-grpc@latest

# Copy go module files
COPY go.mod go.sum ./
RUN go mod download

# Copy source code
COPY . .

# Generate protobuf code (ALWAYS - same as dev)
RUN echo "Generating protobuf code..." && \
    protoc --proto_path=api/proto/fakegrpc \
           --go_out=internal/modules/fakegrpc \
           --go_opt=paths=source_relative \
           --go-grpc_out=internal/modules/fakegrpc \
           --go-grpc_opt=paths=source_relative \
           api/proto/fakegrpc/service.proto && \
    echo "Protobuf code generated successfully"

# Generate swagger - scans entire project recursively
RUN swag init -g cmd/api/main.go \
    --parseDependency \
    --parseInternal \
    -o api/swagger

# Build the application
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -a -o /app/server ./cmd/api

# --- Stage 2: Final (Runtime) ---
FROM alpine:latest

WORKDIR /app

# Install ca-certificates for HTTPS
RUN apk --no-cache add ca-certificates

# Copy binary
COPY --from=builder /app/server /app/server

# Copy configuration
COPY config.yml ./config.yml

# Copy generated swagger docs
COPY --from=builder /src/api/swagger ./api/swagger

# Copy other necessary files
COPY migrations ./migrations
COPY api/proto ./api/proto

RUN chmod +x /app/server

# Expose ports
EXPOSE 8000
EXPOSE 50051

# Run the application
CMD ["/app/server"]