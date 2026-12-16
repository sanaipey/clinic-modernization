# syntax=docker/dockerfile:1
# -----------------------------------------------------------------------------
# Go API image — multi-stage build
#   deps    : download modules once (cached layer)
#   test    : source + toolchain; used by the integration-test runner service
#   build   : compile a static binary
#   runtime : distroless, non-root, no shell/package manager (minimal attack surface)
# Build context is the repository root (see compose.yaml) so the test stage can
# read database/ migration and seed files.
# -----------------------------------------------------------------------------
ARG GO_VERSION=1.27.5

FROM golang:${GO_VERSION}-alpine AS deps
WORKDIR /src/backend
COPY backend/go.mod backend/go.sum ./
RUN go mod download && go mod verify

FROM deps AS test
COPY backend/ ./
COPY database/ /src/database/
# Run as an unprivileged user; caches live under /tmp.
ENV GOCACHE=/tmp/go-build HOME=/tmp GOTELEMETRY=off CGO_ENABLED=0
RUN go vet ./... && go vet -tags=integration ./... \
    && chown -R 65532:65532 /go/pkg/mod
USER 65532:65532
CMD ["go", "test", "-count=1", "-tags=integration", "-v", "./internal/repository/mysql/"]

FROM deps AS build
COPY backend/ ./
ARG VERSION=dev
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath \
      -ldflags "-s -w -X main.version=${VERSION}" \
      -o /out/workbench-api ./cmd/api

FROM gcr.io/distroless/static-debian12:nonroot AS runtime
COPY --from=build /out/workbench-api /usr/local/bin/workbench-api
USER nonroot:nonroot
EXPOSE 8081
HEALTHCHECK --interval=10s --timeout=4s --start-period=5s --retries=3 \
  CMD ["/usr/local/bin/workbench-api", "-healthcheck"]
ENTRYPOINT ["/usr/local/bin/workbench-api"]
