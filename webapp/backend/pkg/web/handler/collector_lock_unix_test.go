//go:build !windows

package handler

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"regexp"
	"syscall"
	"testing"
	"time"

	"github.com/analogj/scrutiny/collector/pkg/omnibus"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

// holdCollectorLock takes the SMART collector's lock the way a scheduled run does, and makes the
// handler see only that collector.
func holdCollectorLock(t *testing.T) (scheduled *os.File, ran chan struct{}) {
	t.Helper()
	gin.SetMode(gin.TestMode)
	origLook, origExec, origDir, origWait := collectorLookPath, collectorExec, collectorLockDir, collectorLockWait
	t.Cleanup(func() {
		collectorLookPath, collectorExec, collectorLockDir, collectorLockWait = origLook, origExec, origDir, origWait
	})
	name := omnibus.CollectorSpecs[0].BinaryName
	collectorLookPath = func(binary string) (string, error) {
		if binary == name {
			return "/bin/" + name, nil
		}
		return "", errors.New("missing")
	}
	ran = make(chan struct{}, 1)
	collectorExec = func(context.Context, string, []string) ([]byte, error) {
		ran <- struct{}{}
		return nil, nil
	}
	collectorLockDir = t.TempDir()

	scheduled, err := os.Create(filepath.Join(collectorLockDir, name+".lock"))
	require.NoError(t, err)
	t.Cleanup(func() { _ = scheduled.Close() })
	require.NoError(t, syscall.Flock(int(scheduled.Fd()), syscall.LOCK_EX))
	return scheduled, ran
}

func TestTriggerCollectors_WaitsForScheduledRun(t *testing.T) {
	scheduled, ran := holdCollectorLock(t)

	require.Equal(t, 202, triggerCollectorsRequest())
	require.Never(t, func() bool { return len(ran) > 0 }, 200*time.Millisecond, 10*time.Millisecond)
	require.True(t, collectorRunStatus(t))

	require.NoError(t, scheduled.Close())
	require.Eventually(t, func() bool { return !collectorRunning.Load() }, 5*time.Second, 5*time.Millisecond)
	require.Len(t, ran, 1)

	// The manual run must let go of the lock, or no scheduled run could follow it.
	next, err := os.Open(scheduled.Name())
	require.NoError(t, err)
	defer func() { _ = next.Close() }()
	require.NoError(t, syscall.Flock(int(next.Fd()), syscall.LOCK_EX|syscall.LOCK_NB))
}

func TestTriggerCollectors_SkipsWhenScheduledRunNeverEnds(t *testing.T) {
	_, ran := holdCollectorLock(t)
	collectorLockWait = 50 * time.Millisecond

	require.Equal(t, 202, triggerCollectorsRequest())
	require.Eventually(t, func() bool { return !collectorRunning.Load() }, 5*time.Second, 5*time.Millisecond)
	require.Empty(t, ran)
}

// The image's cron lines and startup scripts must use the lock file the handler uses.
func TestCollectorLockMatchesImageScripts(t *testing.T) {
	root := filepath.Join("..", "..", "..", "..", "..", "rootfs", "etc")
	for _, pattern := range []string{"cron.d/scrutiny*", "services.d/collector*-once/run"} {
		files, err := filepath.Glob(filepath.Join(root, pattern))
		require.NoError(t, err)
		require.Len(t, files, len(omnibus.CollectorSpecs))
		for _, spec := range omnibus.CollectorSpecs {
			want := regexp.MustCompile(`flock --verbose -w \d+ ` + collectorLockDir + "/" + spec.BinaryName +
				`\.lock /opt/scrutiny/bin/` + spec.BinaryName + ` run`)
			matches := 0
			for _, file := range files {
				content, err := os.ReadFile(file)
				require.NoError(t, err)
				if want.Match(content) {
					matches++
				}
			}
			require.Equal(t, 1, matches, "%s in %s", spec.BinaryName, pattern)
		}
	}
}
