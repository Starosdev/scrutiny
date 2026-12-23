package handler

import (
	"github.com/analogj/scrutiny/webapp/backend/pkg/metrics"
	"github.com/gin-gonic/gin"
)

// removeDeviceMetrics removes a device's metrics from the collector in the request context, if
// there is one.
func removeDeviceMetrics(c *gin.Context, deviceID string) {
	collectorVal, exists := c.Get("METRICS_COLLECTOR")
	if !exists {
		return
	}
	collector, ok := collectorVal.(*metrics.Collector)
	if !ok || collector == nil {
		return
	}
	collector.RemoveDevice(deviceID)
}
