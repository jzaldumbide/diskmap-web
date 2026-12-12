FROM --platform=$BUILDPLATFORM golang:1.23-alpine AS builder

ARG TARGETOS=linux
ARG TARGETARCH=amd64

WORKDIR /src
COPY go.mod ./
COPY *.go ./
COPY static ./static

RUN CGO_ENABLED=0 GOOS=$TARGETOS GOARCH=$TARGETARCH go build -ldflags="-s -w" -o /out/diskmap-web .

FROM alpine:3.20

LABEL org.opencontainers.image.source="https://github.com/jzaldumbide/diskmap-web" \
      org.opencontainers.image.description="DiskMap Web — GrandPerspective-style Cushion Treemap Disk Analyzer for QNAP & NAS"

RUN apk add --no-cache tzdata ca-certificates
WORKDIR /app
COPY --from=builder /out/diskmap-web /app/diskmap-web
RUN mkdir -p /data

ENV DISKMAP_PORT=8790 \
    DISKMAP_DATA_DIR=/data

EXPOSE 8790

ENTRYPOINT ["/app/diskmap-web"]
