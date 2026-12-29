# External Dashboards

You can show Scrutiny data on an e-ink display, a start page or any other dashboard that reads JSON.
Two requests cover most screens: one for drives and one for ZFS pools. All fields are described in
[openapi.yaml](./openapi.yaml).

The examples use `http://localhost:8080`. Change it to your address, and include the base path if you
set one.

## Access

Sign-in is off by default, and then no token is needed. If you turned it on, create a named token with
the `read` scope and send it with each request:

```bash
curl -H "Authorization: Bearer $SCRUTINY_TOKEN" http://localhost:8080/api/summary
```

A `read` token cannot change settings or upload data. See
[Named API Tokens and Scopes](./AUTH.md#named-api-tokens-and-scopes) to create one.

## Drives, failed first

A small screen cannot show every drive, so ask for failed drives first:

```bash
curl 'http://localhost:8080/api/summary?page=1&page_size=25&view=register&sort=status_desc'
```

- `page_size` can be 25, 50, 100 or 250.
- `data.summary` is an object keyed by device ID, so it has no order. The order is in
  `data.pagination.register.order`.
- `data.pagination.register` also has the `failed`, `passed` and `unknown` counts for all drives, not
  only the ones on this page. Archived drives are counted only with `archived=true`.
- Add `health=failed` to get only failed drives.

This prints one line per drive, in order:

```bash
curl -s 'http://localhost:8080/api/summary?page=1&page_size=25&view=register&sort=status_desc' |
  jq -r '.data as $d | $d.pagination.register.order[] | $d.summary[.] |
    [.device.host_id, .device.device_name, .device.model_name, .device.device_status, .smart.temp // "--"] | @tsv'
```

Useful fields for each drive:

| Field | Meaning |
| --- | --- |
| `device.host_id`, `device.device_name`, `device.model_name`, `device.label` | Which drive it is |
| `device.device_status` | `0` passed, `1` failed by the drive's own check, `2` failed by Scrutiny, `3` both |
| `smart.temp` | Temperature in Celsius. Missing when the drive does not report one |
| `smart.power_on_hours` | Total hours. Divide by 8,760 for years |
| `smart.percentage_used` | Life used by an SSD, in percent, when the drive reports it |
| `smart.wearout_value` | Life left according to an ATA SSD, when the drive reports it |
| `smart.emmc_health` | Life used by an eMMC chip, see below |
| `last_seen` | Time of the last report |
| `stale` | `true` when the drive has not reported in time. Sent only when missed ping monitoring is on |

`smart` is missing for a drive that has not sent any data.

### eMMC chips

An eMMC chip reports no temperature or power-on hours. It reports its life used in steps of 10%. If a
chip stops reporting a value, the summary keeps the last one it reported:

| Field in `smart.emmc_health` | Values |
| --- | --- |
| `life_time_a`, `life_time_b` | `1` is 0-10% used, `2` is 10-20%, up to `10` for 90-100%. `11` is past the estimated life |
| `pre_eol_info` | Reserved blocks: `1` normal, `2` 80% used, `3` 90% used |

`0` means the chip did not report that value. Many chips have only one type of memory, so show the
higher of the two life values.

## ZFS pools

```bash
curl http://localhost:8080/api/zfs/summary
```

`data.pools` is an object keyed by pool GUID. Read these two fields together:

| Field | Meaning |
| --- | --- |
| `status` | The last known pool state, such as `ONLINE` or `DEGRADED` |
| `presence` | `present`, `missing`, `stale` or `unknown` |

A pool can be `ONLINE` and `stale` at the same time. `stale` means that the host has not sent a report
within the stale window, 60 minutes by default, so `status` may be out of date. If your ZFS collector
runs less often than that, run it more often or raise `SCRUTINY_WEB_ZFS_POOL_STALE_AFTER_MINUTES` on
the web container. See [Pool Presence](./ZFS_POOL_MONITORING.md#pool-presence).

The response includes archived pools. Skip those with `archived` set to `true`.

## Full history of a drive

To use the stored history in another program, export one or more drives as a JSON file. In the web UI,
open **Manage** on the drive list, select drives and choose **Export**, or use the actions of one drive.
In the Cards view and the Classic view, **Export** at the top exports the drives on the current page.
Through the API:

```bash
curl -OJ 'http://localhost:8080/api/devices/export?device_id=DEVICE_ID&duration_key=forever'
```

- Repeat `device_id` for more drives, up to 50 in one file.
- `duration_key` can be `day`, `week`, `month`, `year` or `forever`.
- `data.devices` has the details, SMART history and temperature history of each drive.
- `data.resolution` states how much detail each period has. The last week has one SMART report per day
  and hourly temperatures. Older data is stored by week, month and year. See
  [Downsampling](./DOWNSAMPLING.md).

The file contains serial numbers. Remove them before you share it in public.

## Stability

Paths and fields in the OpenAPI spec stay the same within an API major version. New fields can appear,
so ignore the ones you do not know. `GET /api/version` returns the current `api_version` and never needs
a token. See [Versioning and Stability](./API.md#versioning-and-stability).
