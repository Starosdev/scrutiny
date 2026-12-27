//go:build !linux

package emmc

import (
	"errors"

	"github.com/analogj/scrutiny/webapp/backend/pkg/models/collector"
)

// ReadHealth is only available on Linux.
func ReadHealth(string) (collector.EmmcHealth, error) {
	return collector.EmmcHealth{}, errors.New("eMMC health can only be read on Linux")
}
