package notify

import (
	"fmt"
	"sort"
	"strconv"

	"github.com/analogj/scrutiny/webapp/backend/pkg"
	"github.com/analogj/scrutiny/webapp/backend/pkg/models/measurements"
)

const (
	notificationAttributeFailed  = "failed"
	notificationAttributeWarning = "warning"
)

// NotificationAttribute is one SMART attribute that triggered a notification.
type NotificationAttribute struct {
	AttributeID  string `json:"attribute_id"`
	Name         string `json:"name"`
	Status       string `json:"status"` // failed or warning
	StatusReason string `json:"status_reason,omitempty"`
	Value        int64  `json:"value"`
	Threshold    int64  `json:"threshold,omitempty"` // manufacturer threshold, when there is one
}

// String formats the attribute as one line of a message.
func (a NotificationAttribute) String() string {
	line := a.AttributeID
	if a.Name != a.AttributeID {
		line += " " + a.Name
	}
	line += fmt.Sprintf(" = %d", a.Value)
	if a.Threshold != 0 {
		line += fmt.Sprintf(", threshold %d", a.Threshold)
	}
	if a.StatusReason == "" {
		return fmt.Sprintf("%s (%s)", line, a.Status)
	}
	return fmt.Sprintf("%s (%s: %s)", line, a.Status, a.StatusReason)
}

// notificationAttributes describes the given attributes, failures first and then by ID.
func notificationAttributes(smartAttrs *measurements.Smart, attributeIDs []string) []NotificationAttribute {
	attributes := make([]NotificationAttribute, 0, len(attributeIDs))
	for _, attrID := range attributeIDs {
		attribute := smartAttrs.Attributes[attrID]
		details := measurements.AttributeAlertDetails(attrID, attribute)
		status := notificationAttributeWarning
		if pkg.AttributeStatusHas(attribute.GetStatus(), pkg.AttributeStatusSet(pkg.AttributeStatusFailedSmart, pkg.AttributeStatusFailedScrutiny)) {
			status = notificationAttributeFailed
		}
		attributes = append(attributes, NotificationAttribute{
			AttributeID:  attrID,
			Name:         details.Name,
			Value:        details.Value,
			Threshold:    details.Threshold,
			Status:       status,
			StatusReason: details.StatusReason,
		})
	}
	sort.Slice(attributes, func(i, j int) bool {
		a, b := attributes[i], attributes[j]
		if a.Status != b.Status {
			return a.Status == notificationAttributeFailed
		}
		aID, aErr := strconv.Atoi(a.AttributeID)
		bID, bErr := strconv.Atoi(b.AttributeID)
		if aErr == nil && bErr == nil {
			return aID < bID
		}
		return a.AttributeID < b.AttributeID
	})
	return attributes
}
