package models

import "time"

// ZFSErrorState holds the error counters and scrub result a pool had at one moment.
type ZFSErrorState struct {
	At             time.Time  `json:"at"`
	ScrubEndTime   *time.Time `json:"scrub_end_time,omitempty"`
	ScrubErrors    int64      `json:"scrub_errors"`
	ReadErrors     int64      `json:"read_errors"`
	WriteErrors    int64      `json:"write_errors"`
	ChecksumErrors int64      `json:"checksum_errors"`
}

// BtrfsErrorState holds the error counters and scrub result a filesystem had at one moment.
type BtrfsErrorState struct {
	At                time.Time          `json:"at"`
	ScrubFinishedAt   *time.Time         `json:"scrub_finished_at,omitempty"`
	Devices           []BtrfsDeviceState `json:"devices"`
	ScrubReadErrors   int64              `json:"scrub_read_errors"`
	ScrubCsumErrors   int64              `json:"scrub_csum_errors"`
	ScrubVerifyErrors int64              `json:"scrub_verify_errors"`
	ScrubSuperErrors  int64              `json:"scrub_super_errors"`
}

// BtrfsDeviceState holds the error counters of one Btrfs device.
type BtrfsDeviceState struct {
	DeviceID         int   `json:"id"`
	ReadIOErrors     int64 `json:"read_io_errors"`
	WriteIOErrors    int64 `json:"write_io_errors"`
	FlushIOErrors    int64 `json:"flush_io_errors"`
	CorruptionErrors int64 `json:"corruption_errors"`
	GenerationErrors int64 `json:"generation_errors"`
}

// ErrorState returns the pool's error counters and scrub result as of at.
func (p *ZFSPool) ErrorState(at time.Time) *ZFSErrorState {
	return &ZFSErrorState{
		At:             at,
		ScrubEndTime:   p.ScrubEndTime,
		ScrubErrors:    p.ScrubErrorsCount,
		ReadErrors:     p.TotalReadErrors,
		WriteErrors:    p.TotalWriteErrors,
		ChecksumErrors: p.TotalChecksumErrors,
	}
}

// DeviceErrorsSince reports whether an error total is above base. A nil base counts from zero.
func (p *ZFSPool) DeviceErrorsSince(base *ZFSErrorState) bool {
	if base == nil {
		return p.HasErrors()
	}
	return p.TotalReadErrors > base.ReadErrors ||
		p.TotalWriteErrors > base.WriteErrors ||
		p.TotalChecksumErrors > base.ChecksumErrors
}

// ScrubErrorsSince reports whether the last finished scrub found errors that base does not cover.
func (p *ZFSPool) ScrubErrorsSince(base *ZFSErrorState) bool {
	if p.ScrubState != ZFSScrubStateFinished || p.ScrubErrorsCount <= 0 {
		return false
	}
	// The same error count can belong to a newer scrub; the end time tells them apart.
	return base == nil || p.ScrubErrorsCount > base.ScrubErrors || !sameTime(base.ScrubEndTime, p.ScrubEndTime)
}

// AcknowledgedAfter returns acknowledged with every counter that was reset on the host set to
// zero, so errors counted after the reset are new. A counter below its acknowledged value was reset.
func (p *ZFSPool) AcknowledgedAfter(acknowledged *ZFSErrorState) (state *ZFSErrorState, changed bool) {
	if acknowledged == nil {
		return nil, false
	}
	adjusted := *acknowledged
	changed = zeroIfReset(&adjusted.ReadErrors, p.TotalReadErrors) || changed
	changed = zeroIfReset(&adjusted.WriteErrors, p.TotalWriteErrors) || changed
	changed = zeroIfReset(&adjusted.ChecksumErrors, p.TotalChecksumErrors) || changed
	return &adjusted, changed
}

// ErrorState returns the filesystem's error counters and scrub result as of at.
func (f *BtrfsFilesystem) ErrorState(at time.Time) *BtrfsErrorState {
	state := &BtrfsErrorState{
		At:                at,
		ScrubFinishedAt:   f.ScrubFinishedAt,
		ScrubReadErrors:   f.ScrubReadErrors,
		ScrubCsumErrors:   f.ScrubCsumErrors,
		ScrubVerifyErrors: f.ScrubVerifyErrors,
		ScrubSuperErrors:  f.ScrubSuperErrors,
		Devices:           make([]BtrfsDeviceState, 0, len(f.Devices)),
	}
	for i := range f.Devices {
		device := &f.Devices[i]
		state.Devices = append(state.Devices, BtrfsDeviceState{
			DeviceID:         device.DeviceID,
			ReadIOErrors:     device.ReadIOErrors,
			WriteIOErrors:    device.WriteIOErrors,
			FlushIOErrors:    device.FlushIOErrors,
			CorruptionErrors: device.CorruptionErrors,
			GenerationErrors: device.GenerationErrors,
		})
	}
	return state
}

// DeviceErrorsSince reports whether a device error counter is above base. A nil base, and a device
// base does not list, count from zero.
func (f *BtrfsFilesystem) DeviceErrorsSince(base *BtrfsErrorState) bool {
	before := map[int]BtrfsDeviceState{}
	if base != nil {
		for _, device := range base.Devices {
			before[device.DeviceID] = device
		}
	}
	for i := range f.Devices {
		device := &f.Devices[i]
		last := before[device.DeviceID]
		if device.ReadIOErrors > last.ReadIOErrors ||
			device.WriteIOErrors > last.WriteIOErrors ||
			device.FlushIOErrors > last.FlushIOErrors ||
			device.CorruptionErrors > last.CorruptionErrors ||
			device.GenerationErrors > last.GenerationErrors {
			return true
		}
	}
	return false
}

// ScrubErrorsSince reports whether the last finished scrub found errors that base does not cover.
func (f *BtrfsFilesystem) ScrubErrorsSince(base *BtrfsErrorState) bool {
	if f.ScrubState != BtrfsScrubStateFinished || !f.HasErrors() {
		return false
	}
	// Same error counts can belong to a newer scrub; the finish time tells them apart.
	return base == nil ||
		f.ScrubReadErrors > base.ScrubReadErrors ||
		f.ScrubCsumErrors > base.ScrubCsumErrors ||
		f.ScrubVerifyErrors > base.ScrubVerifyErrors ||
		f.ScrubSuperErrors > base.ScrubSuperErrors ||
		!sameTime(base.ScrubFinishedAt, f.ScrubFinishedAt)
}

// AcknowledgedAfter returns acknowledged with every counter that was reset on the host set to
// zero, so errors counted after the reset are new. A counter below its acknowledged value was reset.
func (f *BtrfsFilesystem) AcknowledgedAfter(acknowledged *BtrfsErrorState) (state *BtrfsErrorState, changed bool) {
	if acknowledged == nil {
		return nil, false
	}
	adjusted := *acknowledged
	adjusted.Devices = append([]BtrfsDeviceState{}, acknowledged.Devices...)
	current := map[int]*BtrfsDevice{}
	for i := range f.Devices {
		current[f.Devices[i].DeviceID] = &f.Devices[i]
	}
	for i := range adjusted.Devices {
		last := &adjusted.Devices[i]
		// A device missing from this upload has not reported a reset.
		device, reported := current[last.DeviceID]
		if !reported {
			continue
		}
		changed = zeroIfReset(&last.ReadIOErrors, device.ReadIOErrors) || changed
		changed = zeroIfReset(&last.WriteIOErrors, device.WriteIOErrors) || changed
		changed = zeroIfReset(&last.FlushIOErrors, device.FlushIOErrors) || changed
		changed = zeroIfReset(&last.CorruptionErrors, device.CorruptionErrors) || changed
		changed = zeroIfReset(&last.GenerationErrors, device.GenerationErrors) || changed
	}
	return &adjusted, changed
}

func zeroIfReset(acknowledged *int64, current int64) bool {
	if current >= *acknowledged {
		return false
	}
	*acknowledged = 0
	return true
}

func sameTime(a, b *time.Time) bool {
	if a == nil || b == nil {
		return a == b
	}
	return a.Equal(*b)
}
