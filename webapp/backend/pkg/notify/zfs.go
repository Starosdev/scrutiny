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

// ZFS failure types, ordered from most to least severe. A notification that
// carries more than one reason reports the most severe one as its FailureType.
const NotifyFailureTypeZFSPoolDegraded = "ZFSPoolDegraded"
const NotifyFailureTypeZFSDeviceErrors = "ZFSDeviceErrors"
const NotifyFailureTypeZFSScrubErrors = "ZFSScrubErrors"
const NotifyFailureTypeZFSUsageHigh = "ZFSUsageHigh"

const zfsErrorNote = "ZFS keeps device error counters until they are cleared, and scrub results until the next scrub. " +
	"With Repeat Notifications on, this alert repeats until you select Acknowledge errors on the pool's page in Scrutiny. New errors still notify. " +
	"Clearing the counters on the host with 'zpool clear <pool>' also stops the device error alert, but erases the error history."

// ZFSFailureTypes reports which pool problems in current warrant a
// notification, given the state recorded at the previous upload. previous is
// nil on the first upload of a pool. With repeat set, a problem that is still
// present notifies again; otherwise only a new problem notifies: a pool whose
// status changed away from ONLINE, an error total that grew, or a scrub that
// finished with errors since the last upload. usageThreshold is a percent
// compared with the pool's capacity_percent; 0 disables the usage check.
// Device and scrub errors the user acknowledged do not repeat; the acknowledgment
// is read from previous, the stored row.
func ZFSFailureTypes(previous *models.ZFSPool, current *models.ZFSPool, repeat bool, usageThreshold int) []string {
	var types []string
	if !current.IsHealthy() && (repeat || previous == nil || previous.Status != current.Status) {
		types = append(types, NotifyFailureTypeZFSPoolDegraded)
	}
	baseline := zfsErrorBaseline(previous, current, repeat)
	if current.DeviceErrorsSince(baseline) {
		types = append(types, NotifyFailureTypeZFSDeviceErrors)
	}
	if current.ScrubErrorsSince(baseline) {
		types = append(types, NotifyFailureTypeZFSScrubErrors)
	}
	var previousUsage float64
	if previous != nil {
		previousUsage = previous.CapacityPercent
	}
	if usageCrossed(previousUsage, current.CapacityPercent, previous == nil, repeat, usageThreshold) {
		types = append(types, NotifyFailureTypeZFSUsageHigh)
	}
	return types
}

// zfsErrorBaseline is the state error totals are compared with: what the user acknowledged when
// notifications repeat, or the previous upload when they do not.
func zfsErrorBaseline(previous *models.ZFSPool, current *models.ZFSPool, repeat bool) *models.ZFSErrorState {
	if previous == nil {
		return nil
	}
	if !repeat {
		return previous.ErrorState(previous.UpdatedAt)
	}
	acknowledged, _ := current.AcknowledgedAfter(previous.AcknowledgedErrors)
	return acknowledged
}

func zfsDisplayName(pool *models.ZFSPool) string {
	switch {
	case pool.Label != "":
		return pool.Label
	case pool.Name != "":
		return pool.Name
	default:
		return pool.GUID
	}
}

// NewZFSNotify builds a notification for pool carrying every failure type in
// failureTypes, which must be non-empty and ordered by severity.
func NewZFSNotify(logger logrus.FieldLogger, appconfig config.Interface, pool *models.ZFSPool, failureTypes []string) Notify {
	name := zfsDisplayName(pool)
	date := time.Now().Format(time.RFC3339)
	errorTotals := fmt.Sprintf("read=%d write=%d checksum=%d", pool.TotalReadErrors, pool.TotalWriteErrors, pool.TotalChecksumErrors)

	rows := [][2]string{
		{notifyRowFailureType, strings.Join(failureTypes, ", ")},
		{"Pool", name},
		{"Pool GUID", pool.GUID},
		{"Host Id", pool.HostID},
		{"Status", string(pool.Status)},
		{"Health", pool.Health},
		{"Usage", fmt.Sprintf("%.1f%%", pool.CapacityPercent)},
		{"Error Totals", errorTotals},
		{"Scrub State", string(pool.ScrubState)},
		{"Scrub Errors", fmt.Sprintf("%d", pool.ScrubErrorsCount)},
	}
	messageParts := []string{
		fmt.Sprintf("Scrutiny ZFS pool problem notification for pool: %s", name),
		fmt.Sprintf("Failure Type: %s", strings.Join(failureTypes, ", ")),
		fmt.Sprintf("Pool GUID: %s", pool.GUID),
		fmt.Sprintf(fmtHostId, pool.HostID),
		fmt.Sprintf("Status: %s", pool.Status),
		fmt.Sprintf("Health: %s", pool.Health),
		fmt.Sprintf("Usage: %.1f%%", pool.CapacityPercent),
		fmt.Sprintf("Error Totals: %s", errorTotals),
		fmt.Sprintf("Scrub State: %s", pool.ScrubState),
		fmt.Sprintf("Scrub Errors: %d", pool.ScrubErrorsCount),
	}
	if slices.Contains(failureTypes, NotifyFailureTypeZFSDeviceErrors) || slices.Contains(failureTypes, NotifyFailureTypeZFSScrubErrors) {
		rows = append(rows, [2]string{"Note", zfsErrorNote})
		messageParts = append(messageParts, "", zfsErrorNote)
	}
	rows = append(rows, [2]string{"Date", date})
	messageParts = append(messageParts, "", fmt.Sprintf(fmtDate, date))

	payload := Payload{
		HostId:       pool.HostID,
		DeviceType:   "ZFS",
		DeviceName:   name,
		DeviceSerial: pool.GUID,
		DeviceLabel:  pool.Label,
		Test:         false,
		Date:         date,
		FailureType:  failureTypes[0],
		Subject:      fmt.Sprintf("Scrutiny ZFS pool problem (%s) detected on pool: %s", failureTypes[0], name),
		Message:      strings.Join(messageParts, "\n"),
	}
	payload.HTMLMessage = formatNotificationHTML(
		payload.Subject,
		"Scrutiny ZFS pool notification",
		"ZFS POOL PROBLEM",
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
