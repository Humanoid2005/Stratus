# --- Build stage: compile a static Go binary ---
FROM golang:1.27-alpine AS build
WORKDIR /src
COPY go.mod go.sum* ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/worker ./cmd/worker

# --- Runtime stage: small image, non-root user, persistent /data ---
FROM alpine:3.21
RUN addgroup -S worker && adduser -S -G worker worker \
    && mkdir -p /data && chown worker:worker /data
COPY --from=build /out/worker /usr/local/bin/worker
USER worker
ENV PORT=9000 \
    WORKER_DATA_DIR=/data
VOLUME ["/data"]
EXPOSE 9000
ENTRYPOINT ["/usr/local/bin/worker"]
