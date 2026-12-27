package mqtt

import (
	"strings"
	"testing"

	"github.com/analogj/scrutiny/webapp/backend/pkg"
	"github.com/stretchr/testify/require"
)

func TestEmmcHasOnlyStatusSensors(t *testing.T) {
	device := testDevice()
	device.DeviceProtocol = pkg.DeviceProtocolEmmc
	messages := BuildDiscoveryMessages(device, "homeassistant")
	require.Len(t, messages, 2)
	require.True(t, strings.HasSuffix(messages[0].Topic, "_status/config"))
	require.True(t, strings.HasSuffix(messages[1].Topic, "_problem/config"))
}
