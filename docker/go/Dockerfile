# ─── Stage 1: deps ────────────────────────────────────────────────────────────
FROM golang:1.26-alpine AS deps
WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download

# ─── Stage 2: builder ─────────────────────────────────────────────────────────
FROM deps AS builder
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-s -w" -o /bin/pbbg ./cmd/pbbg

# ─── Stage 3: dev (hot reload via air) ────────────────────────────────────────
FROM deps AS dev
RUN go install github.com/air-verse/air@latest
WORKDIR /app
COPY . .
CMD ["air", "-c", ".air.toml"]

# ─── Stage 4: final (staging/prod) ────────────────────────────────────────────
FROM gcr.io/distroless/static-debian12 AS final
COPY --from=builder /bin/pbbg /pbbg
EXPOSE 8080
ENTRYPOINT ["/pbbg"]
