# Scrutiny API

Scrutiny now documents its HTTP API from a canonical OpenAPI specification:

- OpenAPI spec: [openapi.yaml](./openapi.yaml)
- Swagger UI: [swagger-ui.html](./swagger-ui.html)
- Served Swagger UI path: `/docs/api`
- Served OpenAPI path: `/api/docs/openapi.yaml`
- Default auth behavior: both served docs routes require auth unless `web.docs.public=true`

## Scope

The spec covers the current `/api/*` routes registered in [webapp/backend/pkg/web/server.go](../webapp/backend/pkg/web/server.go).

That includes:

- authentication and session login
- health and diagnostics
- device registration, uploads, details, self-test history, actions, and performance
- settings, SMART overrides, and notification URLs
- replacement-risk metadata, including consumer ATA profile usage
- report generation and report history
- JSON export of device details and history
- filesystem capacity
- ZFS pools
- Btrfs filesystems
- MDADM arrays
- Prometheus metrics

## Auth Model

Scrutiny uses Bearer authentication when `web.auth.enabled` is on.

- Public routes: `/api/health`, `/api/auth/status`, `/api/auth/login`, `/api/version`
- Docs routes: `/docs/api` and `/api/docs/openapi.yaml` are protected when authentication is on, unless `web.docs.public=true`
- Protected routes: all other `/api/*` routes
- Metrics route: `/api/metrics` may accept the general auth token or the dedicated metrics token, depending on configuration

Named tokens (`POST /api/settings/tokens`) carry one scope: `read` for endpoints that only read data, `collector` for collector uploads and registration, `admin` for everything. The master token and session JWTs are admin. A token without the needed scope gets HTTP 403. See [AUTH.md](./AUTH.md) for configuration, the per-scope route list, and deployment details.

## Versioning and Stability

- `GET /api/version` returns the release `version`, the `api_version` (the major version of this contract, also `info.version` in the spec), and `auth_required`. Authenticated requests also get a `capabilities` object. Clients should read capability flags from it instead of inferring them from settings responses.
- Paths documented in the spec are stable within an API major version. Fields are only added, never removed or retyped.
- A deprecation is announced one minor release before the change ships in the next major.
- A Go test (`TestRoutesMatchOpenAPI`) compares the routes registered in `server.go` with the paths in the spec and fails on any difference.

To show Scrutiny data on another screen or in another dashboard, see [EXTERNAL_DASHBOARDS.md](./EXTERNAL_DASHBOARDS.md).

## Notes

- The OpenAPI document is the source of truth. Do not add new standalone API tables elsewhere in the repo.
- Some collector payloads are intentionally documented as structured objects with representative fields because the backend accepts large collector-origin JSON models.
- `GET /api/device/{id}/selftest` returns ATA SMART self-test history already recorded during normal SMART uploads, plus additive `data.health` metadata for the newest result and retained failure history. Each entry preserves raw `lifetime_hours` and includes nullable `effective_lifetime_hours`; null means the absolute power-on age could not be resolved. Results follow newest observed controller log order, rather than raw lifetime values. The separate `POST /api/device/{id}/selftest` route remains reserved for future ingestion work.
- Notification URL endpoints cover existing Shoutrrr syntax, explicit `apprise+...` targets, `script://` targets, and raw `http(s)` webhooks.
- The replacement-risk endpoint includes ATA-specific metadata describing whether a bundled consumer-drive profile was enabled and applied for that score, plus provenance fields (source, sample count, match method, catalog version) when a profile is applied. `consumer_drive_profile_applied` reports a match only; `consumer_drive_profile_observed_thresholds` reports whether that profile carries the observed-threshold buckets that replace Backblaze-derived failure rates, which is the field the web UI gates its failure-rate attribution on.
- `GET /api/device/{id}/drive-profile` is a debug surface reporting the full consumer-drive profile match path: match method, confidence gate result, applied overrides, and fallback reason. Its `observed_threshold_attributes` lists which attribute IDs the profile supplies buckets for, so it is the per-attribute form of the replacement-risk endpoint's `consumer_drive_profile_observed_thresholds` boolean.
- For operator-facing behavior and the global opt-out setting, see [CONSUMER_DRIVE_PROFILES.md](./CONSUMER_DRIVE_PROFILES.md).
- If a route is added or changed in `server.go`, update `openapi.yaml` in the same change.
