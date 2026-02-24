# ---------- Stage 1: Builder ----------
FROM golang:1.25-alpine AS builder

WORKDIR /app

# Install certificates (for HTTPS and Postgres)
RUN apk add --no-cache ca-certificates

COPY go.mod go.sum ./
RUN go mod download

COPY . .

# Static build
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 \
    go build -o app ./server/cmd


# ---------- Stage 2: Runtime ----------
FROM scratch

WORKDIR /app

# copy certificates
COPY --from=builder /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/

# Copy binary
COPY --from=builder /app/app .

EXPOSE 8080

CMD ["./app"]