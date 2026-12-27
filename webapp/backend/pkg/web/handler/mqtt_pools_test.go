package handler

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/analogj/scrutiny/webapp/backend/pkg/config"
	mock_database "github.com/analogj/scrutiny/webapp/backend/pkg/database/mock"
	"github.com/analogj/scrutiny/webapp/backend/pkg/models"
	"github.com/analogj/scrutiny/webapp/backend/pkg/mqtt"
	"github.com/gin-gonic/gin"
	"github.com/sirupsen/logrus"
	"github.com/stretchr/testify/require"
	"go.uber.org/mock/gomock"
)

// The stored pool is read back only to publish it, so the read shows whether a handler publishes.
// The mock fails the test on a read it does not expect.
func TestPoolHandlersPublishToMqtt(t *testing.T) {
	gin.SetMode(gin.TestMode)
	const guid = "1234567890"
	const uuid = "11111111-2222-3333-4444-555555555555"

	tests := map[string]struct {
		handler gin.HandlerFunc
		expect  func(*mock_database.MockDeviceRepoMockRecorder)
		zfs     bool
		reads   int
	}{
		"zfs label": {handler: UpdateZFSPoolLabel, zfs: true, reads: 1, expect: func(r *mock_database.MockDeviceRepoMockRecorder) {
			r.UpdateZFSPoolLabel(gomock.Any(), guid, "tank").Return(nil)
		}},
		"zfs unarchive": {handler: UnarchiveZFSPool, zfs: true, reads: 1, expect: func(r *mock_database.MockDeviceRepoMockRecorder) {
			r.UpdateZFSPoolArchived(gomock.Any(), guid, false).Return(nil)
		}},
		"zfs archive": {handler: ArchiveZFSPool, zfs: true, expect: func(r *mock_database.MockDeviceRepoMockRecorder) {
			r.UpdateZFSPoolArchived(gomock.Any(), guid, true).Return(nil)
		}},
		"btrfs label": {handler: UpdateBtrfsFilesystemLabel, reads: 1, expect: func(r *mock_database.MockDeviceRepoMockRecorder) {
			r.UpdateBtrfsFilesystemLabel(gomock.Any(), uuid, "tank").Return(nil)
		}},
		"btrfs unarchive": {handler: UnarchiveBtrfsFilesystem, reads: 1, expect: func(r *mock_database.MockDeviceRepoMockRecorder) {
			r.UpdateBtrfsFilesystemArchived(gomock.Any(), uuid, false).Return(nil)
		}},
		"btrfs archive": {handler: ArchiveBtrfsFilesystem, expect: func(r *mock_database.MockDeviceRepoMockRecorder) {
			r.UpdateBtrfsFilesystemArchived(gomock.Any(), uuid, true).Return(nil)
		}},
	}
	for name, tt := range tests {
		for _, enabled := range []bool{true, false} {
			t.Run(name+map[bool]string{true: "", false: " with pools off"}[enabled], func(t *testing.T) {
				repo := mock_database.NewMockDeviceRepo(gomock.NewController(t))
				tt.expect(repo.EXPECT())
				if enabled && tt.zfs {
					repo.EXPECT().GetZFSPoolDetails(gomock.Any(), guid).Return(models.ZFSPool{GUID: guid}, nil).Times(tt.reads)
				} else if enabled {
					repo.EXPECT().GetBtrfsFilesystemDetails(gomock.Any(), uuid).Return(models.BtrfsFilesystem{UUID: uuid}, nil).Times(tt.reads)
				}

				cfg, err := config.Create()
				require.NoError(t, err)
				require.True(t, cfg.GetBool("web.mqtt.pools"), "on by default")
				cfg.Set("web.mqtt.pools", enabled)
				logger := logrus.NewEntry(logrus.New())
				w := httptest.NewRecorder()
				c, _ := gin.CreateTestContext(w)
				c.Request = httptest.NewRequest(http.MethodPost, "/", strings.NewReader(`{"label":"tank"}`))
				c.Params = gin.Params{{Key: "guid", Value: guid}, {Key: "uuid", Value: uuid}}
				c.Set("LOGGER", logger)
				c.Set("DEVICE_REPOSITORY", repo)
				c.Set("MQTT_PUBLISHER", mqtt.NewPublisher(cfg, logger))

				tt.handler(c)
				require.Equal(t, http.StatusOK, w.Code)
			})
		}
	}
}
