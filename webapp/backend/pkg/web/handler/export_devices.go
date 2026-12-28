package handler

import (
	"errors"
	"fmt"
	"net/http"
	"slices"
	"time"

	"github.com/analogj/scrutiny/webapp/backend/pkg/database"
	"github.com/analogj/scrutiny/webapp/backend/pkg/models"
	"github.com/analogj/scrutiny/webapp/backend/pkg/models/measurements"
	"github.com/analogj/scrutiny/webapp/backend/pkg/validation"
	"github.com/analogj/scrutiny/webapp/backend/pkg/version"
	"github.com/gin-gonic/gin"
	"github.com/sirupsen/logrus"
	"gorm.io/gorm"
)

const (
	maxExportDevices = 50
	// The default write timeout of 30 seconds would cut off a large export on a slow server.
	exportWriteTimeout = 5 * time.Minute
)

// ExportDevices returns the details and stored history of the selected devices as one JSON file.
func ExportDevices(c *gin.Context) {
	logger := c.MustGet("LOGGER").(*logrus.Entry)
	deviceRepo := c.MustGet("DEVICE_REPOSITORY").(database.DeviceRepo)

	deviceIDs := c.QueryArray("device_id")
	if len(deviceIDs) == 0 || len(deviceIDs) > maxExportDevices {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "error": fmt.Sprintf("between 1 and %d device_id values are required", maxExportDevices)})
		return
	}
	slices.Sort(deviceIDs)
	deviceIDs = slices.Compact(deviceIDs)
	durationKey := c.DefaultQuery("duration_key", database.DURATION_KEY_FOREVER)
	now := time.Now().UTC()
	resolution := exportResolution(durationKey, now)
	if resolution == nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "error": "duration_key must be day, week, month, year or forever"})
		return
	}

	if err := http.NewResponseController(c.Writer).SetWriteDeadline(now.Add(exportWriteTimeout)); err != nil {
		logger.Debugln("Could not extend the write timeout for the export", err)
	}

	// Resolve every device first, so an unknown one fails before the slow history queries.
	histories := make([]models.DeviceExportHistory, 0, len(deviceIDs))
	for _, deviceID := range deviceIDs {
		if err := validation.ValidateDeviceIdentifier(deviceID); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"success": false, "error": fmt.Sprintf("invalid device identifier: %s", err.Error())})
			return
		}
		device, err := deviceRepo.GetDeviceDetails(c, deviceID)
		if errors.Is(err, gorm.ErrRecordNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"success": false, "error": "device not found: " + deviceID})
			return
		}
		if err != nil {
			logger.Errorln("An error occurred while retrieving device details for the export", err)
			c.JSON(http.StatusInternalServerError, gin.H{"success": false})
			return
		}
		histories = append(histories, models.DeviceExportHistory{Device: device})
	}

	temperatures, err := deviceRepo.GetSmartTemperatureHistoryForDevices(c, durationKey, deviceIDs)
	if err != nil {
		logger.Errorln("An error occurred while retrieving temperature history for the export", err)
		c.JSON(http.StatusInternalServerError, gin.H{"success": false})
		return
	}
	mergedOverrides := deviceRepo.GetMergedOverrides(c)
	for i := range histories {
		deviceID := histories[i].Device.DeviceID
		smartResults, err := deviceRepo.GetSmartAttributeHistory(c, deviceID, durationKey, 0, 0, nil)
		if err != nil {
			logger.Errorln("An error occurred while retrieving SMART history for the export", err)
			c.JSON(http.StatusInternalServerError, gin.H{"success": false})
			return
		}
		for j := range smartResults {
			smartResults[j].ApplyOverrides(mergedOverrides, deviceID)
		}
		histories[i].SmartResults = smartResults
		histories[i].TempHistory = temperatures[deviceID]
		if histories[i].TempHistory == nil {
			histories[i].TempHistory = []measurements.SmartTemperature{}
		}
		// The query sorts each stored series, but one device can have several.
		slices.SortStableFunc(histories[i].TempHistory, func(a, b measurements.SmartTemperature) int { return a.Date.Compare(b.Date) })
	}

	c.Header("Content-Disposition", fmt.Sprintf(`attachment; filename="scrutiny-export-%s.json"`, now.Format("2006-01-02")))
	c.JSON(http.StatusOK, gin.H{"success": true, "data": models.DeviceExport{
		ExportedAt:      now,
		ScrutinyVersion: version.VERSION,
		DurationKey:     durationKey,
		Resolution:      resolution,
		Devices:         histories,
	}})
}

// exportResolution lists the detail of each stored period, newest first, or nil for an unknown
// duration key. The periods match the ranges and buckets the history queries read.
func exportResolution(durationKey string, now time.Time) []models.ExportPeriod {
	if durationKey == database.DURATION_KEY_DAY {
		return []models.ExportPeriod{{From: now.AddDate(0, 0, -1), To: now, Smart: "daily", Temperature: "all"}}
	}
	var periods []models.ExportPeriod
	to := now
	for _, period := range []struct {
		key, smart, temperature string
		from                    time.Time
	}{
		{database.DURATION_KEY_WEEK, "daily", "hourly", now.AddDate(0, 0, -7)},
		{database.DURATION_KEY_MONTH, "weekly", "weekly", now.AddDate(0, -1, 0)},
		{database.DURATION_KEY_YEAR, "monthly", "monthly", now.AddDate(-1, 0, 0)},
		{database.DURATION_KEY_FOREVER, "yearly", "yearly", now.AddDate(-10, 0, 0)},
	} {
		periods = append(periods, models.ExportPeriod{From: period.from, To: to, Smart: period.smart, Temperature: period.temperature})
		if period.key == durationKey {
			return periods
		}
		to = period.from
	}
	return nil
}
