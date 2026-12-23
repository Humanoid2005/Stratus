# Build context: the repository root (see docker-compose.yml), so the client can be built here.

# --- Build stage: install client dependencies (cached), then build the static UI into dist/ ---
FROM node:22-alpine AS build
WORKDIR /app
COPY client/package.json client/package-lock.json ./
RUN npm ci
COPY client/ ./
RUN npm run build

# --- Runtime stage: nginx serves dist/ and proxies /api to the Request Service ---
FROM nginx:1.27-alpine
COPY nginx/nginx.conf /etc/nginx/conf.d/default.conf
COPY --from=build /app/dist /usr/share/nginx/html
EXPOSE 80
HEALTHCHECK --interval=10s --timeout=3s --retries=3 CMD wget -qO- http://127.0.0.1/nginx-health || exit 1
