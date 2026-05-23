FROM golang:1.24-alpine AS builder
WORKDIR /app
RUN apk add --no-cache gcc musl-dev git
COPY go.mod go.sum ./
COPY . .
RUN if [ ! -d "vendor" ]; then go mod download; fi
ARG TARGETARCH
RUN CGO_ENABLED=0 GOOS=linux GOARCH=${TARGETARCH:-arm64} go build -o pension-service ./cmd

FROM alpine:3.19
WORKDIR /app
RUN apk add --no-cache ca-certificates tzdata
COPY --from=builder /app/pension-service .
RUN mkdir -p uploads
EXPOSE 8081
CMD ["./pension-service"]
