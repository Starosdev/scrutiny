# Scrutiny <-> SmartMonTools 

Scrutiny uses `smartctl --scan` to detect devices/drives. If your devices are not being detected by Scrutiny, or some 
data is missing, this is probably due to a `smartctl` issue. 
The following page will document commonly asked questions and troubleshooting steps for the Scrutiny S.M.A.R.T. data collector.

## WWN vs Device name
`/dev/sd*` device paths are ephemeral.

> Device paths in Linux aren't guaranteed to be consistent across restarts. Device names consist of major numbers (letters) and minor numbers. When the Linux storage device driver detects a new device, the driver assigns major and minor numbers from the available range to the device. When a device is removed, the device numbers are freed for reuse.
>
> The problem occurs because device scanning in Linux is scheduled by the SCSI subsystem to happen asynchronously. As a result, a device path name can vary across restarts.
>
> https://docs.microsoft.com/en-us/troubleshoot/azure/virtual-machines/troubleshoot-device-names-problems

While the Docker Scrutiny collector does require devices to attached to the docker container by device name (using `--device=/dev/sd..`), internally 
Scrutiny stores and references the devices by their `WWN` which is globally unique, and never changes. 

As such, passing devices to the Scrutiny collector container using `/dev/disk/by-id/`, `/dev/disk/by-label/`, `/dev/disk/by-path/` and `/dev/disk/by-uuid/`
paths are unnecessary, unless you'd like to ensure the docker run command never needs to change.

#### Force /dev/disk/by-id paths

Since Scrutiny uses WWN under the hood, it really doesn't care about `/dev/sd*` vs `/dev/disk/by-id/`. The problem is the interaction between docker and smartmontools when using `--device /dev/disk/by-id` paths. 

Basically Scrutiny offloads all device detection to smartmontools, which doesn't seem to detect devices that have been passed into the docker container using `/dev/disk/by-id` paths.

If you must use "static" device references, you can map the host device id/uuid/wwn references to device names within the container:

```
# --device=<Host Device>:<Container Device Mapping>

docker run ....
--device=/dev/disk/by-id/wwn-0x5000xxxxx:/dev/sda
--device=/dev/disk/by-id/wwn-0x5001xxxxx:/dev/sdb
--device=/dev/disk/by-id/wwn-0x5003xxxxx:/dev/sdc
...
```



## Device Detection By Smartctl

The first thing you'll want to do is run `smartctl` locally (not in Docker) and make sure the output shows all your drives as expected.
See the `Drive Types` section below for what this output should look like for `NVMe`/`ATA`/`RAID` drives.

```bash
smartctl --scan

/dev/sda -d scsi # /dev/sda, SCSI device
/dev/sdb -d scsi # /dev/sdb, SCSI device
/dev/sdc -d scsi # /dev/sdc, SCSI device
/dev/sdd -d scsi # /dev/sdd, SCSI device
```

Once you've verified that `smartctl` correctly detects your drives, make sure scrutiny is correctly detecting them as well.
> NOTE: make sure you specify all the devices you'd like scrutiny to process using `--device=` flags.

> NOTE: the set of `--device` mappings must be complete and must match the
> devices visible on the host. If a drive appears in `smartctl --scan` on the
> host but its corresponding `/dev/...` node is not mounted into the container,
> the collector can end up with inconsistent path identity for that drive. In
> practice this can look like reused `/dev/sd*` names, stale device records,
> missing SMART uploads, or false missed-ping alerts for a drive that is still
> present on the host.

```bash
docker run -it --rm \
  -v /run/udev:/run/udev:ro \
  --cap-add SYS_RAWIO \
  --device=/dev/sda \
  --device=/dev/sdb \
  ghcr.io/Staros-Labs/scrutiny:latest-collector smartctl --scan
```

If the output is the same, your devices will be processed by Scrutiny.

If the host and container results differ, do not continue debugging Scrutiny
first. Fix the container device mappings until `smartctl --scan` and direct
`smartctl --info --json /dev/...` checks succeed for every expected disk inside
the container.

### Collector Config File
In some cases `--scan` does not correctly detect the device type, returning incomplete SMART data.
Scrutiny will supports overriding the detected device type via the config file.

A type written in `collector.yaml` is passed to smartctl verbatim as `-d <type>` on every call
the collector makes for that device: identification, SMART collection and the Seagate FARM log.
This includes `scsi` and `ata`. A type that only came from `smartctl --scan` is treated as a
guess instead: `scsi` and `ata` are dropped so smartctl can auto-detect, because container scans
routinely label ATA disks as SCSI and forcing `-d scsi` on them loses the ATA attributes.

[example.collector.yaml](https://github.com/Staros-Labs/scrutiny/blob/master/example.collector.yaml)

### Excluding Devices And Virtual Disks
A device is skipped, and not registered, in these cases. Each is logged once per run by the collector.

- `smartctl --info` failed: a fatal exit status (bit 0 command line error, or bit 1 device open failed), a timeout, a
  missing `smartctl` binary, empty output, or output that is not valid JSON. Without the model and serial number the
  device could only be registered under its device name, and would show up a second time once identification worked.
  The failure is still sent to the server as a collector scan error (type `info`) on every run, so notifications for
  a failing drive keep working. The device is registered on the first run where `--info` succeeds. A non-fatal
  status such as 4 (checksum error, #663) still registers the device. Look for the log line
  `Skipping <device>: smartctl --info failed` and see [Exit Codes](#exit-codes).
- The device matches an entry in the `exclude` list of `collector.yaml`. Each entry is a regular expression
  (case-sensitive) tested against the full device path, the model name and the device type. `exclude` must be a YAML
  list. The `COLLECTOR_EXCLUDE` environment variable splits on whitespace, so it cannot hold a pattern with a space.
  On Windows the device prefix is empty, so a path such as `sda` has no `/dev/` to anchor on; match on model or
  type there.
- The model name is a known emulated disk: `QEMU HARDDISK`, `VBOX HARDDISK`, `Virtual Disk` or `Msft Virtual Disk`
  (matched case-insensitively). These return no SMART data. The default is skipped for a device you name explicitly
  in the `devices` section or in `allow_listed_devices`. Set `exclude_virtual_disks: false` to register every such
  disk, for example a physical RAID volume that reports one of these names. Your own `exclude` entries always apply.

```yaml
# /opt/scrutiny/config/collector.yaml
exclude:
  - '^/dev/loop'
  - '^Longhorn'
exclude_virtual_disks: true
```

### Many Disks Are Slow To Collect
By default the collector reads one disk after another. On a host with many drives behind slow USB bridges this can
take minutes. Set `commands.metrics_parallelism` to read several disks at the same time. Some USB
bridges and RAID controllers reject concurrent commands, so raise it step by step and watch for new
`smartctl returned a fatal error code` lines. `commands.metrics_smartctl_wait` is a pause that each worker takes
after it finishes a disk, so with parallelism above 1 several disks are read between pauses.

```yaml
commands:
  metrics_parallelism: 4
```

### RAID Controllers (Megaraid/3ware/HBA/Adaptec/HPE/etc)
Smartctl has support for a large number of [RAID controllers](https://www.smartmontools.org/wiki/Supported_RAID-Controllers), however this 
support is not automatic, and may require some additional device type hinting. You can provide this information to the Scrutiny collector
using a collector config file. See [example.collector.yaml](../example.collector.yaml)

> NOTE: If you use docker, you **must** pass though the RAID virtual disk to the container using `--device` (see below)
>
> This device may be in `/dev/*` or `/dev/bus/*`.
> If you do not see a virtual device file `/dev/bus/*` you may need to use the `--privileged` flag.
>
> If you're unsure, run `smartctl --scan` on your host, and pass all listed devices to the container.

```yaml
# /opt/scrutiny/config/collector.yaml
devices:
  # Dell PERC/Broadcom Megaraid example
  - device: /dev/bus/0
    type:
      - megaraid,14
      - megaraid,15
      - megaraid,18
      - megaraid,19
      - megaraid,20
      - megaraid,21

  - device: /dev/twa0
    type:
      - 3ware,0
      - 3ware,1
      - 3ware,2
      - 3ware,3
      - 3ware,4
      - 3ware,5
  
  # Adapec RAID
  - device: /dev/sdb
    type:
      - aacraid,0,0,0
      - aacraid,0,0,1

  # HPE Smart Array example
  - device: /dev/sda
    type:
      - 'cciss,0'
      - 'cciss,1'
```

>

### USB/SATA Enclosures (JMicron JMB39x - QNAP TR-004/TR-002)

Multi-bay enclosures built on the JMicron JMB39x bridge present every bay through a single
device file. smartctl reaches the individual disks with the `jmb39x-q,N` device type, where
`N` is the zero-based bay index. This requires smartmontools 7.3 or newer on the host that
runs the collector.

The enclosure must be in **Individual** mode. In the hardware RAID modes the bridge hides the
member disks and no per-disk SMART data is available at all.

Confirm the backend works before configuring Scrutiny:

```bash
# which device file the enclosure is behind
smartctl --scan

# probe each bay; repeat for 1, 2, 3
smartctl -i -d jmb39x-q,0 /dev/sdb
```

Then list one type per populated bay:

```yaml
# /opt/scrutiny/config/collector.yaml
devices:
  - device: /dev/sdb
    type:
      - 'jmb39x-q,0'
      - 'jmb39x-q,1'
      - 'jmb39x-q,2'
      - 'jmb39x-q,3'
```

A single bay can also be written as a plain value, `type: 'jmb39x-q,0'`. The comma belongs to
the device type and is not a separator.

> NOTE: as with RAID controllers, if you use docker you **must** pass the device file through
> to the container with `--device=/dev/sdb`, and add `--cap-add SYS_RAWIO`.

On many of these enclosures smartctl prints `Read Device Statistics page 0x00 failed` and
exits with code 4 on every run. That is a warning about one optional log page, not a failure:
the identity and SMART attributes in the same response are complete, and the collector uses
them. See [Exit Codes](#exit-codes) below.

> If you monitored one of these disks on a Scrutiny release older than the fix for
> [#663](https://github.com/Staros-Labs/scrutiny/issues/663), it was registered without a model,
> serial or WWN. Once the collector can read its identity the disk registers under a new
> device id, and the old entry remains behind showing no data. Delete the stale entry; its
> history is empty and cannot be merged usefully.

### Drives Reported As Failed With Zero SMART Values (Hitachi/Toshiba)

Some Hitachi and Toshiba drives, most often behind a USB bridge or a SAS/SATA controller,
answer an auto-detected smartctl query with no model, no serial, `SMART support is: Unavailable`
and no attributes. Scrutiny then shows the disk as failed with empty metrics, because that is
what smartctl reported. The drive itself is usually fine: the wrong device type was used.

Diagnose by comparing the two calls on the host that runs the collector:

```bash
# auto-detected: reports no model and no SMART support
smartctl -a --json /dev/sdX | jq '.model_name, .smart_support'

# with an explicit type: returns the real identity and attributes
smartctl -a --json -d sat /dev/sdX | jq '.model_name, .smart_support'
```

If the second call works, pin the type in the collector config:

```yaml
# /opt/scrutiny/config/collector.yaml
devices:
  - device: /dev/sdX
    type: 'sat'
```

`sat` is the usual answer for these drives. Other values worth trying are `sat,auto`,
`sat,12`, `scsi`, and `usbjmicron` / `usbsunplus` for specific USB bridges; the full list is in
`man smartctl` under `-d TYPE`. Whatever you configure is passed through verbatim on every
smartctl call for that device.

> NOTE: `scsi` and `ata` used to be ignored when configured, because the collector could not
> tell a configured type from a scanned one. As of the fix for
> [#664](https://github.com/Staros-Labs/scrutiny/issues/664) they are honored. If you have either
> of them in your `collector.yaml` from an older release, where it was a no-op, it now takes
> effect; remove the entry if you actually want auto-detection.

### NVMe Drives

As mentioned in the [README.md](../README.md), NVMe devices require both `--cap-add SYS_RAWIO` and `--cap-add SYS_ADMIN`
to allow smartctl permission to query your NVMe device SMART data.

When attaching NVMe devices using `--device=/dev/nvme..`, make sure to provide the device controller (`/dev/nvme0`)
instead of the block device (`/dev/nvme0n1`).

> The character device /dev/nvme0 is the NVME device controller, and block devices like /dev/nvme0n1 are the NVME storage namespaces: the devices you use for actual storage, which will behave essentially as disks.
>
> In enterprise-grade hardware, there might be support for several namespaces, thin provisioning within namespaces and other features. For now, you could think namespaces as sort of meta-partitions with extra features for enterprise use.

#### Using `device_cgroup_rules` for NVMe

`device_cgroup_rules` helps when disk paths are not stable, for example in a hot-swap bay,
because a rule can use a wildcard minor number instead of naming each device. It is not a
replacement for `devices`.

Read this first: `device_cgroup_rules` grants permission only. It does not create the
device node inside the container, which `devices` does. Pair the rules with a `/dev:/dev`
mount, or keep a `devices` entry for each disk. Rules on their own give a container with
no `/dev/nvme*` at all, and then `smartctl --scan` finds nothing.

A rule such as `b 259:* rwm` grants the NVMe namespace block devices (`/dev/nvme0n1`).
Those cover the performance collector, which runs fio against a namespace, but they do not
cover SMART. The collector reads NVMe SMART data from the controller character device
(`/dev/nvme0`), which is a different device class, so a block rule never matches it. The
NVMe driver takes its character major number from `alloc_chrdev_region()`, so the kernel
assigns that number at module load. Do not hardcode it from memory: the value depends on
module load order, and it differs between kernels and between boots.

Mounting `/dev` does not grant the permission. The node becomes visible, but the device
cgroup is enforced when a process opens the node, so the open of `/dev/nvme0` fails with
`EPERM`, smartctl never reaches its admin passthrough command, and the drive is registered
with no SMART values. Capabilities are a separate requirement: `SYS_RAWIO` and `SYS_ADMIN`
are also needed, and granting them does not substitute for the character rule.

Two options work. The first is recommended.

1. Add a `devices` entry for each NVMe controller. Docker reads the real major and minor
   numbers of the node and writes the matching `c <major>:<minor> rwm` rule for you, so
   there is no number to maintain.

   ```yaml
   devices:
     - /dev/nvme0:/dev/nvme0
   ```

   A `/dev:/dev` bind mount then hides the node that Docker created. That is harmless,
   because the host node carries the same major and minor numbers, and the cgroup rule is
   the part that was missing.

2. Keep the `/dev:/dev` mount for the nodes, read the major number on the host, and write
   the character rule yourself.

   ```bash
   ls -l /dev/nvme0
   # crw------- 1 root root 240, 0 Jan  1 00:00 /dev/nvme0
   ```

   ```yaml
   device_cgroup_rules:
     - "c 240:* rwm"
   ```

   The `240` above is this host's value, not a constant. Read it again after a kernel
   upgrade, and on every host you deploy to.

Before you change the configuration, read the collector log with `docker logs <container>`.
The collector reports the `smartctl` exit code when it cannot open a device, which tells
you whether access is the actual cause.

### eMMC chips

`smartctl` does not support eMMC, so the collector asks the chip itself. Pass the whole chip
to the container, not a partition, and add `SYS_RAWIO`:

```yaml
cap_add:
  - SYS_RAWIO
devices:
  - /dev/mmcblk0
```

Scrutiny shows the three health values the eMMC standard defines:

| Attribute ID | Meaning | Warning | Failed |
| --- | --- | --- | --- |
| `life_time_a`, `life_time_b` | Estimated life used, in steps of 10%, for the two memory types a chip can have | `10` (90-100% used) | `11` (past the estimated life) |
| `pre_eol_info` | State of the reserved blocks that replace worn blocks | `2` (80% used) | `3` (90% used) |

Use these IDs and values with the `eMMC` protocol in attribute overrides. `GET /api/summary`
returns the same values in `smart.emmc_health`; see [External Dashboards](./EXTERNAL_DASHBOARDS.md).

- eMMC chips do not report temperature, power-on hours or power cycles, and Scrutiny does not
  calculate a replacement risk for them.
- SD cards and older eMMC chips (before eMMC 5.0) do not report health, so they are not listed.
- The performance collector does not benchmark eMMC chips, because its test writes add wear.
- The `ignore`, `label`, `exclude` and `allow_listed_devices` settings in `collector.yaml` work as
  they do for other drives. A `type` or `commands` setting has no effect.

Update the Scrutiny server before the collectors. An older server lists the chip without its
health values, and marks it as passed.

If the chip is not listed, compare the host and the container:

```bash
cat /sys/block/mmcblk0/device/life_time       # on the host; 0x00 0x00 means not reported
docker exec scrutiny ls -l /dev/mmcblk0       # must exist in the container
```

### ATA

### USB Devices

The following guidance covers common device passthrough cases.

External HDDs support two modes of operation usb-storage (old, slower, stable) and uas (new, faster, sometimes unstable)
. On some external HDDs, uas mode does not properly pass through SMART information, or even causes hardware issues, so
it has been disabled by the kernel. No amount of smartctl parameters will fix this, as it is being rejected by the
kernel. This is especially true with Seagate HDDs. One solution is to force these devices into usb-storage mode, which
will incur some performance penalty, but may work well enough for you. More info:

- https://smartmontools.org/wiki/Supported_USB-Devices
- https://smartmontools.org/wiki/SAT-with-UAS-Linux
- https://forums.raspberrypi.com/viewtopic.php?t=245931

### Exit Codes

If you see an error message similar to `smartctl returned an error code (2) while processing /dev/sda`, this means that
`smartctl` (not Scrutiny) exited with an error code. Scrutiny will attempt to print a helpful error message to help you
debug, but you can look at the table (and associated links) below to debug `smartctl`.

> smartctl Return Values
> The return values of smartctl are defined by a bitmask. If all is well with the disk, the return value (exit status) of
> smartctl is 0 (all bits turned off). If a problem occurs, or an error, potential error, or fault is detected, then
> a non-zero status is returned. In this case, the eight different bits in the return value have the following meanings 
> for ATA disks; some of these values may also be returned for SCSI disks.
> 
> source: http://www.linuxguide.it/command_line/linux-manpage/do.php?file=smartctl#sect7


| Exit Code (Isolated) | Binary | Problem Message |
| --- | --- | --- |
| 1 | Bit 0 | Command line did not parse. |
| 2 | Bit 1 | Device open failed, or device did not return an IDENTIFY DEVICE structure. |
| 4 | Bit 2 | Some SMART command to the disk failed, or there was a checksum error in a SMART data structure (see В´-bВ´ option above). |
| 8 | Bit 3 | SMART status check returned “DISK FAILING". |
| 16 | Bit 4 | We found prefail Attributes <= threshold. |
| 32 | Bit 5 | SMART status check returned “DISK OK” but we found that some (usage or prefail) Attributes have been <= threshold at some time in the past. |
| 64 | Bit 6 | The device error log contains records of errors. |
| 128 | Bit 7 | The device self-test log contains records of errors. |

#### Standby/Sleeping Disks

Disks in Standby/Sleep can also cause `smartctl` to exit abnormally, usually with `exit code: 2`. 

Standby/sleeping disks can produce the same behavior; inspect the `smartctl` exit code and wake the disk before retrying.

### Volume Mount All Devices (`/dev`) - Privileged

> WARNING: This is an insecure/dangerous workaround. Running Scrutiny (or any Docker image) with `--privileged` is equivalent to running it with root access. 

If you have exhausted all other mechanisms to get your disks working with `smartctl` running within a container, you can try running the docker image with the following additional flags:

- `--privileged` (instead of `--cap-add`) - this gives the docker container full access to your system. Scrutiny does not require this permission, however it can be helpful for `smartctl`
- `-v /dev:/dev:ro` (instead of `--device`) - this mounts the `/dev` folder (containing all your device files) into the container, allowing `smartctl` to see your disks, exactly as if it were running on your host directly. 

With this workaround your `docker run` command would look similar to the following:

```bash
docker run -it --rm -p 8080:8080 -p 8086:8086 \
  -v `pwd`/scrutiny:/opt/scrutiny/config \
  -v `pwd`/influxdb2:/opt/scrutiny/influxdb \
  -v /run/udev:/run/udev:ro \
  --privileged \
  -v /dev:/dev \
  --name scrutiny \
  ghcr.io/Staros-Labs/scrutiny:latest-omnibus
```

## Scrutiny detects Failure but SMART Passed?

There's 2 different mechanisms that Scrutiny uses to detect failures.

The first is simple SMART failures. If SMART thinks an attribute is in a failed state, Scrutiny will display it as failed as well.

The second is using BackBlaze failure data: [https://backblaze.com/blog-smart-stats-2014-8.html](https://backblaze.com/blog-smart-stats-2014-8.html) 
If Scrutiny detects that an attribute corresponds with a high rate of failure using BackBlaze's data, it will also mark that attribute (and disk) as failed (even though SMART may think the device is still healthy).

This can cause some confusion when comparing Scrutiny's dashboard against other SMART analysis tools. 
If you hover over the "failed" label beside an attribute, Scrutiny will tell you if the failure was due to SMART or Scrutiny/BackBlaze data. 

### Device failed but Smart & Scrutiny passed

Device SMART results are the source of truth for Scrutiny, however we don't just take into account the current SMART results, but also historical analysis of a disk.
This means that if a device is marked as failed at any point in its history, it will continue to be stored in the database as failed until the device is removed (or status is reset -- see below).

In some cases, this historical failure may have been due to attribute analysis/thresholds that have since been relaxed:

- NVME - Numb Error Log Entries (v0.4.7)
- ATA - Power Cycle Count (v0.4.7)
- ATA - Read Error Rate (v0.4.13)
- ATA - Seek Error Rate (v0.4.13)

If you'd like to reset the status of a disk (to healthy) and allow the next run of the collector to determine the actual status, you can run the following command:

```bash
# connect to scrutiny docker container
docker exec -it scrutiny bash

# install sqlite CLI tools (inside container)
apt update && apt install -y sqlite3

# connect to the scrutiny database
sqlite3 /opt/scrutiny/config/scrutiny.db

# reset/update the devices table, unset the failure status. 
UPDATE devices SET device_status = null;

# exit sqlite CLI
.exit
```

### Seagate Drives Failing

Some Seagate (Ironwolf and other) drives are often marked as failed by Scrutiny.

#### Seek Error Rate & Read Error Rate (#255)
> The `Seek Error Rate` & `Read Error Rate` attribute raw values are typically very high, and the 
> normalised values (Current / Worst / Threshold) are usually quite low. Despite this, the numbers in most cases are perfectly OK
> 
> The anxiety arises because we intuitively expect that the normalised values should reflect a "health" score, with 
> 100 being the ideal value. Similarly, we would expect that the raw values should reflect an error count, in 
> which case a value of 0 would be most desirable. However, Seagate calculates and applies these attribute values 
> in a counterintuitive way.
> 
> http://www.users.on.net/~fzabkar/HDD/Seagate_SER_RRER_HEC.html

Some analysis has been done which shows that Seagate drives break the common SMART conventions, which also causes Scrutiny's
comparison against BackBlaze data to detect these drives as failed. 

**So what's the Solution?**

After taking a look at the BackBlaze data for the relevant Attributes (`Seek Error Rate` & `Read Error Rate`), I've decided
to disable Scrutiny analysis for them. Both are non-critical, and have low-correlation with failure.

> Please note: SMART failures for these attributes will still cause the drive to be marked as failed. Only BackBlaze analysis has been disabled

If this is effecting your drives, you'll need to do the following:

1. Upgrade to v0.4.13+
2. Reset your drive status using the SQLite script
   in [#device-failed-but-smart--scrutiny-passed](https://github.com/Staros-Labs/scrutiny/blob/master/docs/TROUBLESHOOTING_DEVICE_COLLECTOR.md#device-failed-but-smart--scrutiny-passed)
3. Wait for (or manually start) the collector.

If you'd like to learn more about how the Seagate Ironwolf SMART attributes work under the hood, and how they differ
from
other drives, please read the following:

- http://www.users.on.net/~fzabkar/HDD/Seagate_SER_RRER_HEC.html
- https://www.truenas.com/community/threads/seagate-ironwolf-smart-test-raw_read_error_rate-seek_error_rate.68634/

#### Seagate Raw Values are incorrect (#522)
Basically Seagate drives are known to use a custom data format for a number of their SMART attributes. This causes issues with Scrutiny's threshold analysis. 

- The workaround is to customize the smartctl command that Scrutiny uses for your drive by [creating a collector.yaml file](../example.collector.yaml) and "fixing" each attribute
- The **real "fix"** is to make sure your Seagate drive is correctly supported by smartmontools. See this [PR](https://github.com/smartmontools/smartmontools/pull/247)

Sorry for the bad news, but this is a known issue and there's just not much we can do on the Scrutiny side. 


## Hub & Spoke model, with multiple Hosts.

![multiple-host-ids image](multiple-host-ids.png)

When deploying Scrutiny in a hub & spoke model, it can be difficult to determine exactly which node a set of devices are
associated with.
Thankfully the collector has a special `--host-id` flag (or `COLLECTOR_HOST_ID` env variable) that can be used to
associate devices with a friendly host name.

The host-id is passed from the collector to the web-api when SMART device data is uploaded. There's 3 ways you can set
the host-id:

- using the collector config
  file: [master/example.collector.yaml#L19-L22](https://github.com/Staros-Labs/scrutiny/blob/master/example.collector.yaml#L19-L22)
- using the `--host-id` collector CLI
  argument: [master/collector/cmd/collector-metrics/collector-metrics.go#L180-L185](https://github.com/Staros-Labs/scrutiny/blob/master/collector/cmd/collector-metrics/collector-metrics.go#L180-L185)
- using the `COLLECTOR_HOST_ID` environmental variable.

See the [Hub/Spoke installation guide](./INSTALL_HUB_SPOKE.md) for more information.

### Moving a monitored device to another collector host

`host_id` is mutable device metadata. When a collector registers a device again, Scrutiny updates its stored host ID while preserving the device identity and SMART history. Keep the device's model, serial number, and WWN available so the generated `device_id` remains stable.

To move devices without deleting history:

1. Set the new value with `host.id` in the collector config, `--host-id`, or `COLLECTOR_HOST_ID`.
2. Stop the old collector before starting the new one for the same devices.
3. Run one collection from the new host.
4. Confirm the device appears under the new host ID in the SMART dashboard.

An empty host ID clears the stored assignment, which now takes an explicitly empty value: an unconfigured collector derives one from the machine instead of sending nothing. If two collectors report the same device, the most recent registration wins. Devices with no model, serial number, or WWN use a device-name and host-ID fallback identity, so host migration cannot preserve their history reliably.

## Collector DEBUG mode

You can use environmental variables to enable debug logging and/or log files for the collector:

```bash
DEBUG=true
COLLECTOR_LOG_FILE=/tmp/collector.log
```

Or if you're not using docker, you can pass CLI arguments to the collector during startup:

```bash
scrutiny-collector-metrics run --debug --log-file /tmp/collector.log
```

## Collector trigger on startup

When the `omnibus` docker image starts up, it will automatically trigger the collector, which will populate the Scrutiny
Webui with your disks.
This is not the case when running the collector docker image in **hub/spoke** mode, as the collector and webui are
running in different containers (and potentially different host machines), so
the web container may not be ready for incoming connections. By default the container will only run the collector at the
time specified in the cron schedule.

You can force the collector to run on startup using the following env variables:

- `-e COLLECTOR_RUN_STARTUP=true` - forces the collector to run on startup (cron will be started after the collector
  completes)
- `-e COLLECTOR_RUN_STARTUP_SLEEP=10` - if `COLLECTOR_RUN_STARTUP` is enabled, you can use this env variable to
  configure the delay before the collector is run (default: `1` second). Used to ensure the web container has started
  successfully.  

When startup collection is disabled, the container logs that it skipped the run and names
the variable responsible, so `docker logs <container>` tells you whether a restart
collected anything. This matters after a configuration change: with startup collection
off, nothing is collected until the next cron tick, and until then the dashboard still
shows the previous run's data.

## Manual collection with a configured schedule

The SMART collector stays running when `cron.schedule` is set in its YAML file or
`COLLECTOR_CRON_SCHEDULE` is set in its environment. To collect once and exit,
pass an explicit empty schedule:

```sh
docker exec scrutiny /opt/scrutiny/bin/scrutiny-collector-metrics run --cron-schedule=""
```

Replace `scrutiny` with your container name. For a standalone binary, use the same
`run --cron-schedule=""` arguments. This override also skips the scheduler's startup
delay. API, authentication, and device settings remain in effect.

The dashboard's **Run collectors** action, the omnibus manager, and Docker SMART
cron and startup jobs pass this override. Removing the environment variable alone
does not disable a schedule in the YAML file. Standalone scheduled runs without
this override retain their configured schedule.

### Overlapping runs in the Docker images

In the all-in-one image, scheduled runs, startup runs, and the dashboard's **Run
collectors** action never run the same collector twice at once. The later run waits
up to 5 minutes for the earlier one. If the earlier run is still active after that,
the later run is skipped: cron and startup runs log `flock: timeout while waiting to
get lock`, and the dashboard action logs that the collector was skipped. Different
collectors can still run at the same time. Cron runs in the single-collector images
follow the same rule. A collector you start yourself with `docker exec` does not wait.

### Optional collectors in the dashboard

The dashboard's **Run collectors** action runs SMART by default. It runs ZFS and
MDADM only when their cron schedule is nonempty or their startup flag is true.
Surrounding quotes and whitespace do not enable an empty schedule.
These are the same enablement conditions used by the all-in-one image:

- ZFS: `COLLECTOR_ZFS_CRON_SCHEDULE` or `COLLECTOR_ZFS_RUN_STARTUP`
- MDADM: `COLLECTOR_MDADM_CRON_SCHEDULE` or `COLLECTOR_MDADM_RUN_STARTUP`

A false startup flag prevents startup collection. It does not disable manual
collection when a cron schedule is set. Installed binaries alone do not enable
optional collectors. Disabled collectors log a skip message. Errors from enabled
collectors remain failures, including missing access to `/dev/zfs` for ZFS.

The `COLLECTOR_*_ENABLED` variables, such as `COLLECTOR_ZFS_ENABLED`, apply only
to the [standalone collector omnibus](INSTALL_COLLECTOR_OMNIBUS.md) manager. The
all-in-one image, the Docker collector images, and the **Run collectors** action
ignore them. To disable an optional collector in the all-in-one image, leave its
cron schedule empty and its startup flag unset or false.
