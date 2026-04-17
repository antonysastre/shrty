FROM --platform=$BUILDPLATFORM golang:1.21-alpine AS builder

RUN apk add --no-cache git gcc musl-dev

WORKDIR /build

COPY go.mod ./

RUN --mount=type=cache,target=/go/mod \
    --mount=type=cache,target=/go/pkg \
    go mod download

COPY . .

RUN --mount=type=cache,target=/go/mod \
    --mount=type=cache,target=/go/pkg \
    go mod tidy

ARG TARGETOS
ARG TARGETARCH

RUN --mount=type=cache,target=/go/mod \
    --mount=type=cache,target=/go/pkg \
    CGO_ENABLED=1 GOOS=${TARGETOS} GOARCH=${TARGETARCH} \
    go build -ldflags="-w -s" -o server ./cmd/server

FROM alpine:3.19

RUN apk add --no-cache ca-certificates tzdata

RUN addgroup -S app && adduser -S app -G app

WORKDIR /app

RUN mkdir -p /app/data && chown -R app:app /app/data

COPY --from=builder /build/server .

USER app

EXPOSE 8080

HEALTHCHECK --interval=30s --timeout=3s --start-period=5s --retries=3 \
    CMD wget --no-verbose --tries=1 --spider http://localhost:8080/up || exit 1

ENTRYPOINT ["./server"]
