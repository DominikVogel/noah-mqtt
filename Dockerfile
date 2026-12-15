# Build stage: compiles natively on the build host and cross-compiles for the target platform
FROM --platform=$BUILDPLATFORM golang:1.24-alpine AS builder

ARG TARGETOS
ARG TARGETARCH
ARG VERSION=docker
ARG COMMIT=none

RUN apk add --no-cache ca-certificates

# Set working directory to /app
WORKDIR /app

# Install dependencies
COPY go.mod go.sum ./
RUN go mod download

# Build the application (static binary, required for the scratch image)
COPY . .
RUN CGO_ENABLED=0 GOOS=$TARGETOS GOARCH=$TARGETARCH \
    go build -ldflags "-s -w -X main.version=${VERSION} -X main.commit=${COMMIT}" \
    -o noah-mqtt ./cmd/noah-mqtt

# scratch image to run
FROM scratch

# Copy built binaries
COPY --from=builder /app/noah-mqtt /noah-mqtt
COPY LICENSE /
COPY passwd /etc/passwd
COPY --from=builder /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/

# Set permissions and entry point
USER gouser
ENTRYPOINT ["/noah-mqtt"]
