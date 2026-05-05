# Stage 1: Build the Go binary
FROM public.ecr.aws/docker/library/golang:1.25-alpine AS builder

WORKDIR /app

# Install git for fetching dependencies
RUN apk add --no-cache git

# Copy go.mod and go.sum first for better caching
COPY go.mod go.sum ./
RUN GOPROXY=https://goproxy.cn,direct go mod download

# Copy the source code
COPY . .

# Build the binary
RUN CGO_ENABLED=0 GOOS=linux go build -o /app/server .

# Stage 2: Create a minimal runtime image
FROM public.ecr.aws/docker/library/alpine:3.19

WORKDIR /app

# Install ca-certificates for HTTPS requests to AI APIs
RUN apk add --no-cache ca-certificates tzdata

# Copy the binary from the builder stage
COPY --from=builder /app/server .

# Expose the application port
EXPOSE 8080

# Run the server
CMD ["./server"]
