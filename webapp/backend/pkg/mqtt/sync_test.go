package mqtt

import (
	"context"
	"errors"
	"sync/atomic"
	"testing"
	"time"

	"github.com/analogj/scrutiny/webapp/backend/pkg/database"
	"github.com/analogj/scrutiny/webapp/backend/pkg/models"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"
)

type syncRepository struct {
	database.DeviceRepo
	calls       atomic.Int32
	entered     chan struct{}
	release     chan struct{}
	err         error
	pools       map[string]*models.ZFSPool
	filesystems []models.BtrfsFilesystem
	// detailsRead and detailsRelease pause a pool read after it has its value.
	detailsRead    chan struct{}
	detailsRelease chan struct{}
}

func (r *syncRepository) GetAllZFSPoolsSummary(context.Context) (map[string]*models.ZFSPool, error) {
	return r.pools, nil
}

func (r *syncRepository) GetZFSPoolDetails(_ context.Context, guid string) (models.ZFSPool, error) {
	pool, ok := r.pools[guid]
	if !ok {
		return models.ZFSPool{}, gorm.ErrRecordNotFound
	}
	stored := *pool
	if r.detailsRead != nil {
		r.detailsRead <- struct{}{}
		<-r.detailsRelease
	}
	return stored, nil
}

func (r *syncRepository) GetBtrfsFilesystemDetails(_ context.Context, uuid string) (models.BtrfsFilesystem, error) {
	for i := range r.filesystems {
		if r.filesystems[i].UUID == uuid {
			return r.filesystems[i], nil
		}
	}
	return models.BtrfsFilesystem{}, gorm.ErrRecordNotFound
}

func (r *syncRepository) GetAllBtrfsFilesystems(context.Context) ([]models.BtrfsFilesystem, error) {
	return r.filesystems, nil
}

func (r *syncRepository) GetSummary(context.Context) (map[string]*models.DeviceSummary, error) {
	r.calls.Add(1)
	if r.entered != nil {
		r.entered <- struct{}{}
	}
	if r.release != nil {
		<-r.release
	}
	return map[string]*models.DeviceSummary{}, r.err
}

func TestSyncRejectsInitialConnectionRetry(t *testing.T) {
	transport := &connectionClient{}
	pub := &Publisher{client: &Client{client: transport}, logger: testLogger()}
	repo := &syncRepository{}
	published, cleaned, err := pub.SyncAllDevices(repo, context.Background())
	require.ErrorIs(t, err, ErrNotConnected)
	require.Zero(t, published)
	require.Zero(t, cleaned)
	pub.PublishDiscovery(&models.Device{DeviceID: "test"})
	pub.RemoveDevice(&models.Device{DeviceID: "test", WWN: "wwn"})
	require.Zero(t, transport.publishes.Load())
	require.Zero(t, repo.calls.Load())
}

func TestReconnectSyncWaitsForManualSync(t *testing.T) {
	transport := &connectionClient{open: true}
	pub := &Publisher{client: &Client{client: transport}, logger: testLogger()}
	repo := &syncRepository{release: make(chan struct{}), entered: make(chan struct{}, 2)}
	results := make(chan error, 2)
	go func() {
		_, _, err := pub.SyncAllDevices(repo, context.Background())
		results <- err
	}()
	select {
	case <-repo.entered:
	case <-time.After(time.Second):
		t.Fatal("manual sync did not start")
	}
	go func() { results <- pub.LoadInitialData(repo, context.Background()) }()
	select {
	case <-repo.entered:
		t.Error("reconnect overlapped the manual sync")
	case <-time.After(100 * time.Millisecond):
	}
	close(repo.release)
	for range 2 {
		select {
		case err := <-results:
			require.NoError(t, err)
		case <-time.After(time.Second):
			t.Fatal("sync did not finish")
		}
	}
	require.EqualValues(t, 2, repo.calls.Load(), "reconnect must not be dropped")
}

func TestSyncReleasesLockAfterRepositoryError(t *testing.T) {
	pub := &Publisher{client: &Client{client: &connectionClient{open: true}}}
	repo := &syncRepository{err: errors.New("database unavailable")}
	_, _, err := pub.SyncAllDevices(repo, context.Background())
	require.ErrorIs(t, err, repo.err)
	repo.err = nil
	_, _, err = pub.SyncAllDevices(repo, context.Background())
	require.NoError(t, err)
	require.EqualValues(t, 2, repo.calls.Load())
}
