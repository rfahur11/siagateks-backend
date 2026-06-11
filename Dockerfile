# syntax=docker/dockerfile:1

# --- STAGE 1: BUILDER ---
FROM golang:1.25-alpine AS builder
WORKDIR /src

# Download dependencies first for build cache.
COPY go.mod go.sum ./
RUN go mod download

# Copy source and build binary.
COPY . .
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o /out/server ./main.go

# --- STAGE 2: RUNTIME ---
FROM alpine:3.20
WORKDIR /app

# Runtime certificates for TLS connections (e.g., Supabase).
RUN apk add --no-cache ca-certificates

# [PENTING HUGGING FACE] Buat user non-root dengan ID 1000
RUN adduser -D -u 1000 user

# Copy binary dari stage builder dan langsung ubah hak miliknya ke 'user'
COPY --from=builder --chown=user:user /out/server /app/server

# Beritahu Docker untuk mengeksekusi perintah selanjutnya sebagai 'user'
USER user

# Hugging Face Spaces Docker apps should listen on 7860.
ENV APP_PORT=7860
EXPOSE 7860

CMD ["/app/server"]