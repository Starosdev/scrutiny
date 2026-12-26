package detect

import (
	"testing"

	"github.com/analogj/scrutiny/collector/pkg/config"
	"github.com/stretchr/testify/require"
)

func TestExcludedByConfig(t *testing.T) {
	detectWith := func(key string, value interface{}) *Detect {
		cfg, err := config.Create()
		require.NoError(t, err)
		if key != "" {
			cfg.Set(key, value)
		}
		return &Detect{Config: cfg}
	}
	require.False(t, detectWith("", nil).excludedByConfig("/dev/disk90"))

	d := detectWith("devices", []map[string]interface{}{{"device": "/dev/disk90", "ignore": true}, {"device": "/dev/disk91", "type": "nvme"}})
	require.True(t, d.excludedByConfig("/dev/disk90"))
	require.False(t, d.excludedByConfig("/dev/disk91"))

	d = detectWith("allow_listed_devices", []string{"/dev/disk92"})
	require.True(t, d.excludedByConfig("/dev/disk91"))
	require.False(t, d.excludedByConfig("/dev/disk92"))
}
