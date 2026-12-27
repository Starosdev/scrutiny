package mqtt

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/analogj/scrutiny/webapp/backend/pkg/models"
	pahomqtt "github.com/eclipse/paho.mqtt.golang"
	"github.com/stretchr/testify/require"
)

// retainedClient keeps the last payload per topic, like a broker does for retained messages.
type retainedClient struct {
	connectionClient
	topics map[string]string
	err    error
}

type failedToken struct {
	completedToken
	err error
}

func (t failedToken) Error() error { return t.err }

func (c *retainedClient) Publish(topic string, _ byte, _ bool, payload interface{}) pahomqtt.Token {
	c.publishes.Add(1)
	if c.err != nil {
		return failedToken{err: c.err}
	}
	text, _ := payload.(string)
	if text == "" {
		delete(c.topics, topic)
	} else {
		c.topics[topic] = text
	}
	return completedToken{}
}

func poolPublisher(pools bool) (*Publisher, *retainedClient) {
	transport := &retainedClient{connectionClient: connectionClient{open: true}, topics: map[string]string{}}
	return &Publisher{
		client:      &Client{client: transport, logger: testLogger()},
		logger:      testLogger(),
		topicPrefix: "homeassistant",
		retain:      true,
		pools:       pools,
	}, transport
}

func publishZFS(pub *Publisher, pool *models.ZFSPool) {
	repo := &syncRepository{pools: map[string]*models.ZFSPool{pool.GUID: pool}}
	pub.PublishZFSPool(context.Background(), repo, pool.GUID)
}

func publishBtrfs(pub *Publisher, filesystem *models.BtrfsFilesystem) {
	repo := &syncRepository{filesystems: []models.BtrfsFilesystem{*filesystem}}
	pub.PublishBtrfsFilesystem(context.Background(), repo, filesystem.UUID)
}

func decode(t *testing.T, payload string) map[string]interface{} {
	t.Helper()
	require.NotEmpty(t, payload)
	decoded := map[string]interface{}{}
	require.NoError(t, json.Unmarshal([]byte(payload), &decoded))
	return decoded
}

func testZFSPool() *models.ZFSPool {
	scrubbed := time.Date(2026, 12, 20, 3, 0, 0, 0, time.UTC)
	return &models.ZFSPool{
		GUID: "1234567890", HostID: "nas", Name: "tank", Status: models.ZFSPoolStatusOnline,
		Size: 4000, Allocated: 3000, Free: 1000, UsableUsed: 500, UsableFree: 1500, ScrubEndTime: &scrubbed,
	}
}

func testBtrfsFilesystem() *models.BtrfsFilesystem {
	return &models.BtrfsFilesystem{
		UUID: "11111111-2222-3333-4444-555555555555", HostID: "nas", MountPoint: "/data",
		Status: models.BtrfsFilesystemStatusOnline, StatfsUsed: 250, StatfsAvailable: 750, DeviceSize: 9000, Used: 9000,
	}
}

func TestPublishZFSPool(t *testing.T) {
	pub, broker := poolPublisher(true)
	publishZFS(pub, testZFSPool())
	require.Len(t, broker.topics, 9, "8 entities and one state")

	config := decode(t, broker.topics["homeassistant/sensor/scrutiny/zfs_1234567890_status/config"])
	require.Equal(t, "scrutiny_zfs_1234567890_status", config["unique_id"])
	require.Equal(t, "scrutiny/pool/zfs_1234567890/state", config["state_topic"])
	device, ok := config["device"].(map[string]interface{})
	require.True(t, ok)
	require.Equal(t, "nas tank", device["name"])
	require.Equal(t, []interface{}{"scrutiny_zfs_1234567890"}, device["identifiers"])

	problem := decode(t, broker.topics["homeassistant/binary_sensor/scrutiny/zfs_1234567890_problem/config"])
	require.Equal(t, "Problem", problem["name"])

	require.JSONEq(t, `{"status":"ONLINE","problem":"OFF","used_percent":25,"free_bytes":1500,"size_bytes":2000,
		"errors":0,"scrub_errors":0,"last_scrub":"2026-12-20T03:00:00Z"}`, broker.topics["scrutiny/pool/zfs_1234567890/state"])
}

func TestPublishBtrfsFilesystem(t *testing.T) {
	pub, broker := poolPublisher(true)
	publishBtrfs(pub, testBtrfsFilesystem())
	require.Len(t, broker.topics, 10, "9 entities and one state")

	const id = "btrfs_11111111222233334444555555555555"
	config := decode(t, broker.topics["homeassistant/sensor/scrutiny/"+id+"_missing_devices/config"])
	device, ok := config["device"].(map[string]interface{})
	require.True(t, ok)
	require.Equal(t, "nas /data", device["name"])

	require.JSONEq(t, `{"status":"ONLINE","problem":"OFF","used_percent":25,"free_bytes":750,"size_bytes":1000,
		"errors":0,"scrub_errors":0,"last_scrub":null,"missing_devices":0}`, broker.topics["scrutiny/pool/"+id+"/state"])
}

func TestPoolCapacityFallsBackToRawFigures(t *testing.T) {
	pool := testZFSPool()
	pool.UsableUsed, pool.UsableFree = 0, 0
	state := zfsPoolDevice(pool).state
	require.InDelta(t, 75, state.UsedPercent, 0.01)
	require.EqualValues(t, 1000, state.FreeBytes)
	require.EqualValues(t, 4000, state.SizeBytes)

	filesystem := &models.BtrfsFilesystem{Used: 300, FreeEstimated: 600, DeviceSize: 900}
	state = btrfsFilesystemDevice(filesystem).state
	require.InDelta(t, 33.3, state.UsedPercent, 0.01)
	require.EqualValues(t, 600, state.FreeBytes)
	require.EqualValues(t, 900, state.SizeBytes)

	require.Zero(t, zfsPoolDevice(&models.ZFSPool{}).state.UsedPercent, "an unread size must not divide by zero")
}

func TestPoolProblem(t *testing.T) {
	zfs := map[string]func(*models.ZFSPool){
		"degraded":     func(p *models.ZFSPool) { p.Status = models.ZFSPoolStatusDegraded },
		"errors":       func(p *models.ZFSPool) { p.TotalChecksumErrors = 1 },
		"scrub errors": func(p *models.ZFSPool) { p.ScrubErrorsCount = 1 },
	}
	for name, change := range zfs {
		t.Run("zfs "+name, func(t *testing.T) {
			pool := testZFSPool()
			change(pool)
			require.Equal(t, "ON", zfsPoolDevice(pool).state.Problem)
		})
	}
	btrfs := map[string]func(*models.BtrfsFilesystem){
		"degraded":       func(f *models.BtrfsFilesystem) { f.Status = models.BtrfsFilesystemStatusDegraded },
		"missing device": func(f *models.BtrfsFilesystem) { f.DeviceMissing = 1 },
		"device errors": func(f *models.BtrfsFilesystem) {
			f.Devices = []models.BtrfsDevice{{}, {GenerationErrors: 2}}
		},
		"scrub errors": func(f *models.BtrfsFilesystem) { f.ScrubSuperErrors = 1 },
	}
	for name, change := range btrfs {
		t.Run("btrfs "+name, func(t *testing.T) {
			filesystem := testBtrfsFilesystem()
			change(filesystem)
			require.Equal(t, "ON", btrfsFilesystemDevice(filesystem).state.Problem)
		})
	}
}

func TestPoolNamePrefersLabel(t *testing.T) {
	pool := testZFSPool()
	pool.Label = "Media"
	require.Equal(t, "nas Media", zfsPoolDevice(pool).name)
	pool.HostID = ""
	require.Equal(t, "Media", zfsPoolDevice(pool).name)
}

func TestRemovePoolClearsEveryTopic(t *testing.T) {
	pub, broker := poolPublisher(true)
	publishZFS(pub, testZFSPool())
	publishBtrfs(pub, testBtrfsFilesystem())

	pub.RemoveZFSPool(testZFSPool().GUID)
	require.Len(t, broker.topics, 10, "only the filesystem is left")
	for topic := range broker.topics {
		require.NotContains(t, topic, "zfs_")
	}
	pub.RemoveBtrfsFilesystem(testBtrfsFilesystem().UUID)
	require.Empty(t, broker.topics)
}

func TestSyncPublishesActivePoolsAndRemovesArchived(t *testing.T) {
	pub, broker := poolPublisher(true)
	archivedPool := testZFSPool()
	archivedPool.GUID = "99"
	archivedFilesystem := testBtrfsFilesystem()
	archivedFilesystem.UUID = "99999999-2222-3333-4444-555555555555"
	publishZFS(pub, archivedPool)
	publishBtrfs(pub, archivedFilesystem)
	archivedPool.Archived, archivedFilesystem.Archived = true, true

	repo := &syncRepository{
		pools:       map[string]*models.ZFSPool{"1234567890": testZFSPool(), "99": archivedPool},
		filesystems: []models.BtrfsFilesystem{*testBtrfsFilesystem(), *archivedFilesystem},
	}
	_, _, err := pub.SyncAllDevices(repo, context.Background())
	require.NoError(t, err)
	require.Len(t, broker.topics, 19)
	for topic := range broker.topics {
		require.False(t, strings.Contains(topic, "zfs_99") || strings.Contains(topic, "btrfs_99"), topic)
	}

	pub.pools = false
	_, _, err = pub.SyncAllDevices(repo, context.Background())
	require.NoError(t, err)
	require.Empty(t, broker.topics, "turning pools off removes the ones published before")
}

func TestPoolPublishStopsAtFirstFailure(t *testing.T) {
	pub, broker := poolPublisher(true)
	broker.err = errors.New("broker stalled")
	publishZFS(pub, testZFSPool())
	require.EqualValues(t, 1, broker.publishes.Load())
	pub.RemoveZFSPool(testZFSPool().GUID)
	require.EqualValues(t, 2, broker.publishes.Load())

	broker.open = false
	publishZFS(pub, testZFSPool())
	require.EqualValues(t, 2, broker.publishes.Load())
}

func TestArchiveDuringUploadStaysRemoved(t *testing.T) {
	pub, broker := poolPublisher(true)
	pool := testZFSPool()
	repo := &syncRepository{
		pools:          map[string]*models.ZFSPool{pool.GUID: pool},
		detailsRead:    make(chan struct{}),
		detailsRelease: make(chan struct{}),
	}
	published, removed := make(chan struct{}), make(chan struct{})
	go func() {
		pub.PublishZFSPool(context.Background(), repo, pool.GUID)
		close(published)
	}()
	<-repo.detailsRead // the upload has read the pool as active

	go func() {
		pub.RemoveZFSPool(pool.GUID)
		close(removed)
	}()
	select {
	case <-removed:
		t.Error("the removal must wait for the publish that is under way")
	case <-time.After(100 * time.Millisecond):
	}
	close(repo.detailsRelease)
	for _, done := range []chan struct{}{published, removed} {
		select {
		case <-done:
		case <-time.After(time.Second):
			t.Fatal("publish and removal did not finish")
		}
	}
	require.Empty(t, broker.topics)
}
