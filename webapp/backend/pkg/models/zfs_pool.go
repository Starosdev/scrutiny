package models

import (
	"time"
)

// ZFSPoolStatus represents the health status of a ZFS pool
type ZFSPoolStatus string

const (
	ZFSPoolStatusOnline   ZFSPoolStatus = "ONLINE"
	ZFSPoolStatusDegraded ZFSPoolStatus = "DEGRADED"
	ZFSPoolStatusFaulted  ZFSPoolStatus = "FAULTED"
	ZFSPoolStatusOffline  ZFSPoolStatus = "OFFLINE"
	ZFSPoolStatusRemoved  ZFSPoolStatus = "REMOVED"
	ZFSPoolStatusUnavail  ZFSPoolStatus = "UNAVAIL"
)

// ZFSScrubState represents the state of a ZFS scrub operation
type ZFSScrubState string

const (
	ZFSScrubStateNone     ZFSScrubState = "none"
	ZFSScrubStateScanning ZFSScrubState = "scanning"
	ZFSScrubStateFinished ZFSScrubState = "finished"
	ZFSScrubStateCanceled ZFSScrubState = "canceled"
)

// ZFSPoolPresence describes whether the latest authoritative inventory saw a pool.
type ZFSPoolPresence string

const (
	ZFSPoolPresencePresent ZFSPoolPresence = "present"
	ZFSPoolPresenceMissing ZFSPoolPresence = "missing"
	ZFSPoolPresenceStale   ZFSPoolPresence = "stale"
	ZFSPoolPresenceUnknown ZFSPoolPresence = "unknown"
)

// ZFSPoolWrapper wraps the response for ZFS pool API calls
type ZFSPoolWrapper struct {
	Errors   []error   `json:"errors,omitempty"`
	HostID   string    `json:"host_id,omitempty"`
	Complete bool      `json:"complete,omitempty"`
	Data     []ZFSPool `json:"data"`
	Success  bool      `json:"success"`
}

// ZFSPool represents a ZFS storage pool.
//
// Size, Allocated, and Free are raw vdev capacity from zpool list and count
// parity. UsableUsed and UsableFree come from the pool's root dataset via
// zfs list and exclude parity; both are 0 for pools last reported by a collector
// that predates them.
type ZFSPool struct {
	CreatedAt       time.Time  `json:"created_at"`
	UpdatedAt       time.Time  `json:"updated_at"`
	LastSeenAt      time.Time  `json:"last_seen_at"`
	LastInventoryAt time.Time  `json:"last_inventory_at"`
	DeletedAt       *time.Time `json:"deleted_at,omitempty"`
	ScrubEndTime    *time.Time `json:"scrub_end_time,omitempty"`
	ScrubStartTime  *time.Time `json:"scrub_start_time,omitempty"`
	// AcknowledgedErrors is the state the user acknowledged. Repeat notifications cover only errors above it.
	AcknowledgedErrors   *ZFSErrorState  `json:"acknowledged_errors,omitempty" gorm:"type:text;serializer:json"`
	ScrubState           ZFSScrubState   `json:"scrub_state"`
	HostID               string          `json:"host_id"`
	Health               string          `json:"health"`
	Label                string          `json:"label,omitempty"`
	GUID                 string          `json:"guid" gorm:"primary_key"`
	Status               ZFSPoolStatus   `json:"status"`
	Name                 string          `json:"name"`
	Vdevs                []ZFSVdev       `json:"vdevs,omitempty" gorm:"foreignKey:PoolGUID;references:GUID"`
	Fragmentation        int             `json:"fragmentation"`
	ScrubErrorsCount     int64           `json:"scrub_errors_count"`
	CapacityPercent      float64         `json:"capacity_percent"`
	Free                 int64           `json:"free"`
	ScrubScannedBytes    int64           `json:"scrub_scanned_bytes"`
	ScrubIssuedBytes     int64           `json:"scrub_issued_bytes"`
	ScrubTotalBytes      int64           `json:"scrub_total_bytes"`
	Ashift               int             `json:"ashift"`
	ScrubPercentComplete float64         `json:"scrub_percent_complete"`
	TotalReadErrors      int64           `json:"total_read_errors"`
	TotalWriteErrors     int64           `json:"total_write_errors"`
	TotalChecksumErrors  int64           `json:"total_checksum_errors"`
	Allocated            int64           `json:"allocated"`
	Size                 int64           `json:"size"`
	UsableUsed           int64           `json:"usable_used"`
	UsableFree           int64           `json:"usable_free"`
	Muted                bool            `json:"muted"`
	Archived             bool            `json:"archived"`
	Presence             ZFSPoolPresence `json:"presence" gorm:"-"`
	// UnacknowledgedErrors is set only in the details response.
	UnacknowledgedErrors bool `json:"unacknowledged_errors,omitempty" gorm:"-"`
	// StatusUnread is set by the collector when it could not read the error totals and scrub fields.
	StatusUnread bool `json:"status_unread,omitempty" gorm:"-"`
}

// KeepUnread fills the values the collector could not read from previous, the stored pool. Storing
// them as zero would look like a reset and make the known errors notify as new.
func (p *ZFSPool) KeepUnread(previous *ZFSPool) {
	if previous == nil || !p.StatusUnread {
		return
	}
	p.TotalReadErrors = previous.TotalReadErrors
	p.TotalWriteErrors = previous.TotalWriteErrors
	p.TotalChecksumErrors = previous.TotalChecksumErrors
	p.ScrubState = previous.ScrubState
	p.ScrubStartTime = previous.ScrubStartTime
	p.ScrubEndTime = previous.ScrubEndTime
	p.ScrubScannedBytes = previous.ScrubScannedBytes
	p.ScrubIssuedBytes = previous.ScrubIssuedBytes
	p.ScrubTotalBytes = previous.ScrubTotalBytes
	p.ScrubErrorsCount = previous.ScrubErrorsCount
	p.ScrubPercentComplete = previous.ScrubPercentComplete
}

// ResolvePresence derives current presence from authoritative inventory timestamps.
func (p *ZFSPool) ResolvePresence(now time.Time, staleAfter time.Duration) ZFSPoolPresence {
	if p.LastInventoryAt.IsZero() || p.LastSeenAt.IsZero() {
		return ZFSPoolPresenceUnknown
	}
	if now.Sub(p.LastInventoryAt) > staleAfter {
		return ZFSPoolPresenceStale
	}
	if !p.LastSeenAt.Before(p.LastInventoryAt) {
		return ZFSPoolPresencePresent
	}
	return ZFSPoolPresenceMissing
}

// IsHealthy returns true if the pool status is ONLINE
func (p *ZFSPool) IsHealthy() bool {
	return p.Status == ZFSPoolStatusOnline
}

// IsDegraded returns true if the pool status is DEGRADED
func (p *ZFSPool) IsDegraded() bool {
	return p.Status == ZFSPoolStatusDegraded
}

// IsFaulted returns true if the pool status is FAULTED
func (p *ZFSPool) IsFaulted() bool {
	return p.Status == ZFSPoolStatusFaulted
}

// HasErrors returns true if the pool has any read, write, or checksum errors
func (p *ZFSPool) HasErrors() bool {
	return p.TotalReadErrors > 0 || p.TotalWriteErrors > 0 || p.TotalChecksumErrors > 0
}

// IsScrubbing returns true if a scrub is currently in progress
func (p *ZFSPool) IsScrubbing() bool {
	return p.ScrubState == ZFSScrubStateScanning
}
