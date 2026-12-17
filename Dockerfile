# syntax=docker/dockerfile:1

FROM --platform=$BUILDPLATFORM golang:1.23-alpine AS builder

ARG TARGETOS
ARG TARGETARCH
ARG VERSION=dev

WORKDIR /src

COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN CGO_ENABLED=0 GOOS=${TARGETOS} GOARCH=${TARGETARCH} \
    go build -trimpath \
    -ldflags "-s -w -X github.com/whiteye8780/specgate/internal/cli.Version=${VERSION}" \
    -o /out/specgate ./cmd/specgate

FROM gcr.io/distroless/static:nonroot

COPY --from=builder /out/specgate /usr/local/bin/specgate

WORKDIR /workspace

ENTRYPOINT ["specgate"]
CMD ["--help"]
