# Troubleshooting Duplicate Devices

## Why duplicates happen

Scrutiny uses a deterministic `device_id` generated from the device model, serial number, and WWN. If one of those values changes, Scrutiny can treat the same physical drive as a new device and create a duplicate record.

Common causes:

- failing hardware that reports inconsistent identity data
- controller or enclosure changes that affect the reported WWN
- `smartmontools` upgrades that change how device identity is exposed
- a drive passed to a container under another name, see below

### Renamed drives in a container

Collectors before 2.3.0 could give an NVMe or SCSI drive the WWN of another
drive when the container used a different device name than the host, for example
`--device /dev/nvme1n1:/dev/nvme0n1`. Newer collectors report the correct WWN,
so an affected drive appears once as a new entry with the same model and serial
number. The history under the old entry belongs to the same drive.
[Merge the old entry into the new one](#merge-a-duplicate-into-the-correct-device)
to keep it.

## Migrating from AnalogJ/scrutiny 0.9.x

AnalogJ/scrutiny 0.9.x stored SMART history under an incompatible
`scrutiny_uuid` InfluxDB tag and cleared serial-based fallback WWNs. Direct
migration to affected Staros releases could hide existing history and create a
second row when an NVMe or SCSI collector ran.

Migration `m20260803000000` repairs this state automatically when the SQLite
`migrations` table contains `m20260216155600`. It restores current WWNs, merges
an unambiguous duplicate while preserving user metadata, and rewrites
`smart`/`temp` history in the daily, weekly, monthly, and yearly buckets.

0.9.x also forked a single drive into two rows of its own. It keyed devices by a
UUID over `model + serial + WWN` and blanked the model name on the row that
stopped updating, so the drive ends up as one row with a blank model name and
one carrying it, sharing a WWN and a serial. The migration merges that pair,
keeping the row that reports a model name and carrying the older `created_at`,
any user metadata, and the self-test history onto it.

For rows that already have a WWN, only that exact pair qualifies. The migration
permanently deletes the duplicate. It keeps these rows separate.

- rows that each report a model name. Two of those are two drives as far as the
  migration can tell, and an enclosure that fabricates a WWN can fabricate a
  serial too.
- rows where neither reports a model name, which leaves nothing to say which row
  is the live one.
- rows that share a WWN but report different serials. Drives behind one
  controller, or reporting a vendor-default WWN such as `0x0000000000000000`,
  legitimately share it (#851).
- rows that agree on WWN and serial but name different non-empty `host_id`
  values. That is two collectors reporting one drive.
- rows that agree on WWN and serial but report different non-zero capacities.
- a group of three or more rows, which a drive whose reported model string
  changed twice produces. Nothing says which model-bearing row the blank one
  belongs to.

Each refusal is logged with the serial and the reason. Merge any of these on
request with the endpoint below.

### Cleared WWNs

The migration checks the original rows before it restores a serial-based WWN.
If a serial identifies one row, the migration restores its fallback WWN.
If two rows share a serial, conflicting host IDs or capacities prevent a merge.
An empty host ID or a zero capacity means that the value is unknown.

- If a collector found a hardware WWN, both rows must report the same non-empty model.
  The comparison ignores case and surrounding whitespace. The collector row survives.
- If the WWNs are cleared or serial-based fallbacks, matching models or a blank model alone do not establish identity.
  Both rows must name the same host and device path. The device types must match.
  Conflicting filesystem UUIDs or device serial IDs prevent the merge.
  The row with the model survives so that the next collector report matches it.
- If more than two rows share a serial and one has a cleared WWN, the migration
  does not merge any of them. It can restore independent fallbacks for different
  models on separate hosts when all WWNs are empty.

If the migration cannot identify a match, it logs the device IDs, reason, and
`scrutiny_uuid`. It leaves the unresolved row and its history in place.
This also protects history when another row produces the same UUID.
The merge endpoint cannot read history under `scrutiny_uuid`. Save the warning
for manual recovery. The migration runs once. An upgrade cannot recover rows
that an earlier import deleted.

History rewritten out of 0.9.x is tagged with both `device_id` and `device_wwn`.
A WWN alone does not identify a device, and history queries fall back to the
`device_wwn` tag only while a single device holds that WWN, so WWN-only tags
would be unreadable for every holder of a shared WWN.

Do not change either legacy UUID namespace or its `model + serial + WWN`
formula. Existing 0.9.x history cannot be matched after either value changes.

`idx_devices_wwn` is a plain index, never unique. `device_id` is the device
identity, and a 0.9.x import can present duplicate WWNs before the repair
migration runs, so a unique index aborts the migration chain (#314, #851,
#1056).

## How to find the device IDs

Use the summary API and inspect the `device_id` values:

```bash
curl http://localhost:8080/api/summary | jq '.data.summary | to_entries[] | {device_id: .key, model: .value.device.model_name, serial: .value.device.serial_number, wwn: .value.device.wwn}'
```

If your Scrutiny instance uses auth or a custom base path, include the same token or path you use for other API calls.

## Merge a duplicate into the correct device

Call the merge endpoint with the duplicate device as the route parameter and the device to keep in the JSON body:

```bash
curl -X POST \
  -H 'Content-Type: application/json' \
  -d '{"new_device_id":"DESTINATION_DEVICE_ID"}' \
  http://localhost:8080/api/device/SOURCE_DEVICE_ID/merge_into
```

What the endpoint does:

- copies the source device's InfluxDB history onto the destination device ID and WWN
- preserves the older `created_at` timestamp on the destination record
- deletes the source device row from SQLite after the merge completes

## Before you run it

- Verify the destination device is the record you want to keep.
- Prefer taking a database backup first if this is production data.
- Do not use the same source and destination `device_id`.

## After you run it

Check the destination device details and summary views again. The retained device should include the merged history, and the duplicate source device should no longer appear.
