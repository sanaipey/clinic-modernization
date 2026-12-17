# syntax=docker/dockerfile:1
# -----------------------------------------------------------------------------
# Coding-agent environment for the clinic-modernization Target Codebase
# ADAPTED from the LaunchCode course starter (module_1/Dockerfile, committed
# unmodified in 403bcc4). See "Changes from the course starter" below.
#
# Toolchain for this Go / Angular / MySQL project:
#   Go 1.27.5          backend build, vet and tests        (backend/go.mod)
#   Node 26.15.0 + npm Angular 22 build and Vitest tests   (frontend/package.json)
#   MySQL client       inspect the synthetic database      (mariadb-client)
#   Claude Code        the coding agent, version pinned
#
# Build:  docker build -t clinic-agent-starter:0.1.0 .
#   The root .dockerignore sends only backend/ and database/ as build context,
#   and this file copies nothing from it, so .env can never enter the image.
# Run:    mount ONLY the repository at /workspace; never the home directory or
#         the Docker socket. No credentials are set or copied by this file.
#
# Changes from the course starter:
#   - python:3.12-slim base + requirements.txt/pip  -> Go 1.27.5 image (Debian 13);
#     this project has no Python code
#   - Debian nodejs/npm (Node 20, too old for Angular 22) -> Node 26.15.0
#   - Claude Code: unpinned -> 2.1.209 (the version recorded in the v0.1.0 baseline)
#   - removed OpenCode: not used by this project
#   - removed ngrok: it exposes local services to the internet, which this
#     project's rules forbid ("Do not deploy the application publicly")
#   - removed nano and the python/pip aliases
#   - added mariadb-client and Go/Node settings (no telemetry, no auto-download)
#   - base images pinned by digest; runs as a non-root user instead of root
# The production agent image used by compose.yaml is still
# infrastructure/agent/Dockerfile (clinic-agent:0.1.0, extends the course image).
# -----------------------------------------------------------------------------

# Node 26 is copied from the official image rather than installed with curl | sh.
FROM node:26.15.0-trixie-slim@sha256:d1bc497dd8ceb2b022365a924f667bca16d1cfe64079911ede70f426a8346818 AS node

# Base: official Go 1.27.5 on Debian 13 (already includes git, curl, ca-certificates).
FROM golang:1.27.5-trixie@sha256:0927a69e8e51ee2a7c8a9eebd81faf0dc9b363f3192a7e84f8c9b41635565f3c

WORKDIR /workspace

# General course tools kept from the starter (git, curl and ca-certificates are
# already in the base image), plus a MySQL-protocol client for this project.
RUN apt-get update && apt-get install -y --no-install-recommends \
    bash \
    procps \
    mariadb-client \
    && rm -rf /var/lib/apt/lists/*

# Node.js 26.15.0 and npm, side by side in /opt/node.
COPY --from=node /usr/local/bin/node /opt/node/bin/node
COPY --from=node /usr/local/lib/node_modules/npm /opt/node/lib/node_modules/npm
RUN ln -s ../lib/node_modules/npm/bin/npm-cli.js /opt/node/bin/npm \
 && ln -s ../lib/node_modules/npm/bin/npx-cli.js /opt/node/bin/npx

ENV PATH=/opt/node/bin:/usr/local/go/bin:$PATH \
    GOTOOLCHAIN=local \
    GOTELEMETRY=off \
    GOFLAGS=-buildvcs=false \
    NG_CLI_ANALYTICS=false

# Install Claude Code (pinned, so every build gets the same version).
ARG CLAUDE_CODE_VERSION=2.1.209
RUN npm install -g --no-audit --no-fund "@anthropic-ai/claude-code@${CLAUDE_CODE_VERSION}" \
 && npm cache clean --force

# Non-root user. Its Go module cache, npm cache and Claude login live in its home
# directory; mount a named volume at /home/agent/.claude to keep the login.
RUN useradd --create-home --uid 1000 --shell /bin/bash agent \
 && chown agent:agent /workspace

# Student shell quality-of-life improvements (kept from the starter, minus python/pip aliases).
RUN echo 'export PS1="clinic-agent:\\w$ "' >> /home/agent/.bashrc && \
    echo 'alias ll="ls -alF"' >> /home/agent/.bashrc && \
    echo 'alias la="ls -A"' >> /home/agent/.bashrc && \
    echo 'alias l="ls -CF"' >> /home/agent/.bashrc

USER agent

# Fail the build if the toolchain is not what this project expects.
RUN go version | grep -q 'go1.27.5' \
 && node --version | grep -qx 'v26.15.0' \
 && npm --version \
 && mariadb --version \
 && claude --version

CMD ["/bin/bash"]
