# Frontend — Angular 22

See the [root README](../README.md). All commands run in a pinned Node container (no host Node needed):

    ../scripts/frontend.sh npm ci
    ../scripts/frontend.sh npx ng test --watch=false
    ../scripts/frontend.sh npx ng build

Structure: `src/app/core` (API client, models, loading states) · `src/app/shared` (badges,
chart location path, formatting) · `src/app/features` (dashboard, patients) · global styles in `src/styles.css`.
In Docker, nginx (`nginx.conf`) serves the build and proxies `/api` and `/ready` to the Go API.
