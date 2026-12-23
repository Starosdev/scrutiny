package config

import (
	"strings"
	"testing"

	"github.com/spf13/viper"
	"github.com/stretchr/testify/require"
)

func Test_MergeConfigMap(t *testing.T) {
	//setup
	testConfig := configuration{
		Viper: viper.New(),
	}
	testConfig.Set("user.dashboard_display", "hello")
	testConfig.SetDefault("user.layout", "hello")

	mergeSettings := map[string]interface{}{
		"user": map[string]interface{}{
			"dashboard_display": "dashboard_display",
			"layout":            "layout",
		},
	}
	//test
	err := testConfig.MergeConfigMap(mergeSettings)

	//verify
	require.NoError(t, err)

	// if using Set, the MergeConfigMap functionality will not override
	// if using SetDefault, the MergeConfigMap will override correctly
	require.Equal(t, "hello", testConfig.GetString("user.dashboard_display"))
	require.Equal(t, "layout", testConfig.GetString("user.layout"))

}

func TestWebZFSAllowPoolModificationsDefaultsToTrue(t *testing.T) {
	t.Setenv("SCRUTINY_WEB_ZFS_ALLOW_POOL_MODIFICATIONS", "")

	testConfig, err := Create()
	require.NoError(t, err)
	require.True(t, testConfig.GetBool(WebZFSAllowPoolModificationsKey))
}

func TestWebZFSAllowPoolModificationsSupportsEnvironmentOverride(t *testing.T) {
	t.Setenv("SCRUTINY_WEB_ZFS_ALLOW_POOL_MODIFICATIONS", "false")

	testConfig, err := Create()
	require.NoError(t, err)
	require.False(t, testConfig.GetBool(WebZFSAllowPoolModificationsKey))
}

func TestExampleMatchesDefaults(t *testing.T) {
	example := viper.New()
	example.SetConfigFile("../../../../example.scrutiny.yaml")
	require.NoError(t, example.ReadInConfig())
	defaults, err := Create()
	require.NoError(t, err)
	for _, key := range []string{
		"web.listen.port", "web.listen.host", "web.listen.basepath", "web.listen.max_body_bytes",
		"web.devices.auto_archive_stale_days", "web.reports.path", "web.secrets.dir", "web.auth.enabled",
		"web.database.location", "web.src.frontend.path", "web.zfs.allow_pool_modifications", "web.metrics.enabled",
		"web.influxdb.host", "web.influxdb.port", "web.influxdb.retention_policy", "web.influxdb.retention.daily",
		"web.influxdb.retention.weekly", "web.influxdb.retention.monthly", "log.file", "log.level",
	} {
		t.Setenv("SCRUTINY_"+strings.ToUpper(strings.ReplaceAll(key, ".", "_")), "")
		require.True(t, example.InConfig(key), key)
		require.True(t, defaults.IsSet(key), key)
		require.Equal(t, defaults.GetString(key), example.GetString(key), key)
	}
	t.Setenv("SCRUTINY_WEB_LISTEN_TRUSTED_PROXIES", "")
	require.True(t, example.InConfig("web.listen.trusted_proxies"))
	require.Equal(t, defaults.GetStringSlice("web.listen.trusted_proxies"), example.GetStringSlice("web.listen.trusted_proxies"))
}
