package handler

import (
	"net/http"
	"strings"

	"github.com/analogj/scrutiny/webapp/backend/pkg/database"
	"github.com/analogj/scrutiny/webapp/backend/pkg/models"
	"github.com/gin-gonic/gin"
	"github.com/samber/lo"
	"github.com/sirupsen/logrus"
)

// RegisterZFSPools registers ZFS pools detected by the collector.
// This function is called every time the ZFS collector runs.
func RegisterZFSPools(c *gin.Context) {
	deviceRepo := c.MustGet("DEVICE_REPOSITORY").(database.DeviceRepo)
	logger := c.MustGet("LOGGER").(*logrus.Entry)

	var poolWrapper models.ZFSPoolWrapper
	err := c.BindJSON(&poolWrapper)
	if err != nil {
		logger.Errorln("Cannot parse ZFS pools", err)
		c.JSON(http.StatusInternalServerError, gin.H{"success": false})
		return
	}

	// Filter any pool with empty GUID (they are invalid)
	detectedPools := lo.Filter[models.ZFSPool](poolWrapper.Data, func(pool models.ZFSPool, _ int) bool {
		return len(pool.GUID) > 0
	})

	if poolWrapper.Complete {
		hostID := strings.TrimSpace(poolWrapper.HostID)
		if hostID == "" {
			c.JSON(http.StatusBadRequest, gin.H{"success": false, "error": "complete ZFS inventory requires host_id"})
			return
		}
		for i := range detectedPools {
			if detectedPools[i].HostID != "" && strings.TrimSpace(detectedPools[i].HostID) != hostID {
				c.JSON(http.StatusBadRequest, gin.H{"success": false, "error": "pool host_id does not match inventory host_id"})
				return
			}
			detectedPools[i].HostID = hostID
		}
		notifyChanges := make([]func(), 0, len(detectedPools))
		for i := range detectedPools {
			if previous, known := previousZFSState(c, deviceRepo, logger, detectedPools[i].GUID); known {
				detectedPools[i].KeepUnread(previous)
				notifyChanges = append(notifyChanges, func() {
					maybeNotifyZFS(c, deviceRepo, logger, previous, &detectedPools[i], true)
				})
			}
		}
		if err := deviceRepo.RegisterZFSPoolInventory(c, hostID, detectedPools); err != nil {
			logger.Errorln("An error occurred while recording ZFS pool inventory", err)
			c.JSON(http.StatusInternalServerError, gin.H{"success": false})
			return
		}
		for _, notifyChange := range notifyChanges {
			notifyChange()
		}
		c.JSON(http.StatusOK, models.ZFSPoolWrapper{
			Success:  true,
			HostID:   hostID,
			Complete: true,
			Data:     detectedPools,
		})
		return
	}

	errs := []error{}
	for i := range detectedPools {
		pool := detectedPools[i]
		previous, previousKnown := previousZFSState(c, deviceRepo, logger, pool.GUID)
		pool.KeepUnread(previous)
		// Insert pools into DB (and update specified columns if pool is already registered)
		if err := deviceRepo.RegisterZFSPool(c, pool); err != nil {
			errs = append(errs, err)
			continue
		}
		if previousKnown {
			maybeNotifyZFS(c, deviceRepo, logger, previous, &pool, true)
		}
	}

	if len(errs) > 0 {
		logger.Errorln("An error occurred while registering ZFS pools", errs)
		c.JSON(http.StatusInternalServerError, gin.H{
			"success": false,
		})
		return
	}

	c.JSON(http.StatusOK, models.ZFSPoolWrapper{
		Success: true,
		Data:    detectedPools,
	})
}
