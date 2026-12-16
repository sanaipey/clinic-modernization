# syntax=docker/dockerfile:1
# check=skip=FromPlatformFlagConstDisallowed
# (constant amd64 is intentional: the course image exists only for linux/amd64, so copied
#  Go/Node binaries must be amd64 regardless of the host architecture)
# -----------------------------------------------------------------------------
# clinic-agent — coding-agent image for the clinic-modernization Target Codebase
#
# EXTENDS the LaunchCode course image and PRESERVES its harness unchanged:
#   - USER (root), WORKDIR (/workspace), ENTRYPOINT (docker-entrypoint.sh), CMD (/bin/bash)
#   - the entrypoint's /claude-auth credential restore/save loop
#   - Claude Code (native binary), /root/.claude settings and status line, other global CLIs
# Nothing in this file sets or copies credentials.
#
# ADDS only what this codebase needs:
#   - Go 1.27.5 toolchain            (/usr/local/go)      backend build/test
#   - Node.js 26.15.0 + npm          (/opt/node)          Angular 22 requires Node ^22.22.3 || ^24.15 || >=26;
#                                                         the base image ships Debian's Node 20 (/usr/bin/node, left in place)
#   - mariadb-client (Debian 13)     (mysql/mariadb CLI)  inspect the synthetic MySQL from the agent
#
# Build (from repo root):   docker compose --profile agent build agent
#   (equivalent: docker build --platform linux/amd64 -t clinic-agent:0.1.0 infrastructure/agent)
# The course image is published for linux/amd64 only; on Apple Silicon it runs under emulation.
# -----------------------------------------------------------------------------

# Pinned by digest: ":latest" alone could silently change between builds.
# To adopt a newer course image, pull it, read its digest, update this line, rebuild, re-validate.
ARG BASE_IMAGE=us-central1-docker.pkg.dev/hire-human/hire-human-ai/agentic_engineer_1:latest@sha256:afc0e932282e95fdb99f366f3ab9e8452dffe8ab7af22427b9223dcf4a858b2a

FROM --platform=linux/amd64 golang:1.27.5-trixie AS go
FROM --platform=linux/amd64 node:26.15.0-trixie-slim AS node

FROM ${BASE_IMAGE}

LABEL org.opencontainers.image.title="clinic-agent" \
      org.opencontainers.image.version="0.1.0" \
      org.opencontainers.image.description="LaunchCode coding-agent image with Go, Node and MySQL client for the clinic-modernization codebase (synthetic data only)"

# Go: the toolchain directory is self-contained; copying it avoids curl|sh installers.
COPY --from=go /usr/local/go /usr/local/go

# Node 26 side-by-side in /opt/node. Only node + npm are copied; the node image's
# /usr/local/bin (which contains its own docker-entrypoint.sh) is NOT copied, so the
# course entrypoint cannot be overwritten.
COPY --from=node /usr/local/bin/node /opt/node/bin/node
COPY --from=node /usr/local/lib/node_modules/npm /opt/node/lib/node_modules/npm
RUN ln -s ../lib/node_modules/npm/bin/npm-cli.js /opt/node/bin/npm \
 && ln -s ../lib/node_modules/npm/bin/npx-cli.js /opt/node/bin/npx

# MySQL-protocol client from Debian (MariaDB client, compatible with MySQL 8.4 for basic use).
RUN apt-get update \
 && apt-get install -y --no-install-recommends mariadb-client \
 && rm -rf /var/lib/apt/lists/*

# Put the added toolchains first. GOTOOLCHAIN=local: never auto-download a different Go.
ENV PATH=/opt/node/bin:/usr/local/go/bin:/root/go/bin:/usr/local/bin:/usr/local/sbin:/usr/sbin:/usr/bin:/sbin:/bin \
    GOTOOLCHAIN=local \
    GOTELEMETRY=off \
    NG_CLI_ANALYTICS=false \
    CLINIC_AGENT_IMAGE_VERSION=0.1.0

# Fail the build if anything is missing or the harness was disturbed.
RUN go version | grep -q 'go1.27.5' \
 && node --version | grep -q '^v26\.15\.0$' \
 && npm --version \
 && mariadb --version \
 && claude --version \
 && test -x /usr/local/bin/docker-entrypoint.sh \
 && grep -q '/claude-auth' /usr/local/bin/docker-entrypoint.sh \
 && test -f /root/.claude/settings.json

# USER, WORKDIR, ENTRYPOINT and CMD are intentionally NOT redeclared: they are
# inherited unchanged from the course image.
