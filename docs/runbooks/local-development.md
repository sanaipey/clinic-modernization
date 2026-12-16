# Operational runbook — local development

All commands run from the repository root. Container names are prefixed `clinic-modernization-`.

## 1. Startup

```bash
cp .env.example .env
```

Edit `.env` and replace both `change-me` passwords, for example with `openssl rand -hex 24`. Only do this the first time.

```bash
docker compose up -d --build
```

```bash
docker compose ps
```

Every service should show `(healthy)`. Startup order is enforced by health checks:
`mysql` (healthy only after the schema, seed and read-only user exist) → `api` → `frontend`.
The first-ever start takes about 20 seconds for MySQL initialization.

UI: <http://127.0.0.1:8080> · API: <http://127.0.0.1:8081>

## 2. Shutdown

```bash
docker compose down
```

This stops and removes the containers and networks. **Data is kept** in the volume.

```bash
docker compose stop
```

This stops the containers but keeps them.

`docker compose down -v` also deletes the database volume. Prefer the guarded reset script in §7.

## 3. Health checks

```bash
curl -s http://127.0.0.1:8081/health
```

Liveness. It doesn't touch the DB.

```bash
curl -s http://127.0.0.1:8081/ready
```

Readiness. Returns 503 if the DB is unreachable.

```bash
curl -s http://127.0.0.1:8080/nginx-health
```

The frontend's own liveness check.

```bash
docker inspect clinic-modernization-mysql-1 -f '{{.State.Health.Status}}'
```

## 4. Logs

```bash
docker compose logs -f api
```

The API writes JSON lines: request_id, method, route pattern, status, duration.

```bash
docker compose logs --tail 50 mysql
```

```bash
docker compose logs frontend
```

To follow one request, search the logs for the `request_id`, which is also returned in the
`X-Request-ID` header and in error bodies. Logs intentionally contain **no patient data**.

## 5. Inspect containers, networks, volumes

```bash
docker compose ps
```

```bash
docker inspect clinic-modernization-api-1 -f 'user={{.Config.User}} readonly={{.HostConfig.ReadonlyRootfs}}'
```

```bash
docker network ls --filter name=clinic-modernization
```

```bash
docker network inspect clinic-modernization_data_net -f '{{.Internal}} {{range .Containers}}{{.Name}} {{end}}'
```

```bash
docker volume inspect clinic_modernization_mysql_data
```

## 6. Database connectivity

MySQL has **no host port**. Connect from inside its container as the read-only account:

```bash
docker compose exec mysql sh -c 'MYSQL_PWD="$WORKBENCH_DB_PASSWORD" mysql -u"$WORKBENCH_DB_USER" "$MYSQL_DATABASE"'
```

Example query once connected: `SELECT COUNT(*) FROM patients;`

Troubleshooting:

| Symptom | Likely cause | Fix |
|---|---|---|
| `mysql` stuck in `starting` or `unhealthy` | First init still running, or the init script failed | `docker compose logs mysql`. Look for `003_app_user.sh` or SQL errors. |
| `api` restarting, `/ready` 503 | Wrong `WORKBENCH_DB_PASSWORD`, or `.env` changed after the volume was initialized | The DB password is fixed at first init. Either restore the old value or reset (§7). |
| Compose error `set MYSQL_ROOT_PASSWORD in .env` | `.env` missing | `cp .env.example .env` and set the values |
| Port already in use | Another service is on 8080 or 8081 | Change `FRONTEND_HOST_PORT` or `API_HOST_PORT` in `.env` |
| UI shows "API could not be reached" | `api` not healthy | `docker compose ps`, `docker compose logs api` |

## 7. Safely reset the synthetic database

```bash
scripts/reset-synthetic-db.sh
```

This asks you to type `reset`.

The script removes **only** the volume `clinic_modernization_mysql_data`, after checking that it
belongs to the `clinic-modernization` compose project and isn't used by other containers. It then
re-initializes from the committed migration and seed files. Because the seed is deterministic,
the result is identical every time.

To change the seed data, edit the generator in `backend/internal/seed` and regenerate:

```bash
cd backend && go run ./cmd/seedgen
```

Then reset as above. The unit test `TestCommittedSeedFileMatchesGenerator` will fail if
the SQL file and the generator disagree.

## 8. Testing

| What | Command |
|---|---|
| Everything without a DB | `scripts/validate.sh` |
| Everything plus MySQL integration | `scripts/validate.sh --integration` |
| Go unit tests | `cd backend && go test ./...` |
| MySQL integration only | `scripts/test-integration.sh` |
| Angular tests | `scripts/frontend.sh npx ng test --watch=false` |
| Angular build | `scripts/frontend.sh npx ng build` |
| Agent container self-check | `scripts/validate-agent-container.sh` |

The coding-agent container has its own runbook: [agent-container.md](agent-container.md).

## 9. Filesystem writes you should know about
- `./.cache/` holds Go build and module caches when Go runs on the host (git-ignored).
- `frontend/node_modules/` is installed **inside a Linux container**. If you later run npm natively on macOS, delete it and reinstall.
- `frontend/dist/` and `frontend/.angular/` are build outputs (git-ignored).
- Docker stores images, build cache and the named volume in Docker Desktop's VM.
  Run `docker system df` to see usage.
