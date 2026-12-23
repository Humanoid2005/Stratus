# --- Build stage: download modules (cached) and compile a static Go binary ---
FROM golang:1.27-alpine AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/coordinator ./cmd/coordinator

# --- Runtime stage: small image, non-root user ---
FROM alpine:3.21
RUN addgroup -S coordinator && adduser -S -G coordinator coordinator
COPY --from=build /out/coordinator /usr/local/bin/coordinator
USER coordinator
ENV PORT=8081
EXPOSE 8081
ENTRYPOINT ["/usr/local/bin/coordinator"]
