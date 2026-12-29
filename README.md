<p align="center">
  <a href="https://github.com/Staros-Labs/scrutiny">
  <img width="300" alt="scrutiny_view" src="webapp/frontend/src/assets/images/logo/scrutiny-logo-dark.png">
  </a>
</p>


# Scrutiny

[![CI](https://github.com/Staros-Labs/scrutiny/workflows/CI/badge.svg?branch=master)](https://github.com/Staros-Labs/scrutiny/actions?query=workflow%3ACI)
[![GitHub license](https://img.shields.io/github/license/Staros-Labs/scrutiny.svg?style=flat-square)](https://github.com/Staros-Labs/scrutiny/blob/master/LICENSE)
[![Go Report Card](https://goreportcard.com/badge/github.com/Staros-Labs/scrutiny?style=flat-square)](https://goreportcard.com/report/github.com/Staros-Labs/scrutiny)
[![GitHub release](http://img.shields.io/github/release/Staros-Labs/scrutiny.svg?style=flat-square)](https://github.com/Staros-Labs/scrutiny/releases)
[![Docker Pulls](https://img.shields.io/badge/docker-ghcr.io%2Fstarosdev%2Fscrutiny-blue?style=flat-square&logo=docker)](https://github.com/Staros-Labs/scrutiny/pkgs/container/scrutiny)
[![Roadmap](https://img.shields.io/badge/roadmap-view%20roadmap-8b5cf6?style=flat-square)](https://staroslabs.dev/roadmap)

**Hard Drive Health Dashboard & Monitoring for S.M.A.R.T metrics**

![Sample drive register with one failed drive, one missing report and six passing drives](docs/drive-register.png)

*Sample data, desktop in light mode.* [See the same failed drive on a phone in dark mode](docs/drive-evidence-mobile.png).

New to the drive register? [Find a failing drive or switch to Classic](#smart-dashboard-navigation). Upgrading from 1.x? Read the [2.0 upgrade guide](docs/UPGRADE_2.0.md) before changing images. To stay on 1.x, use the `1-*` image tags, for example `1-omnibus`.

# Why This Fork?

This fork exists to keep Scrutiny alive and growing. The original [AnalogJ/scrutiny](https://github.com/AnalogJ/scrutiny) project development slowed significantly in 2024, while community contributions and feature requests continued to grow. This fork picks up where the original left off, merging pending community PRs and adding new features.

Full credit for the original vision and architecture goes to [AnalogJ](https://github.com/AnalogJ). I started this fork as a learning project, so contributions from more experienced developers are greatly appreciated. All changes are reviewed before merging.

| | Original | This Fork |
|---|---|---|
| **Latest Version** | [![Original release](https://img.shields.io/github/v/release/AnalogJ/scrutiny?label=&style=flat-square)](https://github.com/AnalogJ/scrutiny/releases) | [![GitHub release](https://img.shields.io/github/v/release/Staros-Labs/scrutiny?label=&style=flat-square)](https://github.com/Staros-Labs/scrutiny/releases) |
| **Frontend** | Angular 13 | Angular 22 |
| **Status** | Minimal updates | Actively maintained |
| **Community PRs** | Many pending | Merged |

### What's New in This Fork

- **ZFS Pool Monitoring** - Monitor ZFS pool health alongside individual drives
- **Prometheus Metrics** - Export metrics to Prometheus for advanced monitoring
- **Device Archiving** - Hide decommissioned drives without deleting history
- **Per-Device Notification Control** - Mute notifications for specific devices
- **Device Labels** - Add custom labels to drives via UI or collector config file
- **Day-Resolution Temperature Graphs** - More granular temperature history
- **SAS Temperature Support** - Proper temperature readings for SAS drives
- **SCT Temperature History Toggle** - Control SCT ERC settings per drive
- **S.M.A.R.T Attribute Overrides** - Override manufacturer thresholds via UI or config
- **Drive register** - Find failures across hosts, compare up to four drives and check what changed between readings.
- **Desktop and mobile** - Both use the same drive list and evidence view. Choose Classic in your browser to keep the previous layout.
- **Performance Benchmarking** - Run fio benchmarks and track drive throughput, IOPS, and latency over time
- **Scheduled Reports** [WIP] - Automated daily/weekly/monthly health reports via email with HTML formatting
- **API Authentication** - Optional sign-in for the web UI and protected API routes, off by default. See [authentication](docs/AUTH.md) for token, password and metrics settings.
- **Missed Ping Digest** - Consolidated notification when multiple collectors miss pings (instead of one email per device)
- **HTML Email Notifications** - Rich HTML emails with plain-text fallback for reports, test notifications, collector errors, missed ping digests, and other alert emails over SMTP
- **Enhanced Seagate Drive Support** - Better timeout handling and FARM log collection for Seagate drives
- **Workload Insights** - Visualize daily read/write rates, I/O intensity, SSD endurance, and activity spike detection
- **SMART Host Management** - Search across hosts, keep each host together in Cards, and manage archived drives from Hosts
- **Home Assistant MQTT Discovery** - Native MQTT integration for automatic device discovery in Home Assistant
- **UI-Configurable Notification URLs** - Add, edit, test, and delete notification endpoints directly in the web UI
- **Uptime Kuma Push Monitor** - Dedicated push-based integration for Uptime Kuma status monitoring
- **SHA256 Checksums** - Verify release binary integrity

## Release Schedule

We follow a predictable release cadence to balance new features with stability:

| When | What | Channel |
| --- | --- | --- |
| **Sunday** | Integration testing and maintainer validation | Testing (`:develop`) |
| **Saturday** | New features and release candidates | Beta (`:beta`) |
| **Monthly** | Promote mature beta features to stable | Stable (`:latest`) |
| **As needed** | Critical hotfixes and urgent security patches | Stable (`:latest`) |

Releases are created manually, not on every commit. Track upcoming work on the [Release Schedule](https://github.com/users/Starosdev/projects/1) project board.

## Deployments

This repository also owns the testing and production deployment definitions for Scrutiny.

- Testing images publish from the `develop` branch through [`Deploy Testing Stack`](./.github/workflows/deploy-testing.yml)
- Beta images publish from the `beta` branch through [`Publish Beta Image`](./.github/workflows/deploy-beta.yml)
- Production images publish from release tags through [`Docker`](./.github/workflows/docker-build.yaml)
- Release tags are created by [`Release`](./.github/workflows/release.yaml) after semantic versioning completes
- `beta` is an optional pre-release channel for features that need validation before going to `master`
- Zeus currently runs separate develop, beta, and production host appdata trees:
  - develop: `/mnt/user/appdata/scrutiny-develop`
  - beta: `/mnt/user/appdata/scrutiny-beta`
  - production: `/mnt/user/appdata/scrutiny`
- Zeus host-side deploy helpers target the live appdata-root compose files, not the repo `deploy/*` example compose files:
  - develop helper: `/mnt/user/appdata/scrutiny-develop/docker-compose.yml`
  - production helper: `/mnt/user/appdata/scrutiny/docker-compose.yml`
- Host smoke checks require `/api/health` to return `200`, while the root path may legitimately redirect depending on auth or proxy behavior.
- Deployment compose files, env templates, and host expectations live in [docs/DEPLOYMENTS.md](./docs/DEPLOYMENTS.md)

# Introduction

If you run a server with more than a couple of hard drives, you're probably already familiar with S.M.A.R.T and the `smartd` daemon. If not, it's an incredible open source project described as the following:

> smartd is a daemon that monitors the Self-Monitoring, Analysis and Reporting Technology (SMART) system built into many ATA, IDE and SCSI-3 hard drives. The purpose of SMART is to monitor the reliability of the hard drive and predict drive failures, and to carry out different types of drive self-tests.

These S.M.A.R.T hard drive self-tests can help you detect and replace failing hard drives before they cause permanent data loss. However, there's a couple issues with `smartd`:

- There are more than a hundred S.M.A.R.T attributes, however `smartd` does not differentiate between critical and informational metrics
- `smartd` does not record S.M.A.R.T attribute history, so it can be hard to determine if an attribute is degrading slowly over time.
- S.M.A.R.T attribute thresholds are set by the manufacturer. In some cases these thresholds are unset, or are so high that they can only be used to confirm a failed drive, rather than detecting a drive about to fail.
- `smartd` is a command line only tool. For head-less servers a web UI would be more valuable.

**Scrutiny is a Hard Drive Health Dashboard & Monitoring solution, merging manufacturer provided S.M.A.R.T metrics with real-world failure rates.**

# Features

### Core Features
- Web UI Dashboard - focused on Critical metrics
- `smartd` integration (no re-inventing the wheel)
- Auto-detection of all connected hard-drives
- S.M.A.R.T metric tracking for historical trends
- Customized thresholds using real world failure rates
- Temperature tracking with configurable resolution
- Provided as an all-in-one Docker image (but can be installed manually)
- Configurable Alerting/Notifications via Webhooks

### Extended Features (This Fork)
- **ZFS Pool Monitoring** - Track pool health, capacity, and status, with an optional monitoring-only mode that blocks pool record changes
- **Prometheus Metrics Endpoint** - `/api/metrics` for Grafana integration
- **Device Archiving** - Archive old drives to declutter the dashboard
- **Per-Device Notification Muting** - Control which drives trigger alerts
- **Custom Device Labels** - Add meaningful names via UI or set persistent labels in collector config
- **Day-Resolution Graphs** - View temperature trends at daily granularity
- **SAS Drive Support** - Temperature monitoring and history for read commands, write commands, and idle time on drives that report these counters
- **S.M.A.R.T Attribute Overrides** - Override thresholds per device via UI
- **API Authentication** - Token and password login, collector auth, independent metrics auth
- **Drive evidence** - Check the reported failure, last reading, raw counter changes and available history.
- **Phone navigation** - Open Drives, Storage or Workload from the bottom bar. More includes Hosts, Settings and the option to switch to Classic.
- **API Timeout Configuration** - Adjust timeouts for slow storage systems
- **Performance Benchmarking** - fio-based benchmarks for throughput, IOPS, and latency with historical tracking
- **SMART Self-Test History** - Persist and display recent ATA and SCSI/SAS SMART self-test log entries on device detail pages
- **Scheduled Reports** [WIP] - Automated health reports on daily/weekly/monthly schedules with HTML emails and PDF export
- **Missed Ping Digest** - Batch notification when multiple collectors go unreachable
- **HTML Email Notifications** - Rich HTML formatting with plain-text fallback for SMTP notifications, including reports, test notifications, collector errors, missed ping digests, heartbeat, performance degradation, replacement risk, MDADM degradation, Btrfs filesystem, and ZFS pool alerts
- **Workload Insights** - Daily read/write rates, R/W ratio, I/O intensity classification, SSD endurance tracking, and activity spike detection
- **SMART Host Management** - Global dashboard host search, host-count pagination, and bulk archive, unarchive, or confirmed permanent purge with shared-WWN protection ([operator guide](docs/HOST_MANAGEMENT.md))
- **Consumer Drive Profiles** - Apply vetted ATA HDD and SSD profiles based on Backblaze-informed thresholds, with opt-out controls and replacement-risk transparency
- **Filesystem Capacity Monitoring** - Track logical filesystem free space independently from SMART device health
- **MDADM Monitoring** - Monitor Linux software RAID arrays with a dedicated collector
- **Btrfs Filesystem Monitoring** - Track Btrfs health, scrub status, topology, and usage details
- **Home Assistant MQTT Discovery** - Native push-based integration with automatic entity creation (temperature, health status, power-on hours, power cycles, drive problem)
- **Heartbeat Notifications** - Periodic "all clear" alerts for uptime monitoring integration
- **Uptime Kuma Push Monitor** - Dedicated push-based health status updates to Uptime Kuma endpoints
- **Seagate FARM Log Support** - Collect Field Accessible Reliability Metrics from Seagate Exos, IronWolf, and BarraCuda drives
- **UI-Configurable Notification URLs** - Manage notification endpoints directly in the web UI (add, edit, test, delete)
- **JSON Export** - Download the details and stored history of one or more drives as a JSON file, from the drive list or a drive page
- **Collector-Side Error Notifications** - Receive alerts when smartctl fails to read a drive during collection, not just when SMART attribute thresholds are exceeded

## API Documentation

The Scrutiny API is now documented from a canonical OpenAPI spec:

- OpenAPI: [docs/openapi.yaml](./docs/openapi.yaml)
- Swagger UI: [docs/swagger-ui.html](./docs/swagger-ui.html)
- Overview: [docs/API.md](./docs/API.md)
- Use Scrutiny data in another dashboard: [docs/EXTERNAL_DASHBOARDS.md](./docs/EXTERNAL_DASHBOARDS.md)
- Served Swagger UI: `/docs/api`
- Served OpenAPI spec: `/api/docs/openapi.yaml`
- Runtime auth default: docs/spec are auth-gated unless `web.docs.public=true`

If you change a route in `webapp/backend/pkg/web/server.go`, update `docs/openapi.yaml` in the same change.

# Migration from AnalogJ/scrutiny

If you're currently using the original AnalogJ/scrutiny, migrating is straightforward:

1. **Back up** the config directory and the InfluxDB data.
2. **Update your image reference** from `ghcr.io/analogj/scrutiny` to `ghcr.io/starosdev/scrutiny`.
3. **Optional: turn on sign-in.** It is off by default, so anyone who can reach Scrutiny can use it. See [Authentication](docs/AUTH.md).

Databases from original releases up to 0.9.5 are upgraded at the first start, and your InfluxDB history is kept. Existing `scrutiny.yaml` and `collector.yaml` files still load. Check the [2.0 upgrade guide](docs/UPGRADE_2.0.md) for settings that changed, such as `script://` notification URLs, reverse proxy addresses and the web container user.

# Getting Started

## RAID/Virtual Drives

Scrutiny uses `smartctl --scan` to detect devices/drives.

- All RAID controllers supported by `smartctl` are automatically supported by Scrutiny.
    - While some RAID controllers support passing through the underlying SMART data to `smartctl` others do not.
    - In some cases `--scan` does not correctly detect the device type, returning incomplete SMART data.
    Scrutiny supports overriding detected device type via the config file: see [example.collector.yaml](example.collector.yaml)
- If you use docker, you **must** pass though the RAID virtual disk to the container using `--device` (see below)
    - This device may be in `/dev/*` or `/dev/bus/*`.
    - If you're unsure, run `smartctl --scan` on your host, and pass all listed devices to the container.

See [docs/TROUBLESHOOTING_DEVICE_COLLECTOR.md](./docs/TROUBLESHOOTING_DEVICE_COLLECTOR.md) for help

## Docker

If you're using Docker, getting started is as simple as running the following command:

In this fork, "local Docker testing" means the Zeus Unraid host, not this Mac.
Run containerized Scrutiny tests on Zeus over LAN `192.168.1.33` or NetBird
`100.66.106.240`, and treat the repo `deploy/*` files as examples unless a doc
explicitly points you at the live Zeus appdata compose files.

For a component-level overview of how Omnibus and Hub/Spoke fit together, see [docs/ARCHITECTURE.md](./docs/ARCHITECTURE.md).

Scrutiny stores its relational data in SQLite by default. To use PostgreSQL instead, for example to run several web instances, see [docs/POSTGRESQL.md](./docs/POSTGRESQL.md).

> **Upgrading an existing installation to the release that adds PostgreSQL support:** Back up `scrutiny.db` before starting the new version. SQLite stays the default and needs no configuration change, but the first start runs a one-time migration that makes each setting key unique and deletes duplicate settings rows, keeping the most recent value of each key. Also check the **Send heartbeat pings to this URL** toggle on each notification URL: earlier versions saved URLs added with the toggle off as on, so those URLs may receive heartbeat pings you did not choose ([#888](https://github.com/Starosdev/scrutiny/issues/888)).

> See [docker/example.omnibus.docker-compose.yml](docker/example.omnibus.docker-compose.yml) for a docker-compose file.

> **Existing Omnibus installations upgrading to InfluxDB 2.9.1:** Stop Scrutiny and back up the complete host directory mounted at `/opt/scrutiny/influxdb` before starting the new image. Then set `SCRUTINY_INFLUXDB_29_BACKUP_CONFIRMED=true`. The container blocks InfluxDB startup until this acknowledgement is provided. Fresh installations do not require it. See [Omnibus InfluxDB 2.9 upgrade preflight](docs/DEPLOYMENTS.md#omnibus-influxdb-29-upgrade-preflight).

```bash
docker run -p 8080:8080 --restart unless-stopped \
  -v `pwd`/scrutiny:/opt/scrutiny/config \
  -v `pwd`/influxdb2:/opt/scrutiny/influxdb \
  -e SCRUTINY_INFLUXDB_29_BACKUP_CONFIRMED=false \
  -v /run/udev:/run/udev:ro \
  --cap-add SYS_RAWIO \
  --device=/dev/sda \
  --device=/dev/sdb \
  --name scrutiny \
  ghcr.io/starosdev/scrutiny:latest-omnibus
```

Sign-in is off by default, so anyone who can reach the port can view and change Scrutiny. To require a token, add `-e SCRUTINY_WEB_AUTH_ENABLED=true` to the command above. The omnibus image then generates a token at the next start. Read it with:

```bash
docker exec scrutiny cat /opt/scrutiny/config/.auth-token
```

See [Authentication](docs/AUTH.md) to choose your own token or use a password.

- `/run/udev` is necessary to provide the Scrutiny collector with access to your device metadata
- `--cap-add SYS_RAWIO` is necessary to allow `smartctl` permission to query your device SMART data
    - NOTE: If you have **NVMe** drives, you must add `--cap-add SYS_ADMIN` as well.
    - **eMMC** chips need only `SYS_RAWIO`. See [eMMC chips](docs/TROUBLESHOOTING_DEVICE_COLLECTOR.md#emmc-chips).
- `--device` entries are required to ensure that your hard disk devices are accessible within the container.
- `ghcr.io/starosdev/scrutiny:latest-omnibus` is an omnibus image, containing both the webapp server (frontend & api) as well as the S.M.A.R.T metric collector. (see below)

### Hub/Spoke Deployment

In addition to the Omnibus image (available under the `latest` tag) you can deploy in Hub/Spoke mode using
the following Docker images:

- `ghcr.io/starosdev/scrutiny:latest-collector` - Contains the Scrutiny data collector, `smartctl` binary and cron-like
  scheduler. You can run one collector on each server.
- `ghcr.io/starosdev/scrutiny:latest-collector-omnibus` - Recommended single-spoke image for hub/spoke deployments.
  Bundles the SMART, ZFS, MDADM, Btrfs, filesystem, and performance collectors in one container while keeping each
  optional collector disabled until you enable its existing schedule or run-on-startup env vars.
- `ghcr.io/starosdev/scrutiny:latest-collector-zfs` - ZFS pool collector for monitoring ZFS health.
  Run alongside or instead of the standard collector if you use ZFS. See [docs/ZFS_POOL_MONITORING.md](./docs/ZFS_POOL_MONITORING.md) for setup instructions.
- `ghcr.io/starosdev/scrutiny:latest-collector-mdadm` - MDADM collector for Linux software RAID monitoring.
  See [docs/MDADM_MONITORING.md](./docs/MDADM_MONITORING.md) for setup instructions.
- `ghcr.io/starosdev/scrutiny:latest-collector-btrfs` - Btrfs filesystem health collector.
  See [docs/BTRFS_FILESYSTEM_MONITORING.md](./docs/BTRFS_FILESYSTEM_MONITORING.md) for setup instructions.
- `ghcr.io/starosdev/scrutiny:latest-collector-performance` - Performance benchmark collector using fio.
  Runs periodic benchmarks and tracks throughput, IOPS, and latency over time. See [Performance Benchmarking](#performance-benchmarking) for details.
- `ghcr.io/starosdev/scrutiny:latest-web` - Contains the Web UI and API. Only one container necessary.
  It runs as `PUID:PGID` (default `1000:1000`).
  See [the web image user](docs/UPGRADE_2.0.md#the-web-image-runs-as-an-unprivileged-user).
- `influxdb:2.9` - InfluxDB image, used by the Web container to persist SMART data. Only one container necessary.
  See [docs/TROUBLESHOOTING_INFLUXDB.md](./docs/TROUBLESHOOTING_INFLUXDB.md)

Branch channel tags follow the same pattern across images:

- `develop-*` from the `develop` branch
- `beta-*` from the `beta` branch
- `latest-*` and semver tags from release tags

Default CI image publishing currently builds:

These image build and publish jobs run on GitHub-hosted `ubuntu-latest` runners.
Docker Buildx and QEMU provide multi-platform image output. Zeus is used for
host-side rollout after images are published.

- `collector` for `linux/amd64`, `linux/arm64`, and `linux/arm/v7`
- `collector-omnibus`, `web`, `collector-zfs`, `collector-mdadm`, `collector-btrfs`, and `collector-performance` for `linux/amd64` and `linux/arm64`

> See [docker/example.hubspoke.docker-compose.yml](docker/example.hubspoke.docker-compose.yml) for a docker-compose file.

```bash
docker network create scrutiny

# InfluxDB is not published; the web container reaches it over the "scrutiny" network.
docker run --network scrutiny --restart unless-stopped \
  -v `pwd`/influxdb2:/var/lib/influxdb2 \
  -e INFLUXD_USE_HASHED_TOKENS=false \
  --name scrutiny-influxdb \
  influxdb:2.9

# InfluxDB credentials are generated at first start and saved in the config volume.
docker run -p 8080:8080 --network scrutiny --restart unless-stopped \
  -v `pwd`/scrutiny:/opt/scrutiny/config \
  -e SCRUTINY_WEB_INFLUXDB_HOST=scrutiny-influxdb \
  --name scrutiny-web \
  ghcr.io/starosdev/scrutiny:latest-web

docker run --restart unless-stopped \
  -v /run/udev:/run/udev:ro \
  --cap-add SYS_RAWIO \
  --cap-add SYS_ADMIN \
  --device=/dev/sda \
  --device=/dev/sdb \
  -e COLLECTOR_API_ENDPOINT=http://SCRUTINY_WEB_IPADDRESS:8080 \
  --name scrutiny-collector \
  ghcr.io/starosdev/scrutiny:latest-collector-omnibus
```

To require sign-in, set `SCRUTINY_WEB_AUTH_ENABLED=true` and `SCRUTINY_WEB_AUTH_TOKEN` on the web container, and the same token as `COLLECTOR_API_TOKEN` on every collector. Generate one with `openssl rand -hex 32`. See [Authentication](docs/AUTH.md).

Use `ghcr.io/starosdev/scrutiny:latest-collector` instead if you only want the SMART collector in that spoke and do not
need the extra host tooling for ZFS, MDADM, Btrfs, filesystem, or fio workloads.

## Manual Installation (without-Docker)

While the easiest way to get started with Scrutiny is using Docker (see above),
it is possible to run it manually without much work. You can even mix and match, using Docker for one component and
a manual installation for the other.

See [docs/INSTALL_MANUAL.md](docs/INSTALL_MANUAL.md) for instructions.
For a single download containing every collector plus a built-in scheduler,
see [Standalone Collector Omnibus](docs/INSTALL_COLLECTOR_OMNIBUS.md).

## Usage

Open Scrutiny at `http://localhost:8080` or your configured address. If you turned on sign-in, see [Authentication](docs/AUTH.md#web-ui-login). The password tab appears only when password login is configured.

The omnibus image normally runs the collector at startup and once a day. A hub with separate collectors stays empty until a collector sends its first report.

### SMART Dashboard Navigation

The drive register opens by default on new and upgraded installations.

| Task | Desktop | Phone |
| --- | --- | --- |
| Open settings | **Settings** | **More > Settings** |
| Return to the previous layout | **More options** (three dots) **> Switch to Classic** | **More > Switch to Classic** |
| Return from Classic | **Use new UI** in the header | **Use new UI** in the header |
| Check pools, filesystems and arrays | **Storage > All storage** | **Storage > All storage** |

Save open forms before switching layouts. The page reloads. The choice stays in this browser for this installation and requires local storage. Other browsers keep their own choice. You can also use **Cards** without switching layouts.

#### Find a failing drive

**Drives** lists 25 drives per page, with failures first across hosts. Select a result count or use **Filter** to narrow the list. Counts cover the entire active or archived inventory. Marks beside a host follow label order and appear for groups of up to 20 drives. They do not identify physical slots. When a server lacks register support, a notice explains which filters cover only the current page.

Open a drive to see **Evidence**. A retained failure stays visible if the latest report has expired. **No data** means there is no reading and no enabled failure. An age warning flags SMART readings older than two weeks. The missed-ping monitor uses a separate timeout under **Settings > Health and alerts**. A counter can have a nonzero value without causing a failure. Check the reported reason and timestamp before acting. Verify your backup, drive identity and redundancy before replacement.

For example, [the phone view of Bay 04](docs/drive-evidence-mobile.png) shows 12 reallocated sectors, up from 4. The change is 8. Both SMART and Scrutiny reported a failure in this sample.

#### Other views and settings

- **SMART** opens the full attribute table. Select a reading for history. On a phone use **More** in the drive section bar for temperature, benchmarks, filesystems, identity and risk when available.
- **Compare** shows two to four drives. Readings reflect the time of selection. Clear and reselect drives to refresh those readings. Open a drive to move through the selected drives, then use **Back to comparison** to return. Clearing the selection, changing archive scope or reloading the app starts a new comparison.
- **Manage** archives, unarchives or deletes several drives at once. Select drives one by one or with **Select page**. The selection carries over to other pages and filters, and the confirmation lists every selected drive. Deleting also removes the history and needs the word `DELETE`. To clean up silent drives, choose **not reporting** first.
- **Arrow keys** open the previous or next drive while you view a drive.
- **Replacement risk** uses the same 30-day assessment everywhere. The list and **Cards** show the level from the drive's last report, and show none until a drive reports after an upgrade to this version. Compare and drive detail request a fresh score each time you open them. A low score can coexist with a failed check. Check the failed attribute and the latest backup before deciding what to do.
- **Temperature** shows history for multiple drives. On phones, open the three-dot menu beside **Filter** to find the drive views.
- **Cards** keeps grouped drives, card density, host paging, filesystem summaries and collector controls on servers that enable them.
- **Storage** lists ZFS pools, Btrfs filesystems and MDADM arrays. If a link is hidden, check **Settings > Navigation**. A storage warning and a failed SMART check describe different things. If one source fails, retry it independently. Switching to Classic from the combined Storage overview opens its dashboard. Individual storage links work in either layout.
- **Settings** groups shared preferences by topic. Display, health and alerts, reports and navigation apply on Save. SMART override and notification channel actions apply immediately. The appearance menu changes the shared theme. The public welcome and sign-in screens follow system appearance.

The Classic SMART dashboard keeps all devices from each host on the same page. **Search hosts** and page controls appear when the active or archived view has multiple hosts. Search covers all pages. With multiple active hosts, you can choose 5, 10, 25, or 50 hosts per page in Dashboard Settings. The default is 10.

Archiving, unarchiving, or deleting a device reloads the current page. Scrutiny moves to the last valid page only when the current page no longer exists. MDADM arrays remain available from the dedicated MDADM page and do not appear among SMART device cards.

See [SMART Host Management](docs/HOST_MANAGEMENT.md) for host archive and purge behavior.

To collect SMART data once, without waiting for the schedule, run:

```bash
docker exec scrutiny /opt/scrutiny/bin/scrutiny-collector-metrics run --cron-schedule=""
```

Keep `--cron-schedule=""`. Without it, the command does not exit when a schedule is configured. It stays in the container as a second scheduler. See [Manual collection with a configured schedule](docs/TROUBLESHOOTING_DEVICE_COLLECTOR.md#manual-collection-with-a-configured-schedule).

# Configuration
By default Scrutiny looks for its YAML configuration files in `/opt/scrutiny/config`

There are four primary configuration files available:

- Webapp/API config via `scrutiny.yaml` - [example.scrutiny.yaml](example.scrutiny.yaml).
- Collector config via `collector.yaml` - [example.collector.yaml](example.collector.yaml).
- ZFS Collector config via `collector-zfs.yaml` - [example.collector-zfs.yaml](example.collector-zfs.yaml). See [docs/ZFS_POOL_MONITORING.md](./docs/ZFS_POOL_MONITORING.md) for setup instructions.
- Performance Collector config via `collector-performance.yaml` - [example.collector-performance.yaml](example.collector-performance.yaml). Falls back to `collector.yaml` if not found.

Additional dedicated collectors also have their own config surfaces:

- MDADM collector via `collector-mdadm.yaml` - see [docs/MDADM_MONITORING.md](./docs/MDADM_MONITORING.md)
- Btrfs collector via `collector-btrfs.yaml` - see [docs/BTRFS_FILESYSTEM_MONITORING.md](./docs/BTRFS_FILESYSTEM_MONITORING.md)
- Filesystem capacity collector uses its own binary and scheduling env vars - see [docs/FILESYSTEM_CAPACITY.md](./docs/FILESYSTEM_CAPACITY.md)

None of these files are required, however if provided, they allow you to configure how Scrutiny functions.

## Cron Schedule
Unfortunately the Cron schedule cannot be configured via the `collector.yaml` (as the collector binary needs to be triggered by a scheduler/cron).
However, if you are using the official `ghcr.io/starosdev/scrutiny:latest-collector`, `ghcr.io/starosdev/scrutiny:latest-collector-omnibus`,
or `ghcr.io/starosdev/scrutiny:latest-omnibus` docker images,
you can use the `COLLECTOR_CRON_SCHEDULE` environmental variable to override the default cron schedule (daily @ midnight - `0 0 * * *`).

`docker run -e COLLECTOR_CRON_SCHEDULE="0 0 * * *" ...`

## Prometheus Metrics

Scrutiny exposes a Prometheus metrics endpoint at `/api/metrics`. You can scrape this endpoint to integrate with Grafana or other monitoring tools.

When authentication is on, the endpoint requires a token: `web.metrics.token`, or a named token with the `read` scope. When it is off (the default), the endpoint is open unless you set `web.metrics.token`. See [Authentication](docs/AUTH.md#prometheus-metrics-authentication).

Example Prometheus scrape config:

```yaml
scrape_configs:
  - job_name: 'scrutiny'
    metrics_path: '/api/metrics'
    bearer_token: 'your-metrics-token-here'
    static_configs:
      - targets: ['scrutiny:8080']
```

Remove `bearer_token` if authentication is off (the default) and you did not set `web.metrics.token`.

## Home Assistant Integration (MQTT Discovery)

Scrutiny can natively integrate with Home Assistant via MQTT Discovery. When enabled, each drive automatically appears as a device in Home Assistant with sensors for temperature, health status, power-on hours, power cycle count, and a problem binary sensor. Each ZFS pool and Btrfs filesystem also appears as its own device.

This is a push-based integration -- state updates are published to MQTT whenever a collector uploads new data, so there's no polling delay. It uses the standard [HA MQTT Discovery](https://www.home-assistant.io/integrations/mqtt/#mqtt-discovery) protocol, so no custom components or HACS add-ons are needed.

### Requirements

- An MQTT broker (e.g., Mosquitto, EMQX) accessible from the Scrutiny web server
- Home Assistant with the MQTT integration configured and connected to the same broker

### Configuration

Add the following to your `scrutiny.yaml` (or use environment variables):

```yaml
web:
  mqtt:
    enabled: true
    broker: "tcp://localhost:1883"
    username: ""
    password: ""
    client_id: "scrutiny"
    topic_prefix: "homeassistant"
    pools: true # set to false to publish drives only
```

Or via environment variables in Docker:

```yaml
environment:
  SCRUTINY_WEB_MQTT_ENABLED: 'true'
  SCRUTINY_WEB_MQTT_BROKER: 'tcp://mosquitto:1883'
  SCRUTINY_WEB_MQTT_USERNAME: ''
  SCRUTINY_WEB_MQTT_PASSWORD: ''
  SCRUTINY_WEB_MQTT_CLIENT_ID: 'scrutiny'
  SCRUTINY_WEB_MQTT_TOPIC_PREFIX: 'homeassistant'
  SCRUTINY_WEB_MQTT_POOLS: 'true'
```

### Entities Per Drive

Each drive is registered as an HA device with the following entities:

| Entity | Type | Device Class | Description |
|--------|------|-------------|-------------|
| Temperature | `sensor` | `temperature` | Current drive temperature in Celsius |
| Health Status | `sensor` | -- | Passed / Failed (SMART) / Failed (Scrutiny) / Failed (Both) |
| Power On Hours | `sensor` | `duration` | Total hours the drive has been powered on |
| Power Cycle Count | `sensor` | -- | Number of power on/off cycles |
| Drive Problem | `binary_sensor` | `problem` | ON when the drive has any failure status |

### Entities Per ZFS Pool and Btrfs Filesystem

Each pool and filesystem is registered as an HA device, identified by the pool GUID or filesystem UUID:

| Entity | Type | Device Class | Description |
|--------|------|-------------|-------------|
| Status | `sensor` | -- | ONLINE, DEGRADED, and so on |
| Used | `sensor` | -- | Used space in percent |
| Free Space | `sensor` | `data_size` | Free space in GB |
| Total Size | `sensor` | `data_size` | Total space in GB |
| Errors | `sensor` | -- | Read, write and checksum errors for ZFS; all device error counters for Btrfs |
| Scrub Errors | `sensor` | -- | Errors found by the last scrub |
| Last Scrub | `sensor` | `timestamp` | When the last scrub ended. Unknown while a scrub runs or when the pool was never scrubbed |
| Missing Devices | `sensor` | -- | Number of missing devices (Btrfs only) |
| Problem | `binary_sensor` | `problem` | ON when the status is not ONLINE, a device is missing, or any error count is above 0 |

Acknowledging errors in Scrutiny stops repeat notifications but does not turn Problem off. To turn it off, clear the counters on the host (`zpool clear`, `btrfs device stats -z`), and for scrub errors finish a scrub without errors. Home Assistant updates when the collector runs again.

A pool that disappears from a host keeps its last reported state in Home Assistant until you archive or delete it in Scrutiny.

Set `web.mqtt.pools` to `false` to publish drives only. Pools and filesystems that were published before are removed from Home Assistant at the next start.

### Device Naming

The HA device name of a drive follows this priority:
1. **Custom label** (if set via the Scrutiny UI) -- e.g., "Parity Drive"
2. **Model + device name** -- e.g., "ST4000DM000 (sda)"
3. **Model name only** -- e.g., "ST4000DM000"
4. **Device name only** -- e.g., "sda"
5. **WWN fallback** -- e.g., "Drive 0x5000cca264eb01d7"

Pools and filesystems are named after the host and the pool, for example "nas tank". A label replaces the pool name. A Btrfs filesystem without a label uses its mount point.

Changing a label in Scrutiny immediately updates the device name in Home Assistant.

### Behavior

- **Startup**: On startup, Scrutiny publishes discovery configs and current state for all active (non-archived) devices, pools and filesystems
- **SMART upload**: Each time a collector uploads new S.M.A.R.T data, the device state is published to MQTT
- **Pool upload**: Each time a ZFS or Btrfs collector uploads metrics, the pool or filesystem is published to MQTT
- **Device registration**: New devices are published to HA when first detected by a collector
- **Archiving**: Archiving a device, pool or filesystem removes it from HA; unarchiving restores it
- **Deletion**: Deleting a device, pool or filesystem removes it from HA
- **Availability**: Scrutiny publishes an LWT (Last Will and Testament) message so HA marks all entities as unavailable if the Scrutiny server goes offline

### Troubleshooting

See [docs/TROUBLESHOOTING_NOTIFICATIONS.md](./docs/TROUBLESHOOTING_NOTIFICATIONS.md#mqtt--home-assistant) for MQTT troubleshooting tips.

## Performance Benchmarking

Scrutiny can run periodic [fio](https://fio.readthedocs.io/) benchmarks on your drives and track performance over time. This helps detect drive degradation before S.M.A.R.T failures appear -- a drive that is suddenly 50% slower may be failing even if S.M.A.R.T attributes look normal.

### What's Measured

| Metric | Description |
| ------ | ----------- |
| Sequential Read/Write | Throughput in bytes/sec (large block sequential I/O) |
| Random Read/Write IOPS | Input/output operations per second (4K random I/O) |
| Read/Write Latency | Average, P50, P95, P99 latency in nanoseconds |
| Mixed Read/Write IOPS | Combined random read+write performance |

### How It Works

1. The **performance collector** (`scrutiny-collector-performance`) runs fio benchmarks on configured devices
2. Results are uploaded to the Scrutiny API and stored as time-series data in InfluxDB
3. The **web UI** displays performance history charts and summary cards on the device detail page
4. A **baseline** is computed from the last 5 results, and current results are compared against it
5. **Degradation detection** flags warnings (>20% throughput drop or >30% latency increase) and failures (>40% / >60%)

### Deployment

The performance collector is available as a separate Docker image:

```bash
docker run --restart unless-stopped \
  --cap-add SYS_RAWIO \
  --cap-add SYS_ADMIN \
  --device=/dev/sda \
  --device=/dev/sdb \
  -e COLLECTOR_PERF_API_ENDPOINT=http://SCRUTINY_WEB_IPADDRESS:8080 \
  --name scrutiny-perf-collector \
  ghcr.io/starosdev/scrutiny:latest-collector-performance
```

The collector requires direct device access (not virtualized). Running benchmarks will temporarily increase I/O on the target drives, so schedule accordingly.

Write tests need a writable filesystem on the target device, because the
benchmark writes a temporary file into it. Passing the device node alone yields
read-only results: raw block device write tests are disabled so a benchmark can
never overwrite data. Mount the device's filesystem into the container
(`-v /data:/data`) to measure writes. Any filesystem the device backs is
eligible, including the root filesystem on a single-disk host; set
`performance.allow_direct_device_io: true` to keep read-only results, or name a
specific filesystem with `performance.mount_points`. See
[docs/TROUBLESHOOTING_PERFORMANCE_COLLECTOR.md](./docs/TROUBLESHOOTING_PERFORMANCE_COLLECTOR.md)
when write tests are skipped.

### Viewing Results

Performance data appears on the device detail page when benchmark results are available. The UI shows:

- **Summary cards** with latest values and baseline comparison badges
- **Throughput chart** -- sequential read/write bandwidth over time
- **IOPS chart** -- random read/write and mixed IOPS over time
- **Latency chart** -- read latency (average, P95, P99) over time

Use the duration selector to view day, week, month, or year ranges.

## Workload Insights

Scrutiny computes drive workload statistics from existing S.M.A.R.T attribute and device-log history. No additional collector configuration is required -- once at least two data points exist for a device, workload insights are available.

### What's Computed

| Metric | Description |
| ------ | ----------- |
| Daily Writes / Reads | Average bytes written/read per day over the selected duration |
| R/W Ratio | Ratio of read to write volume (e.g., 2.0:1 means 2x more reads than writes) |
| Intensity | Workload classification: idle, light, medium, or heavy based on total daily I/O |
| SSD Endurance | SMART-reported wear percentage, plus optional rated-TBW usage when configured per device |
| Est. Remaining | Projected remaining lifespan in days/years based on current usage rate |
| Activity Spike | Alert when recent write activity exceeds 3x the baseline average |

### Computation Details

1. Scrutiny queries cumulative read/write counters from InfluxDB: Total LBAs Written/Read for ATA, Data Units Written/Read for NVMe, and gigabytes-processed fields from SCSI/SAS Read/Write Error Counter log pages
2. The delta between the first and last data points in the selected time range is used to compute daily rates
3. Intensity is classified by total daily I/O: idle (<1 GB/day), light (1-20 GB), medium (20-100 GB), heavy (>100 GB)
4. SSD endurance is estimated from wear-leveling or percentage-used SMART attributes combined with power-on hours
5. If a rated TBW value is configured for a device, Scrutiny also shows cumulative TB written versus the configured limit
6. Spike detection compares the most recent daily rate against the long-term baseline

### Supported Protocols

- **ATA**: Uses SMART attributes 241/242 (Total LBAs Written/Read) or DeviceStats 1.24/1.40 (Logical Sectors Written/Read)
- **NVMe**: Uses Data Units Written/Read counters
- **SCSI/SAS**: Uses the "gigabytes processed" fields from the SCSI Read/Write Error Counter log pages as cumulative read/write counters. SAS SSDs that report the Solid State Media log page's "Percentage used endurance indicator" (`endurance_used`) also get endurance/percentage-used tracking, matching NVMe. Not all SAS drives report these fields, in which case workload/endurance data is unavailable for that device.

On SCSI/SAS drives that report the General Statistics and Performance log, the device detail page also tracks cumulative read commands, write commands, and idle time. Scrutiny converts idle intervals to whole seconds using the drive's interval descriptor (`integer × 10^(-exponent)` seconds per interval). These activity counters have no default failure thresholds and do not affect workload or TBW estimates.

### Viewing Workload Data

Open **Workload** from the main navigation, or from the bottom bar on a phone. Use the duration selector (Day, Week, Month, Year, All) to adjust the analysis window. Click any row to navigate to the device detail page.

### Rated TBW Overrides

Some SSDs report misleading wear percentages through SMART. To supplement those values, you can set a per-device rated TBW value from the device detail page. Scrutiny will then show:

- TB written so far
- Rated TBW
- TBW used percentage

This value is user-supplied and does not replace the existing SMART wear indicators.

## SMART Self-Test History

Scrutiny now retains ATA and SCSI/SAS SMART self-test log entries that are already present in uploaded `smartctl` payloads. On ATA and SCSI/SAS drive detail pages, the web UI shows a **SMART Self-Tests** card with the recorded test type, pass/attention status, controller detail string, and power-on age.

- Data is read from normal SMART uploads. To let the collector start the tests too, see [Scheduled Self-Tests](#scheduled-self-tests)
- Both ATA (`AtaSmartSelfTestLog`) and SCSI/SAS (`scsi_self_test_N` log entries) devices show this section
- Scrutiny keeps the most recent 21 entries per physical device identity using collection time and controller log position, including when ATA lifetime hours wrap
- Raw controller hours remain available. SCSI/SAS entries report smartctl's absolute, non-wrapping `accumulated_power_on_hours`, so their power-on age is known until the counter reaches its 65,535-hour limit. ATA entries use a 16-bit lifetime-hours counter that can wrap; for those, an absolute power-on age is shown only when the current Power-On Hours and log order identify one rollover epoch, otherwise the UI shows "Unknown (may be wrapped)"
- The page also shows how long the drive has been powered on since its last completed short or long test. Aborted, interrupted and running tests do not count
- To get a warning on the drive page when that is too long, set **Self-Test Overdue After (days)** under **Settings > Health and alerts** (`metrics.self_test_max_age_days`, 1 to 3650; 0, the default, turns it off). A day is 24 hours of power-on time. It sends no notification
- Scrutiny shows **Unknown** and does not warn when it cannot tell the age, for example when the ATA counter may have wrapped or has stopped at its 65,535-hour limit, as it does on some drives, when the drive logs no hours, or when a SCSI/SAS drive's counter has reached its 65,535-hour limit. A drive with no recorded test gets no warning either
- Existing history remains intact during upgrade. ATA ages stay unknown until a new collection provides enough context; already pruned or overwritten records cannot be recovered
- Rolling back to a web release that uses the old raw-lifetime uniqueness key requires restoring a pre-upgrade database backup
- The API route `GET /api/device/{id}/selftest` returns the same history used by the device detail page
- The web UI shows history only. It cannot start or schedule a self-test
- See [PR #848](https://github.com/Starosdev/scrutiny/pull/848) for background on SCSI/SAS self-test history and endurance handling

## Scheduled Self-Tests

The SMART collector can tell your drives to run their own self-tests. This is **off by default**, and you turn it on for each collector by setting an interval in `collector.yaml` or with environment variables:

```yaml
self_test:
  short_interval_days: 7
  long_interval_days: 30
  window: '22:00-06:00'
  short_only:
    - 'ZA00AAAA'
```

| Config Key | Environment Variable | Default | Description |
| --- | --- | --- | --- |
| `self_test.short_interval_days` | `COLLECTOR_SELF_TEST_SHORT_INTERVAL_DAYS` | `0` (off) | Days between short tests, which take a few minutes |
| `self_test.long_interval_days` | `COLLECTOR_SELF_TEST_LONG_INTERVAL_DAYS` | `0` (off) | Days between long tests, which read the whole drive for hours |
| `self_test.max_concurrent_long` | `COLLECTOR_SELF_TEST_MAX_CONCURRENT_LONG` | `1` | Long tests that may run at the same time for this collector |
| `self_test.window` | `COLLECTOR_SELF_TEST_WINDOW` | any time | Local times between which tests may start, such as `22:00-06:00` |
| `self_test.exclude` | `COLLECTOR_SELF_TEST_EXCLUDE` | none | Drives that get no test |
| `self_test.short_only` | `COLLECTOR_SELF_TEST_SHORT_ONLY` | none | Drives that never get a long test |
| `self_test.state_file` | `COLLECTOR_SELF_TEST_STATE_FILE` | see below | File where the collector records the tests it started |

> **Leave failing drives out of long tests.** A long test reads the whole drive, which can finish off a drive that is already failing. Copy its data first, and add the drive to `short_only` or `exclude`. Scrutiny starts no long test on a drive whose own SMART status says that it is failing, but many drives fail without saying so.

- At the end of each SMART collection, the collector starts the tests that are due. There is no separate schedule, so tests can only start when a collection runs. With a `window`, make sure that a collection runs inside it. In a container, set `TZ` for local time
- The drive runs the test itself and stays usable. Its result arrives with a later SMART collection
- The drive's own log says when it was last tested, so tests started by hand or by another program count too. A day is 24 hours of power-on time. A long test also counts as a short one, and a test that did not finish is tried again after a day
- The drive that has waited longest for a long test goes first. The others wait for a later collection. With one collection a day and the default limit, at most one long test starts each day, so allow at least as many days as you have drives
- A drive that is already running a test is left alone, and any running test counts towards the limit
- Name drives in `exclude` and `short_only` by serial number, or by the device path that Scrutiny uses, such as `/dev/sda`. Paths can change after a restart, so serial numbers are safer. Quote them in YAML, and separate them with spaces in an environment variable. The collector logs a warning for a name that matches no drive
- A test that could not start is logged and sent as a collector error, which notifies you if **Notify on Collector smartctl Errors** is on
- A drive only remembers its last 21 tests, so `long_interval_days` can be at most 18 times `short_interval_days`
- Only ATA (SATA) drives are supported. NVMe, SCSI/SAS and eMMC drives are never tested
- The collector also records the tests it started in `state_file`. That is for drives whose log cannot be used: some accept a test and never log it, which is reported as a collector error, and on some the hour counter has stopped at 65,535. When the age of the last test is unknown, the first test starts one full interval after you turn this on
- By default the file is `/opt/scrutiny/config/.self-tests.json` if that directory exists, or else `scrutiny/self-tests.json` in the cache directory of the user that runs the collector. The `omnibus` and `collector-omnibus` images have that directory. The plain `collector` image does not, so mount a volume there or set `state_file`. If it cannot be written, for example because the config volume is read-only, no test starts and the collector reports it. Set `state_file` to a writable path on a volume, so that the record outlasts the container

## SMART Error Log

The drive detail page of ATA and NVMe drives shows the errors the drive recorded itself, such as an unreadable sector with its address and the drive's power-on age at that moment. Scrutiny reads them from normal SMART uploads, so only the server needs this version.

- The page shows the drive's total count and its newest entries: up to 8 on ATA and 16 on NVMe with the default collector command
- A rise of the count is marked for a week after the upload that first showed it
- The log is informational. It does not change the drive status or send notifications, because drives also log harmless errors. Many NVMe drives count every command they do not support
- NVMe drives do not record when an error happened. Some clear the entries when they lose power but keep the total
- SCSI/SAS drives report error counters in the attribute table instead
- The API route is `GET /api/device/{id}/error-log`

## SMART Attribute Overrides

Scrutiny allows you to customize how individual SMART attributes are evaluated. Use this to suppress false positives, ignore noisy attributes, force specific statuses, or set custom warning/failure thresholds.

### From the Device Detail Page (Quick Action)

1. Open a drive. In the new interface, select **SMART**
2. Find the attribute in the table
3. Click the three-dot menu in the **Actions** column (appears on failed/warning attributes)
4. Select **Ignore attribute** to suppress it, **Force passed** to override its status, or **Acknowledge current value** to accept the value as it stands today

These quick actions create device-specific overrides. To remove an override, click the purple tune icon and select **Remove override**.

### From Dashboard Settings (Global)

1. Open **Settings**. On a phone, select **More > Settings**.
2. Select **SMART overrides**. In Classic, open Dashboard Settings and expand **SMART Attribute Overrides**.
3. Fill in the override form:
   - **Protocol**: ATA, NVMe, SCSI, or eMMC
   - **Attribute ID**: The attribute identifier (e.g., `199` for UltraDMA CRC Error Count, `media_errors` for NVMe)
   - **Action**: Ignore, Force Status, Acknowledge Current Value, or Custom Threshold
   - **Device**: required for Acknowledge, since it pins the pass to one device's current value
   - **Device WWN** (optional): Leave empty to apply globally, or specify a WWN for a single device
4. Click **Add Override**

### From Config File

Add overrides to `scrutiny.yaml` under `smart.attribute_overrides`. See [example.scrutiny.yaml](example.scrutiny.yaml) for examples including ignore, force status, and custom threshold configurations.

### Override Types

| Action | Behavior |
| ------ | -------- |
| Ignore | Attribute marked as passed; excluded from device failure status and notifications |
| Force Status | Overrides computed status to passed, warn, or failed |
| Acknowledge Current Value | Attribute passes while its value stays where it is now. Any change restores the normal verdict, so a one-off event stops alerting without hiding the next one. Requires a device. A manufacturer SMART failure is never masked |
| Custom Threshold | Replaces default thresholds with user-defined warn_above/fail_above values |

Overrides apply at the next SMART data collection. Device status is recalculated immediately when overrides are added or removed via the UI.

#### Command Timeout (attribute 188) on SSDs

Scrutiny does not apply its own failure limits to attribute 188 on SATA SSDs. Some SSDs also count harmless link resets there, for example at each warm reboot. A bad cable or controller can raise the count too. To get a warning when it rises on an SSD, add a **Custom Threshold** for that drive with protocol `ATA`, attribute ID `188`, and **Warn Above** set a little higher than the current raw value.

## Consumer Drive Profiles

Scrutiny can apply vetted ATA consumer drive model or family overrides when evaluating SMART status and computing replacement risk. These profiles are intended to improve interpretation for common SATA HDD and SSD lines using validated thresholds informed by Backblaze failure data.

The feature is enabled by default and can be disabled under **Settings > Health and alerts > Consumer Drive Profiles** if you prefer generic ATA rules only. On ATA drive detail pages, Scrutiny also shows which evaluation path was used so the replacement-risk output is transparent:

- matched consumer drive profile family
- generic ATA rules because profiles were disabled
- generic ATA rules because no vetted profile matched the drive

For matching behavior, confidence thresholds, and API fields such as `consumer_drive_profiles_enabled` and `consumer_drive_profile_family`, see [docs/CONSUMER_DRIVE_PROFILES.md](./docs/CONSUMER_DRIVE_PROFILES.md).

## Notifications

Scrutiny supports multiple notification target types:

- Shoutrrr targets using the existing `discord://`, `smtp://`, `telegram://`, `gotify://`, and similar URL formats
- Apprise targets using an explicit `apprise+` prefix, for example `apprise+mailto://...`, `apprise+gotify://...`, or `apprise+https://discord.com/api/webhooks/...`
- Custom `script://` targets that execute a local script with notification metadata in environment variables. These are accepted only from the `notify.urls` config setting, not from the UI or API
- Raw `http://` and `https://` webhook targets

This keeps existing Shoutrrr configuration backward compatible while adding Apprise as a second notification engine. If you want Scrutiny to route a target through Apprise, the `apprise+` prefix is required.

Common examples:

- `discord://token@webhookid`
- `gotify://gotify-host/token`
- `script:///file/path/on/disk`
- `https://www.example.com/path`
- `apprise+mailto://example.com?user=alerts@example.com&pass=app-password&to=admin@example.com`
- `apprise+gotify://gotify-host/token`
- `apprise+tgram://123456789:ABCDEF/123456789/`

Check the `notify.urls` section of [example.scrutiny.yaml](example.scrutiny.yaml) for more examples.

For more information and troubleshooting, see the [TROUBLESHOOTING_NOTIFICATIONS.md](./docs/TROUBLESHOOTING_NOTIFICATIONS.md) file

Quiet-hours digests are delivered on the next background check after quiet hours end, even when missed-ping alerts are disabled. Failed or rate-limited digests remain queued for retry. The check uses **Missed Ping Check Interval** (default: 5 minutes).

### Drive Temperature Notifications

Enable **Temperature Notifications** under **Settings > Health and alerts** to alert when any unmuted drive stays at or above a global threshold (default: **55°C for 30 minutes**). The UI uses your selected Celsius/Fahrenheit unit; the backend stores whole degrees Celsius. A duration of **0** alerts on the first hot reading. Each excursion alerts once and re-arms after a valid reading below the threshold. Unknown readings (0 or lower) are ignored.

Checks run on collector uploads, so delivery can be delayed until the next upload. After a server restart, Scrutiny can seed the timer from up to 24 hours of raw temperature history when storage is enabled and the history includes the current upload. Otherwise timing starts with that upload. Longer durations may need additional time after restarting, and an ongoing excursion may notify again after each restart. Quiet hours and rate limits apply.

Changing the threshold/duration or receiving an upload while notifications are disabled or the device is muted resets its timer. On resuming, the next hot reading starts a new timer. See [temperature notification troubleshooting](docs/TROUBLESHOOTING_NOTIFICATIONS.md#drive-temperature-notifications) for details.

Temperature alerts ignore **Repeat Notifications**: each sustained hot excursion sends one alert, and cooling below the threshold re-arms silently. There is no recovery notification or hysteresis margin.

### Heartbeat Notifications

Scrutiny can send periodic "all clear" heartbeat notifications to confirm the monitoring system is running and all drives are healthy. This is useful for integration with uptime monitoring tools like Uptime Kuma. When delivered through SMTP or HTML-capable Apprise targets, heartbeat messages use the same HTML-plus-plain-text pattern as the other email notifications.

- **Disabled by default** -- enable via Settings in the web UI or the `/api/settings` API
- **Configurable interval** -- defaults to every 24 hours
- **Suppressed during failures** -- heartbeat is not sent if any drive has active failures (failure notifications take priority)

### Per-Device Notification Control

You can mute notifications for specific devices through the web UI. This is useful for drives that are known to have issues but are being monitored before replacement.

### Scheduled Reports [WIP]

Scrutiny can generate and email periodic health reports summarizing device status, temperature, alerts, and ZFS pool health. Reports are sent via your configured notification URLs. SMTP deliveries use multipart email with separate HTML and plain-text bodies. HTML-capable Apprise targets receive the HTML body when supported by the destination, while plain-text-only targets receive the text body.

> **Note:** This feature is a work in progress. It is functional and tested, but the UI and report content may change based on feedback. We'd appreciate hearing about your experience -- please open an issue with suggestions or bug reports.

Configure delivery under **Settings > Scheduled reports** or through `/api/settings`. Set the [PDF directory](docs/UPGRADE_2.0.md#report-pdf-directory-is-config-only) in the server configuration.

| Setting | Key | Default | Description |
| ------- | --- | ------- | ----------- |
| Enable reports | `metrics.report_enabled` | `false` | Master toggle for scheduled reports |
| Daily reports | `metrics.report_daily_enabled` | `false` | Enable daily report |
| Daily time | `metrics.report_daily_time` | `"03:00"` | Time to send daily report (24h format) |
| Weekly reports | `metrics.report_weekly_enabled` | `false` | Enable weekly report |
| Weekly day | `metrics.report_weekly_day` | `1` | Day of week (0=Sunday, 1=Monday, ..., 6=Saturday) |
| Weekly time | `metrics.report_weekly_time` | `"03:00"` | Time to send weekly report |
| Monthly reports | `metrics.report_monthly_enabled` | `false` | Enable monthly report |
| Monthly day | `metrics.report_monthly_day` | `1` | Day of month (1-28) |
| Monthly time | `metrics.report_monthly_time` | `"03:00"` | Time to send monthly report |
| PDF export | `metrics.report_pdf_enabled` | `false` | Also save reports as PDF files |
| PDF path | `web.reports.path` (config file only) | `"/opt/scrutiny/reports"` | Directory for PDF files |

The API examples below read your Scrutiny token from `SCRUTINY_TOKEN`. A named token needs the `admin` scope.

**Example API call to enable daily reports:**

```bash
curl -X POST http://localhost:8080/api/settings \
  -H "Authorization: Bearer $SCRUTINY_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"metrics": {"report_enabled": true, "report_daily_enabled": true, "report_daily_time": "07:00"}}'
```

**On-demand report generation:**

```bash
# Generate and send a report immediately
curl -H "Authorization: Bearer $SCRUTINY_TOKEN" \
  'http://localhost:8080/api/reports/generate?period=daily&test=true'

# Generate a PDF report
curl -H "Authorization: Bearer $SCRUTINY_TOKEN" \
  'http://localhost:8080/api/reports/generate?period=daily&format=pdf'
```

**Report content includes:**

- Overall health status (passed/warning/failed) with color-coded banner
- Summary counts (total, passed, warning, failed devices)
- Failure and warning details per device
- Device table with status, temperature, power-on hours, and alert counts
- Temperature summary (hottest/coldest devices)
- ZFS pool health (if applicable)

### Missed Ping Digest

When multiple collectors miss their expected check-in within the configured timeout, Scrutiny sends a single consolidated notification listing all affected devices, instead of flooding your inbox with one email per device.

While missed ping alerts are enabled, the drive list and the drive page also mark each of these drives **Not reporting**. When there are any, a **not reporting** button next to the health counts shows only those drives.

### Testing Notifications

You can test that your notifications are configured correctly by posting an empty payload to the notifications health check API.

```bash
curl -X POST -H "Authorization: Bearer $SCRUTINY_TOKEN" \
  http://localhost:8080/api/health/notify
```

The test route sends through the same configured targets as normal notifications, including Shoutrrr, explicit `apprise+...` targets, scripts, and raw webhooks.

# Debug mode & Log Files
Scrutiny provides various methods to change the log level and generate log files.
The web server and collector have **independent** log configurations and can be set separately.

## Shared Startup Banner Suppression

Set `SCRUTINY_NO_LOGO=true` to suppress the ASCII startup banner in the web binary and all container-facing collector binaries.

By default, the banner is still printed during startup. This env var is evaluated at process startup, so it works alongside `SCRUTINY_LOG_LEVEL` and `COLLECTOR_LOG_LEVEL` when you want quiet `WARN` or `ERROR` startup behavior without changing the default banner behavior for other runs.

## Valid Log Levels

The following log levels are supported (case-insensitive), listed from highest to lowest severity:

| Level | Description |
| --- | --- |
| `PANIC` | Calls panic after logging |
| `FATAL` | Calls os.Exit(1) after logging |
| `ERROR` | Error conditions |
| `WARN` | Warning conditions (also accepts `WARNING`) |
| `INFO` | General operational messages **(default)** |
| `DEBUG` | Verbose diagnostic information |
| `TRACE` | Very fine-grained diagnostic information |

Setting a level includes all messages at that level **and above** (higher severity).
For example, setting `WARN` will show WARN, ERROR, FATAL, and PANIC messages, but not INFO, DEBUG, or TRACE.

## Web Server/API

You can use environmental variables to enable debug logging and/or log files for the web server:

```bash
DEBUG=true
SCRUTINY_NO_LOGO=true
SCRUTINY_LOG_FILE=/tmp/web.log
```

You can configure the log level and log file in the config file:

```yml
log:
  file: '/tmp/web.log'
  level: DEBUG
```

Or if you're not using docker, you can pass CLI arguments to the web server during startup:

```bash
scrutiny start --debug --log-file /tmp/web.log
```

### Web Server Environment Variable Overrides

Any web server configuration key can be overridden via environment variables using the `SCRUTINY_` prefix.
Dots and dashes in key names become underscores.

| Config Key | Environment Variable | Default Value |
| --- | --- | --- |
| `web.listen.port` | `SCRUTINY_WEB_LISTEN_PORT` | `8080` |
| `web.listen.host` | `SCRUTINY_WEB_LISTEN_HOST` | `0.0.0.0` |
| `web.listen.basepath` | `SCRUTINY_WEB_LISTEN_BASEPATH` | `` |
| `web.listen.read_timeout_seconds` | `SCRUTINY_WEB_LISTEN_READ_TIMEOUT_SECONDS` | `10` |
| `web.listen.write_timeout_seconds` | `SCRUTINY_WEB_LISTEN_WRITE_TIMEOUT_SECONDS` | `30` |
| `web.listen.idle_timeout_seconds` | `SCRUTINY_WEB_LISTEN_IDLE_TIMEOUT_SECONDS` | `60` |
| `web.database.location` | `SCRUTINY_WEB_DATABASE_LOCATION` | `/opt/scrutiny/config/scrutiny.db` |
| `web.database.journal_mode` | `SCRUTINY_WEB_DATABASE_JOURNAL_MODE` | `WAL` |
| `web.database.type` | `SCRUTINY_WEB_DATABASE_TYPE` | `sqlite` (or `postgres`, see [PostgreSQL](docs/POSTGRESQL.md)) |
| `web.database.dsn` | `SCRUTINY_WEB_DATABASE_DSN` | `` (required for `postgres`) |
| `web.database.max_open_conns` | `SCRUTINY_WEB_DATABASE_MAX_OPEN_CONNS` | `10` (PostgreSQL only) |
| `web.database.max_idle_conns` | `SCRUTINY_WEB_DATABASE_MAX_IDLE_CONNS` | `5` (PostgreSQL only) |
| `web.src.frontend.path` | `SCRUTINY_WEB_SRC_FRONTEND_PATH` | `/opt/scrutiny/web` |
| `web.zfs.allow_pool_modifications` | `SCRUTINY_WEB_ZFS_ALLOW_POOL_MODIFICATIONS` | `true` |
| `web.influxdb.scheme` | `SCRUTINY_WEB_INFLUXDB_SCHEME` | `http` |
| `web.influxdb.host` | `SCRUTINY_WEB_INFLUXDB_HOST` | `localhost` |
| `web.influxdb.port` | `SCRUTINY_WEB_INFLUXDB_PORT` | `8086` |
| `web.influxdb.org` | `SCRUTINY_WEB_INFLUXDB_ORG` | `scrutiny` |
| `web.influxdb.bucket` | `SCRUTINY_WEB_INFLUXDB_BUCKET` | `metrics` |
| `web.influxdb.token` | `SCRUTINY_WEB_INFLUXDB_TOKEN` | (empty: generated at first InfluxDB setup and saved to `web.secrets.dir`) |
| `web.influxdb.init_username` | `SCRUTINY_WEB_INFLUXDB_INIT_USERNAME` | `admin` |
| `web.influxdb.init_password` | `SCRUTINY_WEB_INFLUXDB_INIT_PASSWORD` | (empty: generated at first InfluxDB setup and saved to `web.secrets.dir`) |
| `web.influxdb.tls.insecure_skip_verify` | `SCRUTINY_WEB_INFLUXDB_TLS_INSECURE_SKIP_VERIFY` | `false` |
| `web.influxdb.retention_policy` | `SCRUTINY_WEB_INFLUXDB_RETENTION_POLICY` | `true` |
| `web.influxdb.retention.daily` | `SCRUTINY_WEB_INFLUXDB_RETENTION_DAILY` | `2419200` (28 days) |
| `web.influxdb.retention.weekly` | `SCRUTINY_WEB_INFLUXDB_RETENTION_WEEKLY` | `8467200` (14 weeks) |
| `web.influxdb.retention.monthly` | `SCRUTINY_WEB_INFLUXDB_RETENTION_MONTHLY` | `96768000` (37 months) |
| `web.metrics.enabled` | `SCRUTINY_WEB_METRICS_ENABLED` | `true` |
| `web.metrics.token` | `SCRUTINY_WEB_METRICS_TOKEN` | `` |
| `web.uptime_kuma.enabled` | `SCRUTINY_WEB_UPTIME_KUMA_ENABLED` | Not set (uses the saved setting). Use `true` or `false`; other text counts as `false` |
| `web.uptime_kuma.push_url` | `SCRUTINY_WEB_UPTIME_KUMA_PUSH_URL` | Not set (uses the saved setting) |
| `web.uptime_kuma.insecure_skip_verify` | `SCRUTINY_WEB_UPTIME_KUMA_INSECURE_SKIP_VERIFY` | `false` |
| `web.auth.enabled` | `SCRUTINY_WEB_AUTH_ENABLED` | `false` |
| `web.auth.token` | `SCRUTINY_WEB_AUTH_TOKEN` | (empty: with auth on, the omnibus image generates one and the web image does not start) |
| `web.auth.jwt_secret` | `SCRUTINY_WEB_AUTH_JWT_SECRET` | (empty: generated and saved to `web.secrets.dir`) |
| `web.auth.jwt_expiry_hours` | `SCRUTINY_WEB_AUTH_JWT_EXPIRY_HOURS` | `24` |
| `web.auth.admin_username` | `SCRUTINY_WEB_AUTH_ADMIN_USERNAME` | `admin` |
| `web.auth.admin_password` | `SCRUTINY_WEB_AUTH_ADMIN_PASSWORD` | `` |
| `web.docs.public` | `SCRUTINY_WEB_DOCS_PUBLIC` | `false` |
| `web.secrets.dir` | `SCRUTINY_WEB_SECRETS_DIR` | `/opt/scrutiny/config` |
| `web.listen.trusted_proxies` | `SCRUTINY_WEB_LISTEN_TRUSTED_PROXIES` | `` |
| `web.listen.max_body_bytes` | `SCRUTINY_WEB_LISTEN_MAX_BODY_BYTES` | `16777216` |
| `web.reports.path` | `SCRUTINY_WEB_REPORTS_PATH` | `/opt/scrutiny/reports` |
| `web.mqtt.enabled` | `SCRUTINY_WEB_MQTT_ENABLED` | `false` |
| `web.mqtt.broker` | `SCRUTINY_WEB_MQTT_BROKER` | `tcp://localhost:1883` |
| `web.mqtt.username` | `SCRUTINY_WEB_MQTT_USERNAME` | `` |
| `web.mqtt.password` | `SCRUTINY_WEB_MQTT_PASSWORD` | `` |
| `web.mqtt.client_id` | `SCRUTINY_WEB_MQTT_CLIENT_ID` | `scrutiny` |
| `web.mqtt.topic_prefix` | `SCRUTINY_WEB_MQTT_TOPIC_PREFIX` | `homeassistant` |
| `web.mqtt.qos` | `SCRUTINY_WEB_MQTT_QOS` | `1` |
| `web.mqtt.retain` | `SCRUTINY_WEB_MQTT_RETAIN` | `true` |
| `web.mqtt.pools` | `SCRUTINY_WEB_MQTT_POOLS` | `true` |
| `log.level` | `SCRUTINY_LOG_LEVEL` | `INFO` |
| `log.file` | `SCRUTINY_LOG_FILE` | `` |
| `notify.urls` | `SCRUTINY_NOTIFY_URLS` | `` |
| `notify.subject_prefix` | `SCRUTINY_NOTIFY_SUBJECT_PREFIX` | `` |
| `failures.transient.ata` | `SCRUTINY_FAILURES_TRANSIENT_ATA` | `[195]` |
| `failures.ignored.ata` | `SCRUTINY_FAILURES_IGNORED_ATA` | `[]` |
| `failures.ignored.devstat` | `SCRUTINY_FAILURES_IGNORED_DEVSTAT` | `[]` |
| `failures.ignored.nvme` | `SCRUTINY_FAILURES_IGNORED_NVME` | `[]` |
| `failures.ignored.scsi` | `SCRUTINY_FAILURES_IGNORED_SCSI` | `[]` |

Environment variables take precedence over config file values. This is useful for containerized
deployments where you want to override specific settings without modifying the config file.

Example:

```bash
docker run -e SCRUTINY_WEB_LISTEN_PORT=9090 \
  -e SCRUTINY_WEB_INFLUXDB_HOST=influxdb.local \
  -e SCRUTINY_NO_LOGO=true \
  -e SCRUTINY_LOG_LEVEL=DEBUG \
  ghcr.io/starosdev/scrutiny:latest-web
```

## Collector

You can use environmental variables to enable debug logging and/or log files for the collector:

```bash
DEBUG=true
SCRUTINY_NO_LOGO=true
COLLECTOR_LOG_FILE=/tmp/collector.log
```

Or if you're not using docker, you can pass CLI arguments to the collector during startup:

```bash
scrutiny-collector-metrics run --debug --log-file /tmp/collector.log
```

### Collector Environment Variable Overrides

Any collector configuration key can be overridden via environment variables using the `COLLECTOR_` prefix.
Dots and dashes in key names become underscores.

| Config Key | Environment Variable | Default Value |
| --- | --- | --- |
| `host.id` | `COLLECTOR_HOST_ID` | hostname, else `/etc/machine-id`, else `/var/lib/dbus/machine-id` |
| `api.endpoint` | `COLLECTOR_API_ENDPOINT` | `http://localhost:8080` |
| `api.timeout` | `COLLECTOR_API_TIMEOUT` | `60` |
| `api.token` | `COLLECTOR_API_TOKEN` | `` |
| `commands.metrics_smartctl_bin` | `COLLECTOR_COMMANDS_METRICS_SMARTCTL_BIN` | `smartctl` |
| `commands.metrics_scan_args` | `COLLECTOR_COMMANDS_METRICS_SCAN_ARGS` | `--scan --json` |
| `commands.metrics_info_args` | `COLLECTOR_COMMANDS_METRICS_INFO_ARGS` | `--info --json` |
| `commands.metrics_smart_args` | `COLLECTOR_COMMANDS_METRICS_SMART_ARGS` | `--xall --json` |
| `commands.metrics_smartctl_wait` | `COLLECTOR_COMMANDS_METRICS_SMARTCTL_WAIT` | `0` |
| `commands.metrics_parallelism` | `COLLECTOR_COMMANDS_METRICS_PARALLELISM` | `1` |
| `allow_listed_devices` | `COLLECTOR_ALLOW_LISTED_DEVICES` | `[]` |
| `exclude` | (config file only) | `[]` |
| `exclude_virtual_disks` | `COLLECTOR_EXCLUDE_VIRTUAL_DISKS` | `true` |
| `log.level` | `COLLECTOR_LOG_LEVEL` | `INFO` |
| `log.file` | `COLLECTOR_LOG_FILE` | `` |

Environment variables take precedence over config file values. This is useful for containerized
deployments where you want to override specific settings without modifying the config file.

Example:

```bash
docker run -e COLLECTOR_COMMANDS_METRICS_SMART_ARGS="--xall --json -T permissive" \
  -e COLLECTOR_API_ENDPOINT=http://scrutiny-web:8080 \
  -e SCRUTINY_NO_LOGO=true \
  ghcr.io/starosdev/scrutiny:latest-collector
```

### Docker-Only Environment Variables

These environment variables are only available when running the collector in Docker containers (handled by the entrypoint script, not Viper configuration):

| Environment Variable | Default Value | Description |
| --- | --- | --- |
| `COLLECTOR_CRON_SCHEDULE` | `0 0 * * *` | Cron schedule for SMART data collection |
| `COLLECTOR_RUN_STARTUP` | `false` | Run collector immediately on container start |
| `COLLECTOR_RUN_STARTUP_SLEEP` | `1` | Delay in seconds before startup collection |

> **Startup runs in the omnibus image.** The all-in-one omnibus image starts the collector once shortly after the web service reports healthy, so its effective default is `true` rather than the `false` shown above. Set `COLLECTOR_RUN_STARTUP` to `false` to suppress that run and leave `COLLECTOR_CRON_SCHEDULE` as the only trigger. The standalone collector and collector-omnibus images default to `false` and run at startup only when the variable is `true`.
>
> Values are read the same way `strconv.ParseBool` reads them, so `false`, `False`, `f`, and `0` all suppress the run, with surrounding quotes and whitespace ignored.
>
> `COLLECTOR_RUN_STARTUP_SLEEP` has no effect in the all-in-one image. That image waits for the web service and its `/api/health` endpoint instead of sleeping for a fixed interval. The variable applies to the standalone collector images.
>
> Unraid installs created from `docker/unraid/scrutiny-omnibus.xml` before this behavior was fixed have `COLLECTOR_RUN_STARTUP` explicitly set to `false`, because that was the template default. Those containers stop collecting at startup once they are updated. Change the field to `true` to keep the previous behavior. The template now ships `true`.

## Performance Collector

The performance collector is a separate binary (`scrutiny-collector-performance`) that runs fio benchmarks. It can use its own config file (`collector-performance.yaml`) or fall back to the main `collector.yaml`.

```bash
DEBUG=true
SCRUTINY_NO_LOGO=true
COLLECTOR_PERF_LOG_FILE=/tmp/performance.log
```

Or via CLI:

```bash
scrutiny-collector-performance run --debug --log-file /tmp/performance.log --profile quick
```

### Performance Collector Environment Variable Overrides

The performance collector checks `COLLECTOR_PERF_` prefixed variables first, then falls back to `COLLECTOR_` prefixed variables.

| Config Key | Environment Variable | Default Value |
| --- | --- | --- |
| `host.id` | `COLLECTOR_PERF_HOST_ID` or `COLLECTOR_HOST_ID` | hostname, else `/etc/machine-id`, else `/var/lib/dbus/machine-id` |
| `api.endpoint` | `COLLECTOR_PERF_API_ENDPOINT` or `COLLECTOR_API_ENDPOINT` | `http://localhost:8080` |
| `performance.profile` | `COLLECTOR_PERF_PROFILE` | `quick` |
| `performance.enabled` | `COLLECTOR_PERFORMANCE_ENABLED` | `false` |
| `performance.allow_direct_device_io` | `COLLECTOR_PERFORMANCE_ALLOW_DIRECT_DEVICE_IO` | `false` |
| `performance.temp_file_size` | `COLLECTOR_PERFORMANCE_TEMP_FILE_SIZE` | `256M` |
| `performance.mount_points.<device>` | `COLLECTOR_PERFORMANCE_MOUNT_POINTS_<DEVICE>` | unset |
| `commands.performance_fio_bin` | `COLLECTOR_COMMANDS_PERFORMANCE_FIO_BIN` | `fio` |
| `log.level` | `COLLECTOR_LOG_LEVEL` | `INFO` |
| `log.file` | `COLLECTOR_PERF_LOG_FILE` or `COLLECTOR_LOG_FILE` | `` |

### Performance Collector Docker-Only Environment Variables

| Environment Variable | Default Value | Description |
| --- | --- | --- |
| `COLLECTOR_PERF_CRON_SCHEDULE` | `0 2 * * 0` | Cron schedule (default: Sunday 2 AM) |
| `COLLECTOR_PERF_RUN_STARTUP` | `false` | Run benchmark immediately on container start |
| `COLLECTOR_PERF_RUN_STARTUP_SLEEP` | `1` | Delay in seconds before startup run |

> **Startup runs in the omnibus image.** Setting `COLLECTOR_PERF_CRON_SCHEDULE` also enables a benchmark shortly after the all-in-one omnibus container starts. Set `COLLECTOR_PERF_RUN_STARTUP` to `false` to keep the schedule without the startup benchmark. The same applies to `COLLECTOR_ZFS_RUN_STARTUP`, `COLLECTOR_MDADM_RUN_STARTUP`, `COLLECTOR_BTRFS_RUN_STARTUP`, and `COLLECTOR_FILESYSTEM_RUN_STARTUP`.
>
> The matching `*_RUN_STARTUP_SLEEP` variables are likewise ignored by the all-in-one image.

Example:

```bash
docker run --restart unless-stopped \
  --cap-add SYS_RAWIO \
  --cap-add SYS_ADMIN \
  --device=/dev/sda \
  --device=/dev/sdb \
  -e COLLECTOR_PERF_API_ENDPOINT=http://scrutiny-web:8080 \
  -e COLLECTOR_PERF_PROFILE=quick \
  -e COLLECTOR_PERF_CRON_SCHEDULE="0 2 * * 0" \
  ghcr.io/starosdev/scrutiny:latest-collector-performance
```

`performance.mount_points` maps a device name (`sdb`) or WWN
(`0x5000cca7aae69487`) to the mount point the benchmark should write its test
file into, as the collector sees it. The environment variable form uppercases
the key and maps `-` to `_`, for example
`COLLECTOR_PERFORMANCE_MOUNT_POINTS_SDB=/data`. Set it when the device's
filesystem is reached through another layer such as LVM, mdadm, or ZFS. See
[docs/TROUBLESHOOTING_PERFORMANCE_COLLECTOR.md](./docs/TROUBLESHOOTING_PERFORMANCE_COLLECTOR.md).

## MDADM Collector

MDADM RAID monitoring is handled by a separate binary, `scrutiny-collector-mdadm`. It is not part of the SMART metrics collector or the fio performance collector.

The MDADM collector prefers its own config file, `collector-mdadm.yaml`, and falls back to `collector.yaml` if that file is not present.

### MDADM Collector Environment Variable Overrides

| Setting | Preferred Environment Variable | Fallback |
| --- | --- | --- |
| API endpoint | `COLLECTOR_MDADM_API_ENDPOINT` | `COLLECTOR_API_ENDPOINT` |
| API token | `COLLECTOR_MDADM_API_TOKEN` | `COLLECTOR_API_TOKEN` |
| Log file | `COLLECTOR_MDADM_LOG_FILE` | `COLLECTOR_LOG_FILE` |
| Debug logging | `COLLECTOR_MDADM_DEBUG` | `COLLECTOR_DEBUG` or `DEBUG` |

### MDADM Collector Docker-Only Scheduling Variables

| Environment Variable | Default Value | Description |
| --- | --- | --- |
| `COLLECTOR_MDADM_CRON_SCHEDULE` | `*/15 * * * *` | Cron schedule for MDADM collection |
| `COLLECTOR_MDADM_RUN_STARTUP` | `false` | Run collection immediately on container start |
| `COLLECTOR_MDADM_RUN_STARTUP_SLEEP` | `1` | Delay in seconds before the startup run |

For mounts, capabilities, compose examples, and troubleshooting, see [docs/MDADM_MONITORING.md](docs/MDADM_MONITORING.md).

If you upgrade from a build that registered MDADM arrays before `host_id` was persisted on re-registration, run one fresh MDADM collection on each affected host so grouped host headings can backfill correctly in the UI.

# Supported Architectures

| Architecture Name | Binaries | Docker |
| --- | --- | --- |
| linux-amd64 | :white_check_mark: | :white_check_mark: |
| linux-arm-5 | :white_check_mark: |  |
| linux-arm-6 | :white_check_mark: |  |
| linux-arm-7 | :white_check_mark: | web/collector only |
| linux-arm64 | :white_check_mark: | :white_check_mark: |
| freebsd-amd64 | :white_check_mark: |  |
| macos-amd64 | :white_check_mark: |  |
| macos-arm64 | :white_check_mark: |  |
| windows-amd64 | :white_check_mark: | WIP |
| windows-arm64 | :white_check_mark: |  |


# Contributing

Please see the [CONTRIBUTING.md](CONTRIBUTING.md) for instructions for how to develop and contribute to the scrutiny codebase.

Work your magic and then submit a pull request. We love pull requests!

If you find the documentation lacking, help us out and update this README.md. If you don't have the time to work on Scrutiny, but found something we should know about, please submit an issue.

# Versioning

We use SemVer for versioning. For the versions available, see the tags on this repository.

# Credits

**Original Author:** Jason Kulatunga ([@AnalogJ](https://github.com/AnalogJ)) -- Created Scrutiny and built the foundation this fork builds upon.

**Fork Maintainer:** [@Starosdev](https://github.com/Starosdev) -- Maintaining this fork with continued development and community contributions.

# License

- MIT
- Logo: [Glasses by matias porta lezcano](https://thenounproject.com/term/glasses/775232)
