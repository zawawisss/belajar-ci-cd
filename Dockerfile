# syntax=docker/dockerfile:1

# ---------- stage 1: build ----------
FROM golang:1.27-alpine AS build
WORKDIR /src

# cache dependency dulu, supaya layer ini tidak rebuild tiap kode berubah
COPY go.mod go.sum ./
RUN go mod download

COPY . .

# CGO_ENABLED=0 -> static binary, bisa jalan di image minimal
RUN CGO_ENABLED=0 GOOS=linux go build \
    -trimpath -ldflags="-s -w" \
    -o /out/server ./gin

# ---------- stage 2: runtime ----------
FROM alpine:3.20
RUN apk add --no-cache ca-certificates tzdata \
    && adduser -D -u 10001 app

WORKDIR /app
COPY --from=build /out/server /app/server

ENV GIN_MODE=release
EXPOSE 8080
USER app
ENTRYPOINT ["/app/server"]
