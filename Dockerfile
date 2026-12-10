# syntax=docker/dockerfile:1

# Pinned multi-arch base images matching go.mod (Go 1.27.3) for reproducible builds.
ARG BUILDPLATFORM
FROM --platform=$BUILDPLATFORM golang:1.27.3-bookworm@sha256:dc0963f32053e4bc451d24d87e3892d42d01021b61f093e98eb95c0352bb84b0 AS builder-base

WORKDIR /src

# Download and verify module dependencies before copying source for layer caching.
COPY go.mod go.sum ./
RUN go mod download && go mod verify

COPY cmd ./cmd
COPY internal ./internal
COPY pkg ./pkg

FROM builder-base AS build-api
ARG TARGETOS=linux
ARG TARGETARCH
RUN CGO_ENABLED=0 GOOS=${TARGETOS} GOARCH=${TARGETARCH} \
    go build -trimpath -buildvcs=false -ldflags="-s -w" \
    -o /out/gojudge ./cmd/gojudge

FROM builder-base AS build-orchestrator
ARG TARGETOS=linux
ARG TARGETARCH
RUN CGO_ENABLED=0 GOOS=${TARGETOS} GOARCH=${TARGETARCH} \
    go build -trimpath -buildvcs=false -ldflags="-s -w" \
    -o /out/orchestrator ./cmd/orchestrator

# Minimal non-root runtime image with CA certificates (needed for outbound HTTPS such as Auth0 JWKS).
FROM gcr.io/distroless/static-debian12:nonroot@sha256:afa5c872c891853ca7fcf1f12c3edb23f7eeef36189728842dd51042ff57f7ab AS api
LABEL org.opencontainers.image.title="gojudge-api" \
      org.opencontainers.image.description="GoJudge API service container image" \
      org.opencontainers.image.source="https://github.com/ITA-Internship/GoJudge"
WORKDIR /app
COPY --from=build-api --chown=nonroot:nonroot /out/gojudge /app/gojudge
USER nonroot:nonroot
EXPOSE 8080
ENTRYPOINT ["/app/gojudge"]

FROM gcr.io/distroless/static-debian12:nonroot@sha256:afa5c872c891853ca7fcf1f12c3edb23f7eeef36189728842dd51042ff57f7ab AS orchestrator
LABEL org.opencontainers.image.title="gojudge-orchestrator" \
      org.opencontainers.image.description="GoJudge orchestrator service container image" \
      org.opencontainers.image.source="https://github.com/ITA-Internship/GoJudge"
WORKDIR /app
COPY --from=build-orchestrator --chown=nonroot:nonroot /out/orchestrator /app/orchestrator
USER nonroot:nonroot
ENTRYPOINT ["/app/orchestrator"]
