# syntax=docker/dockerfile:1
# -----------------------------------------------------------------------------
# Angular frontend image — multi-stage build
#   build   : Node LTS, reproducible install from package-lock.json (npm ci)
#   runtime : unprivileged nginx (UID 101) serving static files + /api proxy
# -----------------------------------------------------------------------------
FROM node:26.15.0-alpine AS build
WORKDIR /app
ENV NG_CLI_ANALYTICS=false CI=true
COPY package.json package-lock.json ./
RUN npm ci --no-audit --no-fund
COPY . .
RUN npx ng build --configuration production

FROM nginxinc/nginx-unprivileged:1.30.6-alpine AS runtime
COPY nginx.conf /etc/nginx/conf.d/default.conf
COPY --from=build /app/dist/clinic-web/browser /usr/share/nginx/html
USER 101
EXPOSE 8080
HEALTHCHECK --interval=10s --timeout=3s --start-period=5s --retries=3 \
  CMD wget -q -O /dev/null http://127.0.0.1:8080/nginx-health || exit 1
