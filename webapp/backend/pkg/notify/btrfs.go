package notify

import (
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/analogj/scrutiny/webapp/backend/pkg/config"
	"github.com/analogj/scrutiny/webapp/backend/pkg/models"
	"github.com/sirupsen/logrus"
)

// Btrfs failure types, ordered from most to least severe. A notification that
// carries more than one reason reports the most severe one as its FailureType.
const NotifyFailureTypeBtrfsDegraded = "BtrfsDegraded"
const NotifyFailureTypeBtrfsDeviceErrors = "BtrfsDeviceErrors"
const NotifyFailureTypeBtrfsScrubErrors = "BtrfsScrubErrors"
const NotifyFailureTypeBtrfsUsageHigh = "BtrfsUsageHigh"

const btrfsErrorNote = "Btrfs keeps device error counters until they are reset, and scrub results until the next scrub. " +
	"With Repeat Notifications on, this alert repeats until you select Acknowledge errors on the filesystem's page in Scrutiny. New errors still notify. " +
	"Resetting the counters on the host with 'btrfs device stats -z <mount point>' also stops the device error alert, but erases the error history."

// BtrfsFailureTypes reports which Btrfs problems in current warrant a
// notification, given the state recorded at the previous upload. previous is
// nil on the first upload of a filesystem. With repeat set, a problem that is
// still present notifies again; otherwise only a new problem notifies: a
// filesystem that became degraded, a device error counter that grew, or a scrub
// that finished with errors since the last upload. usageThreshold is a percent;
// 0 disables the usage check. Device and scrub errors the user acknowledged do
// not repeat; the acknowledgment is read from previous, the stored row.
func BtrfsFailureTypes(previous *models.BtrfsFilesystem, current *models.BtrfsFilesystem, repeat bool, usageThreshold int) []string {
	var types []string
	if current.Status == models.BtrfsFilesystemStatusDegraded && (repeat || previous == nil || previous.Status != models.BtrfsFilesystemStatusDegraded) {
		types = append(types, NotifyFailureTypeBtrfsDegraded)
	}
	baseline := btrfsErrorBaseline(previous, current, repeat)
	if current.DeviceErrorsSince(baseline) {
		types = append(types, NotifyFailureTypeBtrfsDeviceErrors)
	}
	if current.ScrubErrorsSince(baseline) {
		types = append(types, NotifyFailureTypeBtrfsScrubErrors)
	}
	var previousUsage float64
	if previous != nil {
		previousUsage = BtrfsUsagePercent(previous)
	}
	if usageCrossed(previousUsage, BtrfsUsagePercent(current), previous == nil, repeat, usageThreshold) {
		types = append(types, NotifyFailureTypeBtrfsUsageHigh)
	}
	return types
}

// BtrfsUsagePercent mirrors the dashboard: statfs figures when the collector
// sent them, raw used over device size otherwise.
func BtrfsUsagePercent(filesystem *models.BtrfsFilesystem) float64 {
	used, total := filesystem.Used, filesystem.DeviceSize
	if filesystem.StatfsUsed+filesystem.StatfsAvailable > 0 {
		used, total = filesystem.StatfsUsed, filesystem.StatfsUsed+filesystem.StatfsAvailable
	}
	if total <= 0 {
		return 0
	}
	return float64(used) / float64(total) * 100
}

// usageCrossed reports whether usage warrants a notification: at or above a
// non-zero threshold, and either newly so, first seen, or repeating.
func usageCrossed(previousUsage, currentUsage float64, first, repeat bool, threshold int) bool {
	if threshold <= 0 || currentUsage < float64(threshold) {
		return false
	}
	return repeat || first || previousUsage < float64(threshold)
}

// btrfsErrorBaseline is the state error counters are compared with: what the user acknowledged when
// notifications repeat, or the previous upload when they do not.
func btrfsErrorBaseline(previous *models.BtrfsFilesystem, current *models.BtrfsFilesystem, repeat bool) *models.BtrfsErrorState {
	if previous == nil {
		return nil
	}
	if !repeat {
		return previous.ErrorState(previous.UpdatedAt)
	}
	acknowledged, _ := current.AcknowledgedAfter(previous.AcknowledgedErrors)
	return acknowledged
}

func btrfsDisplayName(filesystem *models.BtrfsFilesystem) string {
	switch {
	case filesystem.Label != "":
		return filesystem.Label
	case filesystem.MountPoint != "":
		return filesystem.MountPoint
	default:
		return filesystem.UUID
	}
}

func btrfsDeviceErrorLines(filesystem *models.BtrfsFilesystem) []string {
	var lines []string
	for _, device := range filesystem.Devices {
		if device.Missing {
			lines = append(lines, fmt.Sprintf("Device %d (%s): missing", device.DeviceID, device.Path))
		}
		if device.HasErrors() {
			lines = append(lines, fmt.Sprintf("Device %d (%s): write_io_errs=%d read_io_errs=%d flush_io_errs=%d corruption_errs=%d generation_errs=%d",
				device.DeviceID, device.Path, device.WriteIOErrors, device.ReadIOErrors, device.FlushIOErrors, device.CorruptionErrors, device.GenerationErrors))
		}
	}
	return lines
}

// NewBtrfsNotify builds a notification for filesystem carrying every failure
// type in failureTypes, which must be non-empty and ordered by severity.
func NewBtrfsNotify(logger logrus.FieldLogger, appconfig config.Interface, filesystem *models.BtrfsFilesystem, failureTypes []string) Notify {
	name := btrfsDisplayName(filesystem)
	date := time.Now().Format(time.RFC3339)
	scrubErrors := fmt.Sprintf("read=%d csum=%d verify=%d super=%d",
		filesystem.ScrubReadErrors, filesystem.ScrubCsumErrors, filesystem.ScrubVerifyErrors, filesystem.ScrubSuperErrors)

	usage := fmt.Sprintf("%.1f%%", BtrfsUsagePercent(filesystem))
	rows := [][2]string{
		{notifyRowFailureType, strings.Join(failureTypes, ", ")},
		{"Filesystem", name},
		{"Filesystem UUID", filesystem.UUID},
		{"Host Id", filesystem.HostID},
		{"Mount Point", filesystem.MountPoint},
		{"Status", string(filesystem.Status)},
		{"Missing Devices", fmt.Sprintf("%d", filesystem.DeviceMissing)},
		{"Usage", usage},
		{"Scrub State", string(filesystem.ScrubState)},
		{"Scrub Errors", scrubErrors},
	}
	messageParts := []string{
		fmt.Sprintf("Scrutiny Btrfs problem notification for filesystem: %s", name),
		fmt.Sprintf("Failure Type: %s", strings.Join(failureTypes, ", ")),
		fmt.Sprintf("Filesystem UUID: %s", filesystem.UUID),
		fmt.Sprintf(fmtHostId, filesystem.HostID),
		fmt.Sprintf("Mount Point: %s", filesystem.MountPoint),
		fmt.Sprintf("Status: %s", filesystem.Status),
		fmt.Sprintf("Missing Devices: %d", filesystem.DeviceMissing),
		fmt.Sprintf("Usage: %s", usage),
		fmt.Sprintf("Scrub State: %s", filesystem.ScrubState),
		fmt.Sprintf("Scrub Errors: %s", scrubErrors),
	}
	for _, line := range btrfsDeviceErrorLines(filesystem) {
		rows = append(rows, [2]string{"Device Errors", line})
		messageParts = append(messageParts, line)
	}
	if slices.Contains(failureTypes, NotifyFailureTypeBtrfsDeviceErrors) || slices.Contains(failureTypes, NotifyFailureTypeBtrfsScrubErrors) {
		rows = append(rows, [2]string{"Note", btrfsErrorNote})
		messageParts = append(messageParts, "", btrfsErrorNote)
	}
	rows = append(rows, [2]string{"Date", date})
	messageParts = append(messageParts, "", fmt.Sprintf(fmtDate, date))

	payload := Payload{
		HostId:       filesystem.HostID,
		DeviceType:   "Btrfs",
		DeviceName:   name,
		DeviceSerial: filesystem.UUID,
		DeviceLabel:  filesystem.Label,
		Test:         false,
		Date:         date,
		FailureType:  failureTypes[0],
		Subject:      fmt.Sprintf("Scrutiny Btrfs problem (%s) detected on filesystem: %s", failureTypes[0], name),
		Message:      strings.Join(messageParts, "\n"),
	}
	payload.HTMLMessage = formatNotificationHTML(
		payload.Subject,
		"Scrutiny Btrfs filesystem notification",
		"BTRFS PROBLEM",
		"#dc3545",
		rows,
		notifyFooterText,
	)

	return Notify{
		Logger:  logger,
		Config:  appconfig,
		Payload: payload,
	}
}
