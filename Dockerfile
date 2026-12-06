FROM golang:1.26.4-alpine AS builder

WORKDIR /src

COPY go.mod go.sum ./
RUN go mod download

COPY api/ ./api/
COPY cmd/ ./cmd/
COPY internal/ ./internal/
COPY migrations/ ./migrations/

RUN CGO_ENABLED=0 go build -o /out/catalog-service ./cmd/http

FROM alpine:3.23

WORKDIR /app

COPY --from=builder /out/catalog-service /app/catalog-service

USER 10001:10001

EXPOSE 8080 9090

ENTRYPOINT ["/app/catalog-service"]
