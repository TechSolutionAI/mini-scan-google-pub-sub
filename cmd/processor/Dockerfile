FROM golang:1.20 AS builder

WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download && go mod verify
COPY . .
RUN CGO_ENABLED=0 go build -o processor ./cmd/processor

FROM alpine
RUN apk add --no-cache ca-certificates
WORKDIR /app
COPY --from=builder /src/processor .
RUN mkdir -p /data
CMD ["/app/processor"]