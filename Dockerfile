# syntax=docker/dockerfile:1
# check=skip=FromPlatformFlagConstDisallowed
# (constant amd64 is intentional: the course image exists only for linux/amd64, so copied
#  Go/Node binaries must be amd64 regardless of the host architecture)
# -----------------------------------------------------------------------------
# clinic-agent — the ONE coding-agent image for the clinic-modernization Target Codebase
#
# History (see git log -- Dockerfile):
#   403bcc4  LaunchCode module_1 starter copied unmodified
#   0ca3357  starter adapted for Go / Angular / MySQL (standalone, non-root)
#   this     consolidated with the former infrastructure/agent/Dockerfile: the base is
#            the LaunchCode course image so its Claude Code harness is preserved
#
# Changes from the module_1 starter:
#   - python:3.12-slim + requirements.txt/pip -> the LaunchCode course image (pinned by
#     digest), which already provides Claude Code, git, curl, bash and the course harness;
#     this project has no Python code
#   - Debian nodejs/npm (Node 20, too old for Angular 22) -> Node 26.15.0
#   - no npm install of Claude Code: the course image's own Claude Code (2.1.209) is kept
#   - OpenCode, ngrok, nano and the python/pip aliases are NOT added. ngrok exposes local
#     services to the internet, which this project's rules forbid.
#   - added Go 1.27.5, mariadb-client, and Go/Node settings (no telemetry, no auto-download)
#
# PRESERVED unchanged from the course image:
#   - USER (root), WORKDIR (/workspace), ENTRYPOINT (docker-entrypoint.sh), CMD (/bin/bash)
#   - the entrypoint's /claude-auth credential restore/save loop
#   - Claude Code, /root/.claude settings and status line, other global CLIs
# Running as root is an accepted, documented risk (ADR-0009): the course harness needs it.
# Nothing in this file sets or copies credentials. Dockerfile.dockerignore keeps the build
# context empty, so nothing from the repository (including .env) can enter the image.
#
# Build (from repo root):   docker compose --profile agent build agent
# Validate:                 scripts/validate-agent-container.sh
# The course image is published for linux/amd64 only; on Apple Silicon it runs under emulation.
# -----------------------------------------------------------------------------

# Pinned by digest: ":latest" alone could silently change between builds.
# To adopt a newer course image, pull it, read its digest, update this line, rebuild, re-validate.
ARG BASE_IMAGE=us-central1-docker.pkg.dev/hire-human/hire-human-ai/agentic_engineer_1:latest@sha256:afc0e932282e95fdb99f366f3ab9e8452dffe8ab7af22427b9223dcf4a858b2a

# Toolchain sources: official images, pinned by tag AND digest.
FROM --platform=linux/amd64 golang:1.27.5-trixie@sha256:0927a69e8e51ee2a7c8a9eebd81faf0dc9b363f3192a7e84f8c9b41635565f3c AS go
FROM --platform=linux/amd64 node:26.15.0-trixie-slim@sha256:d1bc497dd8ceb2b022365a924f667bca16d1cfe64079911ede70f426a8346818 AS node

FROM ${BASE_IMAGE}

LABEL org.opencontainers.image.title="clinic-agent" \
      org.opencontainers.image.version="0.2.0" \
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
# GOFLAGS=-buildvcs=false: /workspace is owned by the host user, which makes Go's VCS
# stamping fail for root inside the container.
ENV PATH=/opt/node/bin:/usr/local/go/bin:/root/go/bin:/usr/local/bin:/usr/local/sbin:/usr/sbin:/usr/bin:/sbin:/bin \
    GOTOOLCHAIN=local \
    GOTELEMETRY=off \
    GOFLAGS=-buildvcs=false \
    NG_CLI_ANALYTICS=false \
    CLINIC_AGENT_IMAGE_VERSION=0.2.0

# Fail the build if anything is missing or the harness was disturbed.
RUN go version | grep -q 'go1.27.5' \
 && node --version | grep -qx 'v26.15.0' \
 && npm --version \
 && mariadb --version \
 && claude --version \
 && test -x /usr/local/bin/docker-entrypoint.sh \
 && grep -q '/claude-auth' /usr/local/bin/docker-entrypoint.sh \
 && test -f /root/.claude/settings.json

# USER, WORKDIR, ENTRYPOINT and CMD are intentionally NOT redeclared: they are
# inherited unchanged from the course image.
