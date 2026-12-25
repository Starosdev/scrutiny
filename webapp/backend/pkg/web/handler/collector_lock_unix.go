//go:build !windows

package handler

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"syscall"
	"time"

	"github.com/sirupsen/logrus"
)

// lockCollector takes the lock that the all-in-one image's cron jobs and startup scripts hold
// through flock(1) while they run the same collector, waiting until ctx is done. The returned
// function releases it.
func lockCollector(ctx context.Context, logger *logrus.Entry, binaryName string) (func(), error) {
	file, err := os.OpenFile(filepath.Join(collectorLockDir, binaryName+".lock"), os.O_CREATE|os.O_RDWR, 0o600)
	if err != nil {
		// Only the image schedules collectors with this lock, and there the directory is writable.
		logger.Debugf("Running collector %s without a lock: %v", binaryName, err)
		return func() {}, nil
	}

	waiting := false
	for {
		err = syscall.Flock(int(file.Fd()), syscall.LOCK_EX|syscall.LOCK_NB)
		if err == nil {
			// Closing the only descriptor releases the lock. Go opens files close-on-exec, so the
			// collector does not inherit it.
			return func() { _ = file.Close() }, nil
		}
		if !errors.Is(err, syscall.EWOULDBLOCK) && !errors.Is(err, syscall.EINTR) {
			_ = file.Close()
			return nil, err
		}
		if !waiting {
			waiting = true
			logger.Infof("Collector %s is already running, waiting for it to finish", binaryName)
		}
		select {
		case <-ctx.Done():
			_ = file.Close()
			return nil, ctx.Err()
		case <-time.After(time.Second):
		}
	}
}
