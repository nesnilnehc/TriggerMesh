# Stage 1: Build the application
FROM golang:1.25-alpine@sha256:1ae0735f00daffa3aaf1363a5184c0d2dc55c78e3db4ec70241cdac97bf84b59 AS builder

# Install CGO dependencies for go-sqlite3
# gcc and musl-dev are required for CGO compilation
RUN apk add --no-cache gcc musl-dev

# Set GOPROXY (using default Go proxy)
ENV GOPROXY=https://proxy.golang.org,direct

# Enable CGO (required for go-sqlite3)
ENV CGO_ENABLED=1

WORKDIR /app

# Copy go mod and sum files
COPY go.mod go.sum ./

# Download dependencies with timeout
RUN timeout -s INT 60s go mod download || go mod download

# Copy the source code
COPY . .

# Build the application with CGO enabled
RUN go build -o triggermesh ./cmd/triggermesh

# Stage 2: Create the final image
FROM alpine:3.18

WORKDIR /app

# Copy the binary from the builder stage
COPY --from=builder /app/triggermesh .

# Copy the default configuration file
COPY config.yaml.example ./config.yaml.example

# Expose the port the app runs on
EXPOSE 8080

# Command to run the application
CMD ["./triggermesh", "--config", "./config.yaml"]
