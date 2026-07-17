# syntax=docker/dockerfile:1

# 1) Build the Vue frontend. Vite's outDir is ../backend/dist, which the Go
#    binary embeds via //go:embed, so this must run before the Go build.
FROM node:22-alpine AS frontend
WORKDIR /app
COPY frontend/package.json frontend/package-lock.json ./frontend/
RUN cd frontend && npm ci
COPY frontend/ ./frontend/
RUN cd frontend && npm run build

# 2) Build the Go binary with the frontend embedded.
FROM golang:1.24-alpine AS backend
WORKDIR /app/backend
COPY backend/go.mod ./
RUN go mod download
COPY backend/ ./
COPY --from=frontend /app/backend/dist ./dist
RUN CGO_ENABLED=0 GOOS=linux go build -o /lemme .

# 3) Minimal runtime image.
FROM alpine:latest
WORKDIR /app
RUN mkdir -p /data
COPY --from=backend /lemme ./lemme
EXPOSE 8080
CMD ["./lemme"]
