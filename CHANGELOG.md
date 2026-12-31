# Changelog

All notable changes to Scrutiny will be documented in this file.

## [2.5.0](https://github.com/Starosdev/scrutiny/compare/v2.4.1...v2.5.0) (2026-12-29)

### Features

* **collector:** start drive self-tests on a schedule ([#1342](https://github.com/Starosdev/scrutiny/issues/1342)) ([20b3170](https://github.com/Starosdev/scrutiny/commit/20b3170e5f3238fd61623a679883b0cbbe3b837e))

### Bug Fixes

* **docker:** stop logging a false fatal error when a container stops ([#1341](https://github.com/Starosdev/scrutiny/issues/1341)) ([183f440](https://github.com/Starosdev/scrutiny/commit/183f440ae982322e04d1cd93843d31b685751247))
* **web:** do not reveal whether files outside the web directory exist ([#1344](https://github.com/Starosdev/scrutiny/issues/1344)) ([65fd85d](https://github.com/Starosdev/scrutiny/commit/65fd85d46a0ea77add8b41aa1dabf71820d48fd9))

## [2.4.1](https://github.com/Starosdev/scrutiny/compare/v2.4.0...v2.4.1) (2026-12-29)

### Bug Fixes

* **ui:** keep the dashboard header and settings hints readable on phones ([#1339](https://github.com/Starosdev/scrutiny/issues/1339)) ([0399a57](https://github.com/Starosdev/scrutiny/commit/0399a57834ab9629c60db2fe7d17487ec787659d))
* **ui:** make Export work on the Classic dashboard and in the Cards view ([#1338](https://github.com/Starosdev/scrutiny/issues/1338)) ([37a6990](https://github.com/Starosdev/scrutiny/commit/37a6990b1f69dc5ffb0d3191a634dceb708145fc))

## [2.4.0](https://github.com/Starosdev/scrutiny/compare/v2.3.0...v2.4.0) (2026-12-28)

### Features

* eMMC health in the summary, JSON export and an external dashboard guide ([#1335](https://github.com/Starosdev/scrutiny/issues/1335)) ([e8b6f49](https://github.com/Starosdev/scrutiny/commit/e8b6f497d69f17ec0f1f501b3608f483bf37b385))

## [2.3.0](https://github.com/Starosdev/scrutiny/compare/v2.2.0...v2.3.0) (2026-12-27)

### Features

* monitor the health of eMMC chips ([#1318](https://github.com/Starosdev/scrutiny/issues/1318)) ([e0bb87e](https://github.com/Starosdev/scrutiny/commit/e0bb87ef960ff096080d162a564eb7dcdba17545))
* **mqtt:** publish ZFS pools and Btrfs filesystems to Home Assistant ([#1327](https://github.com/Starosdev/scrutiny/issues/1327)) ([4f6f399](https://github.com/Starosdev/scrutiny/commit/4f6f399a2fc4d2685e1c42aa13ae3cbd71954233))
* show the SMART error log on the drive page ([#1320](https://github.com/Starosdev/scrutiny/issues/1320)) ([ba0a4f8](https://github.com/Starosdev/scrutiny/commit/ba0a4f8fe3543193f2bbbacce01b5aaec47934eb))
* **ui:** warn when a drive's self-test is overdue ([#1328](https://github.com/Starosdev/scrutiny/issues/1328)) ([ba3de51](https://github.com/Starosdev/scrutiny/commit/ba3de5157a315c399ee2b3750c4ea1d97d7a8586))

### Bug Fixes

* **backend:** do not show an old age for tests logged by a stopped hour counter ([#1332](https://github.com/Starosdev/scrutiny/issues/1332)) ([06c4b8a](https://github.com/Starosdev/scrutiny/commit/06c4b8a61011736139e508ca9aa98aae48b52de4))
* **ci:** build the beta images after master is synced into beta ([#1316](https://github.com/Starosdev/scrutiny/issues/1316)) ([4dc0d7a](https://github.com/Starosdev/scrutiny/commit/4dc0d7ad0a728e0c62205929d204a03cc6aad39d))
* **collector:** show the readable part of an eMMC firmware version ([#1330](https://github.com/Starosdev/scrutiny/issues/1330)) ([84c00f3](https://github.com/Starosdev/scrutiny/commit/84c00f3c842e844590a6099549471b56f2930913))
* **frontend:** say when a pool or array change cannot be saved ([#1317](https://github.com/Starosdev/scrutiny/issues/1317)) ([5044671](https://github.com/Starosdev/scrutiny/commit/5044671584cb887dee3be74cb71ad224d41a26e5))
* redact more secrets, lock settings, and correct drive identity and SSD scoring ([#1326](https://github.com/Starosdev/scrutiny/issues/1326)) ([a34b737](https://github.com/Starosdev/scrutiny/commit/a34b737d9726f2eb20a9c17aacf849a967d24abe))

## [2.2.0](https://github.com/Starosdev/scrutiny/compare/v2.1.0...v2.2.0) (2026-12-27)

### Features

* keep long-term usage history for ZFS pools and Btrfs filesystems ([#1311](https://github.com/Starosdev/scrutiny/issues/1311)) ([9c1f44e](https://github.com/Starosdev/scrutiny/commit/9c1f44e71e53bdbe1b8d2de08c83914571fbd88a))

### Bug Fixes

* keep the login logo in proportion and tuck away the token help ([#1313](https://github.com/Starosdev/scrutiny/issues/1313)) ([2811189](https://github.com/Starosdev/scrutiny/commit/281118975bc295f383321c6af3f08cd992af10eb))

### Refactoring

* **frontend:** remove unused markdown packages ([#1309](https://github.com/Starosdev/scrutiny/issues/1309)) ([7c7491b](https://github.com/Starosdev/scrutiny/commit/7c7491b516d30d8d1cc8cfc3b1cf8629c4ef43a0))

## [2.1.0](https://github.com/Starosdev/scrutiny/compare/v2.0.0...v2.1.0) (2026-12-26)

### Features

* **dashboard:** filter the drive list to drives that stopped reporting ([#1295](https://github.com/Starosdev/scrutiny/issues/1295)) ([1c235b7](https://github.com/Starosdev/scrutiny/commit/1c235b7497f9ba38ab517066378b5f4ed3aefc5a)), closes [#1292](https://github.com/Starosdev/scrutiny/issues/1292)
* **docker:** add health checks to the ZFS, Btrfs, MDADM and performance collector images ([#1285](https://github.com/Starosdev/scrutiny/issues/1285)) ([d094b0c](https://github.com/Starosdev/scrutiny/commit/d094b0cc1a1e835026f3c0925f2538e53132e5c8))
* **frontend:** add a page to create, list and revoke API tokens ([#1293](https://github.com/Starosdev/scrutiny/issues/1293)) ([213e637](https://github.com/Starosdev/scrutiny/commit/213e6373cc50a8108a0733ab9df98a34fdac64fa))
* **frontend:** manage several drives at once and move between drives with the arrow keys ([#1299](https://github.com/Starosdev/scrutiny/issues/1299)) ([0f169de](https://github.com/Starosdev/scrutiny/commit/0f169deaa5d1410bf1752e5b4c98116a2a56ddf9)), closes [#533](https://github.com/Starosdev/scrutiny/issues/533) [#533](https://github.com/Starosdev/scrutiny/issues/533) [#915](https://github.com/Starosdev/scrutiny/issues/915) [#533](https://github.com/Starosdev/scrutiny/issues/533)
* **notify:** acknowledge known Btrfs and ZFS errors ([#1281](https://github.com/Starosdev/scrutiny/issues/1281)) ([b4db572](https://github.com/Starosdev/scrutiny/commit/b4db572d58af8d07105dfea7c40565fcfa148ca4)), closes [#1136](https://github.com/Starosdev/scrutiny/issues/1136)
* **notify:** name the triggering attributes in SMART alerts ([#1279](https://github.com/Starosdev/scrutiny/issues/1279)) ([47dbed8](https://github.com/Starosdev/scrutiny/commit/47dbed883f91e4e5573f2d023c5b55d85445bd9f)), closes [#1106](https://github.com/Starosdev/scrutiny/issues/1106)
* **settings:** set auto-archiving of silent drives in the UI ([#1294](https://github.com/Starosdev/scrutiny/issues/1294)) ([525feea](https://github.com/Starosdev/scrutiny/commit/525feea10b97654d5ffa4a440dc6acc48c11bebb))
* show where collectors look for config and link versions to releases ([#1283](https://github.com/Starosdev/scrutiny/issues/1283)) ([03d8ac9](https://github.com/Starosdev/scrutiny/commit/03d8ac9b6790e98d6cceaf104b389250cbf0c223)), closes [#893](https://github.com/Starosdev/scrutiny/issues/893) [#925](https://github.com/Starosdev/scrutiny/issues/925) [#893](https://github.com/Starosdev/scrutiny/issues/893) [#925](https://github.com/Starosdev/scrutiny/issues/925)

### Bug Fixes

* **collector:** keep pool errors when a read fails ([#1289](https://github.com/Starosdev/scrutiny/issues/1289)) ([ef3793b](https://github.com/Starosdev/scrutiny/commit/ef3793b9ae5f1a0b303d3bce1170a074c5a3842b)), closes [#973](https://github.com/Starosdev/scrutiny/issues/973)
* **collector:** name the host in scan error notifications ([#1287](https://github.com/Starosdev/scrutiny/issues/1287)) ([7bcabd2](https://github.com/Starosdev/scrutiny/commit/7bcabd2bdeced53ef300c6043bb03a30f8fcb120)), closes [#1284](https://github.com/Starosdev/scrutiny/issues/1284)
* correct backend and collector follow-ups from the 2.0 review ([#1284](https://github.com/Starosdev/scrutiny/issues/1284)) ([5c148a8](https://github.com/Starosdev/scrutiny/commit/5c148a855a94be9b27b8c004711231fafa20fb7b))
* **dashboard:** hold the last temperature reading between readings ([#1280](https://github.com/Starosdev/scrutiny/issues/1280)) ([8f848bb](https://github.com/Starosdev/scrutiny/commit/8f848bb23aef05dce50065ff570b331faf1698a6)), closes [#1137](https://github.com/Starosdev/scrutiny/issues/1137) [#1076](https://github.com/Starosdev/scrutiny/issues/1076)
* **deps:** remove the unused bundled npm and its audit exceptions ([#1278](https://github.com/Starosdev/scrutiny/issues/1278)) ([50e6468](https://github.com/Starosdev/scrutiny/commit/50e6468ea43dbd2a20766012c5d06d661f832c89)), closes [#927](https://github.com/Starosdev/scrutiny/issues/927)
* **frontend:** restore drive dialog focus and improve storage and mobile labels ([#1286](https://github.com/Starosdev/scrutiny/issues/1286)) ([87a6d22](https://github.com/Starosdev/scrutiny/commit/87a6d22e6a8e1aa5ad45a48cf6226663757bb8fc))
* **frontend:** show heartbeat save errors and mark silent drives on the drive page ([#1298](https://github.com/Starosdev/scrutiny/issues/1298)) ([10e82dd](https://github.com/Starosdev/scrutiny/commit/10e82dd5d359b118678b3cc13529dd3fe6c461ed)), closes [#973](https://github.com/Starosdev/scrutiny/issues/973)
* **influxdb:** keep history when a downsample run is missed ([#1290](https://github.com/Starosdev/scrutiny/issues/1290)) ([b0a1801](https://github.com/Starosdev/scrutiny/commit/b0a1801d08d0ae1905a4873a27b959d6636e65e3)), closes [#973](https://github.com/Starosdev/scrutiny/issues/973)
* **influxdb:** keep the generated schedule on task updates and stop rewriting unchanged tasks ([#1300](https://github.com/Starosdev/scrutiny/issues/1300)) ([abb95c9](https://github.com/Starosdev/scrutiny/commit/abb95c9ff950e4b55d53096a46c444470d0bbfab))
* log InfluxDB token problems once and mark drives that stopped reporting ([#1292](https://github.com/Starosdev/scrutiny/issues/1292)) ([c80817e](https://github.com/Starosdev/scrutiny/commit/c80817eaa4cfe06f23bbefcbf52e232ae8f4bf1f)), closes [#973](https://github.com/Starosdev/scrutiny/issues/973) [#975](https://github.com/Starosdev/scrutiny/issues/975)
* **notify:** send Btrfs and ZFS alerts when repeats are off ([#1282](https://github.com/Starosdev/scrutiny/issues/1282)) ([e6e07d3](https://github.com/Starosdev/scrutiny/commit/e6e07d36aba7826d429e7b1a16f84aa4cc336c6e)), closes [#1136](https://github.com/Starosdev/scrutiny/issues/1136)
* **release:** include beta PRs in prerelease notes and fix the previous tag ([#1288](https://github.com/Starosdev/scrutiny/issues/1288)) ([13ecf90](https://github.com/Starosdev/scrutiny/commit/13ecf900e40466ed6229110006931c9d22bdd362)), closes [#973](https://github.com/Starosdev/scrutiny/issues/973) [#979](https://github.com/Starosdev/scrutiny/issues/979) [#982](https://github.com/Starosdev/scrutiny/issues/982) [#991](https://github.com/Starosdev/scrutiny/issues/991)
* **server:** keep manual collector runs from overlapping scheduled ones ([#1291](https://github.com/Starosdev/scrutiny/issues/1291)) ([a937e81](https://github.com/Starosdev/scrutiny/commit/a937e8115003952b3becb6bba1124dae375ce0d0)), closes [#973](https://github.com/Starosdev/scrutiny/issues/973) [#975](https://github.com/Starosdev/scrutiny/issues/975)

### Build

* **docker:** cross-compile the ARM programs instead of emulating the compiler ([#1302](https://github.com/Starosdev/scrutiny/issues/1302)) ([c4cf24b](https://github.com/Starosdev/scrutiny/commit/c4cf24be52c9b2ab3c59cd9ffdf402498ca5047a))
* make Go binaries reproducible and pin Docker base images ([#1296](https://github.com/Starosdev/scrutiny/issues/1296)) ([bb4bada](https://github.com/Starosdev/scrutiny/commit/bb4bada428a38bafa8c89e06732ce741c4121d18)), closes [#973](https://github.com/Starosdev/scrutiny/issues/973) [#972](https://github.com/Starosdev/scrutiny/issues/972)

## [2.0.0](https://github.com/Starosdev/scrutiny/compare/v1.82.0...v2.0.0) (2026-12-25)

### ⚠ BREAKING CHANGES

* a SQLite database last migrated by a Scrutiny release older than 1.70.0 is refused at startup. Run the latest 1.76.x release on it once, then start 2.0. AnalogJ/scrutiny databases up to 0.9.5 are not affected.
* the web image runs the server as uid 1000 (PUID/PGID) and changes the owner of files in the config volume. Set PUID=0 to keep running as root. Volumes that refuse chown must be made writable by PUID:PGID.
* the server no longer trusts X-Forwarded-For from any client. Behind a reverse proxy, set web.listen.trusted_proxies (SCRUTINY_WEB_LISTEN_TRUSTED_PROXIES) to the proxy address or CIDR. Requests larger than 16 MiB are rejected unless web.listen.max_body_bytes is raised. The value must be a whole number of bytes; anything else stops startup.
* script:// notification URLs can no longer be added through the UI or API, and ones already stored in the database are skipped with a warning. Move them to notify.urls in scrutiny.yaml and delete the stored entry.
* the report_pdf_path setting is removed from the settings API and ignored if stored. Set web.reports.path (SCRUTINY_WEB_REPORTS_PATH) to change the PDF directory. GET /api/reports/history no longer returns a path field.
* notify.filter_attributes and notify.level no longer fail config validation. They are ignored; remove them from scrutiny.yaml.
* a second POST /api/collectors/run issued while a run is in progress returns 409 instead of starting an overlapping run.
* devices whose smartctl --info call fails are no longer registered; the failure is reported as a collector scan error. Disks whose model is QEMU HARDDISK, VBOX HARDDISK, Virtual Disk or Msft Virtual Disk are skipped by default unless listed under devices or allow_listed_devices, or exclude_virtual_disks is set to false.
* example deployments no longer expose InfluxDB on port 8086. Existing deployments keep their current port mappings.
* the drive register is the default interface. Each browser can switch back to the previous one with Switch to Classic in the menu.
* changing the image tag back to 1.x does not undo the database migration, so back up the config volume and InfluxDB before upgrading. 1.x started on InfluxDB data used by 2.0 deletes older readings unless the retention values in docs/UPGRADE_2.0.md are set first. If 2.0 generated the InfluxDB token, 1.x also needs it in SCRUTINY_WEB_INFLUXDB_TOKEN.

### Features

* bring Scrutiny 2.0 from beta into develop ([#1271](https://github.com/Starosdev/scrutiny/issues/1271)) ([3a84c70](https://github.com/Starosdev/scrutiny/commit/3a84c7020e673161898635f9ff37822b8ab206b2))

### Bug Fixes

* **detail:** correct labels and zero values for converted attributes ([#1245](https://github.com/Starosdev/scrutiny/issues/1245)) ([54c04ce](https://github.com/Starosdev/scrutiny/commit/54c04cee8698b76c20a0151fa131c7f7711846bb)), closes [#1232](https://github.com/Starosdev/scrutiny/issues/1232)
* **frontend:** make history charts fill their cards ([#1251](https://github.com/Starosdev/scrutiny/issues/1251)) ([cd57ff3](https://github.com/Starosdev/scrutiny/commit/cd57ff37e3c6fc173d155a0413b79f79eb6354e8)), closes [#1250](https://github.com/Starosdev/scrutiny/issues/1250)
* **frontend:** remove raw chart labels and fit the RAID health chart ([#1254](https://github.com/Starosdev/scrutiny/issues/1254)) ([63e1def](https://github.com/Starosdev/scrutiny/commit/63e1def02d6a80e26535d92c11f5e446a1c31c0b)), closes [#1253](https://github.com/Starosdev/scrutiny/issues/1253)
* **metrics:** stop exporting archived devices to Prometheus ([#1258](https://github.com/Starosdev/scrutiny/issues/1258)) ([b0e8d27](https://github.com/Starosdev/scrutiny/commit/b0e8d27c7a489bc7448d5f9abfdf45293a8262d0))
* **metrics:** stop exporting deleted devices to Prometheus ([#1263](https://github.com/Starosdev/scrutiny/issues/1263)) ([253f881](https://github.com/Starosdev/scrutiny/commit/253f881388b06365f1090ec6907deb6726ddb132))

## [2.0.0-beta.3](https://github.com/Starosdev/scrutiny/compare/v2.0.0-beta.2...v2.0.0-beta.3) (2026-10-17)

### Bug Fixes

* **database:** start SQLite transactions with BEGIN IMMEDIATE ([#991](https://github.com/Starosdev/scrutiny/issues/991)) ([bc7b1d3](https://github.com/Starosdev/scrutiny/commit/bc7b1d3ed0fb730c73ddd2e0152d3db48cdd6eb9))

## [2.0.0-beta.2](https://github.com/Starosdev/scrutiny/compare/v2.0.0-beta.1...v2.0.0-beta.2) (2026-10-15)

### Bug Fixes

* **ci:** publish distinct per-image tags for prerelease versions ([35b8637](https://github.com/Starosdev/scrutiny/commit/35b8637f85d7de5f545db87fb3e1703fe7acbf81))
* **docker:** strip Debian's zfsutils-linux cron + scripts from the remaining images ([2ba3df5](https://github.com/Starosdev/scrutiny/commit/2ba3df5a469691a030100b4f8d10cf5a223f297b))
* **docker:** strip Debian's zfsutils-linux cron + scripts from the remaining images ([c11e245](https://github.com/Starosdev/scrutiny/commit/c11e2456bbfa31769fa124d6474dca177e69c57d))
* **docker:** strip Debian's zfsutils-linux cron from the omnibus image ([b9d5130](https://github.com/Starosdev/scrutiny/commit/b9d5130225653567966531e2568de63a41e96b21))
* **summary:** report stale only when missed ping monitoring is enabled ([#982](https://github.com/Starosdev/scrutiny/issues/982)) ([0ba95a0](https://github.com/Starosdev/scrutiny/commit/0ba95a0b091716754b26242a1c048aa528c7adda))

## [2.0.0-beta.1](https://github.com/Starosdev/scrutiny/compare/v1.76.5...v2.0.0-beta.1) (2026-10-13)

### ⚠ BREAKING CHANGES

* **database:** a SQLite database last migrated by a Scrutiny release
older than 1.70.0 is refused at startup. Run the latest 1.76.x release on
it once, then start 2.0. AnalogJ/scrutiny databases are not affected.
* **server:** a second POST /api/collectors/run issued while a run is in progress now returns 409 instead of starting an overlapping run.
* **docker:** example deployments no longer expose InfluxDB on port 8086.
Existing deployments keep their current port mappings.
* **docker:** the web image now runs the server as uid 1000 (PUID/PGID) and
changes the owner of files in the config volume. Set PUID=0 to keep running as
root; volumes that refuse chown must be made writable by PUID:PGID.
* **reports:** the report_pdf_path setting is removed from the settings API
and ignored if stored. Set web.reports.path (SCRUTINY_WEB_REPORTS_PATH) in the
config file to change the PDF directory. GET /api/reports/history no longer
returns a path field.
* **notify:** script:// notification URLs can no longer be added through the
UI or API, and ones already stored in the database are skipped with a warning
instead of running. Move them to notify.urls in scrutiny.yaml and delete the
stored entry.
* **web:** the server no longer trusts X-Forwarded-For from any client.
Behind a reverse proxy, set web.listen.trusted_proxies (SCRUTINY_WEB_LISTEN_TRUSTED_PROXIES,
space-separated) to the proxy address or CIDR; until then logs and the login
rate limiter see the proxy IP. Requests larger than 16 MiB are rejected unless
web.listen.max_body_bytes is raised.
* **auth:** API authentication is enabled by default. Hub/spoke web
containers exit at startup unless SCRUTINY_WEB_AUTH_TOKEN (web.auth.token) is
set, and every collector must send the same value as COLLECTOR_API_TOKEN. The
omnibus image generates a token at first start and saves it to
/opt/scrutiny/config/.auth-token; the config volume must be writable. Set
SCRUTINY_WEB_AUTH_ENABLED=false to keep running without authentication, or stay
on the :1 image tag. See docs/UPGRADE_2.0.md.
* **auth:** notify.filter_attributes and notify.level no longer fail
config validation. They are silently ignored; remove them from scrutiny.yaml.
* **collector:** devices whose smartctl --info call fails are no longer
registered; the failure is reported as a collector scan error instead. Disks
whose model is QEMU HARDDISK, VBOX HARDDISK, Virtual Disk or Msft Virtual Disk
are skipped by default unless listed explicitly under devices or
allow_listed_devices, or exclude_virtual_disks is set to false.

### Features

* **api:** add scoped API tokens and GET /api/version ([a66f0fc](https://github.com/Starosdev/scrutiny/commit/a66f0fc085f8b0e500f2b42d4f70e141a8acff1d))
* **auth:** enable API authentication by default ([3c48dd5](https://github.com/Starosdev/scrutiny/commit/3c48dd59dc1243f445315e97e91bbeafaeacb9ea))
* **database:** create new SQLite databases from the baseline schema ([778c64e](https://github.com/Starosdev/scrutiny/commit/778c64e558894270853acd1dd9d36a72c6646779)), closes [#965](https://github.com/Starosdev/scrutiny/issues/965)
* **database:** drop legacy token scope default and record auto-archived devices ([dc88952](https://github.com/Starosdev/scrutiny/commit/dc88952125aa19b4c9359a30ccc473d22575be11)), closes [#965](https://github.com/Starosdev/scrutiny/issues/965)
* **docker:** add collector image HEALTHCHECK and run-state file ([72ffa6b](https://github.com/Starosdev/scrutiny/commit/72ffa6b1003d0979d25f39eb2c6d656bdcb66977))
* **docker:** run the web image as an unprivileged user ([93578ad](https://github.com/Starosdev/scrutiny/commit/93578adea617bb1d13c0f1c847a64a526a48d5f5))
* **influxdb:** generate admin credentials at first setup ([f205d29](https://github.com/Starosdev/scrutiny/commit/f205d29dabd78ee8915f709ab97e800f665deee8))
* **secrets:** add helper to generate and persist secrets in the config dir ([2b0b892](https://github.com/Starosdev/scrutiny/commit/2b0b892a3a6802a67e433d6de2a25d59911fb49b))
* **summary:** report last_seen and stale per device, optional auto-archive ([f8a1fc6](https://github.com/Starosdev/scrutiny/commit/f8a1fc68e309a2de620cadd1ce71c8353ff8a82b))

### Bug Fixes

* **api:** redact secret settings for non-admin scopes and harden token expiry ([9586713](https://github.com/Starosdev/scrutiny/commit/9586713089f5a75a80fa3cc8740cfa5347d8365b))
* **auth:** satisfy gosec and gocritic lint on config key names ([1dd17cd](https://github.com/Starosdev/scrutiny/commit/1dd17cd6c35f521bd398aa4ed081b0c11262014e))
* **ci:** do not publish latest image tags for prerelease versions ([2949ac3](https://github.com/Starosdev/scrutiny/commit/2949ac35564608ddaea9eaff7f7fe1bda21c79ec))
* **ci:** keep major and minor image tags off prerelease versions ([9452e3b](https://github.com/Starosdev/scrutiny/commit/9452e3b44e69c2822e569cab3c2cf1d0ccff52b8))
* **ci:** stop syncing develop after master merges ([#962](https://github.com/Starosdev/scrutiny/issues/962)) ([d1e2b87](https://github.com/Starosdev/scrutiny/commit/d1e2b87e2e58392d18d30ef74af5023c86e66498))
* **collector:** fall back to SCRUTINY_WEB_AUTH_TOKEN for the API token ([df223cc](https://github.com/Starosdev/scrutiny/commit/df223cc5bd83600d6d35b400b0eb17e2748707e9))
* **collector:** mark absolute udev path joins for gocritic ([9e99cde](https://github.com/Starosdev/scrutiny/commit/9e99cde917aaafac54ac8e60a3ef91ce9d77e439))
* **collector:** report unidentified devices as scan errors and respect explicit devices ([c949e8d](https://github.com/Starosdev/scrutiny/commit/c949e8d33f95b5ec0c27d3cd2d2ec586e6b0f5ea))
* **collector:** satisfy gocritic and fieldalignment lint ([f5ebee3](https://github.com/Starosdev/scrutiny/commit/f5ebee3cb68b038d0c7188429fd4aa4435c6afab))
* **collector:** satisfy lint on udev path reads touched by ioutil removal ([81a5229](https://github.com/Starosdev/scrutiny/commit/81a52291d4d0ebb4b7b5a90cf98ff341fea7ce42))
* **collector:** skip identity-less devices, add exclude list and bounded parallel collection ([f8d79b3](https://github.com/Starosdev/scrutiny/commit/f8d79b31c3c42dafd3eaf0f21fd6c92acd18254e)), closes [#663](https://github.com/Starosdev/scrutiny/issues/663)
* **database:** avoid shadowing err in the SQLite precheck ([5c7a420](https://github.com/Starosdev/scrutiny/commit/5c7a420c7aff85e0ae7118f08a2dd90dbd1a36d7)), closes [#965](https://github.com/Starosdev/scrutiny/issues/965)
* **database:** keep PostgreSQL schema stable and refuse old SQLite before writing ([f2b4cc7](https://github.com/Starosdev/scrutiny/commit/f2b4cc734bafeb5cc6324f38467f29c6042af47b)), closes [#965](https://github.com/Starosdev/scrutiny/issues/965)
* **docker:** harden web entrypoint privilege drop ([9870c44](https://github.com/Starosdev/scrutiny/commit/9870c4499d2bcb829a941dd4e670f099a2c2fea3))
* **docker:** make Unraid collector token optional and unpublish InfluxDB in README ([ea3420d](https://github.com/Starosdev/scrutiny/commit/ea3420d9a7f6d6a34fea797bdbfd91864db5dd6e))
* **docker:** stop publishing InfluxDB and require the hub/spoke auth token in examples ([be000f7](https://github.com/Starosdev/scrutiny/commit/be000f702a93b09f95366eaf286c10cd9dbd1bc6))
* **frontend:** add 2.0 login token guidance, drop report_pdf_path, surface notification URL errors ([b6ad7fc](https://github.com/Starosdev/scrutiny/commit/b6ad7fc3c3c0fd82558ac8ccfe12157ed93c1a47))
* **frontend:** tidy notification error alert and password toggle label ([b356a81](https://github.com/Starosdev/scrutiny/commit/b356a811681cd16b235b174b6dcab3abca896c4b))
* **influxdb:** name the token source when InfluxDB rejects it; document cap_drop behavior ([f6fa51d](https://github.com/Starosdev/scrutiny/commit/f6fa51d9155fc22a2469f931e5dccde62bcc46dd))
* **influxdb:** raise default retention so a missed downsample run loses nothing ([54b3449](https://github.com/Starosdev/scrutiny/commit/54b3449b603194b168c8a8795c50b8504c4099c3))
* **influxdb:** silence gosec false positives on credential file and key names ([77138f0](https://github.com/Starosdev/scrutiny/commit/77138f07a160a33a7da985afdbdf77724a409f17))
* **notify:** block apprise option injection and trim test errors ([dc94937](https://github.com/Starosdev/scrutiny/commit/dc94937e12ba273ea3fb456b8b3992173bfe8305))
* **notify:** restrict script:// notification URLs to the config file ([2ca6abb](https://github.com/Starosdev/scrutiny/commit/2ca6abbb3b8ef455df448b2745ea8374ab543343))
* **nvme:** satisfy fieldalignment and comment lint ([f990c86](https://github.com/Starosdev/scrutiny/commit/f990c866eb256a3b02c9ce9d0dfc16e647e49dec))
* **nvme:** treat critical_warning as a SMART failure and decode its bits ([3edc4f0](https://github.com/Starosdev/scrutiny/commit/3edc4f075bd62810b7ee30d472b923ef08cb2b3a))
* **release:** pin conventionalcommits preset to 9.3.1 and backfill changelog ([34b87d4](https://github.com/Starosdev/scrutiny/commit/34b87d40f568955f3050550a732080252be633d8))
* **reports:** make the PDF report directory config-only ([e873d59](https://github.com/Starosdev/scrutiny/commit/e873d5940be144d84c1e6adaa46e0b4f28519afc))
* **secrets:** publish atomically under a lock when hard links are unavailable ([394400d](https://github.com/Starosdev/scrutiny/commit/394400d1631fc4f3b3ad4e8c2873ddb6e0cd2415))
* **secrets:** publish generated secrets atomically without following symlinks ([7114854](https://github.com/Starosdev/scrutiny/commit/7114854375593f0a4c3c713b777461cb312504c6))
* **secrets:** publish secrets atomically and honour SCRUTINY_WEB_SECRETS_DIR in collectors ([d452f89](https://github.com/Starosdev/scrutiny/commit/d452f8934d0924567d945f24e4102a59deb8d381))
* **secrets:** satisfy shadow and nolintlint checks ([0fc0853](https://github.com/Starosdev/scrutiny/commit/0fc085309894277224b1d42b13d82ee7eac2b55f))
* **server:** guard concurrent collector runs and run every bundled collector ([39bd9bc](https://github.com/Starosdev/scrutiny/commit/39bd9bcb879d225b106006bf48c1e36b6aec0c14))
* **smart:** match smartctl when_failed values "now" and "past" ([e2e6ddd](https://github.com/Starosdev/scrutiny/commit/e2e6ddd81d6005abf110df3c20ab09f1af22aa98))
* **status:** honor transient ATA attributes for manufacturer failures ([8d56761](https://github.com/Starosdev/scrutiny/commit/8d567619ea2c0aaa1f6970e83417e96d46551cc8))
* **status:** keep manufacturer SMART failure through status recalculation ([a2b00be](https://github.com/Starosdev/scrutiny/commit/a2b00be1c98bf5ffda756374609577cf15edba7f))
* **summary:** default stale timeout, notify on auto-archive, cache last-seen ([d25f6f1](https://github.com/Starosdev/scrutiny/commit/d25f6f1e10d5f0341f02da422715db824f1ccf4a))
* **web:** cap /api/auth bodies at 64 KiB and warn on untrusted X-Forwarded-For ([8d90766](https://github.com/Starosdev/scrutiny/commit/8d90766b16b8a35412e619e6e70111ab71e865c5))
* **web:** cap login bodies, warn on untrusted X-Forwarded-For, extend auth docs ([c1c48a3](https://github.com/Starosdev/scrutiny/commit/c1c48a3c05f88ee7ea11161c555df2522d0b75f5))
* **web:** keep the /api/auth body cap when max_body_bytes is 0 ([7b07cda](https://github.com/Starosdev/scrutiny/commit/7b07cdab107d971cef6874149ad72d09b916835f))
* **web:** limit request bodies and stop trusting spoofable client IPs ([6fe3ef1](https://github.com/Starosdev/scrutiny/commit/6fe3ef1cae250f689cdd5fa6c582444a99c9e868))

### Documentation

* **collector:** document skip causes, exclude semantics and per-worker wait ([0a452cd](https://github.com/Starosdev/scrutiny/commit/0a452cd91a00f81233212234f563076d2e52de4f))

## [1.82.0](https://github.com/Starosdev/scrutiny/compare/v1.81.0...v1.82.0) (2026-12-23)

### Features

* **uptime-kuma:** enable the push monitor from the configuration ([#1241](https://github.com/Starosdev/scrutiny/issues/1241)) ([3bcfa64](https://github.com/Starosdev/scrutiny/commit/3bcfa648ab2a175ce64a06b8030252a8d4f0168b)), closes [#1233](https://github.com/Starosdev/scrutiny/issues/1233)

### Bug Fixes

* **frontend:** load the new frontend after an upgrade and keep two Crucial SMART labels ([#1240](https://github.com/Starosdev/scrutiny/issues/1240)) ([8375fba](https://github.com/Starosdev/scrutiny/commit/8375fbaf87c1adcefbd82fd967ba35d4901dfa75)), closes [#1238](https://github.com/Starosdev/scrutiny/issues/1238) [#1239](https://github.com/Starosdev/scrutiny/issues/1239)
* **frontend:** show smartctl names and formatted ATA raw values ([#1218](https://github.com/Starosdev/scrutiny/issues/1218)) ([aee6d2a](https://github.com/Starosdev/scrutiny/commit/aee6d2a0759a2ccbb626262b59ef27c3a26950ba)), closes [#1217](https://github.com/Starosdev/scrutiny/issues/1217)
* **settings:** keep saved settings when one setting changes ([#1235](https://github.com/Starosdev/scrutiny/issues/1235)) ([15fb870](https://github.com/Starosdev/scrutiny/commit/15fb87086fa5be0447dc9c796d8afb2dc895045a)), closes [#1234](https://github.com/Starosdev/scrutiny/issues/1234) [#351](https://github.com/Starosdev/scrutiny/issues/351)
* **settings:** keep settings that an API request does not send ([#1237](https://github.com/Starosdev/scrutiny/issues/1237)) ([22a6f27](https://github.com/Starosdev/scrutiny/commit/22a6f27bd9d69229428d57d6329eaad9df59e5d9)), closes [#1236](https://github.com/Starosdev/scrutiny/issues/1236) [#351](https://github.com/Starosdev/scrutiny/issues/351)
* **settings:** persist time format and replacement risk settings ([#1228](https://github.com/Starosdev/scrutiny/issues/1228)) ([5393b2b](https://github.com/Starosdev/scrutiny/commit/5393b2bd89a46471485287d3f112057799c69d86)), closes [#351](https://github.com/Starosdev/scrutiny/issues/351)
* **settings:** show the active sort in dashboard settings ([#1231](https://github.com/Starosdev/scrutiny/issues/1231)) ([cd9b968](https://github.com/Starosdev/scrutiny/commit/cd9b9683fd469a422ce4ef4d8700944747225b91)), closes [#1230](https://github.com/Starosdev/scrutiny/issues/1230)

## [1.81.0](https://github.com/Starosdev/scrutiny/compare/v1.80.8...v1.81.0) (2026-12-13)

### Features

* hide single-host controls and complete release notes ([8dcc0b8](https://github.com/Starosdev/scrutiny/commit/8dcc0b851467b76107e0b4a3b1675d067eda4d52))

## [1.80.8](https://github.com/Starosdev/scrutiny/compare/v1.80.7...v1.80.8) (2026-12-12)

### Bug Fixes

* **database:** guard AnalogJ device merges against ambiguous identities ([#1203](https://github.com/Starosdev/scrutiny/issues/1203)) ([448ce06](https://github.com/Starosdev/scrutiny/commit/448ce065bc41c0e1697bfddd6b66324a14101969)), closes [#1072](https://github.com/Starosdev/scrutiny/issues/1072)

## [1.80.7](https://github.com/Starosdev/scrutiny/compare/v1.80.6...v1.80.7) (2026-12-12)

### Bug Fixes

* manual release trigger ([47477f0](https://github.com/Starosdev/scrutiny/commit/47477f0a82c0120402aec2a1b16806445307ae59))

## [1.80.6](https://github.com/Starosdev/scrutiny/compare/v1.80.5...v1.80.6) (2026-12-05)

### Bug Fixes

* **release:** list the range's changes when no PR has product changes ([#1183](https://github.com/Starosdev/scrutiny/issues/1183)) ([e43bee7](https://github.com/Starosdev/scrutiny/commit/e43bee7666b37f83a66b93fa7c2ead4fd25f6e94)), closes [#1176](https://github.com/Starosdev/scrutiny/issues/1176) [#1175](https://github.com/Starosdev/scrutiny/issues/1175) [#1174](https://github.com/Starosdev/scrutiny/issues/1174)

## [1.80.5](https://github.com/Starosdev/scrutiny/compare/v1.80.4...v1.80.5) (2026-12-05)

### Bug Fixes

* **ci:** resolve the release-commit conflicts when syncing master into beta ([#1181](https://github.com/Starosdev/scrutiny/issues/1181)) ([3b444e2](https://github.com/Starosdev/scrutiny/commit/3b444e2db77d3562589b6efc5066a511d9b50b0c)), closes [#1119](https://github.com/Starosdev/scrutiny/issues/1119) [#1179](https://github.com/Starosdev/scrutiny/issues/1179) [#1178](https://github.com/Starosdev/scrutiny/issues/1178) [#1180](https://github.com/Starosdev/scrutiny/issues/1180) [#1180](https://github.com/Starosdev/scrutiny/issues/1180) [#1180](https://github.com/Starosdev/scrutiny/issues/1180)

## [1.80.4](https://github.com/Starosdev/scrutiny/compare/v1.80.3...v1.80.4) (2026-12-05)

### Bug Fixes

* **deps:** allowlist tar GHSA-9239-v992-p74f in the bundled npm ([#1174](https://github.com/Starosdev/scrutiny/issues/1174)) ([ca74b1e](https://github.com/Starosdev/scrutiny/commit/ca74b1e462ef673a7786dd97146140e6f5289acf)), closes [#1173](https://github.com/Starosdev/scrutiny/issues/1173)
* **release:** skip a Summary that starts with None. in generated release notes ([#1175](https://github.com/Starosdev/scrutiny/issues/1175)) ([54c4b63](https://github.com/Starosdev/scrutiny/commit/54c4b63a8e653d8e6ef2faab92854e449ad2bb29)), closes [#1170](https://github.com/Starosdev/scrutiny/issues/1170)

## [1.80.3](https://github.com/Starosdev/scrutiny/compare/v1.80.2...v1.80.3) (2026-12-05)

### Bug Fixes

* **deps:** allowlist glob GHSA-c6wh-w8c3-cv3g in the bundled npm ([#1172](https://github.com/Starosdev/scrutiny/issues/1172)) ([fe409a6](https://github.com/Starosdev/scrutiny/commit/fe409a6a12d9778dffd10a31e0bf95dad04ab6ea)), closes [#1171](https://github.com/Starosdev/scrutiny/issues/1171) [#1171](https://github.com/Starosdev/scrutiny/issues/1171)
* **deps:** clear the December 2026 npm audit findings ([#1171](https://github.com/Starosdev/scrutiny/issues/1171)) ([2cf7570](https://github.com/Starosdev/scrutiny/commit/2cf757070cc15666343d00535162d1f419dfd2c4))

## [1.80.2](https://github.com/Starosdev/scrutiny/compare/v1.80.1...v1.80.2) (2026-11-11)

### Bug Fixes

* **notify:** notify once for a when_failed "past" attribute ([#1143](https://github.com/Starosdev/scrutiny/issues/1143)) ([#1151](https://github.com/Starosdev/scrutiny/issues/1151)) ([bf353ec](https://github.com/Starosdev/scrutiny/commit/bf353ec26e2eacc44cf3c74d6c990baf4771026c)), closes [#1126](https://github.com/Starosdev/scrutiny/issues/1126) [#1108](https://github.com/Starosdev/scrutiny/issues/1108) [#1144](https://github.com/Starosdev/scrutiny/issues/1144) [#1129](https://github.com/Starosdev/scrutiny/issues/1129)

## [1.80.1](https://github.com/Starosdev/scrutiny/compare/v1.80.0...v1.80.1) (2026-11-07)

### Bug Fixes

* **btrfs,zfs:** read scrub times in local time and count finished Btrfs scrubs ([#1139](https://github.com/Starosdev/scrutiny/issues/1139)) ([25c7151](https://github.com/Starosdev/scrutiny/commit/25c7151ebc33c140a6f6a002a2161682f9475da1)), closes [#1138](https://github.com/Starosdev/scrutiny/issues/1138)
* **dashboard:** reload after the collector run finishes, not after 15s ([#1141](https://github.com/Starosdev/scrutiny/issues/1141)) ([5dbb8ed](https://github.com/Starosdev/scrutiny/commit/5dbb8ed70bf0d95547a5f6917b2604702bd85942)), closes [#1140](https://github.com/Starosdev/scrutiny/issues/1140) [#1123](https://github.com/Starosdev/scrutiny/issues/1123)
* manual release trigger ([7174703](https://github.com/Starosdev/scrutiny/commit/71747034b9ce3c05a52afb492d05f687bcf96bfd))

## [1.80.0](https://github.com/Starosdev/scrutiny/compare/v1.79.3...v1.80.0) (2026-11-05)

### Features

* **btrfs:** notify on degraded filesystems, device errors and scrub errors ([#1127](https://github.com/Starosdev/scrutiny/issues/1127)) ([36e1e23](https://github.com/Starosdev/scrutiny/commit/36e1e23b556788629d5fe486bdc515e0e62785a8)), closes [#1110](https://github.com/Starosdev/scrutiny/issues/1110)
* manual release trigger ([44f3e44](https://github.com/Starosdev/scrutiny/commit/44f3e442e83c3dd5e6280e136a8b85aba561ee3a))
* **notify:** alert when Btrfs or ZFS usage reaches a configurable threshold ([#1133](https://github.com/Starosdev/scrutiny/issues/1133)) ([6e79118](https://github.com/Starosdev/scrutiny/commit/6e791189c81b601ffc62f7015bfe4c173946e270)), closes [#1127](https://github.com/Starosdev/scrutiny/issues/1127) [#1132](https://github.com/Starosdev/scrutiny/issues/1132) [#1127](https://github.com/Starosdev/scrutiny/issues/1127)
* **zfs:** notify on unhealthy pools, error totals and scrub errors ([#1131](https://github.com/Starosdev/scrutiny/issues/1131)) ([9c6544c](https://github.com/Starosdev/scrutiny/commit/9c6544c0b57ef28010c2d7df1ef908c8e19292af)), closes [#1127](https://github.com/Starosdev/scrutiny/issues/1127) [#1130](https://github.com/Starosdev/scrutiny/issues/1130) [#1127](https://github.com/Starosdev/scrutiny/issues/1127)

### Bug Fixes

* **database:** inline validated ids in Btrfs and ZFS history queries for InfluxDB OSS ([#1111](https://github.com/Starosdev/scrutiny/issues/1111)) ([#1124](https://github.com/Starosdev/scrutiny/issues/1124)) ([b0a1c69](https://github.com/Starosdev/scrutiny/commit/b0a1c69581321470ffd48068b4d2884c07667cb3)), closes [#157](https://github.com/Starosdev/scrutiny/issues/157) [#155](https://github.com/Starosdev/scrutiny/issues/155) [#157](https://github.com/Starosdev/scrutiny/issues/157) [#157](https://github.com/Starosdev/scrutiny/issues/157)
* **mdadm:** honor repeat notifications and retry failed degraded alerts ([#1128](https://github.com/Starosdev/scrutiny/issues/1128)) ([62f9cef](https://github.com/Starosdev/scrutiny/commit/62f9cefd423f9b190e0c5e5c1f724efa791ef710)), closes [#1109](https://github.com/Starosdev/scrutiny/issues/1109)
* **notify:** notify on manufacturer SMART failures at every notify level ([#1126](https://github.com/Starosdev/scrutiny/issues/1126)) ([5cb3622](https://github.com/Starosdev/scrutiny/commit/5cb3622eab47806e44af38cf3f392b67b6e896f5))

## [1.79.3](https://github.com/Starosdev/scrutiny/compare/v1.79.2...v1.79.3) (2026-11-05)

### Bug Fixes

* **release:** restore changelog bodies and add a release dry run ([#1113](https://github.com/Starosdev/scrutiny/issues/1113)) ([ee517f2](https://github.com/Starosdev/scrutiny/commit/ee517f2e3cd611b4a3535121b984bccc1cdacdfe)), closes [#1112](https://github.com/Starosdev/scrutiny/issues/1112)
* **reports:** count warning devices from active failures in report generator ([#1107](https://github.com/Starosdev/scrutiny/issues/1107)) ([1c80d1a](https://github.com/Starosdev/scrutiny/commit/1c80d1a90402e36ae0310c030c7798b5a2c51a99)), closes [#1105](https://github.com/Starosdev/scrutiny/issues/1105)

### Refactoring

* **reports:** use AttributeEvaluatedValue for ATA alert values ([#1104](https://github.com/Starosdev/scrutiny/issues/1104)) ([aa4e266](https://github.com/Starosdev/scrutiny/commit/aa4e26615cd467b4772f3495b590393a44127944)), closes [#1085](https://github.com/Starosdev/scrutiny/issues/1085) [#1086](https://github.com/Starosdev/scrutiny/issues/1086) [#1086](https://github.com/Starosdev/scrutiny/issues/1086) [#1085](https://github.com/Starosdev/scrutiny/issues/1085) [#1103](https://github.com/Starosdev/scrutiny/issues/1103)

## [1.79.2](https://github.com/Starosdev/scrutiny/compare/v1.79.1...v1.79.2) (2026-11-04)

## [1.79.1](https://github.com/Starosdev/scrutiny/compare/v1.79.0...v1.79.1) (2026-11-04)

### Bug Fixes

* manual release trigger ([d92bb7f](https://github.com/Starosdev/scrutiny/commit/d92bb7fd9c41dfdc5cfd436eedcfb0438401cec1))
* **dashboard:** draw every temperature series as a continuous line in the day view ([#1087](https://github.com/Starosdev/scrutiny/issues/1087)) ([e276646](https://github.com/Starosdev/scrutiny/commit/e2766466b2818ea7cc228e60a9265336ef4ddf77))
* **notify:** compare evaluated value for repeat-only-on-change notifications ([#1086](https://github.com/Starosdev/scrutiny/issues/1086)) ([7f0413d](https://github.com/Starosdev/scrutiny/commit/7f0413d9783d3ec81e861d01455bcae935f74062))
* **reports:** show attribute name, value and threshold in alert lines ([#1085](https://github.com/Starosdev/scrutiny/issues/1085)) ([73dd8d6](https://github.com/Starosdev/scrutiny/commit/73dd8d65acbeb4ac1c75f8dcf79e2eff3d9034d3))
* **risk:** correct replacement risk trend, value and critical attribute coverage ([#1089](https://github.com/Starosdev/scrutiny/issues/1089)) ([e143f79](https://github.com/Starosdev/scrutiny/commit/e143f79eccfb43dd659191595094276b8faf37f3))
* **risk:** weight every critical ATA attribute again after #1088 ([#1092](https://github.com/Starosdev/scrutiny/issues/1092)) ([5063930](https://github.com/Starosdev/scrutiny/commit/50639305353a7324c72d90726555bae7d1464009))
* **risk:** weight non-critical attributes that can warn ([#1096](https://github.com/Starosdev/scrutiny/issues/1096)) ([7929815](https://github.com/Starosdev/scrutiny/commit/79298155361937281499998e10507722a12d3731))
* **smart:** drop observed-threshold buckets from usage counters 4 and 192 ([#1094](https://github.com/Starosdev/scrutiny/issues/1094)) ([fe1c823](https://github.com/Starosdev/scrutiny/commit/fe1c823ab801989aea7021ecaf8aa0b3bebdac40))
* **smart:** score ATA observed thresholds by worsening direction ([#1088](https://github.com/Starosdev/scrutiny/issues/1088)) ([2dadf5d](https://github.com/Starosdev/scrutiny/commit/2dadf5deb159f66114fb5ca1a6f8252c4ebda31c))

## [1.79.0](https://github.com/Starosdev/scrutiny/compare/v1.78.0...v1.79.0) (2026-10-31)

## [1.78.0](https://github.com/Starosdev/scrutiny/compare/v1.77.0...v1.78.0) (2026-10-30)

## [1.77.0](https://github.com/Starosdev/scrutiny/compare/v1.76.9...v1.77.0) (2026-10-25)

## [1.76.9](https://github.com/Starosdev/scrutiny/compare/v1.76.8...v1.76.9) (2026-10-21)

## [1.76.8](https://github.com/Starosdev/scrutiny/compare/v1.76.7...v1.76.8) (2026-10-20)

## [1.76.7](https://github.com/Starosdev/scrutiny/compare/v1.76.6...v1.76.7) (2026-10-18)

## [1.76.6](https://github.com/Starosdev/scrutiny/compare/v1.76.5...v1.76.6) (2026-10-15)

## [1.76.5](https://github.com/Starosdev/scrutiny/compare/v1.76.4...v1.76.5) (2026-10-13)

### Bug Fixes

* **ci:** serialize Project Router runs per issue ([#951](https://github.com/Starosdev/scrutiny/issues/951)) ([d7d29f1](https://github.com/Starosdev/scrutiny/commit/d7d29f1d73ae4b5db69f83c5729c043e3c75b84d))
* **dashboard:** sort failed drives first for Status (Failed First) ([#945](https://github.com/Starosdev/scrutiny/issues/945)) ([4abeca3](https://github.com/Starosdev/scrutiny/commit/4abeca3aa5285842f8d54696aea860b62b555d67))
* **deps:** clear new govulncheck and release-tooling audit findings ([#948](https://github.com/Starosdev/scrutiny/issues/948)) ([06ae095](https://github.com/Starosdev/scrutiny/commit/06ae095680576abcf78dcf79188bcf7764a7641a))
* **detail:** color the status badge from the displayed status ([#959](https://github.com/Starosdev/scrutiny/issues/959)) ([3b5437f](https://github.com/Starosdev/scrutiny/commit/3b5437f235e63ecfb1a31618f53122959870817b))
* **hooks:** format only staged frontend files in pre-commit ([#950](https://github.com/Starosdev/scrutiny/issues/950)) ([b722f2d](https://github.com/Starosdev/scrutiny/commit/b722f2d3f5a9e1cc7aeebd1f68592c38f501f669))
* **hooks:** stage formatted frontend files from the repository root ([#958](https://github.com/Starosdev/scrutiny/issues/958)) ([a810845](https://github.com/Starosdev/scrutiny/commit/a810845d68c2b40e1567a0cbff699ed0c4e9070e))
* **settings:** wrap notification channel fields instead of shrinking them ([#947](https://github.com/Starosdev/scrutiny/issues/947)) ([3bbe6ba](https://github.com/Starosdev/scrutiny/commit/3bbe6baed24f8b3c366370918cd927fe56987134)), closes [#937](https://github.com/Starosdev/scrutiny/issues/937)
* **web:** scope detail-page SMART overrides by device_id ([#946](https://github.com/Starosdev/scrutiny/issues/946)) ([9755a6c](https://github.com/Starosdev/scrutiny/commit/9755a6c8758680aea3e7a0435827887018b8fe19))

## [1.76.4](https://github.com/Starosdev/scrutiny/compare/v1.76.3...v1.76.4) (2026-10-02)

### Bug Fixes

* **collector:** forget typed overrides that a later entry replaced ([75fa06b](https://github.com/Starosdev/scrutiny/commit/75fa06bbe842356b1fc4f640372bf77249806131))
* **collector:** keep earlier override groups for symlink aliases ([10a690b](https://github.com/Starosdev/scrutiny/commit/10a690b6c5e1bd35808d4ee85b11375ebfa4a92b))
* **collector:** keep earlier override groups only for typed aliases ([cac5442](https://github.com/Starosdev/scrutiny/commit/cac54425e8591808a5cd636b40f7de136ec25c30))
* **collector:** match symlinked config device paths to scanned devices ([a31c823](https://github.com/Starosdev/scrutiny/commit/a31c8237100deddce3851cb45c604684a1fe172b)), closes [#910](https://github.com/Starosdev/scrutiny/issues/910)
* **collector:** skip drives that smartctl -n standby leaves asleep ([50cffa7](https://github.com/Starosdev/scrutiny/commit/50cffa7ba4f80754a7502f5ec3423bc551cbda1c)), closes [#911](https://github.com/Starosdev/scrutiny/issues/911)
* **collector:** typed aliases win and share their device file ([4c2c80f](https://github.com/Starosdev/scrutiny/commit/4c2c80fe05336c4188f07a00d6c55101c2070b75)), closes [#933](https://github.com/Starosdev/scrutiny/issues/933)

## [1.76.3](https://github.com/Starosdev/scrutiny/compare/v1.76.2...v1.76.3) (2026-09-30)

### Bug Fixes

* manual release trigger ([0dffbfa](https://github.com/Starosdev/scrutiny/commit/0dffbfa67a8b83b6c12d6c49f135f2463cf25d60))

## [1.76.2](https://github.com/Starosdev/scrutiny/compare/v1.76.1...v1.76.2) (2026-09-27)

### Bug Fixes

* **deps:** update shoutrrr to v0.21.1 ([bfc5a06](https://github.com/Starosdev/scrutiny/commit/bfc5a0639b65da9e3b55fab627d60715ab89a657)), closes [#872](https://github.com/Starosdev/scrutiny/issues/872)

## [1.76.1](https://github.com/Starosdev/scrutiny/compare/v1.76.0...v1.76.1) (2026-09-27)

### Bug Fixes

* **docker:** stop InfluxDB when the 2.9 upgrade preflight blocks ([b464a32](https://github.com/Starosdev/scrutiny/commit/b464a32475298e8effbca8a92a256d165065f644)), closes [#900](https://github.com/Starosdev/scrutiny/issues/900)

## [1.76.0](https://github.com/Starosdev/scrutiny/compare/v1.75.1...v1.76.0) (2026-09-27)

### Features

* add scrutiny db import-sqlite to move an install to PostgreSQL ([d527ee2](https://github.com/Starosdev/scrutiny/commit/d527ee23d2c6e1cd3b60492b60a6dd12f162c4c0)), closes [#880](https://github.com/Starosdev/scrutiny/issues/880)
* **database:** add an optional PostgreSQL backend ([4a42edb](https://github.com/Starosdev/scrutiny/commit/4a42edb415dcef61b27c55689cc808f0751fd413)), closes [#880](https://github.com/Starosdev/scrutiny/issues/880)
* **database:** add scheduler lease table and leader elector ([93673fc](https://github.com/Starosdev/scrutiny/commit/93673fc21de7431b7cfaa5bc61e549d2b32e5fe8)), closes [#880](https://github.com/Starosdev/scrutiny/issues/880)
* **database:** build a baseline schema from the current models ([6b97b50](https://github.com/Starosdev/scrutiny/commit/6b97b5030b85ffd6231459253bfea8cb8c4ea717)), closes [#880](https://github.com/Starosdev/scrutiny/issues/880)
* **notify:** deliver notifications through a leader-drained outbox ([07b1c8b](https://github.com/Starosdev/scrutiny/commit/07b1c8bf6a6000f43170a5bdc2c8b3f24cfff0f2)), closes [#880](https://github.com/Starosdev/scrutiny/issues/880)
* **reports:** claim each report run before sending it ([a9c7328](https://github.com/Starosdev/scrutiny/commit/a9c732814e9ef8f3aec065bfa2843ee7052ef721)), closes [#880](https://github.com/Starosdev/scrutiny/issues/880)
* **web:** run monitors and the report scheduler on the leader only ([a09e945](https://github.com/Starosdev/scrutiny/commit/a09e94574c9c266c2b64f522332fa9cf11e254c3)), closes [#880](https://github.com/Starosdev/scrutiny/issues/880)

### Bug Fixes

* **database:** close the SQL connection pool when a repository closes ([f9dc145](https://github.com/Starosdev/scrutiny/commit/f9dc14593a1c812cd789b469901265ce3c1ea1ec)), closes [#880](https://github.com/Starosdev/scrutiny/issues/880)
* **database:** keep one settings row per key and enforce it ([0748530](https://github.com/Starosdev/scrutiny/commit/07485307ec6ffafc99a3cc7dc65b6bc72dbe31b7)), closes [#889](https://github.com/Starosdev/scrutiny/issues/889)
* **database:** skip runtime tables and explain read-only WAL errors in import-sqlite ([fa2fa06](https://github.com/Starosdev/scrutiny/commit/fa2fa06a041b0ed38b4b1fcd0267afe963a007b5)), closes [#880](https://github.com/Starosdev/scrutiny/issues/880)
* **leader:** order Elector fields for govet fieldalignment ([0b9e49f](https://github.com/Starosdev/scrutiny/commit/0b9e49fa2d809ce41069c0c5bfbc81c28192a66a)), closes [#880](https://github.com/Starosdev/scrutiny/issues/880)
* **notify:** deliver directly on the leader so failed alerts are retried ([7b5ddb9](https://github.com/Starosdev/scrutiny/commit/7b5ddb914ba549ef71d2d7b0d0af72508fafd770)), closes [#884](https://github.com/Starosdev/scrutiny/issues/884) [#880](https://github.com/Starosdev/scrutiny/issues/880)
* **notify:** order outbox structs for govet fieldalignment ([9ee1fe4](https://github.com/Starosdev/scrutiny/commit/9ee1fe41490de9c5faabbd5beba315770f60b099)), closes [#880](https://github.com/Starosdev/scrutiny/issues/880)
* **notify:** save the heartbeat setting of a new notification URL ([df8c58c](https://github.com/Starosdev/scrutiny/commit/df8c58c8c31d677e3155ce1c6cfb98e19d68cf5a)), closes [#888](https://github.com/Starosdev/scrutiny/issues/888)
* **web:** name the configured database in the health check log ([dd0f151](https://github.com/Starosdev/scrutiny/commit/dd0f15179f557966be1b06e013481340c6fb75ac)), closes [#880](https://github.com/Starosdev/scrutiny/issues/880)

## [1.75.1](https://github.com/Starosdev/scrutiny/compare/v1.75.0...v1.75.1) (2026-09-21)

### Bug Fixes

* manual release trigger ([4a390af](https://github.com/Starosdev/scrutiny/commit/4a390af5d96496270bb233de1b78009af39e2c4b))
* **webapp:** tolerate SMART history samples that lack an attribute ([#871](https://github.com/Starosdev/scrutiny/issues/871)) ([ca9264a](https://github.com/Starosdev/scrutiny/commit/ca9264a9d7dd3f3602b9014c5f2a5e31d9ff8ab6))

## [1.75.0](https://github.com/Starosdev/scrutiny/compare/v1.74.3...v1.75.0) (2026-09-19)

### Features

* **webapp:** Add scsi attributes for data written ([a437617](https://github.com/Starosdev/scrutiny/commit/a437617f3bca6cdb3ee5565f4ff3af2ae4a29fb3))
* **webapp:** scsi selftest support ([410ce95](https://github.com/Starosdev/scrutiny/commit/410ce953de9e6a2e005f932cf3d7a0c4af21bb59))

### Bug Fixes

* **mqtt:** keep reconnect syncs safe while the broker is unavailable ([7d9d6d3](https://github.com/Starosdev/scrutiny/commit/7d9d6d3e137ccb4b416ce681c57ae58f7e35e14e))
* **webapp:** add missing scsi support for tests to frontend on details page ([697f0e9](https://github.com/Starosdev/scrutiny/commit/697f0e9eb9bf269805c5d02e948b225fdb261b3f))
* **webapp:** Fix scsi revision detection (scsi_revision in smartctl data) ([55589c3](https://github.com/Starosdev/scrutiny/commit/55589c38d71f11f4eb3616481220acbafe913d14))

## [1.74.3](https://github.com/Starosdev/scrutiny/compare/v1.74.2...v1.74.3) (2026-09-16)

### Bug Fixes

* **backend:** delete device history before the device row ([#861](https://github.com/Starosdev/scrutiny/issues/861)) ([47950d2](https://github.com/Starosdev/scrutiny/commit/47950d2e5c85acf5c644e408aab243df1c3d4941))

### Refactoring

* **web:** share the startup migration step with the server tests ([#860](https://github.com/Starosdev/scrutiny/issues/860)) ([1c7f1a9](https://github.com/Starosdev/scrutiny/commit/1c7f1a9e24d6224783f4a85088e14b398e22a7b0))

## [1.74.2](https://github.com/Starosdev/scrutiny/compare/v1.74.1...v1.74.2) (2026-09-15)

### Bug Fixes

* **#845:** avoid SQLite table rebuild for attribute override migration ([a6ba687](https://github.com/Starosdev/scrutiny/commit/a6ba6873600f7c6365e407fb3d88f4ae38292485)), closes [#845](https://github.com/Starosdev/scrutiny/issues/845)
* **backend:** attribute aggregated history and downsampled points by device_id ([#851](https://github.com/Starosdev/scrutiny/issues/851)) ([76e9e13](https://github.com/Starosdev/scrutiny/commit/76e9e1327b2fa7a3162310e92c2350186a51cd32))
* **backend:** delete device history by device_id ([#851](https://github.com/Starosdev/scrutiny/issues/851)) ([12e38d0](https://github.com/Starosdev/scrutiny/commit/12e38d0c50ae1ce076d605181a7121689df3b338))
* **backend:** keep history of re-keyed devices while their WWN is unique ([#851](https://github.com/Starosdev/scrutiny/issues/851)) ([5c0d759](https://github.com/Starosdev/scrutiny/commit/5c0d7591768fd10d41111095b11ad2903e456d5c))
* **backend:** keep the newest whole SMART row per day and tolerate missing tags ([5fd2929](https://github.com/Starosdev/scrutiny/commit/5fd2929e1daa240651468a33768f1044e7234225))
* **backend:** merge a device's SMART series before daily aggregation ([#851](https://github.com/Starosdev/scrutiny/issues/851)) ([a028d3f](https://github.com/Starosdev/scrutiny/commit/a028d3f634553b5bd0602fd981e6abced3a69923))
* **backend:** read and write single-device history by device_id ([#851](https://github.com/Starosdev/scrutiny/issues/851)) ([e43dfe7](https://github.com/Starosdev/scrutiny/commit/e43dfe7f2f98920dc545d726aca9469bedcc15e1))
* **backend:** register the devices that succeed and drop the unique WWN index ([#851](https://github.com/Starosdev/scrutiny/issues/851)) ([1890ea6](https://github.com/Starosdev/scrutiny/commit/1890ea69984e17520790827ce1b83dc387d0715e)), closes [#850](https://github.com/Starosdev/scrutiny/issues/850)
* **backend:** treat null SMART history columns as absent ([1ba42dc](https://github.com/Starosdev/scrutiny/commit/1ba42dcb09d4e13744dc7c75ffbaeb136639fac2))
* **collector:** key the serial fallback on a shared device file, not a type list ([#850](https://github.com/Starosdev/scrutiny/issues/850)) ([5c208f8](https://github.com/Starosdev/scrutiny/commit/5c208f8aad278708a55b05a1d2d36a24aecdcea1))
* **collector:** stop sharing the block device WWN across controller drives ([#850](https://github.com/Starosdev/scrutiny/issues/850)) ([f5b4b11](https://github.com/Starosdev/scrutiny/commit/f5b4b11b03f5e8043753120541eac0181b1818d3))
* label device detail icon actions ([9424f41](https://github.com/Starosdev/scrutiny/commit/9424f4186050dbdcdc7430cb2b59df4a802f744f))

### Refactoring

* **backend:** pass SMART info to SaveSmartAttributes by pointer ([#851](https://github.com/Starosdev/scrutiny/issues/851)) ([014a0ab](https://github.com/Starosdev/scrutiny/commit/014a0ab447150c279f4266a758846f57f7fa16f5))

## [1.74.1](https://github.com/Starosdev/scrutiny/compare/v1.74.0...v1.74.1) (2026-09-11)

### Bug Fixes

* **#824:** repair promotion CI checks ([54ecb8c](https://github.com/Starosdev/scrutiny/commit/54ecb8cdee03d3b064956cf763a94a94c8949d31)), closes [#824](https://github.com/Starosdev/scrutiny/issues/824)
* **deps:** bump socket.io-parser override to 4.2.7 ([94278b1](https://github.com/Starosdev/scrutiny/commit/94278b1cc663155e56e320ede691353e74e86392))
* **zfs:** track pool inventory presence for [#814](https://github.com/Starosdev/scrutiny/issues/814) ([52652bd](https://github.com/Starosdev/scrutiny/commit/52652bd82a3c4d24e28ad40af1f59ab6ac525471))
* **zfs:** treat missing pools as empty inventory ([63111bb](https://github.com/Starosdev/scrutiny/commit/63111bbc728c00379306449a48f3c1c3fe6a7f9a))

## [1.74.0](https://github.com/Starosdev/scrutiny/compare/v1.73.0...v1.74.0) (2026-09-10)

### Features

* **metrics:** expose latest SMART self-test status ([5bc9ddc](https://github.com/Starosdev/scrutiny/commit/5bc9ddc7aee8ace6b289fca9b50806a2cfb99224))

### Bug Fixes

* **ci:** prevent stable tags from using dev frontend version ([e600923](https://github.com/Starosdev/scrutiny/commit/e6009234b28bd110d6f03e566d2d6c357f6c269f)), closes [#831](https://github.com/Starosdev/scrutiny/issues/831)
* **dashboard:** persist temperature drive selection ([3f06fd0](https://github.com/Starosdev/scrutiny/commit/3f06fd0a549f33aba3287736454819ef8f47c41c))
* **smart:** preserve device history across host migration ([83849d8](https://github.com/Starosdev/scrutiny/commit/83849d8716c1a044be5eac91d89c447d7e9be69e))

## [1.73.0](https://github.com/Starosdev/scrutiny/compare/v1.72.0...v1.73.0) (2026-09-07)

### Features

* add sustained drive temperature notifications ([f144cb8](https://github.com/Starosdev/scrutiny/commit/f144cb8230bcf3bc31f64542a413dec5d1399a78))

### Bug Fixes

* **ci:** let a release commit match the docker build path filter ([b5fafb9](https://github.com/Starosdev/scrutiny/commit/b5fafb94d37854f9ee11f7ce226f4fc64bbb699b)), closes [#822](https://github.com/Starosdev/scrutiny/issues/822)
* **ci:** publish bare version tags and stop latest racing the release ([ee1baa6](https://github.com/Starosdev/scrutiny/commit/ee1baa6327343e54786359ce88ba65e7d6ab5c78)), closes [#818](https://github.com/Starosdev/scrutiny/issues/818)
* harden temperature alert editing and history evaluation ([7df7f50](https://github.com/Starosdev/scrutiny/commit/7df7f50303c7bb116e9c030b4919a8d3b34e1f07))
* **notify:** align temperature alert subject formatting ([4752307](https://github.com/Starosdev/scrutiny/commit/4752307af942760b4246c616515a42cc94f53702))
* **notify:** bound notification transport execution ([c061ebb](https://github.com/Starosdev/scrutiny/commit/c061ebba4ca1b9fdf9f893a0da63226f983bb94d))
* **notify:** bound webhook delivery and reject unsuccessful responses ([8163e1b](https://github.com/Starosdev/scrutiny/commit/8163e1b96ec701e8f2dc674bf95ecf7e8c31c37b))
* **notify:** deliver and retain quiet-hours digests ([2d35795](https://github.com/Starosdev/scrutiny/commit/2d35795de62b62ed1c6a3c562404e7f771b9477d))
* **notify:** satisfy tracker field alignment checks ([2f57c65](https://github.com/Starosdev/scrutiny/commit/2f57c656717c594d4031f795ddf348ed4761474d))
* **notify:** seed temperature alerts from device-specific history ([9c74105](https://github.com/Starosdev/scrutiny/commit/9c74105b32b4fe21fff6ae3e38c7e7417743c0dc))
* **notify:** validate temperature settings and reduce alert noise ([9025824](https://github.com/Starosdev/scrutiny/commit/902582433a121ea63f833c96737f0b7964973430))
* **release:** join wrapped prose in release note summaries ([48f6205](https://github.com/Starosdev/scrutiny/commit/48f6205e603d9bb8e9ce221112524b99f5d4193a)), closes [#819](https://github.com/Starosdev/scrutiny/issues/819)

### Refactoring

* **notify:** share settings across upload notifications ([f375fea](https://github.com/Starosdev/scrutiny/commit/f375feac5dc0f926433e099b7025823dce8a5b19))

## [1.72.0](https://github.com/Starosdev/scrutiny/compare/v1.71.0...v1.72.0) (2026-09-07)

### Features

* **overrides:** add acknowledge action pinned to an attribute's current value ([7c24a58](https://github.com/Starosdev/scrutiny/commit/7c24a587ae69a8c6dc62603319efe6d009d26f04)), closes [#775](https://github.com/Starosdev/scrutiny/issues/775)
* **zfs:** report usable pool capacity alongside raw size ([#801](https://github.com/Starosdev/scrutiny/issues/801)) ([0fe1b0d](https://github.com/Starosdev/scrutiny/commit/0fe1b0d73b0bf25b94edde46ca9ee079162868b4)), closes [#754](https://github.com/Starosdev/scrutiny/issues/754) [#754](https://github.com/Starosdev/scrutiny/issues/754)

### Bug Fixes

* **database:** tolerate summary records missing optional fields ([#807](https://github.com/Starosdev/scrutiny/issues/807)) ([d18a698](https://github.com/Starosdev/scrutiny/commit/d18a698e4e82bdb8bb12a34ae92a2d064ac24f22)), closes [#621](https://github.com/Starosdev/scrutiny/issues/621)
* **deps:** bump engine.io and ws overrides on develop ([#802](https://github.com/Starosdev/scrutiny/issues/802)) ([1d5c38e](https://github.com/Starosdev/scrutiny/commit/1d5c38e1876635b464ce41ffe3a8492319cc455b)), closes [#741](https://github.com/Starosdev/scrutiny/issues/741)
* **docker:** add a healthcheck so a dead web process is visible ([#811](https://github.com/Starosdev/scrutiny/issues/811)) ([2eac9f6](https://github.com/Starosdev/scrutiny/commit/2eac9f66f74fbb3b85f74305e7599c78080f0d6a))
* **models:** make a missing temperature distinguishable from 0C ([#812](https://github.com/Starosdev/scrutiny/issues/812)) ([4de9ee9](https://github.com/Starosdev/scrutiny/commit/4de9ee9df59d6aa8109d9440b43d96a2f8ed3f4e))
* **release:** preserve release note provenance ([7184760](https://github.com/Starosdev/scrutiny/commit/71847605d35e142ad54c589e2703149e679bebdd))
* **theme:** preserve Angular Material system map in Treo adapter ([#805](https://github.com/Starosdev/scrutiny/issues/805)) ([503a127](https://github.com/Starosdev/scrutiny/commit/503a12718dc286a84ff31ecb785e97e18e8a71d1)), closes [#541](https://github.com/Starosdev/scrutiny/issues/541) [#165](https://github.com/Starosdev/scrutiny/issues/165)
* **zfs:** raise contrast on the raw capacity line ([#808](https://github.com/Starosdev/scrutiny/issues/808)) ([d3881db](https://github.com/Starosdev/scrutiny/commit/d3881dbfb9fb813604eba577c2409ca8398b6678)), closes [#801](https://github.com/Starosdev/scrutiny/issues/801)

## [1.71.0](https://github.com/Starosdev/scrutiny/compare/v1.70.0...v1.71.0) (2026-09-06)

### Features

* **smart:** add Toshiba N300 drive profile ([#770](https://github.com/Starosdev/scrutiny/issues/770)) ([0b3e741](https://github.com/Starosdev/scrutiny/commit/0b3e7414cc9f965d43f797af62dd48bb2df194b5)), closes [#767](https://github.com/Starosdev/scrutiny/issues/767)
* **smart:** add WD Gold WD102KRYZ drive profile ([#769](https://github.com/Starosdev/scrutiny/issues/769)) ([d34090e](https://github.com/Starosdev/scrutiny/commit/d34090e99273783d8c61a49f99222216cba26d63))

### Bug Fixes

* **database:** respect retention during AnalogJ history repair ([#787](https://github.com/Starosdev/scrutiny/issues/787)) ([3b06800](https://github.com/Starosdev/scrutiny/commit/3b068007932bf7a3f0ebf4e5fe1c06da7431486f))
* **docker:** support omnibus startup under AppArmor ([#788](https://github.com/Starosdev/scrutiny/issues/788)) ([205c86a](https://github.com/Starosdev/scrutiny/commit/205c86aed71d823306ed2231e35703625ffafe73))
* **release:** use actions token for protected release commits ([#795](https://github.com/Starosdev/scrutiny/issues/795)) ([722cc16](https://github.com/Starosdev/scrutiny/commit/722cc165b260503f8d7b14a0173fba69fa05b5c6))
* **release:** use owner token for protected release commits ([#797](https://github.com/Starosdev/scrutiny/issues/797)) ([5a364a9](https://github.com/Starosdev/scrutiny/commit/5a364a9c2da4393663672b4a47b464cf912e9f2c))
* **smart:** preserve ATA self-test chronology across lifetime rollover ([#789](https://github.com/Starosdev/scrutiny/issues/789)) ([cf1da6e](https://github.com/Starosdev/scrutiny/commit/cf1da6e859a72498455196cbe8cdea380a64712b))

## [1.70.0](https://github.com/Starosdev/scrutiny/compare/v1.69.2...v1.70.0) (2026-08-28)

### Features

* **smart:** add Toshiba N300 consumer drive profile ([#774](https://github.com/Starosdev/scrutiny/issues/774)) ([0f19cb4](https://github.com/Starosdev/scrutiny/commit/0f19cb4ef2ffd25eb75c26eb2fcefb0afafcf2e7))
* **smart:** add WD Gold WD102KRYZ drive profile ([#777](https://github.com/Starosdev/scrutiny/issues/777)) ([d85deef](https://github.com/Starosdev/scrutiny/commit/d85deefc76b9aee1f2d8674b42b9904660bc640e))

### Bug Fixes

* **lint:** use switch for override scope ([a7d50eb](https://github.com/Starosdev/scrutiny/commit/a7d50eb9741a93c74af3fe446e72d525d72cb4f2))
* **overrides:** scope SMART overrides by device ([a18d4d5](https://github.com/Starosdev/scrutiny/commit/a18d4d5b11dddf89bc882d2e3ab4a3dcf404d12e))

## [1.69.2](https://github.com/Starosdev/scrutiny/compare/v1.69.1...v1.69.2) (2026-08-25)

### Bug Fixes

* support device-scoped SMART attribute overrides ([#766](https://github.com/Starosdev/scrutiny/issues/766)) ([afebfbf](https://github.com/Starosdev/scrutiny/commit/afebfbf527ad7fc55e9e3464212d4761e5adc42f)), closes [#755](https://github.com/Starosdev/scrutiny/issues/755)

## [1.69.1](https://github.com/Staros-Labs/scrutiny/compare/v1.69.0...v1.69.1) (2026-08-19)

### Bug Fixes

* keep public scanner workflows local ([05aed87](https://github.com/Starosdev/scrutiny/commit/05aed878bc5175b54b6bb3a0ac54d328a7351024))
* keep public scanner workflows local ([016ca25](https://github.com/Starosdev/scrutiny/commit/016ca25c2a544e1b5ce1afae7e80c4fe4068f142))
* **release:** omit operational pull requests ([5c52777](https://github.com/Starosdev/scrutiny/commit/5c52777daae0cb9c1b5ea716767a9538e6211bed))
* **release:** omit shared guard contract ([f42dce2](https://github.com/Starosdev/scrutiny/commit/f42dce2b60500064f6cf36e96b1a2a2f468c682d))
* **release:** preserve authored release notes ([003880d](https://github.com/Starosdev/scrutiny/commit/003880dd62155c7b2d30edae579e999070c89309))
* use canonical security scan contexts ([37cc4c5](https://github.com/Starosdev/scrutiny/commit/37cc4c5331496228c52d40748a824b541210b42b))
* use canonical security scan contexts ([455fa04](https://github.com/Starosdev/scrutiny/commit/455fa045a8b76cf4d435d1681f140829e28753a3))

## [1.69.0](https://github.com/Staros-Labs/scrutiny/compare/v1.68.0...v1.69.0) (2026-08-13)

### Features

* **dashboard:** add global host search and host-count pagination that keeps each host's SMART devices together ([#674](https://github.com/Starosdev/scrutiny/issues/674))
* **web:** add monitoring-only ZFS pool management mode ([#691](https://github.com/Starosdev/scrutiny/issues/691)) ([c681369](https://github.com/Starosdev/scrutiny/commit/c681369340f482219b1eb497112057ffa0b3f421))
* **api:** expose and update heartbeat_enabled on notify URLs ([99bb242](https://github.com/Starosdev/scrutiny/commit/99bb24280c386a3be5fd04ed4975577ef5399340))
* **docker:** add collector omnibus spoke image ([976c8ea](https://github.com/Starosdev/scrutiny/commit/976c8ea33dfe58c906eb97d49272db96c980c3cd))
* enhance ATA consumer-drive profile pipeline, matching, and observability ([#552](https://github.com/Starosdev/scrutiny/issues/552)) ([#637](https://github.com/Starosdev/scrutiny/issues/637)) ([09bdb93](https://github.com/Starosdev/scrutiny/commit/09bdb93210173423ecc6326e3c066109f5f8de61))
* **heartbeat:** filter notify URLs by heartbeat_enabled ([24f359a](https://github.com/Starosdev/scrutiny/commit/24f359ac6981803461f3b8be90c06c30d81bacd4))
* **notify:** add heartbeat_enabled field to notify_urls ([6432a2c](https://github.com/Starosdev/scrutiny/commit/6432a2c9b16223b8f3e1cfdf9c621ffedd2f5393))
* **notify:** enhance server alert emails ([66e5df0](https://github.com/Starosdev/scrutiny/commit/66e5df06bc28280c3093d42271872c40ec6154eb))
* **notify:** LoadHeartbeatDatabaseUrls filters by heartbeat_enabled ([51d8662](https://github.com/Starosdev/scrutiny/commit/51d866237bc4b876ab0058bc7918b0d32ae856cb))
* **thresholds:** detect Power-On Hours 16-bit counter rollover ([#595](https://github.com/Starosdev/scrutiny/issues/595)) ([#625](https://github.com/Starosdev/scrutiny/issues/625)) ([390de8b](https://github.com/Starosdev/scrutiny/commit/390de8b1d0144cb3f6b9183ff319b764a42a632e))
* **ui:** add contextual help links for settings docs ([#492](https://github.com/Starosdev/scrutiny/issues/492)) ([8ceb12b](https://github.com/Starosdev/scrutiny/commit/8ceb12b92d095dcb2c8001f6f07b8fda704b6713))
* **ui:** add contextual help links pointing to docs folder ([#492](https://github.com/Starosdev/scrutiny/issues/492)) ([7b484a0](https://github.com/Starosdev/scrutiny/commit/7b484a0d463f8f86b601c294f5e9a8ca1f207f7d))
* **ui:** add heartbeat toggle per notification URL ([e6bbfea](https://github.com/Starosdev/scrutiny/commit/e6bbfea6978eed6c625ac46bcab9b2fac945123a))
* **ui:** add navigation visibility settings for ZFS, MDADM, Btrfs, Workload ([#588](https://github.com/Starosdev/scrutiny/issues/588)) ([fca1ae3](https://github.com/Starosdev/scrutiny/commit/fca1ae313cecbdec26d0dfac51a82b6ae6605df3))
* **ui:** group MDADM and Workload pages by host ([#579](https://github.com/Starosdev/scrutiny/issues/579)) ([3e3aa73](https://github.com/Starosdev/scrutiny/commit/3e3aa73e69c7086e66b58fba00c78fb5eadbd089))
* **web:** add ZFS pool read-only mode ([c681369](https://github.com/Starosdev/scrutiny/commit/c681369340f482219b1eb497112057ffa0b3f421))

### Bug Fixes

* **dashboard:** retain the current page after device archive actions and remove MDADM cards from the SMART dashboard ([#674](https://github.com/Starosdev/scrutiny/issues/674))
* **smart:** skip generic HDD observed-threshold scoring for vendor-specific ATA SSD attributes and add a Crucial RealSSD compatibility profile ([#587](https://github.com/Starosdev/scrutiny/issues/587))
* **api:** return 404 when heartbeat toggle targets non-existent notify URL ([8c375c2](https://github.com/Starosdev/scrutiny/commit/8c375c288aeaa68c1257a62be1cec71178ef3139))
* **backend:** pass SmartInfo by pointer to syncDeviceSelfTests (hugeParam) ([e027c33](https://github.com/Starosdev/scrutiny/commit/e027c336f810e666043762a82b15d7fed7fc4bdc))
* **backend:** satisfy gocritic hugeParam and govet fieldalignment lint ([be05416](https://github.com/Starosdev/scrutiny/commit/be054166d7577db9eb0fbf05198ecbbfb9912835))
* **ci:** pass ATA metadata helper by pointer ([07de6a5](https://github.com/Starosdev/scrutiny/commit/07de6a59bf03fc1303523e5b36917c68d25ce627))
* **ci:** restore GitHub-hosted runners ([c06cf55](https://github.com/Starosdev/scrutiny/commit/c06cf55f09c950140d44764ae12edc0447914ce2))
* **collector:** pass explicitly configured smartctl device types verbatim ([#678](https://github.com/Starosdev/scrutiny/issues/678)) ([b2d03c7](https://github.com/Starosdev/scrutiny/commit/b2d03c74aae1aadc3ff12754eaeeaddf00cd5cf1)), closes [#664](https://github.com/Starosdev/scrutiny/issues/664)
* **collector:** preserve jmb39x-q device type and accept usable SMART JSON ([#677](https://github.com/Starosdev/scrutiny/issues/677)) ([967bbaa](https://github.com/Starosdev/scrutiny/commit/967bbaaff4a2c7200b367cf2c159c4e1c1690e54))
* **dashboard:** stabilize temperature data panel ([b4a555b](https://github.com/Starosdev/scrutiny/commit/b4a555bb7cbe75f1f1831a80e9f4c84a37c995a4))
* **database:** repair AnalogJ 0.9.x migration ([9a2ce05](https://github.com/Starosdev/scrutiny/commit/9a2ce059410feb206a945150a465417c5bb2d2e5)), closes [#694](https://github.com/Starosdev/scrutiny/issues/694)
* **database:** use case-insensitive serial comparison ([0eb8307](https://github.com/Starosdev/scrutiny/commit/0eb8307e37835d0423fe98f4d5500f8dbae2a370))
* **db:** simplify migration func to satisfy unlambda linter ([8158a34](https://github.com/Starosdev/scrutiny/commit/8158a346e3fdc85dcb3c084eb11ca9467c8fa0c0))
* **deps:** update influxdb version to 2.9 ([#655](https://github.com/Starosdev/scrutiny/issues/655)) ([1599e60](https://github.com/Starosdev/scrutiny/commit/1599e60848f9f4db55d261b6cb029aff75b12363))
* **docker:** restore frontend directory permissions ([f0a4d50](https://github.com/Starosdev/scrutiny/commit/f0a4d502cee3266c5d35e9ad796d67f2be4e2d34))
* **frontend:** keep scroll position when a menu closes ([#679](https://github.com/Starosdev/scrutiny/issues/679)) ([5d196cb](https://github.com/Starosdev/scrutiny/commit/5d196cbf240407282da4ff896e6040a958d5d201))
* **logging:** honor startup log level and suppress banner ([341c880](https://github.com/Starosdev/scrutiny/commit/341c88058361eb8bb9ad443b7e18e4141589e669))
* **logging:** structure startup service logs ([231985f](https://github.com/Starosdev/scrutiny/commit/231985f48091d566e164bc38fd50f1af9fdf4a13))
* **mdadm:** handle missing array devices ([#653](https://github.com/Starosdev/scrutiny/issues/653)) ([410c22c](https://github.com/Starosdev/scrutiny/commit/410c22c046df6208c26f878e5dfc8eb7eb080f35))
* **mdadm:** persist host_id on array re-registration ([#640](https://github.com/Starosdev/scrutiny/issues/640)) ([23ea370](https://github.com/Starosdev/scrutiny/commit/23ea370c9bec83c6fc11ddf18de920000746635f))
* **notify:** polish alert email subjects and details ([eae218d](https://github.com/Starosdev/scrutiny/commit/eae218dab8efa67a483a1f1af559ace1920dfc84))
* **ui:** dark mode tokens for settings dialog and dropdowns ([0dc8048](https://github.com/Starosdev/scrutiny/commit/0dc8048c0ba5c68cb729d4d0ff30c8ba43586731))
* **ui:** style learn more link in Consumer Drive Profiles hint ([#492](https://github.com/Starosdev/scrutiny/issues/492)) ([ba5b6c3](https://github.com/Starosdev/scrutiny/commit/ba5b6c38aeda1520e0048c81214c605413a2951d))

### Refactoring

* **collector:** reduce cognitive complexity in collector commands ([#617](https://github.com/Starosdev/scrutiny/issues/617)) ([dedf386](https://github.com/Starosdev/scrutiny/commit/dedf386ebbd9c6f0b58cc739ac35ecfe9cfb2d1f)), closes [#616](https://github.com/Starosdev/scrutiny/issues/616)
* **collector:** reduce cognitive complexity in device detection ([#619](https://github.com/Starosdev/scrutiny/issues/619)) ([b2e5a9d](https://github.com/Starosdev/scrutiny/commit/b2e5a9de791c1682b1e758c6d991294a9b1daa45))
* **database:** reduce cognitive complexity in repository ([#621](https://github.com/Starosdev/scrutiny/issues/621)) ([4990d88](https://github.com/Starosdev/scrutiny/commit/4990d8846216f422c41cbaca37ca32ae3c36d993))
* **database:** reduce cognitive complexity in the migration runner ([#624](https://github.com/Starosdev/scrutiny/issues/624)) ([037c82d](https://github.com/Starosdev/scrutiny/commit/037c82d08d75994c06bf85aece0a1e85f61b22f6))
* **frontend:** reduce cognitive complexity in components ([#620](https://github.com/Starosdev/scrutiny/issues/620)) ([278cd44](https://github.com/Starosdev/scrutiny/commit/278cd44bca76cbc3e7947efc28dbb56a6fd78792))
* **measurements:** reduce cognitive complexity in smart.go ([#616](https://github.com/Starosdev/scrutiny/issues/616)) ([b82e0f5](https://github.com/Starosdev/scrutiny/commit/b82e0f5a6591227753091d0c0282a7b990fa84a0))
* **models:** reduce cognitive complexity in measurement models ([#622](https://github.com/Starosdev/scrutiny/issues/622)) ([900e4c3](https://github.com/Starosdev/scrutiny/commit/900e4c323a4d494eb88a8242dc0eb86fcf0a44d9))
* **notify:** reduce cognitive complexity in notification senders ([#618](https://github.com/Starosdev/scrutiny/issues/618)) ([249d836](https://github.com/Starosdev/scrutiny/commit/249d83631f1f38a1ec431740ccddf49924070122)), closes [#616](https://github.com/Starosdev/scrutiny/issues/616) [#617](https://github.com/Starosdev/scrutiny/issues/617)
* **web:** reduce cognitive complexity in middleware and monitors ([#623](https://github.com/Starosdev/scrutiny/issues/623)) ([8695dc8](https://github.com/Starosdev/scrutiny/commit/8695dc833a9b34c48ebca240204c177673296373))

## [1.68.0](https://github.com/Starosdev/scrutiny/compare/v1.67.1...v1.68.0) (2026-07-30)

### Features

* **notify:** enhance server alert emails ([#690](https://github.com/Starosdev/scrutiny/issues/690)) ([3c4690f](https://github.com/Starosdev/scrutiny/commit/3c4690f8feff3a0bc52a8ea7c8139f4145736afe))

## [1.67.1](https://github.com/Starosdev/scrutiny/compare/v1.67.0...v1.67.1) (2026-07-28)

### Bug Fixes

* manual release trigger ([724b0e1](https://github.com/Starosdev/scrutiny/commit/724b0e14dad19d43910ed235ba07a29cd9663487))

## [1.67.0](https://github.com/Starosdev/scrutiny/compare/v1.66.0...v1.67.0) (2026-07-17)

### Features

* **release:** promote develop to master ([#661](https://github.com/Starosdev/scrutiny/issues/661)) ([d464935](https://github.com/Starosdev/scrutiny/commit/d464935c6244e0f710604957fff1641d54af559f))

### Bug Fixes

* **docker:** gate InfluxDB 2.9 upgrade on backup ([c9bf302](https://github.com/Starosdev/scrutiny/commit/c9bf302358ffe879d3f57f04d189c724fa552195))

## [1.66.0](https://github.com/Starosdev/scrutiny/compare/v1.65.0...v1.66.0) (2026-07-08)

### Features

* **release:** promote beta to master ([#650](https://github.com/Starosdev/scrutiny/issues/650)) ([c963973](https://github.com/Starosdev/scrutiny/commit/c9639733617fe1833414f8073820caf57c4a1ebf))

### Bug Fixes

* **ui:** dark mode tokens for settings dialog and dropdowns ([#634](https://github.com/Starosdev/scrutiny/issues/634)) ([c38d06f](https://github.com/Starosdev/scrutiny/commit/c38d06ff1d9bf1ef09eaaafaa6a91734b1ec3030))

## [1.65.0](https://github.com/Starosdev/scrutiny/compare/v1.64.0...v1.65.0) (2026-06-29)

### Features

* **release:** v1.65.0 - PoH rollover detection, dashboard density controls, settings fix ([#629](https://github.com/Starosdev/scrutiny/issues/629)) ([2516ca1](https://github.com/Starosdev/scrutiny/commit/2516ca196b80130add104e9dcbf5ec1c37274d7f)), closes [#595](https://github.com/Starosdev/scrutiny/issues/595) [#625](https://github.com/Starosdev/scrutiny/issues/625) [#471](https://github.com/Starosdev/scrutiny/issues/471) [616-#624](https://github.com/Starosdev/616-/issues/624)

## [1.65.0-beta.1](https://github.com/Starosdev/scrutiny/compare/v1.64.0...v1.65.0-beta.1) (2026-06-20)

### Features

* **api:** expose and update heartbeat_enabled on notify URLs ([99bb242](https://github.com/Starosdev/scrutiny/commit/99bb24280c386a3be5fd04ed4975577ef5399340))
* **heartbeat:** filter notify URLs by heartbeat_enabled ([24f359a](https://github.com/Starosdev/scrutiny/commit/24f359ac6981803461f3b8be90c06c30d81bacd4))
* **notify:** add heartbeat_enabled field to notify_urls ([6432a2c](https://github.com/Starosdev/scrutiny/commit/6432a2c9b16223b8f3e1cfdf9c621ffedd2f5393))
* **notify:** LoadHeartbeatDatabaseUrls filters by heartbeat_enabled ([51d8662](https://github.com/Starosdev/scrutiny/commit/51d866237bc4b876ab0058bc7918b0d32ae856cb))
* **thresholds:** detect Power-On Hours 16-bit counter rollover ([#595](https://github.com/Starosdev/scrutiny/issues/595)) ([#625](https://github.com/Starosdev/scrutiny/issues/625)) ([390de8b](https://github.com/Starosdev/scrutiny/commit/390de8b1d0144cb3f6b9183ff319b764a42a632e))
* **ui:** add contextual help links for settings docs ([#492](https://github.com/Starosdev/scrutiny/issues/492)) ([8ceb12b](https://github.com/Starosdev/scrutiny/commit/8ceb12b92d095dcb2c8001f6f07b8fda704b6713))
* **ui:** add contextual help links pointing to docs folder ([#492](https://github.com/Starosdev/scrutiny/issues/492)) ([7b484a0](https://github.com/Starosdev/scrutiny/commit/7b484a0d463f8f86b601c294f5e9a8ca1f207f7d))
* **ui:** add heartbeat toggle per notification URL ([e6bbfea](https://github.com/Starosdev/scrutiny/commit/e6bbfea6978eed6c625ac46bcab9b2fac945123a))
* **ui:** add navigation visibility settings for ZFS, MDADM, Btrfs, Workload ([#588](https://github.com/Starosdev/scrutiny/issues/588)) ([fca1ae3](https://github.com/Starosdev/scrutiny/commit/fca1ae313cecbdec26d0dfac51a82b6ae6605df3))
* **ui:** group MDADM and Workload pages by host ([#579](https://github.com/Starosdev/scrutiny/issues/579)) ([3e3aa73](https://github.com/Starosdev/scrutiny/commit/3e3aa73e69c7086e66b58fba00c78fb5eadbd089))

### Bug Fixes

* **api:** return 404 when heartbeat toggle targets non-existent notify URL ([8c375c2](https://github.com/Starosdev/scrutiny/commit/8c375c288aeaa68c1257a62be1cec71178ef3139))
* **backend:** pass SmartInfo by pointer to syncDeviceSelfTests (hugeParam) ([e027c33](https://github.com/Starosdev/scrutiny/commit/e027c336f810e666043762a82b15d7fed7fc4bdc))
* **backend:** satisfy gocritic hugeParam and govet fieldalignment lint ([be05416](https://github.com/Starosdev/scrutiny/commit/be054166d7577db9eb0fbf05198ecbbfb9912835))
* **db:** simplify migration func to satisfy unlambda linter ([8158a34](https://github.com/Starosdev/scrutiny/commit/8158a346e3fdc85dcb3c084eb11ca9467c8fa0c0))
* **ui:** style learn more link in Consumer Drive Profiles hint ([#492](https://github.com/Starosdev/scrutiny/issues/492)) ([ba5b6c3](https://github.com/Starosdev/scrutiny/commit/ba5b6c38aeda1520e0048c81214c605413a2951d))

### Refactoring

* **collector:** reduce cognitive complexity in collector commands ([#617](https://github.com/Starosdev/scrutiny/issues/617)) ([dedf386](https://github.com/Starosdev/scrutiny/commit/dedf386ebbd9c6f0b58cc739ac35ecfe9cfb2d1f)), closes [#616](https://github.com/Starosdev/scrutiny/issues/616)
* **collector:** reduce cognitive complexity in device detection ([#619](https://github.com/Starosdev/scrutiny/issues/619)) ([b2e5a9d](https://github.com/Starosdev/scrutiny/commit/b2e5a9de791c1682b1e758c6d991294a9b1daa45))
* **database:** reduce cognitive complexity in repository ([#621](https://github.com/Starosdev/scrutiny/issues/621)) ([4990d88](https://github.com/Starosdev/scrutiny/commit/4990d8846216f422c41cbaca37ca32ae3c36d993))
* **database:** reduce cognitive complexity in the migration runner ([#624](https://github.com/Starosdev/scrutiny/issues/624)) ([037c82d](https://github.com/Starosdev/scrutiny/commit/037c82d08d75994c06bf85aece0a1e85f61b22f6))
* **frontend:** reduce cognitive complexity in components ([#620](https://github.com/Starosdev/scrutiny/issues/620)) ([278cd44](https://github.com/Starosdev/scrutiny/commit/278cd44bca76cbc3e7947efc28dbb56a6fd78792))
* **measurements:** reduce cognitive complexity in smart.go ([#616](https://github.com/Starosdev/scrutiny/issues/616)) ([b82e0f5](https://github.com/Starosdev/scrutiny/commit/b82e0f5a6591227753091d0c0282a7b990fa84a0))
* **models:** reduce cognitive complexity in measurement models ([#622](https://github.com/Starosdev/scrutiny/issues/622)) ([900e4c3](https://github.com/Starosdev/scrutiny/commit/900e4c323a4d494eb88a8242dc0eb86fcf0a44d9))
* **notify:** reduce cognitive complexity in notification senders ([#618](https://github.com/Starosdev/scrutiny/issues/618)) ([249d836](https://github.com/Starosdev/scrutiny/commit/249d83631f1f38a1ec431740ccddf49924070122)), closes [#616](https://github.com/Starosdev/scrutiny/issues/616) [#617](https://github.com/Starosdev/scrutiny/issues/617)
* **web:** reduce cognitive complexity in middleware and monitors ([#623](https://github.com/Starosdev/scrutiny/issues/623)) ([8695dc8](https://github.com/Starosdev/scrutiny/commit/8695dc833a9b34c48ebca240204c177673296373))

## [1.64.0](https://github.com/Starosdev/scrutiny/compare/v1.63.0...v1.64.0) (2026-06-18)

### Features

* **ui:** per-URL heartbeat toggle, navigation visibility settings, host grouping ([#613](https://github.com/Starosdev/scrutiny/issues/613)) ([1c4628a](https://github.com/Starosdev/scrutiny/commit/1c4628ad270c6dbe5c658be219acdd11ed15e821)), closes [#492](https://github.com/Starosdev/scrutiny/issues/492) [#579](https://github.com/Starosdev/scrutiny/issues/579) [#588](https://github.com/Starosdev/scrutiny/issues/588)

## [1.63.0](https://github.com/Starosdev/scrutiny/compare/v1.62.4...v1.63.0) (2026-06-11)

### Features

* **ui:** navigation visibility, host grouping, contextual help, heartbeat URL filter ([#602](https://github.com/Starosdev/scrutiny/issues/602)) ([f99c3ff](https://github.com/Starosdev/scrutiny/commit/f99c3ff1bbeb86616c403e924704c414a75ad5ad)), closes [#588](https://github.com/Starosdev/scrutiny/issues/588) [#579](https://github.com/Starosdev/scrutiny/issues/579) [#492](https://github.com/Starosdev/scrutiny/issues/492) [#492](https://github.com/Starosdev/scrutiny/issues/492) [#601](https://github.com/Starosdev/scrutiny/issues/601) [#588](https://github.com/Starosdev/scrutiny/issues/588) [#579](https://github.com/Starosdev/scrutiny/issues/579) [#492](https://github.com/Starosdev/scrutiny/issues/492)

## [1.62.4](https://github.com/Starosdev/scrutiny/compare/v1.62.3...v1.62.4) (2026-06-09)

### Bug Fixes

* address SonarQube findings (THR-000) ([85d8d3e](https://github.com/Starosdev/scrutiny/commit/85d8d3e6f7a1e6cea503440684ef0771d1cc934a))
* **apparmor:** update collector profile for Ubuntu 26.04 compatibility ([c0401c4](https://github.com/Starosdev/scrutiny/commit/c0401c4ab32e318e3bd151f579ec6db42589d022))
* **collector:** add --host-id flag to MDADM collector ([#573](https://github.com/Starosdev/scrutiny/issues/573)) ([87655af](https://github.com/Starosdev/scrutiny/commit/87655af02ea919b634121db038222b9555f4bcc9))
* **collector:** handle megaraid duplicate scan paths ([6aa65e1](https://github.com/Starosdev/scrutiny/commit/6aa65e10dcf11b211413b4e1da85e615edc7c045))
* **collector:** skip empty device names from smartctl --scan output ([c79b6ed](https://github.com/Starosdev/scrutiny/commit/c79b6edcf9601e2b9fd3473aa53ce4ca2b042dc9))
* **database:** prevent orphan blank device rows after registration ([#567](https://github.com/Starosdev/scrutiny/issues/567)) ([a32885e](https://github.com/Starosdev/scrutiny/commit/a32885e347664f7494d7f5c7619188f768d01e42))
* **docs:** fix environment block indentation and add Btrfs env vars to omnibus compose ([115ddb1](https://github.com/Starosdev/scrutiny/commit/115ddb18c33002f656548f5d20b4b786e903ab66))
* **frontend:** add flex-col to stat cards in detail views ([f2ff59f](https://github.com/Starosdev/scrutiny/commit/f2ff59fbf523b3b2cf6bbe9d602f92a832964213))
* **lint:** check error returns in linux device detection ([a102d8c](https://github.com/Starosdev/scrutiny/commit/a102d8c62148f2999c1c3e8b3528a9d3b98c8fba))
* **lint:** deduplicate string literals and document empty functions ([643e607](https://github.com/Starosdev/scrutiny/commit/643e607a4b417ccb4f68eda600b5d0a33e8b5614))
* **lint:** mark never-reassigned private members as readonly ([16b5b24](https://github.com/Starosdev/scrutiny/commit/16b5b24364fd83f96d1c6c533dee7ac93d18127b))
* **lint:** resolve govet and gocritic findings for master baseline ([104c964](https://github.com/Starosdev/scrutiny/commit/104c9648afeefdadc4b6ff09c9913f57eb76f435))
* **security:** replace Math.random() with crypto.randomUUID() in mock GUID util ([f744667](https://github.com/Starosdev/scrutiny/commit/f74466774ee9f31e027390fc2cf5326403e1b9b7))

## [1.62.3](https://github.com/Starosdev/scrutiny/compare/v1.62.2...v1.62.3) (2026-06-05)

### Bug Fixes

* **web:** preserve zero temperature readings ([5809ebf](https://github.com/Starosdev/scrutiny/commit/5809ebf3a932ac2bb273d224a977dbfc08d2dcd7))

## [1.62.2](https://github.com/Starosdev/scrutiny/compare/v1.62.1...v1.62.2) (2026-06-01)

### Bug Fixes

* **collector:** harden metrics publishing, megaraid dedup, mobile drives tab, MX500 profile ([#586](https://github.com/Starosdev/scrutiny/issues/586)) ([6469511](https://github.com/Starosdev/scrutiny/commit/6469511626fcc8d0c92f3d105574be3917b11d44)), closes [#582](https://github.com/Starosdev/scrutiny/issues/582) [#580](https://github.com/Starosdev/scrutiny/issues/580) [#583](https://github.com/Starosdev/scrutiny/issues/583)

## [1.62.1](https://github.com/Starosdev/scrutiny/compare/v1.62.0...v1.62.1) (2026-05-29)

### Bug Fixes

* collector fixes, MDADM host-id, Btrfs/ZFS layout, orphan device rows ([#578](https://github.com/Starosdev/scrutiny/issues/578)) ([883131c](https://github.com/Starosdev/scrutiny/commit/883131c1f4241abe12ff759bad17344b0c710519)), closes [#573](https://github.com/Starosdev/scrutiny/issues/573) [#569](https://github.com/Starosdev/scrutiny/issues/569) [#567](https://github.com/Starosdev/scrutiny/issues/567) [#572](https://github.com/Starosdev/scrutiny/issues/572) [#567](https://github.com/Starosdev/scrutiny/issues/567) [#569](https://github.com/Starosdev/scrutiny/issues/569) [#572](https://github.com/Starosdev/scrutiny/issues/572) [#573](https://github.com/Starosdev/scrutiny/issues/573)

## [1.62.0](https://github.com/Starosdev/scrutiny/compare/v1.61.0...v1.62.0) (2026-05-28)

### Features

* **notify:** add Apprise notification support ([b2c94d5](https://github.com/Starosdev/scrutiny/commit/b2c94d5433a247ff6a728c6ef5f4e57dbadbdc3c))

### Bug Fixes

* **db:** reconcile legacy device identity drift ([05802ca](https://github.com/Starosdev/scrutiny/commit/05802ca2473fed4e3ba93480185c0eeba1703af8))
* **db:** refresh device metadata on registration ([2edde86](https://github.com/Starosdev/scrutiny/commit/2edde869bfe5888db43723e964668ea956595923))
* **db:** self-heal missing model_family migration drift ([240464a](https://github.com/Starosdev/scrutiny/commit/240464a846dd70b45e1349e5e3626d54b19c035c))
* **docker:** create Apprise bin directory ([7a41294](https://github.com/Starosdev/scrutiny/commit/7a41294817a41d5bdce122740be89215e2277227))
* **docker:** install Apprise in omnibus image ([9315505](https://github.com/Starosdev/scrutiny/commit/9315505f1c8a7a294747c478b41b54dc4d692fe2))
* **frontend:** restore settings dialog actions ([3f2ea96](https://github.com/Starosdev/scrutiny/commit/3f2ea965eb0745110e93d118cdad73a608c29a6f))
* **frontend:** restore solid material overlay backgrounds ([07bcd07](https://github.com/Starosdev/scrutiny/commit/07bcd07f6c338b7df7482b5dcb6fffbae7b6d15a))
* **lint:** add comment spacing and gosec nolint for SHA1 id generation ([5666b0d](https://github.com/Starosdev/scrutiny/commit/5666b0d4759985c8d83fd1ca8d604ba1ecfba894))
* **lint:** fix fieldalignment, hugeParam, and rangeValCopy in consumer drive profiles ([a2c2373](https://github.com/Starosdev/scrutiny/commit/a2c2373a03e9c61db9f9129f310703b694b42031))
* **lint:** further optimize ConsumerDriveProfile field alignment to 112 pointer bytes ([3a48c25](https://github.com/Starosdev/scrutiny/commit/3a48c2566413dccdbe7eff89ab7db98543fa3c57))
* **lint:** pass Device by pointer to silence hugeParam in reconcile funcs ([76860f2](https://github.com/Starosdev/scrutiny/commit/76860f264e89a9e6cd74f02ae9ad8700489271a4))
* **mdadm:** synthesize array id without UUID ([79055ab](https://github.com/Starosdev/scrutiny/commit/79055ab38ef5bf5d466490746a4bf7f3b7a22e29))
* **release:** publish mdadm collector artifacts ([abfc57d](https://github.com/Starosdev/scrutiny/commit/abfc57d251afe2165f916a8143070ecfdbfabeb1))
* **web:** copy pwa manifest and root icons into build output ([4a812e2](https://github.com/Starosdev/scrutiny/commit/4a812e2162d147ef5a44cb1aa007c4b01dd350e6))

## [1.61.0](https://github.com/Starosdev/scrutiny/compare/v1.60.0...v1.61.0) (2026-05-24)

### Features

* **smart:** add consumer drive profiles and scoring transparency ([#468](https://github.com/Starosdev/scrutiny/issues/468)) ([#560](https://github.com/Starosdev/scrutiny/issues/560)) ([8f0e4fa](https://github.com/Starosdev/scrutiny/commit/8f0e4fac15a65dbe1141048450d561855f5f9b97)), closes [#518](https://github.com/Starosdev/scrutiny/issues/518)

### Bug Fixes

* **actions:** restore project router PAT usage ([1889734](https://github.com/Starosdev/scrutiny/commit/1889734e8a38a4139a60d96f7979c6a5684268a8))

## [1.60.0](https://github.com/Starosdev/scrutiny/compare/v1.59.0...v1.60.0) (2026-05-23)

### Features

* **notify:** Apprise support, HTML email alerts, Synology Btrfs detection, and stability fixes ([#551](https://github.com/Starosdev/scrutiny/issues/551)) ([893bc13](https://github.com/Starosdev/scrutiny/commit/893bc1322dc7bd03887d4fca9497a35c79bff8c9))

## [1.59.0](https://github.com/Starosdev/scrutiny/compare/v1.58.2...v1.59.0) (2026-05-21)

### Features

* **notify:** add Apprise notification support and bug fixes ([#550](https://github.com/Starosdev/scrutiny/issues/550)) ([816d880](https://github.com/Starosdev/scrutiny/commit/816d88018c21bc75e64761620cfb25a44e86ca7d))

## [1.58.2](https://github.com/Starosdev/scrutiny/compare/v1.58.1...v1.58.2) (2026-05-20)

### Bug Fixes

* harden attribute override SQLite migration and restore overlay backgrounds ([#544](https://github.com/Starosdev/scrutiny/issues/544)) ([a4c2430](https://github.com/Starosdev/scrutiny/commit/a4c2430d8d622f2f1a3f9616e9beb2644f60e00b))

## [1.58.1](https://github.com/Starosdev/scrutiny/compare/v1.58.0...v1.58.1) (2026-05-19)

### Bug Fixes

* **mdadm:** fall back to export UUID parsing ([b3c0faa](https://github.com/Starosdev/scrutiny/commit/b3c0faa68986ae92763a66b7d152275bc892e8a5))
* **mdadm:** ignore legacy blank UUID arrays ([116c866](https://github.com/Starosdev/scrutiny/commit/116c8661687c58f7636614fc7e08ca73fc07e641))
* **mdadm:** preserve partial registration metrics ([51766a8](https://github.com/Starosdev/scrutiny/commit/51766a88fa680cabcacb8d5b126694cd96f9d705))

## [1.58.0](https://github.com/Starosdev/scrutiny/compare/v1.57.0...v1.58.0) (2026-05-18)

### Features

* **workload:** add rated TBW tracking ([2c0601c](https://github.com/Starosdev/scrutiny/commit/2c0601ca10af938d02f84b23575eeff1881650cf))

### Bug Fixes

* accept legacy smart support registration payloads ([d078d7f](https://github.com/Starosdev/scrutiny/commit/d078d7fd09d91cd7cd69fb63fad16c45b0dab790))
* **ci:** handle large PR diffs in golangci-lint; fix rangeValCopy ([9477fda](https://github.com/Starosdev/scrutiny/commit/9477fda20a948bdc6d345289a02b5ab090d6d92d))
* correct Swagger spec path ([07e03c8](https://github.com/Starosdev/scrutiny/commit/07e03c8f9be799c4f7be01dbda2542fef9ca5c0b))
* **frontend:** preserve dark badge contrast ([d6b2e38](https://github.com/Starosdev/scrutiny/commit/d6b2e38499d4f0cfeac2b0b080bacaef25098b84))
* **frontend:** restore dark settings badge contrast ([d8489bb](https://github.com/Starosdev/scrutiny/commit/d8489bb10514f02d604c59310196cd2777865d11))
* **frontend:** restore dark table contrast ([e958da6](https://github.com/Starosdev/scrutiny/commit/e958da67dfbbc9c5bc8b964f04e38c4a04a8fc99))
* gate API docs behind auth by default ([cdb13fe](https://github.com/Starosdev/scrutiny/commit/cdb13feff298bc247ff7ef83fcffd9b7ccc50c27))
* **lint:** add spaces after // in mdadm routes; split filepath.Join path separator ([055ce42](https://github.com/Starosdev/scrutiny/commit/055ce422cb68039b2f4c98ca276228cec25842b9))
* **lint:** suppress gocritic filepathJoin on legitimate absolute path ([7cf3ef3](https://github.com/Starosdev/scrutiny/commit/7cf3ef39f9b3b6a8c2288165040e2610fb74072e))
* **mdadm:** preserve partial registration metrics ([44cdeaa](https://github.com/Starosdev/scrutiny/commit/44cdeaa73be70543043c8c120b0bed986b493e28))
* **migrations:** add missing quotes on json:muted struct tags ([1bb3162](https://github.com/Starosdev/scrutiny/commit/1bb3162ae8790153b9923d0a99a2eda5c9b7027e))
* **release:** initialize empty release note sections ([0424a2a](https://github.com/Starosdev/scrutiny/commit/0424a2ab3b2abc48b8935ba992d4a6150aa892bd))
* **workload:** align TBW override model with sqlite schema ([f7e932e](https://github.com/Starosdev/scrutiny/commit/f7e932e8f632cc1dcaf75a1bed8538c95bc6e19b))
* **workload:** lowercase error string in attachDeviceEnduranceOverrides ([8772b0e](https://github.com/Starosdev/scrutiny/commit/8772b0e1e5b4d430833aa9c175a353fec9289eb1))

## [1.57.0](https://github.com/Starosdev/scrutiny/compare/v1.56.1...v1.57.0) (2026-05-18)

### Features

* dark contrast, mdadm registration, legacy SMART support, and TBW tracking ([#535](https://github.com/Starosdev/scrutiny/issues/535)) ([4981d7d](https://github.com/Starosdev/scrutiny/commit/4981d7d9fcf90c46449c4fe8d9b1a92176dd8771))

## [1.56.1](https://github.com/Starosdev/scrutiny/compare/v1.56.0...v1.56.1) (2026-05-18)

### Bug Fixes

* **release:** handle empty release note sections ([1d186b3](https://github.com/Starosdev/scrutiny/commit/1d186b3419ac0bead4e18a5c94853f52b08d9cc4))
* **release:** keep asset publishing alive when notes fail ([3d57b3a](https://github.com/Starosdev/scrutiny/commit/3d57b3a9f0fb65c546dc55010c7ec470344c815c))

## [1.56.0](https://github.com/Starosdev/scrutiny/compare/v1.55.1...v1.56.0) (2026-05-18)

### Features

* add array size and used device size metrics to mdadm collector and frontend UI ([6454b12](https://github.com/Starosdev/scrutiny/commit/6454b127ccc3af1f3a572604c0643d4a2960ab69))
* add debug and error logging to mdadm repository query methods ([b591988](https://github.com/Starosdev/scrutiny/commit/b591988235ace77682419ebe5f6dfb7276f7f28f))
* add dynamic mdadm array status styling and sync progress visualization to dashboard ([1525601](https://github.com/Starosdev/scrutiny/commit/152560182ec222fbdba015ce786370ab492c6b82))
* add dynamic status display, sync progress, and improved empty state handling for MDADM details ([4880422](https://github.com/Starosdev/scrutiny/commit/4880422d469ab6effb3e8d543a5ef26c6ac1a618))
* add manual collector trigger capability to dashboard and backend API ([95544aa](https://github.com/Starosdev/scrutiny/commit/95544aa5964d7b11e64dedab43dc0b6dafeee4ab))
* add MDADM array state and sync progress monitoring to UI and backend summary endpoint ([ab719c4](https://github.com/Starosdev/scrutiny/commit/ab719c47f157bf1b8e3aea40922e296fb55b2429))
* add MDADM recovery progress tracking and dedicated endpoint for latest metrics retrieval ([c799868](https://github.com/Starosdev/scrutiny/commit/c799868a29956fc053217716e2abf94a5570c05c))
* add support for MDADM RAID array monitoring and reporting ([fdd4ad5](https://github.com/Starosdev/scrutiny/commit/fdd4ad5186105f086e8f289904493da1fc92f389))
* add support for MDADM RAID array monitoring and visualization ([e618932](https://github.com/Starosdev/scrutiny/commit/e6189321486785682929c2769f3c78fffee8377e))
* add udev, dev, and mdstat volume mounts to support MDADM monitoring ([08ed2c6](https://github.com/Starosdev/scrutiny/commit/08ed2c604433789bbc48bd148b58f9c8d3818b92))
* capture and display raw /proc/mdstat output for mdadm arrays ([ee1da6c](https://github.com/Starosdev/scrutiny/commit/ee1da6cd246f5756342e4cc909a807c58d8268e0))
* **frontend:** add 12-hour / 24-hour time format preference ([#445](https://github.com/Starosdev/scrutiny/issues/445)) ([ea174dc](https://github.com/Starosdev/scrutiny/commit/ea174dc6a4bf936c867f9a17bfc3ff14a3db77f4))
* implement dynamic mdstat path resolution to support containerized environments ([cf72f27](https://github.com/Starosdev/scrutiny/commit/cf72f274a6c3c9e0ee37f4510ca7af59a517ad70))
* implement filesystem summary dashboard widgets and backend repository support ([8568995](https://github.com/Starosdev/scrutiny/commit/8568995d4be194eb0cdb03987c398736c569abd8))
* implement registration filtering for mdadm array metrics upload ([bf0eaf5](https://github.com/Starosdev/scrutiny/commit/bf0eaf548d2cbeca2def79149784bc6cdbd07c83))
* import MatProgressSpinnerModule into dashboard module ([e419cd7](https://github.com/Starosdev/scrutiny/commit/e419cd7eff02d15e571c806297b28a7fc3997aff))
* integrate notification gate for MDADM metric uploads and update mock database methods ([7a946c9](https://github.com/Starosdev/scrutiny/commit/7a946c95ea6020bb206d75685f1554aeae2d14cd))
* parse sync progress from /proc/mdstat when mdadm detail is unavailable ([4ef70e0](https://github.com/Starosdev/scrutiny/commit/4ef70e09fa7f35352b708a80a43443e5c96928c6))
* support float progress percentages for mdadm, add group to influx query, and include database test utility ([722364c](https://github.com/Starosdev/scrutiny/commit/722364ceaec2605f8c32bf6caf3e0cbeae8931bb))
* **workload:** add rated TBW tracking and reduce frontend lint debt ([#522](https://github.com/Starosdev/scrutiny/issues/522)) ([05e6cb3](https://github.com/Starosdev/scrutiny/commit/05e6cb3637cb9e2ff28f316f41235b2c84bf6fc5)), closes [#460](https://github.com/Starosdev/scrutiny/issues/460) [#517](https://github.com/Starosdev/scrutiny/issues/517) [#520](https://github.com/Starosdev/scrutiny/issues/520)

### Bug Fixes

* add sudo support for mdadm commands and use raw UUID in API endpoint path ([953fc14](https://github.com/Starosdev/scrutiny/commit/953fc14e152904c84ede198c35a42ccaa2e8b516))
* **backend:** address potential memory leak sources ([#419](https://github.com/Starosdev/scrutiny/issues/419)) ([#426](https://github.com/Starosdev/scrutiny/issues/426)) ([1fa8906](https://github.com/Starosdev/scrutiny/commit/1fa89061e33f244cd18ff2cb63419f44cd5262b8))
* **ci:** harden release notes script against edge cases ([8374e99](https://github.com/Starosdev/scrutiny/commit/8374e99952fbb1f58739c021f085fd4761736ff2))
* **ci:** include develop-to-master integration PRs in release notes ([0c01c77](https://github.com/Starosdev/scrutiny/commit/0c01c77095d3236c2e5889aca52a347e23d7c18a))
* **ci:** match v1.48.0 release note format (dash list, hyperlinked closes, no separators) ([acc14c3](https://github.com/Starosdev/scrutiny/commit/acc14c39082c9b66afcecb158b60f81cf06d37ad))
* **ci:** use --slurpfile to avoid ARG_MAX error in release notes script ([38ddb0b](https://github.com/Starosdev/scrutiny/commit/38ddb0bfee94d076f47b3105e3917442574538e5))
* **database:** handle missing device_wwn column in summary query ([#423](https://github.com/Starosdev/scrutiny/issues/423)) ([8fe85a0](https://github.com/Starosdev/scrutiny/commit/8fe85a09454c5415bd2525571b804959ff9fec91))
* **database:** handle missing device_wwn column in summary query ([#423](https://github.com/Starosdev/scrutiny/issues/423)) ([4359719](https://github.com/Starosdev/scrutiny/commit/435971948fd3526be5a583b0f7395ee5b2151c22))
* **frontend:** temperature chart tooltip truncation and spike hover ([#443](https://github.com/Starosdev/scrutiny/issues/443)) ([1742a4d](https://github.com/Starosdev/scrutiny/commit/1742a4dbdb5e5e4180b8471d9569738b08f20973))
* handle null history and update InfluxDB queries to preserve string fields using schema.fieldsAsCols ([7753c49](https://github.com/Starosdev/scrutiny/commit/7753c49158857d88abe0d9a5325d305e321bb511))
* handle zero-value used_bytes in UI and improve RAID mount point detection for partitioned devices ([01e3b39](https://github.com/Starosdev/scrutiny/commit/01e3b39620cc18a46cd103d0eb0cb646ee22e906))
* **mdadm:** close PR 474 merge blockers ([046bbe8](https://github.com/Starosdev/scrutiny/commit/046bbe8ccfa3c2609fbd4c54b1bcd5ad57148325))
* **notify:** auto-add disabletls=Yes for Gotify URLs on HTTP ports ([#472](https://github.com/Starosdev/scrutiny/issues/472)) ([79c2cc9](https://github.com/Starosdev/scrutiny/commit/79c2cc976c45b290d3dbda7731404aaa8a4dd302))
* remove scrutiny-collector-performance from manual collector run list ([68bf0c7](https://github.com/Starosdev/scrutiny/commit/68bf0c700ba7b4ff4176da4e706e906e932b302f))
* **settings:** block override submission for remaining 400 cases ([#476](https://github.com/Starosdev/scrutiny/issues/476)) ([#480](https://github.com/Starosdev/scrutiny/issues/480)) ([40a8a66](https://github.com/Starosdev/scrutiny/commit/40a8a66d4b046911ec51099241458f5da471b1f4))
* **settings:** prevent 400 error when adding attribute overrides ([3db7ffb](https://github.com/Starosdev/scrutiny/commit/3db7ffb545dc045859f4d6191b829df391d682da)), closes [#476](https://github.com/Starosdev/scrutiny/issues/476)
* **settings:** widen settings dialog to prevent content cutoff ([#475](https://github.com/Starosdev/scrutiny/issues/475)) ([63acac4](https://github.com/Starosdev/scrutiny/commit/63acac4a3f74cb3e36332e3e0aa0577e33d0b706))
* **uptime-kuma:** add insecure_skip_verify option for self-signed TLS certs ([#418](https://github.com/Starosdev/scrutiny/issues/418)) ([b76923d](https://github.com/Starosdev/scrutiny/commit/b76923d387d5ffff7a428158409f27b17badae6e))
* **uptime-kuma:** add nolint directive for gosec G402 on InsecureSkipVerify ([52c53f0](https://github.com/Starosdev/scrutiny/commit/52c53f0add99e81676125840d5c5e85f3c36b836))
* **uptime-kuma:** always set TLS transport to satisfy gosec G402 lint ([6b4fe54](https://github.com/Starosdev/scrutiny/commit/6b4fe5423f881cfeebda8c916e43bbe0910ffafe))
* **uptime-kuma:** use variable for InsecureSkipVerify to satisfy gosec G402 ([a1e56ff](https://github.com/Starosdev/scrutiny/commit/a1e56ffe1f31b4cdc5c4208368c54a8e8e020407))

### Refactoring

* move getMountUsage to build-tagged files for cross-platform support ([dd9c410](https://github.com/Starosdev/scrutiny/commit/dd9c410d35853843aa35fac5fb4a94080cb58c89))
* remove parameterized InfluxDB queries in favor of direct string formatting for MDADM metrics ([3b53070](https://github.com/Starosdev/scrutiny/commit/3b5307008ca0c0eeca40b79506299e613b880a26))
* replace lsblk usage detection with direct mount point lookup via /proc/self/mountinfo ([f2c90b4](https://github.com/Starosdev/scrutiny/commit/f2c90b4a751ea28b76f341146df57ffd17444bb0))
* replace mount-based usage detection with lsblk JSON output for improved container compatibility ([4d5647c](https://github.com/Starosdev/scrutiny/commit/4d5647ced0aab78aaec9421d54da4647ee1f2e42))
* replace UsedDevSize with filesystem-level UsedBytes metric for mdadm arrays ([c88f5c3](https://github.com/Starosdev/scrutiny/commit/c88f5c36e5facb3d38f6b0138605d1a47782185c))

## [1.55.1](https://github.com/Starosdev/scrutiny/compare/v1.55.0...v1.55.1) (2026-05-16)

### Features

* **mdadm:** add Linux MDADM RAID monitoring, API endpoints, collector support, and dashboard UI (contributed by Jacob Linder in PR [#474](https://github.com/Starosdev/scrutiny/pull/474)) ([c73dbd7](https://github.com/Starosdev/scrutiny/commit/c73dbd73ea50b950f0e6a4a9f905ad2debbededa))

### Bug Fixes

* harden release notes generation ([cf1fd49](https://github.com/Starosdev/scrutiny/commit/cf1fd49dd42e6aff75fe874c69b09f8c35c86ad3))
* **ops:** align deploy helpers with the live stack layout ([a4a32a3](https://github.com/Starosdev/scrutiny/commit/a4a32a377eb115abc00ffe17c0f8231efb67c6f2))

## [1.55.0](https://github.com/Starosdev/scrutiny/compare/v1.54.1...v1.55.0) (2026-05-15)

### Features

* add filesystem capacity monitoring ([#359](https://github.com/Starosdev/scrutiny/issues/359)) ([a5dce7f](https://github.com/Starosdev/scrutiny/commit/a5dce7f0c67896186d949c5d0845a07bdb3dcc2b))
* enable omnibus filesystem collector scheduling ([1cd0249](https://github.com/Starosdev/scrutiny/commit/1cd0249429e7dd16727c714841c2a771b2192114))
* export ZFS and workload Prometheus metrics ([4f00eda](https://github.com/Starosdev/scrutiny/commit/4f00eda7ae2b241ae54b1ea8588642bbaf92e79c))

### Bug Fixes

* **ci:** isolate docker build caches per image job ([a86fc4b](https://github.com/Starosdev/scrutiny/commit/a86fc4b517c9e0012d0e658f66053e31f9fa7102))
* clear PR 519 backend lint failures ([83af9c6](https://github.com/Starosdev/scrutiny/commit/83af9c60075d38523f068e0490b9987f2ecb26fc))
* **database:** handle missing WWNs in device_id backfill ([d92f824](https://github.com/Starosdev/scrutiny/commit/d92f824c0b3e955d8279dab6af0cf5b115c11810))
* filter container-only filesystem mounts ([28b7f41](https://github.com/Starosdev/scrutiny/commit/28b7f414542cf30ab7c575f95caa19e382031190))
* **lint:** resolve golangci-lint and Windows build failures ([f3fb235](https://github.com/Starosdev/scrutiny/commit/f3fb23572b9dc5f83aa9bde0f2504312fec268e4))
* **lint:** resolve second err shadow in collector-filesystem action handler ([20c32a7](https://github.com/Starosdev/scrutiny/commit/20c32a7e3eca3e075765a0dc35aeffdcf5e2ebeb))
* package filesystem collector in omnibus image ([01bcc0c](https://github.com/Starosdev/scrutiny/commit/01bcc0cf7a819f8a4c25ff058671a371007ef19f))

## [1.54.0](https://github.com/Starosdev/scrutiny/compare/v1.53.1...v1.54.0) (2026-05-14)

### Features

* **collector:** add filesystem capacity monitoring and Prometheus metrics ([#359](https://github.com/Starosdev/scrutiny/issues/359), [#298](https://github.com/Starosdev/scrutiny/issues/298)) ([#508](https://github.com/Starosdev/scrutiny/issues/508)) ([3ae7e93](https://github.com/Starosdev/scrutiny/commit/3ae7e9384b9d7aa2deb391c441b6ebd8dba9f28c))

### Bug Fixes

* manual release trigger ([7b8f8e3](https://github.com/Starosdev/scrutiny/commit/7b8f8e3edb78a58ef08e0009c6fff2cc2b632c43))

## [1.53.1](https://github.com/Starosdev/scrutiny/compare/v1.53.0...v1.53.1) (2026-05-10)

### Bug Fixes

* **ci:** normalize GHCR image tags to lowercase in deploy workflows ([#504](https://github.com/Starosdev/scrutiny/issues/504)) ([a4e5262](https://github.com/Starosdev/scrutiny/commit/a4e526275ce1bf82d540b3e68c5cb100f0f7286c))

## [1.53.0](https://github.com/Starosdev/scrutiny/compare/v1.52.0...v1.53.0) (2026-05-09)

### Features

* device merge endpoint, time format preference, and multiple fixes ([#497](https://github.com/Starosdev/scrutiny/issues/497)) ([03de887](https://github.com/Starosdev/scrutiny/commit/03de887138ce3d705be54cc6c8effb870199b8ba)), closes [#490](https://github.com/Starosdev/scrutiny/issues/490) [#445](https://github.com/Starosdev/scrutiny/issues/445) [#488](https://github.com/Starosdev/scrutiny/issues/488) [#480](https://github.com/Starosdev/scrutiny/issues/480) [#475](https://github.com/Starosdev/scrutiny/issues/475) [#472](https://github.com/Starosdev/scrutiny/issues/472) [#443](https://github.com/Starosdev/scrutiny/issues/443) [#423](https://github.com/Starosdev/scrutiny/issues/423) [#426](https://github.com/Starosdev/scrutiny/issues/426) [#427](https://github.com/Starosdev/scrutiny/issues/427) [#428](https://github.com/Starosdev/scrutiny/issues/428) [#429](https://github.com/Starosdev/scrutiny/issues/429) [#490](https://github.com/Starosdev/scrutiny/issues/490) [#488](https://github.com/Starosdev/scrutiny/issues/488) [#480](https://github.com/Starosdev/scrutiny/issues/480) [#475](https://github.com/Starosdev/scrutiny/issues/475) [#472](https://github.com/Starosdev/scrutiny/issues/472) [#445](https://github.com/Starosdev/scrutiny/issues/445) [#443](https://github.com/Starosdev/scrutiny/issues/443) [#426](https://github.com/Starosdev/scrutiny/issues/426) [#423](https://github.com/Starosdev/scrutiny/issues/423)

## [1.52.0](https://github.com/Starosdev/scrutiny/compare/v1.51.0...v1.52.0) (2026-04-30)

### Features

* **settings:** attribute override validation, time format preference, and bug fixes ([#481](https://github.com/Starosdev/scrutiny/issues/481)) ([4218085](https://github.com/Starosdev/scrutiny/commit/42180850fd1947f4d9b2b063fc4a2c3531f0cf88)), closes [#445](https://github.com/Starosdev/scrutiny/issues/445) [#476](https://github.com/Starosdev/scrutiny/issues/476) [#480](https://github.com/Starosdev/scrutiny/issues/480) [#475](https://github.com/Starosdev/scrutiny/issues/475) [#472](https://github.com/Starosdev/scrutiny/issues/472) [#443](https://github.com/Starosdev/scrutiny/issues/443) [#418](https://github.com/Starosdev/scrutiny/issues/418) [#419](https://github.com/Starosdev/scrutiny/issues/419) [#423](https://github.com/Starosdev/scrutiny/issues/423) [#476](https://github.com/Starosdev/scrutiny/issues/476) [#475](https://github.com/Starosdev/scrutiny/issues/475) [#472](https://github.com/Starosdev/scrutiny/issues/472) [#443](https://github.com/Starosdev/scrutiny/issues/443) [#418](https://github.com/Starosdev/scrutiny/issues/418)

## [1.51.0](https://github.com/Starosdev/scrutiny/compare/v1.50.0...v1.51.0) (2026-04-25)

### Features

* **frontend:** time format preference, Gotify HTTP fix, settings overrides fixes ([#478](https://github.com/Starosdev/scrutiny/issues/478)) ([fb66415](https://github.com/Starosdev/scrutiny/commit/fb664158b1aa513ab39a9ac404f41c7fd16b06c3)), closes [#472](https://github.com/Starosdev/scrutiny/issues/472) [#475](https://github.com/Starosdev/scrutiny/issues/475) [#476](https://github.com/Starosdev/scrutiny/issues/476)

## [1.50.0](https://github.com/Starosdev/scrutiny/compare/v1.49.2...v1.50.0) (2026-04-12)

### Features

* **frontend:** time format preference, tooltip fixes, dependency updates ([#450](https://github.com/Starosdev/scrutiny/issues/450)) ([ec58802](https://github.com/Starosdev/scrutiny/commit/ec588020dd316f66daac555a3a9fa6560035561b)), closes [#445](https://github.com/Starosdev/scrutiny/issues/445) [#443](https://github.com/Starosdev/scrutiny/issues/443) [#408](https://github.com/Starosdev/scrutiny/issues/408) [#409](https://github.com/Starosdev/scrutiny/issues/409) [#410](https://github.com/Starosdev/scrutiny/issues/410) [#412](https://github.com/Starosdev/scrutiny/issues/412) [#413](https://github.com/Starosdev/scrutiny/issues/413) [#414](https://github.com/Starosdev/scrutiny/issues/414) [#415](https://github.com/Starosdev/scrutiny/issues/415) [#416](https://github.com/Starosdev/scrutiny/issues/416) [#417](https://github.com/Starosdev/scrutiny/issues/417) [#420](https://github.com/Starosdev/scrutiny/issues/420) [#425](https://github.com/Starosdev/scrutiny/issues/425) [#445](https://github.com/Starosdev/scrutiny/issues/445) [#443](https://github.com/Starosdev/scrutiny/issues/443)

## [1.49.2](https://github.com/Starosdev/scrutiny/compare/v1.49.1...v1.49.2) (2026-04-06)

### Bug Fixes

* **uptime-kuma:** add insecure_skip_verify for self-signed TLS certs ([#418](https://github.com/Starosdev/scrutiny/issues/418)) ([#432](https://github.com/Starosdev/scrutiny/issues/432)) ([f9e701e](https://github.com/Starosdev/scrutiny/commit/f9e701efbe8a3000007914c413a41ec48b55d9b0))

## [1.49.1](https://github.com/Starosdev/scrutiny/compare/v1.49.0...v1.49.1) (2026-04-05)

### Bug Fixes

* **backend:** memory leak, query fixes, and dependency updates ([#431](https://github.com/Starosdev/scrutiny/issues/431)) ([423237a](https://github.com/Starosdev/scrutiny/commit/423237ab529caf408706bbd29347bc8ecd0a9822)), closes [#419](https://github.com/Starosdev/scrutiny/issues/419) [#423](https://github.com/Starosdev/scrutiny/issues/423) [#419](https://github.com/Starosdev/scrutiny/issues/419) [#423](https://github.com/Starosdev/scrutiny/issues/423)

## [1.49.0](https://github.com/Starosdev/scrutiny/compare/v1.48.0...v1.49.0) (2026-04-04)

### Features

* **collector-zfs:** add arm64 support for scrutiny collector zfs ([#422](https://github.com/Starosdev/scrutiny/issues/422)) ([9290987](https://github.com/Starosdev/scrutiny/commit/92909871b1803bc5509320f19fc4200b992ba59b)), closes [#90](https://github.com/Starosdev/scrutiny/issues/90)

## [1.48.0](https://github.com/Starosdev/scrutiny/compare/v1.47.1...v1.48.0) (2026-04-04)

### Features

* **ci:** release schedule system with dependency upgrades and collector fixes ([#406](https://github.com/Starosdev/scrutiny/issues/406)) ([439c378](https://github.com/Starosdev/scrutiny/commit/439c378b4679d4ec1f8dd851f1b1913137a90b5b)), closes [#404](https://github.com/Starosdev/scrutiny/issues/404) [#402](https://github.com/Starosdev/scrutiny/issues/402) [#403](https://github.com/Starosdev/scrutiny/issues/403) [#404](https://github.com/Starosdev/scrutiny/issues/404)
* manual release trigger ([c250b25](https://github.com/Starosdev/scrutiny/commit/c250b2532dda9d98b5dd3303d3b9b047d886d733))
* **smart:** replacement risk scoring system with dashboard UI ([#358](https://github.com/Starosdev/scrutiny/issues/358)) ([#424](https://github.com/Starosdev/scrutiny/issues/424)) ([bd96c3d](https://github.com/Starosdev/scrutiny/commit/bd96c3d0cc200a1599c3a91af531538f0efd5cbc))

## [1.47.1](https://github.com/Starosdev/scrutiny/compare/v1.47.0...v1.47.1) (2026-03-15)

### Bug Fixes

* **collector:** prevent cron bomb from accumulating collector processes ([#365](https://github.com/Starosdev/scrutiny/issues/365)) ([#370](https://github.com/Starosdev/scrutiny/issues/370)) ([11366e7](https://github.com/Starosdev/scrutiny/commit/11366e78db8d6e68ee0dc92abf08955f2dfd0220))
* manual release trigger ([0e47e6a](https://github.com/Starosdev/scrutiny/commit/0e47e6abb420b0445373f3e380f328956cfd758f))

## [1.47.0](https://github.com/Starosdev/scrutiny/compare/v1.46.4...v1.47.0) (2026-03-14)

### Features

* **mobile:** mobile-friendly UI with bottom tab bar and card layouts ([#364](https://github.com/Starosdev/scrutiny/issues/364)) ([#368](https://github.com/Starosdev/scrutiny/issues/368)) ([9d520aa](https://github.com/Starosdev/scrutiny/commit/9d520aa55e6568f2c31feb869ce2000c620eb158))

## [1.46.4](https://github.com/Starosdev/scrutiny/compare/v1.46.3...v1.46.4) (2026-03-14)

### Bug Fixes

* **docker:** add AppArmor profile and detection for TrueNAS/Docker ([#361](https://github.com/Starosdev/scrutiny/issues/361)) ([#363](https://github.com/Starosdev/scrutiny/issues/363)) ([cbb934b](https://github.com/Starosdev/scrutiny/commit/cbb934b327827ee045d51c21bf2bea0282427393))

## [1.46.3](https://github.com/Starosdev/scrutiny/compare/v1.46.2...v1.46.3) (2026-03-14)

### Bug Fixes

* **smart:** treat non-fatal smartctl exit codes as informational ([#352](https://github.com/Starosdev/scrutiny/issues/352), [#353](https://github.com/Starosdev/scrutiny/issues/353)) ([#357](https://github.com/Starosdev/scrutiny/issues/357)) ([8e9e8e5](https://github.com/Starosdev/scrutiny/commit/8e9e8e5400921ba975ea26d972ad6743928ee0c0))

## [1.46.2](https://github.com/Starosdev/scrutiny/compare/v1.46.1...v1.46.2) (2026-03-13)

### Bug Fixes

* **database:** add migration to seed Uptime Kuma settings ([#351](https://github.com/Starosdev/scrutiny/issues/351)) ([#354](https://github.com/Starosdev/scrutiny/issues/354)) ([7b968c3](https://github.com/Starosdev/scrutiny/commit/7b968c35f8878cdee1808e1978630224803b3406))

## [1.46.1](https://github.com/Starosdev/scrutiny/compare/v1.46.0...v1.46.1) (2026-03-13)

### Bug Fixes

* **smart:** validate smartctl exit_status before persisting data ([#348](https://github.com/Starosdev/scrutiny/issues/348)) ([#350](https://github.com/Starosdev/scrutiny/issues/350)) ([37a8f89](https://github.com/Starosdev/scrutiny/commit/37a8f89ffc4f87ce7f028e722476a73c5ea8edbf))

## [1.46.0](https://github.com/Starosdev/scrutiny/compare/v1.45.0...v1.46.0) (2026-03-11)

### Features

* **scrutiny:** collector cron scheduling, smartctl error notifications, and override improvements ([#347](https://github.com/Starosdev/scrutiny/issues/347)) ([e329684](https://github.com/Starosdev/scrutiny/commit/e32968496213d5529538b89ba16fea77f2d24aa8)), closes [#345](https://github.com/Starosdev/scrutiny/issues/345)

## [1.45.0](https://github.com/Starosdev/scrutiny/compare/v1.44.0...v1.45.0) (2026-03-11)

### Features

* **collector:** add built-in cron scheduling ([#333](https://github.com/Starosdev/scrutiny/issues/333)) ([#344](https://github.com/Starosdev/scrutiny/issues/344)) ([ccbb485](https://github.com/Starosdev/scrutiny/commit/ccbb485c8fa99c74a4831d61d09f2cb2dc078c12))

## [1.44.0](https://github.com/Starosdev/scrutiny/compare/v1.43.2...v1.44.0) (2026-03-11)

### Features

* **notify:** add notifications for collector-side smartctl errors ([#334](https://github.com/Starosdev/scrutiny/issues/334)) ([#342](https://github.com/Starosdev/scrutiny/issues/342)) ([140b764](https://github.com/Starosdev/scrutiny/commit/140b76476a42048f43249375e8c818ebfca6aca3))

## [1.43.2](https://github.com/Starosdev/scrutiny/compare/v1.43.1...v1.43.2) (2026-03-10)

### Bug Fixes

* **detect:** preserve device path case for /dev/disk/by-id paths ([#335](https://github.com/Starosdev/scrutiny/issues/335)) ([#341](https://github.com/Starosdev/scrutiny/issues/341)) ([e5e3dcf](https://github.com/Starosdev/scrutiny/commit/e5e3dcfc2da078376e945fded542f08948087667))

## [1.43.1](https://github.com/Starosdev/scrutiny/compare/v1.43.0...v1.43.1) (2026-03-10)

### Bug Fixes

* **collector:** handle macOS IOService/IODeviceTree device paths correctly ([#338](https://github.com/Starosdev/scrutiny/issues/338)) ([fa5b982](https://github.com/Starosdev/scrutiny/commit/fa5b982c0ab0f37a1fae92ae159213faa9421145)), closes [#336](https://github.com/Starosdev/scrutiny/issues/336)

## [1.43.0](https://github.com/Starosdev/scrutiny/compare/v1.42.0...v1.43.0) (2026-03-09)

### Features

* **notify:** support warning-level notify threshold ([#254](https://github.com/Starosdev/scrutiny/issues/254)) ([#332](https://github.com/Starosdev/scrutiny/issues/332)) ([187e374](https://github.com/Starosdev/scrutiny/commit/187e374a9091dd908c024fedfc2b8d4f5be6ab82))

## [1.42.0](https://github.com/Starosdev/scrutiny/compare/v1.41.0...v1.42.0) (2026-03-09)

### Features

* **api:** add on-demand device status reset endpoint and UI button ([#271](https://github.com/Starosdev/scrutiny/issues/271)) ([#329](https://github.com/Starosdev/scrutiny/issues/329)) ([4cb0458](https://github.com/Starosdev/scrutiny/commit/4cb0458b1b8f094b9b487a8602dd10b3644d7232))

## [1.41.0](https://github.com/Starosdev/scrutiny/compare/v1.40.1...v1.41.0) (2026-03-06)

### Features

* **collector:** add configurable timeout for smartctl and fio command execution ([#324](https://github.com/Starosdev/scrutiny/issues/324)) ([0bb2099](https://github.com/Starosdev/scrutiny/commit/0bb2099b031e2f32cb14a9ceebc60973a225a33a)), closes [#267](https://github.com/Starosdev/scrutiny/issues/267)

## [1.40.1](https://github.com/Starosdev/scrutiny/compare/v1.40.0...v1.40.1) (2026-03-05)

### Bug Fixes

* **collector:** prevent double /dev/ prefix on Windows device paths ([#320](https://github.com/Starosdev/scrutiny/issues/320)) ([#321](https://github.com/Starosdev/scrutiny/issues/321)) ([0b5f971](https://github.com/Starosdev/scrutiny/commit/0b5f97169d197a5be278cfb3c78085f2c2d74e8b))

## [1.40.0](https://github.com/Starosdev/scrutiny/compare/v1.39.0...v1.40.0) (2026-03-03)

### Features

* **database:** UUIDv5 device_id migration and MQTT improvements ([#317](https://github.com/Starosdev/scrutiny/issues/317)) ([53a0840](https://github.com/Starosdev/scrutiny/commit/53a08400617997f930458cdebf92565c402450e3)), closes [#308](https://github.com/Starosdev/scrutiny/issues/308) [#255](https://github.com/Starosdev/scrutiny/issues/255) [#270](https://github.com/Starosdev/scrutiny/issues/270) [#310](https://github.com/Starosdev/scrutiny/issues/310) [#270](https://github.com/Starosdev/scrutiny/issues/270) [#270](https://github.com/Starosdev/scrutiny/issues/270) [#270](https://github.com/Starosdev/scrutiny/issues/270) [#312](https://github.com/Starosdev/scrutiny/issues/312) [#313](https://github.com/Starosdev/scrutiny/issues/313) [#316](https://github.com/Starosdev/scrutiny/issues/316) [#314](https://github.com/Starosdev/scrutiny/issues/314)

## [1.39.0](https://github.com/Starosdev/scrutiny/compare/v1.38.0...v1.39.0) (2026-03-01)

### Features

* **database:** UUIDv5 device_id as primary identifier ([#270](https://github.com/Starosdev/scrutiny/issues/270)) ([#311](https://github.com/Starosdev/scrutiny/issues/311)) ([850794e](https://github.com/Starosdev/scrutiny/commit/850794e4d404737d302dad4499d787735c442bd5))

## [1.38.0](https://github.com/Starosdev/scrutiny/compare/v1.37.0...v1.38.0) (2026-03-01)

### Features

* **notifications:** add cooldown, quiet hours, rate limiting, and per-device overrides ([#308](https://github.com/Starosdev/scrutiny/issues/308)) ([#309](https://github.com/Starosdev/scrutiny/issues/309)) ([de63691](https://github.com/Starosdev/scrutiny/commit/de63691fdb904c6e6c1547fffae8c04c3f707c0c)), closes [#255](https://github.com/Starosdev/scrutiny/issues/255)

## [1.37.0](https://github.com/Starosdev/scrutiny/compare/v1.36.0...v1.37.0) (2026-02-28)

### Features

* **collector:** add config-driven device labels ([#301](https://github.com/Starosdev/scrutiny/issues/301)) ([3b3d76b](https://github.com/Starosdev/scrutiny/commit/3b3d76b4f474691eadb20610b4efd111d7a2cefc))

## [1.36.0](https://github.com/Starosdev/scrutiny/compare/v1.35.1...v1.36.0) (2026-02-27)

### Features

* **workload:** respect dashboard_display setting for device titles ([#290](https://github.com/Starosdev/scrutiny/issues/290)) ([dffb4fb](https://github.com/Starosdev/scrutiny/commit/dffb4fb17db97d3a6e849689c1bc0be7fec1c9cd))

### Bug Fixes

* **scsi:** use correct attribute type for SCSI temperature ([#291](https://github.com/Starosdev/scrutiny/issues/291)) ([27ee4d3](https://github.com/Starosdev/scrutiny/commit/27ee4d37f500ad3d915c0815dff2a189a96baee2))

## [1.35.1](https://github.com/Starosdev/scrutiny/compare/v1.35.0...v1.35.1) (2026-02-27)

### Bug Fixes

* **scsi:** use correct attribute type for SCSI temperature ([#291](https://github.com/Starosdev/scrutiny/issues/291)) ([2de04f8](https://github.com/Starosdev/scrutiny/commit/2de04f8d09310a4dd0d799c060a946af367fd8dc))

## [1.35.0](https://github.com/Starosdev/scrutiny/compare/v1.34.0...v1.35.0) (2026-02-27)

### Features

* **collector:** add Seagate FARM log support ([#292](https://github.com/Starosdev/scrutiny/issues/292)) ([35aa354](https://github.com/Starosdev/scrutiny/commit/35aa354e7430659a9181139f0881e0b967715023))
* **web:** add Uptime Kuma push monitor integration ([#288](https://github.com/Starosdev/scrutiny/issues/288)) ([51d09fa](https://github.com/Starosdev/scrutiny/commit/51d09fa005b179c6aa0daa56ccde36384113e460))

### Bug Fixes

* **lint:** rephrase comment to avoid misspell false positive ([602b9db](https://github.com/Starosdev/scrutiny/commit/602b9dbef314eda251b63b32a332c94a920ce18b))
* **lint:** resolve golangci-lint issues in FARM implementation ([39866c5](https://github.com/Starosdev/scrutiny/commit/39866c5317af88125238e3d1816175281288f7fd))
* **web:** resolve golangci-lint issues in Uptime Kuma monitor ([#288](https://github.com/Starosdev/scrutiny/issues/288)) ([5d8af1d](https://github.com/Starosdev/scrutiny/commit/5d8af1d87b481cc5dbd402e487af16f4b50ea608))

## [1.34.0](https://github.com/Starosdev/scrutiny/compare/v1.33.0...v1.34.0) (2026-02-26)

### Features

* **mqtt:** add native Home Assistant MQTT Discovery integration ([#278](https://github.com/Starosdev/scrutiny/issues/278)) ([19fe813](https://github.com/Starosdev/scrutiny/commit/19fe81331a9523a7289e381e874d1d66d661f6a0))
* **notifications:** add UI for notification URL configuration ([#285](https://github.com/Starosdev/scrutiny/issues/285)) ([476b6c0](https://github.com/Starosdev/scrutiny/commit/476b6c044dd400d26267872690a2d64985910339)), closes [#242](https://github.com/Starosdev/scrutiny/issues/242)

### Bug Fixes

* **docker:** add missing cap_add to performance collector examples ([#283](https://github.com/Starosdev/scrutiny/issues/283)) ([6f2419c](https://github.com/Starosdev/scrutiny/commit/6f2419cab49c1cc5ab204112a706f7528bbe8a49))
* **mqtt:** fix remaining lint issues in publisher ([c1af8fa](https://github.com/Starosdev/scrutiny/commit/c1af8fa0060ee240e7603c32a4ab4ce570498a4f))
* **mqtt:** resolve golangci-lint issues in MQTT integration ([48a27e2](https://github.com/Starosdev/scrutiny/commit/48a27e2785919ea495a89cfa29326660e137e657))
* **mqtt:** rewrite if-else chain as switch statement per gocritic lint ([624683b](https://github.com/Starosdev/scrutiny/commit/624683bfeca592e159271b5052e49a5885aaea9c))
* **mqtt:** use device label as HA device name when set ([e10b601](https://github.com/Starosdev/scrutiny/commit/e10b601bd045974aa49c28a595401019d7297606))
* **ui:** add sortingDataAccessor for SMART attributes table columns ([#269](https://github.com/Starosdev/scrutiny/issues/269)) ([da5e74a](https://github.com/Starosdev/scrutiny/commit/da5e74a3b509200a40ac0a99421ff95a4f7878bf))

## [1.33.0](https://github.com/Starosdev/scrutiny/compare/v1.32.0...v1.33.0) (2026-02-25)

### Features

* **docker:** add Unraid Community Applications templates ([#282](https://github.com/Starosdev/scrutiny/issues/282)) ([d4d8401](https://github.com/Starosdev/scrutiny/commit/d4d84017b59570a883e093513c2e2d841faf2ed9)), closes [#281](https://github.com/Starosdev/scrutiny/issues/281)

## [1.32.0](https://github.com/Starosdev/scrutiny/compare/v1.31.2...v1.32.0) (2026-02-25)

### Features

* **mqtt:** native Home Assistant MQTT Discovery integration ([#280](https://github.com/Starosdev/scrutiny/issues/280)) ([232de60](https://github.com/Starosdev/scrutiny/commit/232de6059a26b177779b492ba20e2c63b8ce80d3))

## [1.31.2](https://github.com/Starosdev/scrutiny/compare/v1.31.1...v1.31.2) (2026-02-24)

### Bug Fixes

* **performance:** add smartctl to perf container and configurable mount points ([#274](https://github.com/Starosdev/scrutiny/issues/274)) ([60c5ab1](https://github.com/Starosdev/scrutiny/commit/60c5ab1cd0bcc5addcce077726d9c1929ade6450))

## [1.31.1](https://github.com/Starosdev/scrutiny/compare/v1.31.0...v1.31.1) (2026-02-24)

### Bug Fixes

* **thresholds:** improve devstat status reason messages ([#275](https://github.com/Starosdev/scrutiny/issues/275)) ([8f1c454](https://github.com/Starosdev/scrutiny/commit/8f1c454a3f5bdf4d9e802566a6c43496a422e23a))

## [1.31.0](https://github.com/Starosdev/scrutiny/compare/v1.30.1...v1.31.0) (2026-02-24)

### Features

* **api:** add API token authentication and JWT session infrastructure ([#268](https://github.com/Starosdev/scrutiny/issues/268)) ([58f2889](https://github.com/Starosdev/scrutiny/commit/58f288985bd6816926edbb4a55008e9b979560c6))
* **api:** add independent metrics endpoint authentication ([#268](https://github.com/Starosdev/scrutiny/issues/268)) ([cb736be](https://github.com/Starosdev/scrutiny/commit/cb736bebdb4197c2f27bd858d501a0c0b6a15282))
* **auth:** harden auth with rate limiting, hash comparison, and tests ([#268](https://github.com/Starosdev/scrutiny/issues/268)) ([d81c32a](https://github.com/Starosdev/scrutiny/commit/d81c32a4e4ffa94fae998aded870115ae0217ba9))
* **collector:** add API token authentication for collector-to-server requests ([#268](https://github.com/Starosdev/scrutiny/issues/268)) ([f10e7ec](https://github.com/Starosdev/scrutiny/commit/f10e7ec7eae795017c09ba5b9e7c30b42afaf267))
* **ui:** add web UI authentication with login page and route guards ([#268](https://github.com/Starosdev/scrutiny/issues/268)) ([f99c6e8](https://github.com/Starosdev/scrutiny/commit/f99c6e8ac70a31964c03c44054579222634feb7d))

### Bug Fixes

* **api:** allow frontend routes to bypass auth middleware ([#268](https://github.com/Starosdev/scrutiny/issues/268)) ([4f1585e](https://github.com/Starosdev/scrutiny/commit/4f1585e4eb937d67082f9b4e12761316205c80dd))
* **auth:** address final review items before merge ([#268](https://github.com/Starosdev/scrutiny/issues/268)) ([d1d8a8c](https://github.com/Starosdev/scrutiny/commit/d1d8a8c33be6596a708926f5c6167957817c6bc7))
* **auth:** address review findings before merge ([#268](https://github.com/Starosdev/scrutiny/issues/268)) ([3c07b3a](https://github.com/Starosdev/scrutiny/commit/3c07b3a6866f8324fe38632c1de74f96aef67dc3))
* **auth:** resolve critical bugs found in pre-merge review ([#268](https://github.com/Starosdev/scrutiny/issues/268)) ([857cf94](https://github.com/Starosdev/scrutiny/commit/857cf941409caafb69d3b4ced8ef37d7a869300c))
* **auth:** resolve golangci-lint fieldalignment and gosec warnings ([#268](https://github.com/Starosdev/scrutiny/issues/268)) ([13a9806](https://github.com/Starosdev/scrutiny/commit/13a98061824764884ee247280605fe7c2827abe0))
* **ui:** add sortingDataAccessor for SMART attributes table columns ([#269](https://github.com/Starosdev/scrutiny/issues/269)) ([02a2885](https://github.com/Starosdev/scrutiny/commit/02a2885f234b500e7f19914004d71d55acd8ce8f))
* **ui:** fix login page dark mode styling and scrollbar ([#268](https://github.com/Starosdev/scrutiny/issues/268)) ([93a3e19](https://github.com/Starosdev/scrutiny/commit/93a3e19ba0df1bc5c67e1c7ebc1150f280ba795c))

## [1.30.1](https://github.com/Starosdev/scrutiny/compare/v1.30.0...v1.30.1) (2026-02-22)

### Bug Fixes

* **docker:** update Makefile tags and docs to reference Starosdev/scrutiny ([3074668](https://github.com/Starosdev/scrutiny/commit/3074668a2ca3502f61c0c2b3c96c3772afdd708b))

## [1.30.0](https://github.com/Starosdev/scrutiny/compare/v1.29.2...v1.30.0) (2026-02-22)

### Features

* **workload:** add workload insights page with activity detection ([#259](https://github.com/Starosdev/scrutiny/issues/259)) ([2eb6405](https://github.com/Starosdev/scrutiny/commit/2eb64057ff71f5a8cf28bf93205c55e8970960b1))

### Bug Fixes

* **workload:** filter zero-filled InfluxDB entries and improve R/W ratio display ([df4f703](https://github.com/Starosdev/scrutiny/commit/df4f7039f99a8aa03cd9da340aa9602982a3f07a))
* **workload:** resolve golangci-lint errors ([f6eb352](https://github.com/Starosdev/scrutiny/commit/f6eb3529fac6317dca9ba5ae577dda9a092bd4ab))

## [1.30.0](https://github.com/Starosdev/scrutiny/compare/v1.29.2...v1.30.0) (2026-02-21)

### Features

* **workload:** add workload insights page with daily rates, intensity, endurance, and spike detection ([#259](https://github.com/Starosdev/scrutiny/issues/259))

### Bug Fixes

* **workload:** filter zero-filled InfluxDB entries from downsampled buckets to prevent inflated rate calculations
* **workload:** improve R/W ratio display with human-readable labels (Read-only, Write-only, capped ratios)

## [1.29.2](https://github.com/Starosdev/scrutiny/compare/v1.29.1...v1.29.2) (2026-02-21)

### Bug Fixes

* **db:** use map-based GORM update to reset device status to zero ([31dfd4a](https://github.com/Starosdev/scrutiny/commit/31dfd4a5fca49bc30b40621f761fcb9404bda15d)), closes [#262](https://github.com/Starosdev/scrutiny/issues/262)

## [1.29.1](https://github.com/Starosdev/scrutiny/compare/v1.29.0...v1.29.1) (2026-02-21)

### Bug Fixes

* **web:** add retry logic for database initialization to prevent Docker crash-loops ([9d393c6](https://github.com/Starosdev/scrutiny/commit/9d393c657e1481ef56f9d755aecbc2e8305445fb)), closes [#258](https://github.com/Starosdev/scrutiny/issues/258)

## [1.29.0](https://github.com/Starosdev/scrutiny/compare/v1.28.1...v1.29.0) (2026-02-21)

### Features

* **dashboard:** add spacing between host-id groups ([7983f10](https://github.com/Starosdev/scrutiny/commit/7983f102bc8d6be6b271e080699049f66f6d51a8)), closes [#234](https://github.com/Starosdev/scrutiny/issues/234)

## [1.28.1](https://github.com/Starosdev/scrutiny/compare/v1.28.0...v1.28.1) (2026-02-21)

### Bug Fixes

* **settings:** apply defaults for empty DB values to prevent blank UI ([8d20579](https://github.com/Starosdev/scrutiny/commit/8d2057951716415627f78a50bef2b75223a3e32b))

## [1.28.0](https://github.com/Starosdev/scrutiny/compare/v1.27.3...v1.28.0) (2026-02-21)

### Features

* **notify:** add HTML email template for missed ping digest ([bd4da67](https://github.com/Starosdev/scrutiny/commit/bd4da674a62283039696ba2ffa994bd0c1110205))
* **notify:** persist scheduler timestamps, batch missed pings, add HTML emails ([390db81](https://github.com/Starosdev/scrutiny/commit/390db81178da4d56b91bf3092debf00aab1845e8))
* **reports:** add API endpoints and integrate scheduler into server ([447cd22](https://github.com/Starosdev/scrutiny/commit/447cd22be82fa84f657f0d6e00de416250e555b6))
* **reports:** add go-pdf/fpdf dependency for PDF report generation ([3dadfe5](https://github.com/Starosdev/scrutiny/commit/3dadfe5649ec75a068e48c299ac7dc09b65367c1))
* **reports:** add NewReport notification factory for scheduled reports ([b9fd8e2](https://github.com/Starosdev/scrutiny/commit/b9fd8e2a0ae428fe3493b21242dcc27b3b35fa1e))
* **reports:** add PDF report formatter using go-pdf/fpdf ([51819f8](https://github.com/Starosdev/scrutiny/commit/51819f82d4041e31083aa5f5ae974e33009ef08c))
* **reports:** add report data models ([e277163](https://github.com/Starosdev/scrutiny/commit/e2771632f718c3b609a67f4e07d4eb439458c887))
* **reports:** add report generator with DeviceRepo queries ([24a19ee](https://github.com/Starosdev/scrutiny/commit/24a19ee37a9bf1b21762aa1aad707ad8f5b68e60))
* **reports:** add report scheduler with daily/weekly/monthly scheduling ([f2f156e](https://github.com/Starosdev/scrutiny/commit/f2f156e554cb56ecec2b2e384ae51758014807a9))
* **reports:** add report settings model and database migration ([919bc68](https://github.com/Starosdev/scrutiny/commit/919bc681a4f64144d8064489ed0853e75ae793ad))
* **reports:** add scheduled reports settings UI ([eb67015](https://github.com/Starosdev/scrutiny/commit/eb670156cccdc7ddafb107dc61cd374ba410c88b))
* **reports:** add test notification support to report API ([bbaab7c](https://github.com/Starosdev/scrutiny/commit/bbaab7cbf55a8f368199d3d80ba9c61d3dcff31f))
* **reports:** add text report formatter ([844277e](https://github.com/Starosdev/scrutiny/commit/844277e8f41686c2ab1d53e2dc32ab233f138291))

### Bug Fixes

* **collector:** auto-detect tmpfs mount points and fallback to direct device I/O ([5c45f78](https://github.com/Starosdev/scrutiny/commit/5c45f78a297810f4f95d30c4bcae9ee4e1062e59))
* **collector:** correct block device detection and remove stale nolint ([bab9ded](https://github.com/Starosdev/scrutiny/commit/bab9dedf240e50cd191c0119c83d0159dd9f420d))
* **collector:** resolve gosec G115 integer overflow lint warning ([74f38a9](https://github.com/Starosdev/scrutiny/commit/74f38a97268d415db690a6f13038bd23edcca773))
* **collector:** resolve NVMe controller to namespace block device for fio ([f42517c](https://github.com/Starosdev/scrutiny/commit/f42517c26545daab571b804b77e284eb056f26e0))
* **docker:** update Go base image to 1.25 to match go.mod ([e84fed8](https://github.com/Starosdev/scrutiny/commit/e84fed86b4762af64a2d5d1d4947a6af3fcb16f4))
* **notify:** fix concurrent map crash and HTML email rendering ([ca04372](https://github.com/Starosdev/scrutiny/commit/ca043723b6ee9170adad585a2cd241ec434f02dc))
* **notify:** resolve golangci-lint errors ([c4990e1](https://github.com/Starosdev/scrutiny/commit/c4990e15c9549ad02a9cd86ad58122c1194dc3f6))
* **reports:** address code review findings ([60344d2](https://github.com/Starosdev/scrutiny/commit/60344d2043b1252739642836c4ddeaefdf7c2773))
* **reports:** resolve golangci-lint errors for CI ([92253f9](https://github.com/Starosdev/scrutiny/commit/92253f984186a9a2d46966288d815ff6e300c9bb))

## [1.27.3](https://github.com/Starosdev/scrutiny/compare/v1.27.2...v1.27.3) (2026-02-20)

### Features

* **reports:** scheduled reports with daily/weekly/monthly scheduling [WIP] ([#241](https://github.com/Starosdev/scrutiny/pull/241)), closes [#235](https://github.com/Starosdev/scrutiny/issues/235)
  * Report generation with text, HTML, and PDF output formats
  * Configurable schedules via Settings UI (daily time, weekly day+time, monthly day+time)
  * HTML email reports with device status, temperature summary, and ZFS pool health
  * PDF report generation saved to configurable path
  * On-demand report generation and test notifications via API
  * Scheduler timestamps persisted in SQLite to survive restarts
* **notify:** consolidated missed ping digest notifications ([#245](https://github.com/Starosdev/scrutiny/pull/245))
  * Multiple missed devices batched into a single notification instead of one per device
  * HTML email template for missed ping digest with device table
* **notify:** HTML email support for SMTP notifications ([#245](https://github.com/Starosdev/scrutiny/pull/245))
  * Reports and missed ping digests send rich HTML emails via SMTP
  * Non-SMTP services (Discord, Slack, script, etc.) continue to receive plain text

### Bug Fixes

* **notify:** upgrade shoutrrr to v0.13.2 to fix SMTP zero-timeout bug ([397bb82](https://github.com/Starosdev/scrutiny/commit/397bb8238736ceec47e670d6b80128ea09a5ae55)), closes [#240](https://github.com/Starosdev/scrutiny/issues/240)
* **notify:** fix concurrent map crash when report scheduler and missed ping monitor run simultaneously ([ca04372](https://github.com/Starosdev/scrutiny/commit/ca04372))
* **notify:** fix HTML email rendering in shoutrrr SMTP by setting UseHTML in sender URL ([ca04372](https://github.com/Starosdev/scrutiny/commit/ca04372))
* **collector:** auto-detect tmpfs mount points and fallback to direct device I/O for performance benchmarks ([5c45f78](https://github.com/Starosdev/scrutiny/commit/5c45f78))
* **collector:** resolve NVMe controller to namespace block device for fio benchmarks ([f42517c](https://github.com/Starosdev/scrutiny/commit/f42517c))
* **collector:** resolve gosec G115 integer overflow lint warning ([74f38a9](https://github.com/Starosdev/scrutiny/commit/74f38a9))
* **collector:** correct block device detection and remove stale nolint directives ([bab9ded](https://github.com/Starosdev/scrutiny/commit/bab9ded))
* **docker:** update Go base image to 1.25 to match go.mod ([e84fed8](https://github.com/Starosdev/scrutiny/commit/e84fed8))

## [1.27.2](https://github.com/Starosdev/scrutiny/compare/v1.27.1...v1.27.2) (2026-02-18)

### Bug Fixes

* **zfs:** address Reddit user feedback - scrub parsing, resolver errors, dark theme, vdev spacing ([9253cdb](https://github.com/Starosdev/scrutiny/commit/9253cdb8163f0b3dfc609de8a850b32e7ce784d1)), closes [#212](https://github.com/Starosdev/scrutiny/issues/212)

## [1.27.1](https://github.com/Starosdev/scrutiny/compare/v1.27.0...v1.27.1) (2026-02-18)

### Bug Fixes

* **ci:** use setup-go action in SonarQube workflow ([38b2dea](https://github.com/Starosdev/scrutiny/commit/38b2deacd5e01bc6776ce073249359fb0382a26d))

## [1.27.0](https://github.com/Starosdev/scrutiny/compare/v1.26.0...v1.27.0) (2026-02-18)

### Features

* **ui:** add hint text for device status threshold setting ([5886a98](https://github.com/Starosdev/scrutiny/commit/5886a98caf06dfd7e2a981de355d29a1c82f017f))
* **ui:** display collector version on dashboard and link version to repo ([95c6a55](https://github.com/Starosdev/scrutiny/commit/95c6a5588e43cbcb3122b78065bb593ec8a63634))
* **ui:** display collector version on device detail page ([#176](https://github.com/Starosdev/scrutiny/issues/176)) ([a4be0df](https://github.com/Starosdev/scrutiny/commit/a4be0df8881453e51cca9c89a0e0f9d8d11cecab))

### Bug Fixes

* **ci:** replace packagr container with actions/setup-go for test-backend ([#211](https://github.com/Starosdev/scrutiny/issues/211)) ([73c4e19](https://github.com/Starosdev/scrutiny/commit/73c4e19f856893de67eb9ade4e6bd6a274a60d9b))
* **smart:** correct data read/write display for Patriot Burst Elite SSD ([573a5bb](https://github.com/Starosdev/scrutiny/commit/573a5bb0c332fc9c7af28bf202582c693b97654d)), closes [#179](https://github.com/Starosdev/scrutiny/issues/179)
* **smart:** correct temperature and data unit detection for Patriot Burst Elite ([d078058](https://github.com/Starosdev/scrutiny/commit/d0780580b744d26c8ebeca3c32a8037f88505b41)), closes [#179](https://github.com/Starosdev/scrutiny/issues/179)
* **smart:** sort by time before selecting last seen timestamp ([8e9daac](https://github.com/Starosdev/scrutiny/commit/8e9daac9108c3d7ca762c0883adab68f2b758696)), closes [#181](https://github.com/Starosdev/scrutiny/issues/181)
* **smart:** use per-attribute thresholds for devstat and fix blank raw_value display ([e3ef071](https://github.com/Starosdev/scrutiny/commit/e3ef07145aaf9a361007a1451405d2e4185df4e3)), closes [#215](https://github.com/Starosdev/scrutiny/issues/215)
* **thresholds:** add observed thresholds for wear leveling count (attr 177) ([#203](https://github.com/Starosdev/scrutiny/issues/203)) ([2c8ddb1](https://github.com/Starosdev/scrutiny/commit/2c8ddb19220919f62840fc5d0c29459a6de0b169))
* **ui:** version display clipped on mobile viewports ([eeb805e](https://github.com/Starosdev/scrutiny/commit/eeb805e57143e3e2526f18a1128ad7571fe82dac)), closes [#167](https://github.com/Starosdev/scrutiny/issues/167)

## [1.26.0](https://github.com/Starosdev/scrutiny/compare/v1.25.0...v1.26.0) (2026-02-16)

### Features

* **frontend:** improve archived disk display with filter toggle and gray border ([#218](https://github.com/Starosdev/scrutiny/issues/218)) ([1338a20](https://github.com/Starosdev/scrutiny/commit/1338a204f1ffe46f31dcae672b1919283021c86c))
* **smart:** add delta-based detection for cumulative counter attributes and inline override actions ([21efe55](https://github.com/Starosdev/scrutiny/commit/21efe5529f5986d2cdb725e9916184de12d75e63)), closes [#217](https://github.com/Starosdev/scrutiny/issues/217)

## [1.25.0](https://github.com/Starosdev/scrutiny/compare/v1.24.5...v1.25.0) (2026-02-15)

### Features

* **frontend:** improve archived disk display with filter toggle and gray border ([#218](https://github.com/Starosdev/scrutiny/issues/218))  ([0eb08ff](https://github.com/Starosdev/scrutiny/commit/0eb08ff0c15f6c8a1f11ce886b028b68865ebfaf))

## [1.24.5](https://github.com/Starosdev/scrutiny/compare/v1.24.4...v1.24.5) (2026-02-15)

### Bug Fixes

* **ci:** enhance release notes script to include PR body summaries ([7f8489f](https://github.com/Starosdev/scrutiny/commit/7f8489feb992b5ac24d879b89a0835c5d076ce78))

## [1.24.4](https://github.com/Starosdev/scrutiny/compare/v1.24.3...v1.24.4) (2026-02-15)

### Bug Fixes

* **ci:** replace packagr container with actions/setup-go in release workflow ([#231](https://github.com/Starosdev/scrutiny/issues/231)) ([0a641d0](https://github.com/Starosdev/scrutiny/commit/0a641d01ded8c6203b46cfce0c06ad15635fe525)), closes [#227](https://github.com/Starosdev/scrutiny/issues/227)

## [1.24.3](https://github.com/Starosdev/scrutiny/compare/v1.24.2...v1.24.3) (2026-02-15)

### Bug Fixes

* **collector:** skip write benchmarks when targeting raw block devices ([#230](https://github.com/Starosdev/scrutiny/issues/230)) ([8b48a02](https://github.com/Starosdev/scrutiny/commit/8b48a0272067e75097bbd12d5527b281c112a6fa)), closes [#226](https://github.com/Starosdev/scrutiny/issues/226)

## [1.24.2](https://github.com/Starosdev/scrutiny/compare/v1.24.1...v1.24.2) (2026-02-15)

### Bug Fixes

* **dashboard:** fix temperature chart tooltip issues ([#222](https://github.com/Starosdev/scrutiny/issues/222)) ([#229](https://github.com/Starosdev/scrutiny/issues/229)) ([58abbcc](https://github.com/Starosdev/scrutiny/commit/58abbcc48874a77d50cc3d8f61887e87ac6872bf))

## [1.24.1](https://github.com/Starosdev/scrutiny/compare/v1.24.0...v1.24.1) (2026-02-15)

### Bug Fixes

* **collector:** wire up allow_direct_device_io for performance benchmarks ([#219](https://github.com/Starosdev/scrutiny/issues/219)) ([#226](https://github.com/Starosdev/scrutiny/issues/226)) ([3a61f2c](https://github.com/Starosdev/scrutiny/commit/3a61f2cdd9e029100e059b34b2a1ec8b4eea46ba))

## [1.24.0](https://github.com/Starosdev/scrutiny/compare/v1.23.3...v1.24.0) (2026-02-14)

### Features

* **performance:** hard drive performance benchmarking [WIP] ([#220](https://github.com/Starosdev/scrutiny/issues/220)) ([1755e77](https://github.com/Starosdev/scrutiny/commit/1755e777445556da60d3161233dcf88a41f9ba0f)), closes [#205](https://github.com/Starosdev/scrutiny/issues/205) [#205](https://github.com/Starosdev/scrutiny/issues/205) [#205](https://github.com/Starosdev/scrutiny/issues/205) [#205](https://github.com/Starosdev/scrutiny/issues/205) [#205](https://github.com/Starosdev/scrutiny/issues/205)

## [1.23.3](https://github.com/Starosdev/scrutiny/compare/v1.23.2...v1.23.3) (2026-02-11)

### Bug Fixes

* **ui:** hide threshold for non-normalized ATA attributes ([#214](https://github.com/Starosdev/scrutiny/issues/214)) ([69fe7d4](https://github.com/Starosdev/scrutiny/commit/69fe7d40d462fcf413600157e883e61ea456118c)), closes [#181](https://github.com/Starosdev/scrutiny/issues/181)

## [1.23.2](https://github.com/Starosdev/scrutiny/compare/v1.23.1...v1.23.2) (2026-02-08)

### Bug Fixes

* **smart:** handle manufacturer-specific Power-On Hours encoding ([#199](https://github.com/Starosdev/scrutiny/issues/199)) ([5229fc5](https://github.com/Starosdev/scrutiny/commit/5229fc5f5befe7ae5b9039246a6a3efcfc88e569)), closes [#191](https://github.com/Starosdev/scrutiny/issues/191) [#191](https://github.com/Starosdev/scrutiny/issues/191)

## [1.23.1](https://github.com/Starosdev/scrutiny/compare/v1.23.0...v1.23.1) (2026-02-08)

### Bug Fixes

* **smart:** persist model name for SAS/SCSI drives ([#198](https://github.com/Starosdev/scrutiny/issues/198)) ([599f1b6](https://github.com/Starosdev/scrutiny/commit/599f1b617aaf05bed87f138e44c8180140325fd2)), closes [#190](https://github.com/Starosdev/scrutiny/issues/190) [#190](https://github.com/Starosdev/scrutiny/issues/190)

## [1.23.0](https://github.com/Starosdev/scrutiny/compare/v1.22.0...v1.23.0) (2026-02-07)

### Features

* **smart:** infer failure rate from error interval ([#197](https://github.com/Starosdev/scrutiny/issues/197)) ([e56967a](https://github.com/Starosdev/scrutiny/commit/e56967a60684145972f6c93a6621e6d1a83484e7)), closes [#186](https://github.com/Starosdev/scrutiny/issues/186)

## [1.22.0](https://github.com/Starosdev/scrutiny/compare/v1.21.0...v1.22.0) (2026-02-07)

### Features

* **server:** add configurable HTTP server timeouts ([#187](https://github.com/Starosdev/scrutiny/issues/187)) ([#193](https://github.com/Starosdev/scrutiny/issues/193)) ([ea6282d](https://github.com/Starosdev/scrutiny/commit/ea6282d73a102b6fbc48c3936bf2fd18636d8eed))

## [1.21.0](https://github.com/Starosdev/scrutiny/compare/v1.20.3...v1.21.0) (2026-02-07)

### Features

* **notify:** add periodic heartbeat notifications ([#188](https://github.com/Starosdev/scrutiny/issues/188)) ([#192](https://github.com/Starosdev/scrutiny/issues/192)) ([ceed239](https://github.com/Starosdev/scrutiny/commit/ceed239b6ead6321d2c671b4f77fecf8de294d3a))

## [1.20.3](https://github.com/Starosdev/scrutiny/compare/v1.20.2...v1.20.3) (2026-02-07)

### Bug Fixes

* **logging:** consolidate all logging through injected logrus logger ([#185](https://github.com/Starosdev/scrutiny/issues/185)) ([6e268b0](https://github.com/Starosdev/scrutiny/commit/6e268b05622062c615869544b430e2e8f3656e4c)), closes [#136](https://github.com/Starosdev/scrutiny/issues/136)

## [1.20.2](https://github.com/Starosdev/scrutiny/compare/v1.20.1...v1.20.2) (2026-02-07)

### Bug Fixes

* **ui:** version display clipped on mobile viewports ([#184](https://github.com/Starosdev/scrutiny/issues/184)) ([893fae7](https://github.com/Starosdev/scrutiny/commit/893fae773b52f1359b28c630a95dead4d84d570c)), closes [#167](https://github.com/Starosdev/scrutiny/issues/167)

## [1.20.1](https://github.com/Starosdev/scrutiny/compare/v1.20.0...v1.20.1) (2026-02-06)

### Bug Fixes

* **smart:** Patriot Burst Elite temperature and data unit fixes ([#183](https://github.com/Starosdev/scrutiny/issues/183)) ([f6cb42f](https://github.com/Starosdev/scrutiny/commit/f6cb42ff0bb92353e6e1da4096007bdfd65eec20)), closes [#179](https://github.com/Starosdev/scrutiny/issues/179) [#179](https://github.com/Starosdev/scrutiny/issues/179)

## [1.20.0](https://github.com/Starosdev/scrutiny/compare/v1.19.2...v1.20.0) (2026-02-05)

### Features

* manual release trigger ([00a55c3](https://github.com/Starosdev/scrutiny/commit/00a55c3cbfe1fb1a9df14a8cbcaa40c700158cf4))

## [1.19.2](https://github.com/Starosdev/scrutiny/compare/v1.19.1...v1.19.2) (2026-01-31)

### Bug Fixes

* **overrides:** force_status=failed bypasses threshold filter ([#164](https://github.com/Starosdev/scrutiny/issues/164)) ([#175](https://github.com/Starosdev/scrutiny/issues/175)) ([dc7b914](https://github.com/Starosdev/scrutiny/commit/dc7b914aadaf0dd87f9d87c7d0284b1e7ae0301c))

## [1.19.1](https://github.com/Starosdev/scrutiny/compare/v1.19.0...v1.19.1) (2026-01-31)

### Bug Fixes

* **notify:** fix missed ping notifications not being sent ([#126](https://github.com/Starosdev/scrutiny/issues/126)) ([#174](https://github.com/Starosdev/scrutiny/issues/174)) ([f5bc135](https://github.com/Starosdev/scrutiny/commit/f5bc135f280254e0f8d878ddd76d425faac2cb43))

## [1.19.0](https://github.com/Starosdev/scrutiny/compare/v1.18.0...v1.19.0) (2026-01-30)

### Features

* dark mode toggle, temperature chart visibility, and override recalculation ([#165](https://github.com/Starosdev/scrutiny/issues/165), [#171](https://github.com/Starosdev/scrutiny/issues/171), [#164](https://github.com/Starosdev/scrutiny/issues/164)) ([#173](https://github.com/Starosdev/scrutiny/issues/173)) ([eec5bc4](https://github.com/Starosdev/scrutiny/commit/eec5bc4959458abfdc4b88a342adf07cbcf5f8cc)), closes [#126](https://github.com/Starosdev/scrutiny/issues/126) [#126](https://github.com/Starosdev/scrutiny/issues/126) [#163](https://github.com/Starosdev/scrutiny/issues/163) [#163](https://github.com/Starosdev/scrutiny/issues/163) [#128](https://github.com/Starosdev/scrutiny/issues/128) [#163](https://github.com/Starosdev/scrutiny/issues/163)

## [1.18.0](https://github.com/Starosdev/scrutiny/compare/v1.17.2...v1.18.0) (2026-01-30)

### Features

* **ui:** SMART display mode toggle and Docker fixes ([#163](https://github.com/Starosdev/scrutiny/issues/163)) ([#172](https://github.com/Starosdev/scrutiny/issues/172)) ([ac74f3d](https://github.com/Starosdev/scrutiny/commit/ac74f3d213efde7177078ca328e48e54d4c38c47)), closes [#128](https://github.com/Starosdev/scrutiny/issues/128) [#164](https://github.com/Starosdev/scrutiny/issues/164) [#164](https://github.com/Starosdev/scrutiny/issues/164)

## [1.17.2](https://github.com/Starosdev/scrutiny/compare/v1.17.1...v1.17.2) (2026-01-30)

### Bug Fixes

* **ui:** dark mode improvements and drive filter toggle ([#165](https://github.com/Starosdev/scrutiny/issues/165)) ([#170](https://github.com/Starosdev/scrutiny/issues/170)) ([bc39a72](https://github.com/Starosdev/scrutiny/commit/bc39a723018b4052a2110b1184b9062625d7e072))

## [1.17.1](https://github.com/Starosdev/scrutiny/compare/v1.17.0...v1.17.1) (2026-01-30)

### Bug Fixes

* **diagnostics:** fix missed ping monitor initialization and interface ([#126](https://github.com/Starosdev/scrutiny/issues/126)) ([a8375e6](https://github.com/Starosdev/scrutiny/commit/a8375e6467034ec4004288100123f420a5d143a8))

## [1.17.0](https://github.com/Starosdev/scrutiny/compare/v1.16.3...v1.17.0) (2026-01-27)

### Features

* **api:** improve health check depth with structured response ([#139](https://github.com/Starosdev/scrutiny/issues/139)) ([#153](https://github.com/Starosdev/scrutiny/issues/153)) ([494f8f9](https://github.com/Starosdev/scrutiny/commit/494f8f98050316515ed0fe7126e967d2bd87c0ed))
* **backend:** add container CPU quota awareness with automaxprocs ([#133](https://github.com/Starosdev/scrutiny/issues/133)) ([45a8838](https://github.com/Starosdev/scrutiny/commit/45a88385bdc95a8198c51c145fd7b98c7344ce58)), closes [#72](https://github.com/Starosdev/scrutiny/issues/72) [#82](https://github.com/Starosdev/scrutiny/issues/82) [#71](https://github.com/Starosdev/scrutiny/issues/71) [#71](https://github.com/Starosdev/scrutiny/issues/71) [#71](https://github.com/Starosdev/scrutiny/issues/71) [#71](https://github.com/Starosdev/scrutiny/issues/71) [#71](https://github.com/Starosdev/scrutiny/issues/71) [#71](https://github.com/Starosdev/scrutiny/issues/71) [#74](https://github.com/Starosdev/scrutiny/issues/74)
* **config:** make InfluxDB retention periods configurable ([#138](https://github.com/Starosdev/scrutiny/issues/138)) ([#152](https://github.com/Starosdev/scrutiny/issues/152)) ([b4c25b1](https://github.com/Starosdev/scrutiny/commit/b4c25b114184a1af510c402dd5940d4ba444016a))
* **diagnostics:** add comprehensive diagnostics for missed ping monitoring ([#160](https://github.com/Starosdev/scrutiny/issues/160)) ([4a30a50](https://github.com/Starosdev/scrutiny/commit/4a30a5047c7eb3094835f7dcef698fc30ea0898b)), closes [#126](https://github.com/Starosdev/scrutiny/issues/126) [#126](https://github.com/Starosdev/scrutiny/issues/126)
* **frontend:** improve temperature graph UX ([#40](https://github.com/Starosdev/scrutiny/issues/40)) ([#145](https://github.com/Starosdev/scrutiny/issues/145)) ([23912a5](https://github.com/Starosdev/scrutiny/commit/23912a5152317e89ad399b65edbc74d8516c818a))
* **notify:** add missed collector ping notifications ([#140](https://github.com/Starosdev/scrutiny/issues/140)) ([c2d8bb4](https://github.com/Starosdev/scrutiny/commit/c2d8bb45013a9a7a1cef6fd378d9881466c3ab17)), closes [#72](https://github.com/Starosdev/scrutiny/issues/72) [#82](https://github.com/Starosdev/scrutiny/issues/82) [#71](https://github.com/Starosdev/scrutiny/issues/71) [#71](https://github.com/Starosdev/scrutiny/issues/71) [#71](https://github.com/Starosdev/scrutiny/issues/71) [#71](https://github.com/Starosdev/scrutiny/issues/71) [#71](https://github.com/Starosdev/scrutiny/issues/71) [#71](https://github.com/Starosdev/scrutiny/issues/71) [#74](https://github.com/Starosdev/scrutiny/issues/74)

### Bug Fixes

* **api:** return attribute override ID after save for UI deletion ([#142](https://github.com/Starosdev/scrutiny/issues/142)) ([5ef3d0f](https://github.com/Starosdev/scrutiny/commit/5ef3d0fdc5fbf12c213416a1cd38923a5e632a52)), closes [#141](https://github.com/Starosdev/scrutiny/issues/141)
* **docker:** add SYS_ADMIN capability for NVMe device support ([#159](https://github.com/Starosdev/scrutiny/issues/159)) ([bfddd96](https://github.com/Starosdev/scrutiny/commit/bfddd967588a78cac129fd0f92638883430f3eff)), closes [#26](https://github.com/Starosdev/scrutiny/issues/26) [#209](https://github.com/Starosdev/scrutiny/issues/209)
* **security:** prevent Flux query injection via parameterized queries ([#149](https://github.com/Starosdev/scrutiny/issues/149)) ([0fcb6f5](https://github.com/Starosdev/scrutiny/commit/0fcb6f5c920ef327879581a0765cc00791d6c2d8)), closes [#135](https://github.com/Starosdev/scrutiny/issues/135) [#135](https://github.com/Starosdev/scrutiny/issues/135)
* **validation:** accept serial numbers as WWN fallback for NVMe/SCSI devices ([#158](https://github.com/Starosdev/scrutiny/issues/158)) ([c4daf08](https://github.com/Starosdev/scrutiny/commit/c4daf082b684272733f3735ae4382c5ed4dbc4d8)), closes [#144](https://github.com/Starosdev/scrutiny/issues/144) [#133](https://github.com/Starosdev/scrutiny/issues/133) [#72](https://github.com/Starosdev/scrutiny/issues/72) [#82](https://github.com/Starosdev/scrutiny/issues/82) [#71](https://github.com/Starosdev/scrutiny/issues/71) [#71](https://github.com/Starosdev/scrutiny/issues/71) [#71](https://github.com/Starosdev/scrutiny/issues/71) [#71](https://github.com/Starosdev/scrutiny/issues/71) [#71](https://github.com/Starosdev/scrutiny/issues/71) [#71](https://github.com/Starosdev/scrutiny/issues/71) [#74](https://github.com/Starosdev/scrutiny/issues/74)

### Refactoring

* **backend:** replace fmt.Printf with structured logging ([#136](https://github.com/Starosdev/scrutiny/issues/136)) ([#150](https://github.com/Starosdev/scrutiny/issues/150)) ([4369e9a](https://github.com/Starosdev/scrutiny/commit/4369e9a953de3436efd9677f61f6431b1cd5dec2))
* migrate from moment.js to dayjs for date handling ([#147](https://github.com/Starosdev/scrutiny/issues/147)) ([b6463cc](https://github.com/Starosdev/scrutiny/commit/b6463ccf701196e116ab3f13a6425d95a806755a))

## [1.16.3](https://github.com/Starosdev/scrutiny/compare/v1.16.2...v1.16.3) (2026-01-26)

### Bug Fixes

* **database:** revert parameterized queries for InfluxDB OSS compatibility ([#157](https://github.com/Starosdev/scrutiny/issues/157)) ([6deb0bc](https://github.com/Starosdev/scrutiny/commit/6deb0bc414f1c4274111b40bc7d3f28446c15228)), closes [#155](https://github.com/Starosdev/scrutiny/issues/155)

## [1.16.2](https://github.com/Starosdev/scrutiny/compare/v1.16.1...v1.16.2) (2026-01-26)

### Bug Fixes

* **ci:** improve release notes script output ([accb28d](https://github.com/Starosdev/scrutiny/commit/accb28d794eb9bd9f3433d6744ebc68f9a07f2b9))

## [1.16.1](https://github.com/Starosdev/scrutiny/compare/v1.16.0...v1.16.1) (2026-01-26)

### Bug Fixes

* **ci:** generate release notes from merged PRs ([5b8ff60](https://github.com/Starosdev/scrutiny/commit/5b8ff60e10b2a28f2327766a5f3c8e65475d264b))

## [1.16.0](https://github.com/Starosdev/scrutiny/compare/v1.15.8...v1.16.0) (2026-01-26)

### Features

* manual release trigger ([d7e7bd2](https://github.com/Starosdev/scrutiny/commit/d7e7bd2e6bdfd231d59348186e69b2052fb81512))
## [1.15.8](https://github.com/Starosdev/scrutiny/compare/v1.15.7...v1.15.8) (2026-01-25)

### Refactoring

* migrate from moment.js to dayjs for date handling ([#147](https://github.com/Starosdev/scrutiny/issues/147)) ([ab6584d](https://github.com/Starosdev/scrutiny/commit/ab6584db48f761f332074672d2c11cfeaff36ed6))

## [1.15.7](https://github.com/Starosdev/scrutiny/compare/v1.15.6...v1.15.7) (2026-01-24)

### Bug Fixes

* **docker:** use exec in service scripts to reduce process overhead ([#131](https://github.com/Starosdev/scrutiny/issues/131)) ([43eba12](https://github.com/Starosdev/scrutiny/commit/43eba12b7e574dede4fd2599a14b856369a8e713)), closes [#111](https://github.com/Starosdev/scrutiny/issues/111)

## [1.15.6](https://github.com/Starosdev/scrutiny/compare/v1.15.5...v1.15.6) (2026-01-24)

### Bug Fixes

* **notify:** handle Zulip 60-character topic limit and add force_topic support ([#132](https://github.com/Starosdev/scrutiny/issues/132)) ([a6b45cd](https://github.com/Starosdev/scrutiny/commit/a6b45cd7d6309e74e2fdf934fc3b9d8165c52b95)), closes [#110](https://github.com/Starosdev/scrutiny/issues/110)

## [1.15.5](https://github.com/Starosdev/scrutiny/compare/v1.15.4...v1.15.5) (2026-01-24)

### Bug Fixes

* **backend:** use safe type assertions for SMART metrics parsing ([#130](https://github.com/Starosdev/scrutiny/issues/130)) ([2ec3eb1](https://github.com/Starosdev/scrutiny/commit/2ec3eb1160e072f3c58bc5e7c1583648b1dba412)), closes [#107](https://github.com/Starosdev/scrutiny/issues/107)

## [1.15.4](https://github.com/Starosdev/scrutiny/compare/v1.15.3...v1.15.4) (2026-01-24)

### Bug Fixes

* **notify:** correct repeat notification detection to compare against previous submission ([#129](https://github.com/Starosdev/scrutiny/issues/129)) ([9930980](https://github.com/Starosdev/scrutiny/commit/993098092759d9568aba14de4dfa01188296d6a6)), closes [#67](https://github.com/Starosdev/scrutiny/issues/67)

## [1.15.3](https://github.com/Starosdev/scrutiny/compare/v1.15.2...v1.15.3) (2026-01-24)

### Build

* update Go 1.23 and dependencies for CVE fixes ([bb36d66](https://github.com/Starosdev/scrutiny/commit/bb36d665bc3d04d9d8714152158943596d8e232c))

## [1.15.2](https://github.com/Starosdev/scrutiny/compare/v1.15.1...v1.15.2) (2026-01-24)

### Bug Fixes

* **backend:** scsi wrongly uses nvme metadata ([#124](https://github.com/Starosdev/scrutiny/issues/124)) ([fac6c3e](https://github.com/Starosdev/scrutiny/commit/fac6c3ecbaad55ae78c31e5f3549222a25bc9ae2))

## [1.15.1](https://github.com/Starosdev/scrutiny/compare/v1.15.0...v1.15.1) (2026-01-24)

### Bug Fixes

* **frontend:** improve detail view table layout for issue [#122](https://github.com/Starosdev/scrutiny/issues/122) ([#127](https://github.com/Starosdev/scrutiny/issues/127)) ([b0907f8](https://github.com/Starosdev/scrutiny/commit/b0907f839478455888dc41a70bdb0da7406fe6fe))

## [1.15.0](https://github.com/Starosdev/scrutiny/compare/v1.14.0...v1.15.0) (2026-01-23)

### Features

* **frontend:** add UI for configuring SMART attribute overrides ([#120](https://github.com/Starosdev/scrutiny/issues/120)) ([fa9b54d](https://github.com/Starosdev/scrutiny/commit/fa9b54d2839a9d0621fbda32eb23407b0b896c3a)), closes [#97](https://github.com/Starosdev/scrutiny/issues/97)

## [1.14.0](https://github.com/Starosdev/scrutiny/compare/v1.13.6...v1.14.0) (2026-01-23)

### Features

* **backend:** add SMART attribute overrides support ([#118](https://github.com/Starosdev/scrutiny/issues/118)) ([e113d1f](https://github.com/Starosdev/scrutiny/commit/e113d1f7ab1d2a022e9d12a380abd229aeaad022))

## [1.13.6](https://github.com/Starosdev/scrutiny/compare/v1.13.5...v1.13.6) (2026-01-23)

### Bug Fixes

* **backend:** skip web integration tests when InfluxDB unavailable ([#116](https://github.com/Starosdev/scrutiny/issues/116)) ([ed386d2](https://github.com/Starosdev/scrutiny/commit/ed386d2819b0f0271b6f1471f4be4fa2d1de0b0c)), closes [#78](https://github.com/Starosdev/scrutiny/issues/78)

## [1.13.5](https://github.com/Starosdev/scrutiny/compare/v1.13.4...v1.13.5) (2026-01-23)

### Bug Fixes

* **backend:** reset device status when SMART data passes and add notification logging ([#105](https://github.com/Starosdev/scrutiny/issues/105)) ([72d1773](https://github.com/Starosdev/scrutiny/commit/72d1773439f5a3f2b47456d977ec117d83c090af)), closes [#67](https://github.com/Starosdev/scrutiny/issues/67) [#67](https://github.com/Starosdev/scrutiny/issues/67)

## [1.13.4](https://github.com/Starosdev/scrutiny/compare/v1.13.3...v1.13.4) (2026-01-23)

### Bug Fixes

* **frontend:** remove unused Quill dependency (XSS vulnerability) ([#104](https://github.com/Starosdev/scrutiny/issues/104)) ([15e2a62](https://github.com/Starosdev/scrutiny/commit/15e2a62d1bac0f7674da9c4bf82797ec3575730c)), closes [#69](https://github.com/Starosdev/scrutiny/issues/69)

## [1.13.3](https://github.com/Starosdev/scrutiny/compare/v1.13.2...v1.13.3) (2026-01-23)

### Bug Fixes

* **frontend:** update zfs pool model scrub property names to match the backend response ([#103](https://github.com/Starosdev/scrutiny/issues/103)) ([edce49b](https://github.com/Starosdev/scrutiny/commit/edce49b4e24da4d8698fb446093278b8fde8cb7e))

## [1.13.2](https://github.com/Starosdev/scrutiny/compare/v1.13.1...v1.13.2) (2026-01-22)

### Bug Fixes

* **smart:** correct TB written/read calculation for Intel SSDs ([#101](https://github.com/Starosdev/scrutiny/issues/101)) ([ebef580](https://github.com/Starosdev/scrutiny/commit/ebef580da4e35aa403d374bf150c4b81b304fb1c)), closes [#95](https://github.com/Starosdev/scrutiny/issues/95) [#96](https://github.com/Starosdev/scrutiny/issues/96) [#95](https://github.com/Starosdev/scrutiny/issues/95) [#93](https://github.com/Starosdev/scrutiny/issues/93) [#93](https://github.com/Starosdev/scrutiny/issues/93)

## [1.13.1](https://github.com/Starosdev/scrutiny/compare/v1.13.0...v1.13.1) (2026-01-22)

### Bug Fixes

* **zfs:** ensure pool data updates are persisted to database ([#100](https://github.com/Starosdev/scrutiny/issues/100)) ([e37a924](https://github.com/Starosdev/scrutiny/commit/e37a924bf2f85e4f7a39b9bc5254d6e99d0fcb42)), closes [#91](https://github.com/Starosdev/scrutiny/issues/91)

## [1.13.0](https://github.com/Starosdev/scrutiny/compare/v1.12.1...v1.13.0) (2026-01-22)

### Features

* **dashboard:** add SSD health metrics to dashboard cards ([#99](https://github.com/Starosdev/scrutiny/issues/99)) ([d615d78](https://github.com/Starosdev/scrutiny/commit/d615d78bc626630b9accdec39c9e8b6eefcc71ce)), closes [#95](https://github.com/Starosdev/scrutiny/issues/95) [#96](https://github.com/Starosdev/scrutiny/issues/96) [#95](https://github.com/Starosdev/scrutiny/issues/95)

## [1.12.1](https://github.com/Starosdev/scrutiny/compare/v1.12.0...v1.12.1) (2026-01-22)

### Bug Fixes

* **smart:** prevent false failures from corrupted ATA device statistics ([#98](https://github.com/Starosdev/scrutiny/issues/98)) ([126307f](https://github.com/Starosdev/scrutiny/commit/126307f3301960ef989bf0da1b2bb60cd3f547cd)), closes [#84](https://github.com/Starosdev/scrutiny/issues/84) [#84](https://github.com/Starosdev/scrutiny/issues/84)

## [1.12.0](https://github.com/Starosdev/scrutiny/compare/v1.11.0...v1.12.0) (2026-01-22)

### Features

* **detail:** add SSD health metrics to detail component ([#96](https://github.com/Starosdev/scrutiny/issues/96)) ([4713199](https://github.com/Starosdev/scrutiny/commit/4713199cdae5ac0d4c35d9443ad811b735412ade))

## [1.11.0](https://github.com/Starosdev/scrutiny/compare/v1.10.1...v1.11.0) (2026-01-21)

### Features

* written and read TBs ([#74](https://github.com/Starosdev/scrutiny/issues/74)) ([10698c3](https://github.com/Starosdev/scrutiny/commit/10698c32e089fca86f4ab0d2d0ade1b53cdec94b))

## [1.10.1](https://github.com/Starosdev/scrutiny/compare/v1.10.0...v1.10.1) (2026-01-20)

### Bug Fixes

* **mock:** enhance ZFS pool management methods in MockDeviceRepo ([c8b22fd](https://github.com/Starosdev/scrutiny/commit/c8b22fdcd6a8fc4f75a09ddb42453318110d2062))

## [1.10.0](https://github.com/Starosdev/scrutiny/compare/v1.9.1...v1.10.0) (2026-01-19)

### Features

* **dashboard:** add more sorting options ([#80](https://github.com/Starosdev/scrutiny/issues/80)) ([88ef36e](https://github.com/Starosdev/scrutiny/commit/88ef36e0d227437a9cbc4d8da9ac01bb6a80d5d5)), closes [#72](https://github.com/Starosdev/scrutiny/issues/72)
* **docker:** add ZFS collector to omnibus image ([#82](https://github.com/Starosdev/scrutiny/issues/82)) ([9ed219d](https://github.com/Starosdev/scrutiny/commit/9ed219d0e9779682f661c7dd073360f52179ee5e))
* **frontend:** add attribute history dialog for sparkline charts ([a1a67cf](https://github.com/Starosdev/scrutiny/commit/a1a67cf01063ac31c135ba39b9b4b88f994e7ed9)), closes [#71](https://github.com/Starosdev/scrutiny/issues/71)

### Bug Fixes

* **ci:** limit ZFS collector to amd64 only ([46e4938](https://github.com/Starosdev/scrutiny/commit/46e4938b52fdbd98497a4d3ba4e6ea4e432d84ba))
* **ci:** remove arm/v7 from ZFS collector platforms ([d5ce8be](https://github.com/Starosdev/scrutiny/commit/d5ce8bee221b446592abe9fdd1e960563f44f551))
* **docker:** enable contrib repo for zfsutils-linux package ([c9fc565](https://github.com/Starosdev/scrutiny/commit/c9fc565b39d529f1f64397784fa4acef3edf9fb1))
* **frontend:** add debounce to sparkline hover to prevent flickering ([e987360](https://github.com/Starosdev/scrutiny/commit/e987360312be7de732a180bb70d6011ad70b7c52)), closes [#71](https://github.com/Starosdev/scrutiny/issues/71)
* **frontend:** disable tooltips on sparkline charts ([853d580](https://github.com/Starosdev/scrutiny/commit/853d5802b6cc9812ca2a1f611f7f9ccb5db91bda)), closes [#71](https://github.com/Starosdev/scrutiny/issues/71)
* **frontend:** prevent tooltip cutoff on sparkline charts ([1377179](https://github.com/Starosdev/scrutiny/commit/13771792c4c8474249bed66618c5430f58124ae3)), closes [#71](https://github.com/Starosdev/scrutiny/issues/71)
* **frontend:** use ApexCharts native events for tooltip overflow fix ([0a16d4e](https://github.com/Starosdev/scrutiny/commit/0a16d4e127a2128d14bb5385f1d5c49819fa86ee)), closes [#71](https://github.com/Starosdev/scrutiny/issues/71)
* **frontend:** use fixed tooltip position for sparkline charts ([a81e08a](https://github.com/Starosdev/scrutiny/commit/a81e08a6a9331daf1fb3a04d0005da2b909ca04a)), closes [#71](https://github.com/Starosdev/scrutiny/issues/71)

## [1.9.1](https://github.com/Starosdev/scrutiny/compare/v1.9.0...v1.9.1) (2026-01-19)

### Bug Fixes

* **frontend:** resolve issues related to display zfs pool data ([#87](https://github.com/Starosdev/scrutiny/issues/87)) ([00f9011](https://github.com/Starosdev/scrutiny/commit/00f9011b3c745b91fd8749bb77fbfc8c0012b37a))

## [1.8.0](https://github.com/Starosdev/scrutiny/compare/v1.7.2...v1.8.0) (2026-01-17)

### Features

* **thresholds:** add metadata for all ATA Device Statistics ([6602bf8](https://github.com/Starosdev/scrutiny/commit/6602bf83aea4fbc625a71e1232b732078b511694))
* **thresholds:** add metadata for all remaining unknown attributes ([163284c](https://github.com/Starosdev/scrutiny/commit/163284c196eca32a4ed25beaefb9c6bc536f91be))
* **thresholds:** add metadata for Page 3 and Page 5 device statistics ([72a7ea8](https://github.com/Starosdev/scrutiny/commit/72a7ea84ad8d60a1c66d7d9adf42c254bc4dd863))
* **thresholds:** add metadata for remaining unknown attributes ([7b0acd0](https://github.com/Starosdev/scrutiny/commit/7b0acd0b572a392c9c74c5f61f2860e671b44b3e))

### Bug Fixes

* **frontend:** handle device statistics display in detail view ([1f81689](https://github.com/Starosdev/scrutiny/commit/1f816898da5c628bdd29ef7825e1e38c5e3c9ecc))
* **smart:** add support for ATA Device Statistics (enterprise SSD metrics) ([79d7841](https://github.com/Starosdev/scrutiny/commit/79d784140d7faee7c979047843d4825316bf3603)), closes [#7](https://github.com/Starosdev/scrutiny/issues/7)

## [1.7.2](https://github.com/Starosdev/scrutiny/compare/v1.7.1...v1.7.2) (2026-01-17)

### Bug Fixes

* **mock:** add ZFS pool management methods to MockDeviceRepo ([af2d4bd](https://github.com/Starosdev/scrutiny/commit/af2d4bdb78c9b932a5ba63b73e274212b4386d8e))

## [1.7.1](https://github.com/Starosdev/scrutiny/compare/v1.7.0...v1.7.1) (2026-01-09)

### Bug Fixes

* **deps:** security audit and dependency inventory ([b42e940](https://github.com/Starosdev/scrutiny/commit/b42e94059ac19db10794517ec3bef027558d03e8)), closes [#69](https://github.com/Starosdev/scrutiny/issues/69) [#70](https://github.com/Starosdev/scrutiny/issues/70) [#36](https://github.com/Starosdev/scrutiny/issues/36)

## [1.7.0](https://github.com/Starosdev/scrutiny/compare/v1.6.2...v1.7.0) (2026-01-08)

### Features

* **zfs:** add ZFS pool monitoring support ([6df294a](https://github.com/Starosdev/scrutiny/commit/6df294a8c208f2c2db3a8fecb49d764d47704bbf)), closes [#66](https://github.com/Starosdev/scrutiny/issues/66)

## [1.6.2](https://github.com/Starosdev/scrutiny/compare/v1.6.1...v1.6.2) (2026-01-08)

### Bug Fixes

* **docker:** correct Angular 21 frontend build paths ([18d464b](https://github.com/Starosdev/scrutiny/commit/18d464bad430cb7e3d36f97cd55a7829a79b040f)), closes [#59](https://github.com/Starosdev/scrutiny/issues/59)

## [1.6.1](https://github.com/Starosdev/scrutiny/compare/v1.6.0...v1.6.1) (2026-01-08)

### Bug Fixes

* **ci:** correct frontend tarball path in release workflow ([d46b8f0](https://github.com/Starosdev/scrutiny/commit/d46b8f0696c71ac64af9fd8c3fb7890e44e9db3d)), closes [#59](https://github.com/Starosdev/scrutiny/issues/59)
* **ci:** make frontend coverage upload optional ([5cc5ed1](https://github.com/Starosdev/scrutiny/commit/5cc5ed134044a6dc6d2d2df521e662083bb0b696))

## [1.6.0](https://github.com/Starosdev/scrutiny/compare/v1.5.0...v1.6.0) (2026-01-08)

### Features

* **frontend:** Upgrade Angular 13 to Angular 21 ([d9e4b6a](https://github.com/Starosdev/scrutiny/commit/d9e4b6ad5753a9c1d343a7a44b1bd145dafb92ba)), closes [#9](https://github.com/Starosdev/scrutiny/issues/9)

## [1.5.0](https://github.com/Starosdev/scrutiny/compare/v1.4.1...v1.5.0) (2026-01-08)

### Features

* **notify:** add device label to notification payload ([#48](https://github.com/Starosdev/scrutiny/issues/48)) ([231cc4c](https://github.com/Starosdev/scrutiny/commit/231cc4c2e11d3d04df4aa1a076f9fe839ca5bc56))

### Bug Fixes

* batch of quick wins from GitHub issues ([5eef50e](https://github.com/Starosdev/scrutiny/commit/5eef50e13ba71f400a9846004fedff05e431afed)), closes [#47](https://github.com/Starosdev/scrutiny/issues/47) [#50](https://github.com/Starosdev/scrutiny/issues/50) [#47](https://github.com/Starosdev/scrutiny/issues/47) [#50](https://github.com/Starosdev/scrutiny/issues/50) [#8](https://github.com/Starosdev/scrutiny/issues/8) [#56](https://github.com/Starosdev/scrutiny/issues/56) [#59](https://github.com/Starosdev/scrutiny/issues/59) [#26](https://github.com/Starosdev/scrutiny/issues/26)
* **collector:** populate DeviceType from smartctl info when not set ([6704245](https://github.com/Starosdev/scrutiny/commit/670424567ab2f9d262fc1f3b04fbbf081fc0267e))
* **tests:** add GetString notify.urls mock for notify.Send() ([a2a9f71](https://github.com/Starosdev/scrutiny/commit/a2a9f7109cfe17dce91b036b5b5ad906ea477a55))
* **tests:** add index.html to all web tests for health check ([e1ee2c3](https://github.com/Starosdev/scrutiny/commit/e1ee2c31c5fc341eb23225dde9733a0602c43ffe))
* **tests:** add missing config mock expectations for GORM logging ([5a74c7c](https://github.com/Starosdev/scrutiny/commit/5a74c7c2b050661a45b5aa80779eea36ff318ea2))
* **tests:** add missing config mocks for GORM logging ([2f312cf](https://github.com/Starosdev/scrutiny/commit/2f312cf52ab0f52b5c4f49ad52fd45eefdf53fa8))
* **tests:** add web.metrics.enabled mock ([6418581](https://github.com/Starosdev/scrutiny/commit/6418581a96b26291788beb938f504e1026b93995))
* **tests:** add web.metrics.enabled mock to all test blocks ([3b297c2](https://github.com/Starosdev/scrutiny/commit/3b297c27eff799aae02e8b86d90f9aa418eba8a8))

### Build

* disable VCS stamping in binary builds ([010d287](https://github.com/Starosdev/scrutiny/commit/010d287a108ec4a9069f5d683b33a05f91ec9e81))

## [1.4.3](https://github.com/Starosdev/scrutiny/compare/v1.4.2...v1.4.3) (2026-01-08)

### Build

* disable VCS stamping in binary builds ([010d287](https://github.com/Starosdev/scrutiny/commit/010d287a108ec4a9069f5d683b33a05f91ec9e81))

## [1.4.2](https://github.com/Starosdev/scrutiny/compare/v1.4.1...v1.4.2) (2026-01-08)

### Bug Fixes

* batch of quick wins from GitHub issues ([5eef50e](https://github.com/Starosdev/scrutiny/commit/5eef50e13ba71f400a9846004fedff05e431afed)), closes [#47](https://github.com/Starosdev/scrutiny/issues/47) [#50](https://github.com/Starosdev/scrutiny/issues/50) [#47](https://github.com/Starosdev/scrutiny/issues/47) [#50](https://github.com/Starosdev/scrutiny/issues/50) [#8](https://github.com/Starosdev/scrutiny/issues/8) [#56](https://github.com/Starosdev/scrutiny/issues/56) [#59](https://github.com/Starosdev/scrutiny/issues/59) [#26](https://github.com/Starosdev/scrutiny/issues/26)
* **collector:** populate DeviceType from smartctl info when not set ([6704245](https://github.com/Starosdev/scrutiny/commit/670424567ab2f9d262fc1f3b04fbbf081fc0267e))
* **tests:** add GetString notify.urls mock for notify.Send() ([a2a9f71](https://github.com/Starosdev/scrutiny/commit/a2a9f7109cfe17dce91b036b5b5ad906ea477a55))
* **tests:** add index.html to all web tests for health check ([e1ee2c3](https://github.com/Starosdev/scrutiny/commit/e1ee2c31c5fc341eb23225dde9733a0602c43ffe))
* **tests:** add missing config mock expectations for GORM logging ([5a74c7c](https://github.com/Starosdev/scrutiny/commit/5a74c7c2b050661a45b5aa80779eea36ff318ea2))
* **tests:** add missing config mocks for GORM logging ([2f312cf](https://github.com/Starosdev/scrutiny/commit/2f312cf52ab0f52b5c4f49ad52fd45eefdf53fa8))
* **tests:** add web.metrics.enabled mock ([6418581](https://github.com/Starosdev/scrutiny/commit/6418581a96b26291788beb938f504e1026b93995))
* **tests:** add web.metrics.enabled mock to all test blocks ([3b297c2](https://github.com/Starosdev/scrutiny/commit/3b297c27eff799aae02e8b86d90f9aa418eba8a8))

## [1.4.1](https://github.com/Starosdev/scrutiny/compare/v1.4.0...v1.4.1) (2026-01-08)

### Bug Fixes

* batch of quick wins from GitHub issues ([#60](https://github.com/Starosdev/scrutiny/issues/60)) ([a11d619](https://github.com/Starosdev/scrutiny/commit/a11d619a893458949e67560ff96ee6881dcf13b5))

## [1.3.0](https://github.com/Starosdev/scrutiny/compare/v1.2.0...v1.3.0) (2025-12-20)

### Features

* add device label editing and API timeout configuration ([75050d5](https://github.com/Starosdev/scrutiny/commit/75050d57fa28fe59e833c417671667f43effc472))

## [1.2.0](https://github.com/Starosdev/scrutiny/compare/v1.1.2...v1.2.0) (2025-12-19)

### Features

* **ci:** add SHA256 checksums to GitHub releases ([367a2dc](https://github.com/Starosdev/scrutiny/commit/367a2dc27e95cf17b95f4ea672154c0f8d871cbf)), closes [#28](https://github.com/Starosdev/scrutiny/issues/28)

### Bug Fixes

* Frontend Demo Mode now loads ([#57](https://github.com/Starosdev/scrutiny/issues/57)) ([462a0c3](https://github.com/Starosdev/scrutiny/commit/462a0c362ce5a7b8f5f04a81fe3076fbce4073a8))

## [1.1.2](https://github.com/Starosdev/scrutiny/compare/v1.1.1...v1.1.2) (2025-12-18)

### Refactoring

* **database:** extract hardcoded time ranges to constants ([deb2df0](https://github.com/Starosdev/scrutiny/commit/deb2df0bc718461c5a9826d6b6c1c1307b7122e8)), closes [#49](https://github.com/Starosdev/scrutiny/issues/49)
## [1.1.1](https://github.com/Starosdev/scrutiny/compare/v1.1.0...v1.1.1) (2025-12-09)

### Bug Fixes

* **collector:** handle large LBA values in SMART data parsing ([7f4bceb](https://github.com/Starosdev/scrutiny/commit/7f4bceb85506606d6318253fd406da4b55921383)), closes [#24](https://github.com/Starosdev/scrutiny/issues/24)
* **collector:** ignore bit 6 in smartctl exit-code during detect ([735fe2e](https://github.com/Starosdev/scrutiny/commit/735fe2e57d9afc9d32832619d6c3c758ec91eb11))
* **collector:** keep existing device type ([b5bb1a2](https://github.com/Starosdev/scrutiny/commit/b5bb1a232a2e38e6bbffb041ffa397b54999fc02))
* **config:** use structured logging for config file messages ([03513b7](https://github.com/Starosdev/scrutiny/commit/03513b742622b77d27cd08b941147eadf35bec91)), closes [#22](https://github.com/Starosdev/scrutiny/issues/22)
* **database:** use WAL mode to prevent readonly errors in restricted Docker ([1db337d](https://github.com/Starosdev/scrutiny/commit/1db337d872b655e0c68a4a506f9706f0cb7d4a79)), closes [#25](https://github.com/Starosdev/scrutiny/issues/25)
* **notify:** try to unmarshal notify.urls as JSON array ([9109fb5](https://github.com/Starosdev/scrutiny/commit/9109fb5447080b5faab3377721b830f1e0266500))
* **thresholds:** add observed threshold for attribute 188 with value 0 ([c86ee89](https://github.com/Starosdev/scrutiny/commit/c86ee894468068830fa9e8cf93cde3ef6df1f5d0))
* **thresholds:** mark wear leveling count (attr 177) as critical ([c072119](https://github.com/Starosdev/scrutiny/commit/c0721199b86b02ae398afcc439f4162a760f1d5e)), closes [#21](https://github.com/Starosdev/scrutiny/issues/21)
* **ui:** display temperature graph times in local timezone ([6123347](https://github.com/Starosdev/scrutiny/commit/6123347165794a5de177248802229c9ea0ea4a9f)), closes [#30](https://github.com/Starosdev/scrutiny/issues/30)

## [1.1.0](https://github.com/Starosdev/scrutiny/compare/v1.0.0...v1.1.0) (2025-11-30)

### Features

* Add "day" as resolution for temperature graph ([2670af2](https://github.com/Starosdev/scrutiny/commit/2670af216d491c478b36f8ef20497c5cb6002801))
* add day resolution for temperature graph (upstream PR [#823](https://github.com/Starosdev/scrutiny/issues/823)) ([2d6ffa7](https://github.com/Starosdev/scrutiny/commit/2d6ffa732cda4583c0f867540bed87a331fbb6d4))
* add setting to enable/disable SCT temperature history (upstream PR [#557](https://github.com/Starosdev/scrutiny/issues/557)) ([c3692ac](https://github.com/Starosdev/scrutiny/commit/c3692acd17e310e1c5d1470404566ae13e67d9a5))
* Implement device-wise notification mute/unmute ([925e86d](https://github.com/Starosdev/scrutiny/commit/925e86d461fc2bfe4f318851d790a08d99eb6bde))
* implement device-wise notification mute/unmute (upstream PR [#822](https://github.com/Starosdev/scrutiny/issues/822)) ([ea7102e](https://github.com/Starosdev/scrutiny/commit/ea7102e9297aeb011a808f1133fbf03114176900))
* implement Prometheus metrics support (upstream PR [#830](https://github.com/Starosdev/scrutiny/issues/830)) ([7384f7d](https://github.com/Starosdev/scrutiny/commit/7384f7de6ebf8f6c3936fb52d19ffe3b805bae0c))
* support SAS temperature (upstream PR [#816](https://github.com/Starosdev/scrutiny/issues/816)) ([f954cc8](https://github.com/Starosdev/scrutiny/commit/f954cc815f756bef8842f026a5a0e554bfd5ba80))

### Bug Fixes

* better handling of ata_sct_temperature_history (upstream PR [#825](https://github.com/Starosdev/scrutiny/issues/825)) ([d134ad7](https://github.com/Starosdev/scrutiny/commit/d134ad7160b754ad25d10d600a6fc8e56c0d5914))
* **database:** add missing temperature parameter in SCSI migration ([df7da88](https://github.com/Starosdev/scrutiny/commit/df7da8824c3cd3745f66ae426bcec1db7844e840))
* support transient SMART failures (upstream PR [#375](https://github.com/Starosdev/scrutiny/issues/375)) ([601775e](https://github.com/Starosdev/scrutiny/commit/601775e462f6cd56d442386071c6499dfba3cc39))
* **ui:** fix temperature conversion in temperature.pipe.ts (upstream PR [#815](https://github.com/Starosdev/scrutiny/issues/815)) ([e0f2781](https://github.com/Starosdev/scrutiny/commit/e0f27819facc20c6f04c8903f2ebb85035475b47))

### Refactoring

* use limit() instead of tail() for fetching smart attributes (upstream PR [#829](https://github.com/Starosdev/scrutiny/issues/829)) ([2849531](https://github.com/Starosdev/scrutiny/commit/2849531d3893028861cec68f862d4ed32bedbb0c))

## 1.0.0 (2025-11-29)

### Features

* Ability to override commands args ([604dcf3](https://github.com/Starosdev/scrutiny/commit/604dcf355ce387de5b5030473163838c5855fa31))
* create allow-list for filtering down devices to only a subset ([c9429c6](https://github.com/Starosdev/scrutiny/commit/c9429c61b2aa7dbea9ed412bd9d49326cf408e94))
* dynamic line stroke settings ([536b590](https://github.com/Starosdev/scrutiny/commit/536b590080b589a807765b69612990d41ae97773))
* Update dashboard.component.ts ([bb98b8c](https://github.com/Starosdev/scrutiny/commit/bb98b8c45b13d9b01c3a543022608fb746b207d6))

### Bug Fixes

* **collector:** show correct nvme capacity ([db86bac](https://github.com/Starosdev/scrutiny/commit/db86bac9efb10ca11177a1cf00621a8ea91dc6aa)), closes [#466](https://github.com/Starosdev/scrutiny/issues/466)
* historical collector fix ([50561f3](https://github.com/Starosdev/scrutiny/commit/50561f34ead034c118dd7ea5f1d1f067b0d1d97a))
* igeneric types ([e9cf8a9](https://github.com/Starosdev/scrutiny/commit/e9cf8a9180e5d181f62076bb602888e34596885b))
* increase timeout ([222b810](https://github.com/Starosdev/scrutiny/commit/222b8103d635ddfafd29ac93ea110c3d851a3112))
* prod build command ([50321d8](https://github.com/Starosdev/scrutiny/commit/50321d897a21faa515b142f4b2e285ba16815acd))
* remove fullcalendar ([64ad353](https://github.com/Starosdev/scrutiny/commit/64ad3536284f67cb4652a9e83a02f0024b7dcde9))
* remove outdated option ([5518865](https://github.com/Starosdev/scrutiny/commit/5518865bc69f0a9906977facfa4be8895a7b12d9))

### Refactoring

* update dependencies version ([e18a7e9](https://github.com/Starosdev/scrutiny/commit/e18a7e9ce08e9172853f7bd5f6a6388e278ee4e2))
