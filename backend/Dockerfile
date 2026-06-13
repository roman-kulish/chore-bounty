# Stage 1: build frontend
FROM node:20-alpine AS frontend-builder
WORKDIR /app/frontend
COPY frontend/package*.json ./
RUN npm ci
COPY frontend/ ./
RUN npm run build

# Stage 2: build backend
FROM golang:1.23-alpine AS backend-builder
WORKDIR /app
COPY backend/go.mod backend/go.sum ./
RUN go mod download
COPY backend/ ./
# Embed the built frontend into the binary
COPY --from=frontend-builder /app/frontend/dist ./internal/static/dist
RUN CGO_ENABLED=0 GOOS=linux go build -o /chorebounty ./cmd/server

# Stage 3: minimal runtime image
FROM alpine:3.20
RUN apk add --no-cache ca-certificates wget tzdata
WORKDIR /app
COPY --from=backend-builder /chorebounty ./chorebounty
EXPOSE 8080
ENTRYPOINT ["./chorebounty"]
