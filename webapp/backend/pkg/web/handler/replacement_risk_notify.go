package handler

import (
	"github.com/analogj/scrutiny/webapp/backend/pkg/config"
	"github.com/analogj/scrutiny/webapp/backend/pkg/database"
	"github.com/analogj/scrutiny/webapp/backend/pkg/models"
	"github.com/analogj/scrutiny/webapp/backend/pkg/models/measurements"
	"github.com/analogj/scrutiny/webapp/backend/pkg/notify"
	"github.com/gin-gonic/gin"
	"github.com/sirupsen/logrus"
)

// updateReplacementRisk scores the freshly-saved SMART attributes, stores the score for the
// dashboard, and sends a notification when the settings ask for one. An upload without
// attributes keeps the stored score. eMMC has no risk weights, so it gets no score.
func updateReplacementRisk(
	c *gin.Context,
	logger logrus.FieldLogger,
	appConfig config.Interface,
	deviceRepo database.DeviceRepo,
	device *models.Device,
	latestAttrs map[string]measurements.SmartAttribute,
	settings *models.Settings,
) {
	if len(latestAttrs) == 0 || device.IsEmmc() {
		return
	}
	risk := assessReplacementRisk(c, logger, appConfig, deviceRepo, device, latestAttrs, models.TrendWindow30Days)
	if err := deviceRepo.UpdateDeviceReplacementRiskScore(c, device.DeviceID, risk.Score); err != nil {
		logger.Warnf("Failed to store replacement risk for device %s: %v", device.DeviceID, err)
	}
	if settings != nil && settings.Metrics.NotifyOnReplacementRisk {
		maybeNotifyReplacementRisk(c, logger, appConfig, deviceRepo, device, risk.Score, settings)
	}
}

// maybeNotifyReplacementRisk dispatches a notification if the score meets the configured
// category threshold.
func maybeNotifyReplacementRisk(
	c *gin.Context,
	logger logrus.FieldLogger,
	appConfig config.Interface,
	deviceRepo database.DeviceRepo,
	device *models.Device,
	score int,
	settings *models.Settings,
) {
	if device.Muted {
		return
	}

	notifyCategory := settings.Metrics.ReplacementRiskNotifyCategory
	if notifyCategory == "" {
		notifyCategory = "replace_soon"
	}

	category := models.ScoreToRiskCategory(score)
	if !notify.ReplacementRiskMeetsThreshold(category, notifyCategory) {
		return
	}

	riskNotify := notify.NewReplacementRisk(logger, appConfig, device, score, category)
	riskNotify.LoadDatabaseUrls(c, deviceRepo)

	if gateVal, exists := c.Get("NOTIFICATION_GATE"); exists {
		if gate, ok := gateVal.(*notify.NotificationGate); ok {
			gate.TrySend(&riskNotify, settings, false)
			return
		}
	}

	if sendErr := riskNotify.Send(); sendErr != nil {
		logger.Warnf("Failed to send replacement risk notification for device %s: %v", device.DeviceID, sendErr)
	}
}
