# Upgrading to Scrutiny 2.0

## Before you upgrade

1. Record the image versions, device mappings and collector schedules that work today.
2. Check the minimum version below. Stop Scrutiny and take a consistent backup of the
   configuration, generated secrets, SQL database and InfluxDB data. Verify the backup
   before you start the new version.
3. Review the notification and reverse proxy changes below. Start the web server before
   separate collectors. Keep the backup until you have verified new readings.

If you need to stay on 1.x, replace the `latest` tag on `ghcr.io/starosdev/scrutiny`
with `1`. For a specific image, keep its suffix. The available tags are `1-omnibus`,
`1-web`, `1-collector`, `1-collector-omnibus`, `1-collector-zfs`, `1-collector-mdadm`,
`1-collector-btrfs` and `1-collector-performance`. Pin each service before pulling.
Changing the image tag cannot reverse a database migration. For rollback, stop the new
services and restore the matching data, configuration and previous images together.

Do not start 1.x on InfluxDB data that 2.0 has used, unless you first set these values:

- `SCRUTINY_WEB_INFLUXDB_RETENTION_DAILY=2419200`,
  `SCRUTINY_WEB_INFLUXDB_RETENTION_WEEKLY=8467200` and
  `SCRUTINY_WEB_INFLUXDB_RETENTION_MONTHLY=96768000`. Without them, 1.x applies its shorter
  defaults (15 days, 9 weeks and 25 months) at the first start, and InfluxDB permanently deletes the
  older readings. If you set your own retention values, keep those instead.
- `SCRUTINY_WEB_INFLUXDB_TOKEN`, if 2.0 generated the InfluxDB token. Use the value in
  `/opt/scrutiny/config/.influxdb-token`. 1.x does not read that file.

## Minimum upgrade-from version

The minimum upgrade-from version is **1.70.0**. A SQLite database last migrated by an older
Scrutiny release is refused at startup, before anything is written to it. The error names the
newest migration the database has, and the server exits.

To upgrade an older database:

1. Run the latest 1.76.x release on the database once, until the log shows
   `Database migration completed successfully`.
2. Stop it.
3. Start 2.0.

The check uses migration IDs, not version strings: a database must hold `m20260823000000`, the
last schema migration in 1.70.0. 1.69.2 carries the same migrations, so a 1.69.2 database is
accepted too.

Other cases:

- A new installation creates the current schema directly and records every historical migration
  as applied. It no longer runs the migration history.
- A database from AnalogJ/scrutiny (any release up to 0.9.5) is not affected by the minimum. It
  still runs the full migration history, including the 0.9.x identity repair.
- PostgreSQL support started in 1.76.0, so every PostgreSQL database is already past the minimum.

Three schema changes run on upgrade from 1.82.0:

- `api_tokens.scope` no longer has a default. The old default, `full`, was never a valid scope,
  so a token holding it could not authenticate. Such tokens are left as they are, so no token
  gains access it did not have. Delete them with `DELETE /api/settings/tokens/{id}` ([AUTH.md](AUTH.md)).
- `devices.auto_archived` is new. It is `true` when the missed-ping monitor archived the device
  (`web.devices.auto_archive_stale_days`) and `false` when a person did. Devices archived before
  2.0 count as archived by a person.
  After 2.0.0, a device the monitor archived is unarchived when it reports again. A device
  a person archived stays archived.
- `devices.replacement_risk_score` is new. It holds the score from the drive's last report, so
  the list shows no risk level until the drive reports again.

## Authentication is optional

`web.auth.enabled` still defaults to `false`, as in 1.x. Anyone who can reach the server can then use every endpoint, and the server logs a warning at every start. To require a Bearer token, set `SCRUTINY_WEB_AUTH_ENABLED=true` (or `web.auth.enabled: true`). Health, version, auth status and login stay public. Full reference: [AUTH.md](AUTH.md).

**If you ran a 2.0 beta:** the betas required a token by default. Set `SCRUTINY_WEB_AUTH_ENABLED=true` to keep that. A token on its own has no effect.

| Deployment | What happens at the first start with authentication on | What you do |
|---|---|---|
| Omnibus (`latest-omnibus`) | If `web.auth.token` is empty, the server generates a token and saves it to `/opt/scrutiny/config/.auth-token` (mode 0600). The collectors in the container read that file. The log names the file and never prints the token. | Read the token with `docker exec <container> cat /opt/scrutiny/config/.auth-token` and use it on the login page. The config volume must be writable. |
| Hub/spoke (`latest-web` plus collectors) | The web container exits with an error naming `web.auth.token`. | Set `SCRUTINY_WEB_AUTH_TOKEN` on the web container and `COLLECTOR_API_TOKEN` to the same value on every collector. |
| Already using `web.auth.enabled: true` in 1.x | Unchanged. | Nothing. |

The JWT signing secret is also saved (`/opt/scrutiny/config/.jwt-secret`) when `web.auth.jwt_secret` is empty, so logged-in sessions survive restarts.

If you set your own `SCRUTINY_WEB_AUTH_TOKEN` on an omnibus container, the bundled collectors use it automatically unless you set a separate collector token. For remote collectors you can use a named token with the `collector` scope.

With authentication on, Prometheus also needs a token. A scrape of `/api/metrics` without one gets HTTP 401. Set
`web.metrics.token` and use the same value as `bearer_token` in the scrape configuration. See
[AUTH.md](AUTH.md#prometheus-metrics-authentication).

Related changes in the same release:

- `web.listen.trusted_proxies` (new, default empty): the login rate limiter no longer trusts `X-Forwarded-For` from arbitrary clients. Behind a reverse proxy, list the proxy's IP or CIDR here; until you do, logs and the rate limiter see the proxy address.
- `web.listen.max_body_bytes` (new, default 16 MiB): larger request bodies get HTTP 413. The value is a whole number of bytes. The server does not start with a value such as `16MB`.
- Debug logs no longer include the request and response bodies of the sign-in and settings routes, because they hold passwords, tokens and notification URLs. Logs from 1.x may contain them.
- `web.secrets.dir` (new, default `/opt/scrutiny/config`): where generated secrets are saved.

## Find your drives

The [drive register](../README.md#smart-dashboard-navigation) opens by default. **Drives** lists failures across hosts first. Select a drive to check **Evidence**. For the grouped dashboard, select **Cards** from the drive views menu. On a phone, open that menu beside **Filter**.

To keep the previous interface, save open forms and select **Switch to Classic** from the three-dot menu on desktop or **More** on a phone. The page reloads. Select **Use new UI** in the Classic header to return. This preference uses browser storage for the current installation. Clearing site data restores the default. Switching layouts leaves the server version, database and shared settings unchanged.

Existing drive and storage bookmarks still work. The new **Storage > All storage** page has no Classic equivalent, so switching there opens the Classic dashboard. Check **Settings > Navigation** for hidden storage and workload links. Use **More > Settings** on a phone.

## Check inactive notification channels

Open **Settings > Notification Channels**. Inactive database entries show **Delivery disabled**
and a reason. The list API includes `skip_reason` for those entries. Scrutiny skips them for
alerts and heartbeats. For an `apprise+` target that starts with a dash after the prefix,
add and test a valid replacement URL before you remove the old entry.

### Script URLs are config-file only

`script://` notification URLs can no longer be added through the UI or API. `POST /api/settings/notify-urls` returns HTTP 400 for them, and the per-URL test endpoint refuses a stored one. A script URL runs a program on the host, so it is now accepted only from the `notify.urls` setting in `scrutiny.yaml` (or `SCRUTINY_NOTIFY_URLS`).

Script URLs already stored in the database are skipped when notifications are sent. The server logs a warning each time it skips one, and keeps the row until you remove it. To keep using a script target:

1. Verify the original script path and arguments from a trusted source. The UI can mask parts of the URL.
2. Add it to `notify.urls` in `scrutiny.yaml`.
3. Restart Scrutiny. Verify delivery, then delete the stored entry.

## Report PDF directory is config-only

The `report_pdf_path` dashboard setting is removed from the settings API. PDF reports are written to `web.reports.path` (default `/opt/scrutiny/reports`, env `SCRUTINY_WEB_REPORTS_PATH`). If your database holds a custom `report_pdf_path`, it is ignored and the server logs one warning naming the new setting. `GET /api/reports/history` no longer returns a `path` field (server filesystem paths); it returns `name`, `size`, and `mod_time`.

## Generated InfluxDB credentials

The well-known InfluxDB admin token (`scrutiny-default-admin-token`) and password (`password12345`) are no longer the defaults. `web.influxdb.token` and `web.influxdb.init_password` now default to empty.

| Situation | What happens | What you do |
| --- | --- | --- |
| New install (InfluxDB has no data) | Scrutiny generates a token and an admin password, onboards InfluxDB with them, and saves them in `web.secrets.dir` (default `/opt/scrutiny/config`) as `.influxdb-token` and `.influxdb-password`, mode 0600. The log names the files and never prints the values. | Keep the config volume with the InfluxDB volume. The password is only needed to sign in to the InfluxDB UI. |
| New install with `web.influxdb.token` or `web.influxdb.init_password` set | Your values are used for onboarding and nothing is written to disk for them. | Nothing. |
| Existing install, InfluxDB already onboarded, `web.influxdb.token` set | Unchanged. | Nothing. If the value is the old default, a warning asks you to rotate it. |
| Existing install onboarded with the old default (no token setting) | Scrutiny keeps using the legacy default token so nothing is lost. It logs a warning at every start. | Rotate the token (below). |
| Fresh start of Scrutiny against an InfluxDB that already has data but no `.influxdb-token` | Same as the line above: the legacy token is tried. | If InfluxDB was onboarded with another token, set `SCRUTINY_WEB_INFLUXDB_TOKEN`. |
| Old InfluxDB data restored next to a 2.0 `.influxdb-token` (or a config volume restored without the matching InfluxDB data) | The saved token does not match the data, InfluxDB answers 401, and Scrutiny logs an error that names the token source (`config`, `saved file`, or `legacy default`) and never the value. | Set `SCRUTINY_WEB_INFLUXDB_TOKEN` to a valid token for that InfluxDB, or delete `.influxdb-token` to try the legacy default. |

Existing installs are not broken: the legacy token stays valid for as long as you keep the InfluxDB data, and no command or setting is required to upgrade. If first-time setup cannot write the config directory, Scrutiny stops with an error that names `web.influxdb.token`; make the directory writable or set the token yourself.

Port 8086 is no longer published in `docker/example.omnibus.docker-compose.yml`, `docker/example.hubspoke.docker-compose.yml`, `docs/INSTALL_HUB_SPOKE.md`, the README omnibus command, or the Unraid omnibus template. Anyone who could reach that port with the old default token had full control of the time-series data. Existing deployments keep whatever port mapping they already have; remove it unless you need it, and bind it to loopback (`127.0.0.1:8086:8086`) if you do.

### Rotate the legacy token

1. Reach InfluxDB. For the omnibus image, publish 8086 on loopback for a few minutes (`-p 127.0.0.1:8086:8086`). For hub/spoke, use the InfluxDB container.
2. Sign in as `admin` with the password you set (or `password12345` if you never changed it). Under Load Data, API Tokens, generate an All Access token. Hub/spoke alternative: `docker exec influxdb influx auth create --org scrutiny --all-access --token scrutiny-default-admin-token`.
3. Set the new token in `SCRUTINY_WEB_INFLUXDB_TOKEN` (or `web.influxdb.token`) on the Scrutiny container, or write it to `/opt/scrutiny/config/.influxdb-token`. Restart Scrutiny and confirm the warning is gone from the log.
4. In InfluxDB, delete the old token and change the admin password. Remove the temporary port mapping.

Both InfluxDB images keep `INFLUXD_USE_HASHED_TOKENS=false`. Hashed tokens are not enabled for new installs in 2.0.

## Retention defaults raised

Version 2.0.0 raised the default `web.influxdb.retention.daily` to 21 days (was 15) and `web.influxdb.retention.weekly` to 13 weeks (was 9). The release after it raises them to 28 days and 14 weeks, and `web.influxdb.retention.monthly` to 37 months (was 25). With these periods, the next downsample run also picks up the data of one missed run, for example when the container was stopped on Sunday at 01:00. In 2.0.0 and earlier, a missed run lost that part of the history. Scrutiny applies the new periods to the existing buckets at start; nothing needs to be done. If you set these values yourself, they are kept; see [DOWNSAMPLING.md](DOWNSAMPLING.md) for the minimum values. The cost is about two more weeks of raw points per device than in 1.x.

## Config schema cleanup

Added:

- `web.secrets.dir`, `web.listen.trusted_proxies`, `web.listen.max_body_bytes`, `web.reports.path`.

Removed:

- The startup errors for `notify.filter_attributes` and `notify.level`. These keys were already unsupported (they failed validation with "deprecated"). They are now silently ignored; delete them from `scrutiny.yaml`. Their replacements are the notification level and status threshold settings in the dashboard.
- The `report_pdf_path` setting (see above).
- The startup check that `web.auth.token` is non-empty whenever auth is enabled moved from config validation to server startup, where the omnibus image can generate one. Hub/spoke behavior (refuse to start) is unchanged in effect.

Compare your settings with [example.scrutiny.yaml](../example.scrutiny.yaml) and [example.collector.yaml](../example.collector.yaml). Keep your site-specific values.

## The web image runs as an unprivileged user

`latest-web` no longer runs the server as root. Its entrypoint starts as root only to change the owner of `/opt/scrutiny/config` and `/opt/scrutiny/reports` to `PUID:PGID` (default `1000:1000`), then drops to that user. A config volume that an earlier release created as root works after the upgrade without a manual `chown`.

| Case | Behavior |
| --- | --- |
| Default | Files under the config volume change owner to `1000:1000` on the host. Set `PUID` and `PGID` to pick another owner (Unraid: `99` and `100`, already set in the template). |
| Keep running as root | Set `PUID=0`. |
| `user:` set in Compose (or `runAsUser`) | The entrypoint changes nothing. Make the volume writable by that user before upgrading. |
| `cap_drop: [ALL]` | The container cannot change ownership or drop privileges. It logs a warning and runs as root, but root without `CAP_DAC_OVERRIDE` cannot read the 0600 secrets and files owned by `PUID` that an earlier start created, so the server fails. Set `user: PUID:PGID` (and make the volume writable by it), or add `cap_add: [CHOWN, SETUID, SETGID]`. |
| Volume that refuses `chown` (NFS with root squash, read-only mount) | A warning is logged and ownership is left alone. Make the volume writable by `PUID:PGID`. |

The collector images and the omnibus image still run as root. Collectors need raw device access for `smartctl`, `zpool`, `mdadm`, `btrfs`, and `fio`, and the omnibus image runs InfluxDB, the web server, cron, and the collectors under one s6 supervisor. See [DEPLOYMENTS.md](DEPLOYMENTS.md#container-users-and-privileges).

The `collector` image also gained a `HEALTHCHECK` (cron running, optional age limit). After 2.0.0, the ZFS, Btrfs, MDADM and performance collector images have it too; see [DEPLOYMENTS.md](DEPLOYMENTS.md#collector-image-health).

## API contract and scoped tokens

Added, with no breaking change:

- `GET /api/version` is a new public endpoint. It returns the server version, `api_version` (`"2"`), and `auth_required` to anyone, plus a `capabilities` object for authenticated requests (`auth_required`, `scoped_tokens`, `collector_trigger_enabled`, `zfs_pool_modifications_allowed`, `metrics_enabled`, `mqtt_enabled`). `docs/openapi.yaml` `info.version` is now `2` instead of `1.0.0`. `server_version`, `collector_trigger_enabled`, and `zfs_pool_modifications_allowed` stay in the `GET`/`POST /api/settings` responses for existing clients.
- For a failure-first list, request `GET /api/summary?page=1&page_size=25&view=register&sort=status_desc`. Read the device IDs in `data.pagination.register.order`. The counts cover the full active or archived inventory before filters. Existing clients can keep using the unpaginated or host-grouped summary. See [the API schema](openapi.yaml).
- Named API tokens with `read`, `collector`, and `admin` scopes: `POST`, `GET`, and `DELETE /api/settings/tokens`. See [AUTH.md](AUTH.md#named-api-tokens-and-scopes).
- Routes are now grouped by minimum scope. The master token, session JWTs, and auth-disabled mode behave as before (full access), so no existing client changes. The only way to get a 403 for scope is to use a new named token above its scope.
- A Go test now fails when a registered route and `docs/openapi.yaml` disagree.

## Verify collection after upgrade

- Check `GET /api/health` and `GET /api/version`. Open the dashboard and confirm your saved settings.
- After a collection run, check `GET /api/summary` for each expected disk and a fresh
  reading. Repeat after the next run. If a disk is missing, check device mappings,
  `exclude` patterns and `exclude_virtual_disks` (default `true`). The collector reads
  one disk at a time unless you increase `commands.metrics_parallelism`.
- Check drive details for new warnings. ATA attributes distinguish a current failure
  (`when_failed: now`) from a past threshold crossing (`past`). For NVMe drives, inspect
  the reason for each critical warning. A healthy drive needs no test failure.
- Automatic archiving of silent devices is off by default. Review
  `web.devices.auto_archive_stale_days` before you enable it. Releases after 2.0.0 also have it under
  **Settings > Health and alerts**.
- Test your active notification channels and confirm receipt.
