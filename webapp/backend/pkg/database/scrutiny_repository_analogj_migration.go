package database

import (
	"context"
	"fmt"
	"sort"
	"strings"
	"time"

	"github.com/analogj/scrutiny/webapp/backend/pkg/deviceid"
	"github.com/analogj/scrutiny/webapp/backend/pkg/models"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

const analogJScrutinyUUIDMigrationID = "m20260216155600"

var legacyScrutinyNamespace = uuid.MustParse("3ea22b35-682b-49fb-a655-abffed108e48")

// analogJHistoryTarget is the device that 0.9.x history keyed by one legacy scrutiny_uuid
// belongs to. Both tags are needed. A WWN alone does not identify a device: drives behind
// one controller can share one, and deviceHistoryPredicate admits the device_wwn branch
// only while a single device holds that WWN, so history rewritten with a WWN tag alone is
// unreadable for every holder once the WWN is shared.
type analogJHistoryTarget struct {
	DeviceID string
	WWN      string
}

// migrateM20260803000000 repairs databases imported from AnalogJ/scrutiny 0.9.x.
// That release replaced device_wwn InfluxDB tags with scrutiny_uuid tags and
// cleared serial-fallback WWNs. Staros retained device_wwn as its history key.
func (sr *scrutinyRepository) migrateM20260803000000(ctx context.Context, tx *gorm.DB) error {
	var legacyMigrationCount int64
	if err := tx.WithContext(ctx).Table("migrations").
		Where("id = ?", analogJScrutinyUUIDMigrationID).
		Count(&legacyMigrationCount).Error; err != nil {
		return fmt.Errorf("could not inspect migration lineage for AnalogJ compatibility: %w", err)
	}
	if legacyMigrationCount == 0 {
		return nil
	}

	mapping, err := sr.prepareAnalogJDeviceRepair(ctx, tx)
	if err != nil {
		return err
	}
	if err := sr.mergeAnalogJWWNDuplicates(ctx, tx, mapping); err != nil {
		return err
	}
	if len(mapping) == 0 {
		return nil
	}
	sr.logger.Infof("Repairing AnalogJ/scrutiny 0.9.x history for %d device identities", len(mapping))
	return sr.rewriteAnalogJInfluxHistory(ctx, mapping)
}

// legacyScrutinyUUID reproduces AnalogJ/scrutiny 0.9.x device identity exactly.
// Cross-fork migration needs this value because 0.9.x replaced device_wwn tags
// in InfluxDB with scrutiny_uuid tags before Staros migration runs.
func legacyScrutinyUUID(modelName, serialNumber, wwn string) string {
	return uuid.NewSHA1(legacyScrutinyNamespace, []byte(modelName+serialNumber+wwn)).String()
}

// prepareAnalogJDeviceRepair resolves cleared WWNs against the original inventory.
// A restored serial fallback must never become evidence for another deletion.
func (sr *scrutinyRepository) prepareAnalogJDeviceRepair(ctx context.Context, tx *gorm.DB) (map[string]analogJHistoryTarget, error) {
	var devices []models.Device
	if err := tx.WithContext(ctx).Unscoped().Order("created_at ASC, device_id ASC").Find(&devices).Error; err != nil {
		return nil, fmt.Errorf("could not load devices for AnalogJ migration repair: %w", err)
	}

	groups := make(map[string][]int)
	for i := range devices {
		serial := strings.ToLower(strings.TrimSpace(devices[i].SerialNumber))
		if serial != "" {
			groups[serial] = append(groups[serial], i)
		}
	}

	// Resolve every cleared row before writing. A target of i restores that row's
	// own fallback. Other targets identify the survivor of an approved pair.
	targets := make(map[int]int)
	refused := make(map[string]bool)
	for i := range devices {
		device := &devices[i]
		serial := strings.ToLower(strings.TrimSpace(device.SerialNumber))
		if strings.TrimSpace(device.WWN) != "" || serial == "" {
			continue
		}
		indexes := groups[serial]
		target, reason := analogJRepairTarget(devices, indexes, i)
		if reason != "" {
			legacyUUID := legacyScrutinyUUID(device.ModelName, device.SerialNumber, "")
			refused[legacyUUID] = true
			ids := make([]string, 0, len(indexes))
			for _, index := range indexes {
				ids = append(ids, devices[index].DeviceID)
			}
			sr.logger.Warnf("leaving AnalogJ device %s unrepaired among %v: %s. Its 0.9.x history stays under scrutiny_uuid %s",
				device.DeviceID, ids, reason, legacyUUID)
			continue
		}
		targets[i] = target
	}

	// Restore survivors before moving any metadata or self-tests to them.
	for i, target := range targets {
		if i == target {
			if err := restoreAnalogJFallback(ctx, tx, &devices[i]); err != nil {
				return nil, err
			}
		}
	}
	mapping := make(map[string]analogJHistoryTarget, len(devices))
	for i := range devices {
		device := &devices[i]
		legacyWWN := strings.TrimSpace(device.WWN)
		canonical := device
		if index, ok := targets[i]; ok && index != i {
			canonical = &devices[index]
			if err := mergeAnalogJDeviceRows(ctx, tx, device, canonical); err != nil {
				return nil, err
			}
		} else if legacyWWN == "" {
			continue
		}
		if strings.EqualFold(legacyWWN, strings.TrimSpace(device.SerialNumber)) {
			legacyWWN = ""
		}
		targetWWN := strings.ToLower(strings.TrimSpace(canonical.WWN))
		target := analogJHistoryTarget{DeviceID: canonical.DeviceID, WWN: targetWWN}
		// A serial fallback and a cleared WWN can produce the same legacy UUID.
		// Never let a second row reintroduce a refused rewrite and source delete.
		legacyUUID := legacyScrutinyUUID(device.ModelName, device.SerialNumber, legacyWWN)
		if !refused[legacyUUID] {
			if err := addAnalogJLegacyMapping(mapping, legacyUUID, target); err != nil {
				return nil, err
			}
		}
		if canonical == device && device.WWN != targetWWN {
			if err := tx.WithContext(ctx).Unscoped().Model(&models.Device{}).
				Where(queryDeviceID, device.DeviceID).
				Update("wwn", targetWWN).Error; err != nil {
				return nil, fmt.Errorf("could not normalize WWN for %s: %w", device.DeviceID, err)
			}
		}
	}

	return mapping, nil
}

func restoreAnalogJFallback(ctx context.Context, tx *gorm.DB, device *models.Device) error {
	wwn := strings.ToLower(strings.TrimSpace(device.SerialNumber))
	id := deviceid.GenerateWithFallback(device.ModelName, device.SerialNumber, wwn, device.DeviceName, device.HostId)
	if err := tx.WithContext(ctx).Unscoped().Model(&models.Device{}).
		Where(queryDeviceID, device.DeviceID).
		Updates(map[string]interface{}{"device_id": id, "wwn": wwn}).Error; err != nil {
		return fmt.Errorf("could not restore serial-fallback WWN for %s: %w", device.DeviceID, err)
	}
	if err := moveAnalogJSelfTests(ctx, tx, device.DeviceID, id); err != nil {
		return err
	}
	device.DeviceID, device.WWN = id, wwn
	return nil
}

// mergeAnalogJWWNDuplicates collapses the row pair AnalogJ/scrutiny 0.9.x created for a
// single drive. 0.9.x keyed devices by a UUID over model + serial + WWN and blanked the
// model name on the row that stopped updating, so one drive ends up as a row with a blank
// model name and a row carrying it, sharing a WWN and a serial (#1056). Both survive into
// Staros, where device_id is derived from the same three fields, so the drive appears
// twice with its history split.
//
// Only that exact shape is merged, because the row the merge drops is hard-deleted inside
// a migration and nothing restores it:
//
//   - A blank model name on exactly one of the two rows is the 0.9.x signature. Two rows
//     that each report a model name are two drives as far as anything here can tell, and
//     an enclosure that fabricates a WWN can fabricate a serial too.
//   - Rows sharing a WWN with different serials are the legitimate case where drives
//     behind one controller, or with a vendor-default WWN, share it (#851).
//   - Rows disagreeing on a non-empty host_id are two collectors reporting one drive, and
//     rows disagreeing on a non-zero capacity are two drives.
//
// device_id is derived from the lowercased, trimmed triple, so rows in one group always
// differ in model name and, when their device_id came from that triple, at most one can
// have it blank. That does not bound the group: a drive whose model string changed twice
// leaves three rows. Those are refused rather than merged, because nothing here says which
// of two model-bearing rows the blank one belongs to. Anything declined is left to the
// /api/device/{id}/merge_into endpoint.
func (sr *scrutinyRepository) mergeAnalogJWWNDuplicates(ctx context.Context, tx *gorm.DB, mapping map[string]analogJHistoryTarget) error {
	var devices []models.Device
	if err := tx.WithContext(ctx).Unscoped().Order("device_id ASC").Find(&devices).Error; err != nil {
		return fmt.Errorf("could not load devices for AnalogJ duplicate merge: %w", err)
	}

	groupKeys := make([]string, 0, len(devices))
	groups := make(map[string][]int, len(devices))
	unresolved := make(map[string]bool)
	for i := range devices {
		wwn := strings.ToLower(strings.TrimSpace(devices[i].WWN))
		serial := strings.ToLower(strings.TrimSpace(devices[i].SerialNumber))
		if wwn == "" {
			unresolved[serial] = true
			continue
		}
		if serial == "" {
			continue
		}
		key := wwn + "\x00" + serial
		if _, seen := groups[key]; !seen {
			groupKeys = append(groupKeys, key)
		}
		groups[key] = append(groups[key], i)
	}

	for _, key := range groupKeys {
		indexes := groups[key]
		// Do not narrow an ambiguous serial to a pair. On retry that pair
		// would look like a unique candidate for the remaining cleared row.
		if len(indexes) < 2 || unresolved[strings.ToLower(strings.TrimSpace(devices[indexes[0]].SerialNumber))] {
			continue
		}
		legacyIndex, canonicalIndex, reason := analogJDuplicatePair(devices, indexes)
		if reason != "" {
			sr.logger.Warnf(
				"leaving %d AnalogJ device rows for serial %s unmerged: %s",
				len(indexes),
				devices[indexes[0]].SerialNumber,
				reason,
			)
			continue
		}

		legacy := &devices[legacyIndex]
		canonical := &devices[canonicalIndex]
		sr.logger.Infof(
			"Merging duplicate AnalogJ device row %s into %s (serial %s)",
			legacy.DeviceID,
			canonical.DeviceID,
			canonical.SerialNumber,
		)
		if err := mergeAnalogJDeviceRows(ctx, tx, legacy, canonical); err != nil {
			return err
		}
		// The mapping was built before the merge, so entries naming the deleted row still
		// point at it. Repoint them, or its 0.9.x history is rewritten onto a device_id that
		// no longer exists and becomes unreadable.
		for legacyUUID, target := range mapping {
			if target.DeviceID == legacy.DeviceID {
				mapping[legacyUUID] = analogJHistoryTarget{
					DeviceID: canonical.DeviceID,
					WWN:      strings.ToLower(strings.TrimSpace(canonical.WWN)),
				}
			}
		}
	}

	return nil
}

// analogJDuplicatePair authorizes both deletion paths. Callers group by serial
// and, for populated WWNs, by WWN. A cleared WWN can match a collector's real
// WWN only through an exact, non-empty model match (#694).
func analogJDuplicatePair(devices []models.Device, indexes []int) (legacyIndex, canonicalIndex int, reason string) {
	if len(indexes) != 2 {
		return 0, 0, fmt.Sprintf("the group holds %d rows rather than one 0.9.x pair", len(indexes))
	}
	if reason := analogJUnmergeableReason(devices, indexes); reason != "" {
		return 0, 0, reason
	}
	left, right := indexes[0], indexes[1]
	if strings.TrimSpace(devices[left].WWN) != "" {
		left, right = right, left
	}
	leftModel := strings.TrimSpace(devices[left].ModelName)
	rightModel := strings.TrimSpace(devices[right].ModelName)
	rightWWN := strings.TrimSpace(devices[right].WWN)
	// A serial-derived WWN adds no independent evidence. Require matching
	// collector identity even when both models match.
	if rightWWN == "" || strings.EqualFold(rightWWN, strings.TrimSpace(devices[right].SerialNumber)) {
		if reason := analogJFallbackConflict(&devices[left], &devices[right]); reason != "" {
			return 0, 0, reason
		}
	}
	if strings.TrimSpace(devices[left].WWN) == "" && rightWWN != "" {
		if rightModel != "" && strings.EqualFold(leftModel, rightModel) {
			return left, right, ""
		}
		// A blank model identifies a duplicate only if restoring the serial
		// fallback would also give both rows the same WWN.
		if rightModel == "" || !strings.EqualFold(rightWWN, strings.TrimSpace(devices[left].SerialNumber)) {
			return 0, 0, "the collector identity does not match the cleared row"
		}
	}
	switch {
	case leftModel == "" && rightModel == "":
		return 0, 0, "neither row reports a model name"
	case leftModel == "":
		return left, right, ""
	case rightModel == "":
		return right, left, ""
	default:
		return 0, 0, "both rows report a model name"
	}
}

func analogJFallbackConflict(left, right *models.Device) string {
	host := strings.TrimSpace(left.HostId)
	path := strings.TrimSpace(left.DeviceName)
	if host == "" || host != strings.TrimSpace(right.HostId) ||
		path == "" || path != strings.TrimSpace(right.DeviceName) ||
		strings.TrimSpace(left.DeviceType) != strings.TrimSpace(right.DeviceType) {
		return "the rows lack a matching host, device name and device type"
	}
	if left.DeviceUUID != "" && right.DeviceUUID != "" && left.DeviceUUID != right.DeviceUUID {
		return "they report different filesystem UUIDs"
	}
	if left.DeviceSerialID != "" && right.DeviceSerialID != "" && left.DeviceSerialID != right.DeviceSerialID {
		return "they report different device serial IDs"
	}
	return ""
}

// Missing host or capacity is unknown. Conflicting known values veto any merge.
func analogJUnmergeableReason(devices []models.Device, indexes []int) string {
	hostID := ""
	var capacity int64
	for _, i := range indexes {
		if current := strings.TrimSpace(devices[i].HostId); current != "" {
			if hostID != "" && hostID != current {
				return "they report different host ids"
			}
			hostID = current
		}
		if current := devices[i].Capacity; current != 0 {
			if capacity != 0 && capacity != current {
				return "they report different capacities"
			}
			capacity = current
		}
	}
	return ""
}

func analogJRepairTarget(devices []models.Device, indexes []int, i int) (int, string) {
	if len(indexes) == 1 {
		return i, ""
	}
	// Distinct hosts can independently recover their own cleared fallbacks
	// even when a third, blank-model row cannot be assigned to either (#1056).
	model := strings.TrimSpace(devices[i].ModelName)
	host := strings.TrimSpace(devices[i].HostId)
	if len(indexes) > 2 && model != "" && host != "" {
		for _, j := range indexes {
			if i == j {
				continue
			}
			other := &devices[j]
			if strings.TrimSpace(other.WWN) != "" {
				return 0, "multiple possible identities"
			}
			if strings.TrimSpace(other.ModelName) == "" {
				continue
			}
			otherHost := strings.TrimSpace(other.HostId)
			if otherHost == "" || host == otherHost || strings.EqualFold(model, strings.TrimSpace(other.ModelName)) {
				return 0, "multiple possible identities"
			}
		}
		return i, ""
	}
	_, keep, reason := analogJDuplicatePair(devices, indexes)
	return keep, reason
}

func mergeAnalogJDeviceRows(ctx context.Context, tx *gorm.DB, legacy, canonical *models.Device) error {
	updates := map[string]interface{}{}
	if legacy.CreatedAt.Before(canonical.CreatedAt) {
		updates["created_at"] = legacy.CreatedAt
	}
	if legacy.DeletedAt == nil && canonical.DeletedAt != nil {
		updates["deleted_at"] = nil
	}
	if canonical.Label == "" && legacy.Label != "" {
		updates["label"] = legacy.Label
	}
	if legacy.Archived {
		updates["archived"] = true
	}
	if legacy.Muted {
		updates["muted"] = true
	}
	if !canonical.HasForcedFailure && legacy.HasForcedFailure {
		updates["has_forced_failure"] = true
	}
	if canonical.MissedPingTimeoutOverride == 0 && legacy.MissedPingTimeoutOverride != 0 {
		updates["missed_ping_timeout_override"] = legacy.MissedPingTimeoutOverride
	}
	if (canonical.SmartDisplayMode == "" || canonical.SmartDisplayMode == "scrutiny") &&
		legacy.SmartDisplayMode != "" && legacy.SmartDisplayMode != "scrutiny" {
		updates["smart_display_mode"] = legacy.SmartDisplayMode
	}

	if len(updates) > 0 {
		if err := tx.WithContext(ctx).Unscoped().Model(&models.Device{}).
			Where(queryDeviceID, canonical.DeviceID).
			Updates(updates).Error; err != nil {
			return fmt.Errorf("could not preserve metadata while merging AnalogJ device %s: %w", legacy.DeviceID, err)
		}
	}
	if err := moveAnalogJSelfTests(ctx, tx, legacy.DeviceID, canonical.DeviceID); err != nil {
		return err
	}
	if err := moveDeviceErrorLog(tx.WithContext(ctx), legacy.DeviceID, canonical.DeviceID); err != nil {
		return err
	}
	if err := tx.WithContext(ctx).Unscoped().Where(queryDeviceID, legacy.DeviceID).Delete(&models.Device{}).Error; err != nil {
		return fmt.Errorf("could not remove duplicate AnalogJ device %s: %w", legacy.DeviceID, err)
	}
	return nil
}

// m20260914000001 later re-keys device_identity from device_id. Move both
// whenever a fallback is restored or a pair is merged.
func moveAnalogJSelfTests(ctx context.Context, tx *gorm.DB, from, to string) error {
	if tx.Migrator().HasTable(&models.DeviceSelfTest{}) {
		if err := tx.WithContext(ctx).Model(&models.DeviceSelfTest{}).
			Where("device_id = ?", from).
			Updates(map[string]interface{}{"device_id": to, "device_identity": to}).Error; err != nil {
			return fmt.Errorf("could not move self-test history off AnalogJ device %s: %w", from, err)
		}
	}
	return nil
}

func addAnalogJLegacyMapping(mapping map[string]analogJHistoryTarget, legacyUUID string, target analogJHistoryTarget) error {
	if existing, ok := mapping[legacyUUID]; ok && existing != target {
		return fmt.Errorf(
			"legacy scrutiny_uuid %s maps to conflicting devices %q/%q and %q/%q",
			legacyUUID, existing.DeviceID, existing.WWN, target.DeviceID, target.WWN,
		)
	}
	mapping[legacyUUID] = target
	return nil
}

func (sr *scrutinyRepository) rewriteAnalogJInfluxHistory(ctx context.Context, mapping map[string]analogJHistoryTarget) error {
	if sr.appConfig == nil || sr.influxQueryApi == nil || sr.influxClient == nil {
		return fmt.Errorf("InfluxDB client unavailable for AnalogJ history migration")
	}

	baseBucket := sr.appConfig.GetString(cfgInfluxDBBucket)
	buckets := []string{baseBucket, baseBucket + "_weekly", baseBucket + "_monthly", baseBucket + "_yearly"}
	legacyUUIDs := make([]string, 0, len(mapping))
	for legacyUUID := range mapping {
		legacyUUIDs = append(legacyUUIDs, legacyUUID)
	}
	sort.Strings(legacyUUIDs)

	org := sr.appConfig.GetString(cfgInfluxDBOrg)
	deleteStart := time.Unix(0, 0).UTC()
	deleteStop := time.Now().UTC().Add(24 * time.Hour)
	for _, bucket := range buckets {
		bucketInfo, err := findBucketInOrg(ctx, sr.influxClient.BucketsAPI(), org, bucket)
		if err != nil {
			return fmt.Errorf("could not inspect retention for AnalogJ history in bucket %s: %w", bucket, err)
		}
		var retentionSeconds int64
		if len(bucketInfo.RetentionRules) > 0 {
			retentionSeconds = bucketInfo.RetentionRules[0].EverySeconds
		}
		for _, legacyUUID := range legacyUUIDs {
			target := mapping[legacyUUID]
			sr.logger.Debugf(
				"Rewriting AnalogJ history in bucket %s from scrutiny_uuid %s to device_id %s, device_wwn %s",
				bucket, legacyUUID, target.DeviceID, target.WWN,
			)
			query := analogJInfluxMigrationQuery(bucket, org, legacyUUID, target.DeviceID, target.WWN, retentionSeconds)
			result, err := sr.influxQueryApi.Query(ctx, query)
			if err != nil {
				return fmt.Errorf("could not rewrite AnalogJ history in bucket %s for %s: %w", bucket, legacyUUID, err)
			}
			for result.Next() {
			}
			resultErr := result.Err()
			if closeErr := result.Close(); resultErr == nil {
				resultErr = closeErr
			}
			if resultErr != nil {
				return fmt.Errorf("could not finish AnalogJ history rewrite in bucket %s for %s: %w", bucket, legacyUUID, resultErr)
			}

			if err := sr.influxClient.DeleteAPI().DeleteWithName(
				ctx,
				org,
				bucket,
				deleteStart,
				deleteStop,
				fmt.Sprintf("scrutiny_uuid=%q", legacyUUID),
			); err != nil {
				return fmt.Errorf("could not remove migrated AnalogJ history in bucket %s for %s: %w", bucket, legacyUUID, err)
			}
		}
	}
	return nil
}

func analogJInfluxMigrationQuery(bucket, org, legacyUUID, targetDeviceID, targetWWN string, retentionSeconds int64) string {
	// Expired shards can remain queryable even though their points can no longer
	// be written. Use the server's retention window, including custom durations.
	start := "0"
	if retentionSeconds > 0 {
		start = fmt.Sprintf("-%ds", retentionSeconds)
	}
	return fmt.Sprintf(`from(bucket: %q)
|> range(start: %s)
|> filter(fn: (r) => r["_measurement"] == "smart" or r["_measurement"] == "temp")
|> filter(fn: (r) => exists r["scrutiny_uuid"] and r["scrutiny_uuid"] == %q)
|> drop(columns: ["scrutiny_uuid"])
|> set(key: "device_id", value: %q)
|> set(key: "device_wwn", value: %q)
|> to(bucket: %q, org: %q)`, bucket, start, legacyUUID, targetDeviceID, targetWWN, bucket, org)
}
