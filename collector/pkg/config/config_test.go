package config_test

import (
	"os"
	"path"
	"strings"
	"testing"

	"github.com/analogj/scrutiny/collector/pkg/config"
	"github.com/analogj/scrutiny/collector/pkg/models"
	"github.com/sirupsen/logrus"
	"github.com/spf13/viper"
	"github.com/stretchr/testify/require"
)

func testLogger() *logrus.Entry {
	return logrus.WithFields(logrus.Fields{"type": "test"})
}

func TestConfiguration_InvalidConfigPath(t *testing.T) {
	t.Parallel()

	//setup
	testConfig, _ := config.Create()

	//test
	err := testConfig.ReadConfig("does_not_exist.yaml", testLogger())

	//assert
	require.Error(t, err, "should return an error")
}

func TestConfiguration_GetScanOverrides_Simple(t *testing.T) {
	t.Parallel()

	//setup
	testConfig, _ := config.Create()

	//test
	err := testConfig.ReadConfig(path.Join("testdata", "simple_device.yaml"), testLogger())
	require.NoError(t, err, "should correctly load simple device config")
	scanOverrides := testConfig.GetDeviceOverrides()

	//assert
	require.Equal(t, []models.ScanOverride{{Device: "/dev/sda", DeviceType: []string{"sat"}, Ignore: false}}, scanOverrides)
}

// fixes #418, #663
func TestConfiguration_GetScanOverrides_DeviceTypeComma(t *testing.T) {
	t.Parallel()

	//setup
	testConfig, _ := config.Create()

	//test
	err := testConfig.ReadConfig(path.Join("testdata", "device_type_comma.yaml"), testLogger())
	require.NoError(t, err, "should correctly load simple device config")
	scanOverrides := testConfig.GetDeviceOverrides()

	//assert
	// a comma is part of the smartctl device type, so both the scalar and the list
	// form must yield exactly one type.
	require.Equal(t, []models.ScanOverride{
		{Device: "/dev/sda", DeviceType: []string{"sat,auto"}, Ignore: false},
		{Device: "/dev/sdb", DeviceType: []string{"sat,auto"}, Ignore: false},
	}, scanOverrides)
}

// fixes #663: QNAP TR-004 enclosures address each bay as `jmb39x-q,N`.
func TestConfiguration_GetScanOverrides_DeviceTypeJmb39x(t *testing.T) {
	t.Parallel()

	//setup
	testConfig, _ := config.Create()

	//test
	err := testConfig.ReadConfig(path.Join("testdata", "device_type_jmb39x.yaml"), testLogger())
	require.NoError(t, err, "should correctly load jmb39x device config")
	scanOverrides := testConfig.GetDeviceOverrides()

	//assert
	require.Equal(t, []models.ScanOverride{
		{Device: "/dev/sda", DeviceType: []string{"jmb39x-q,0"}, Ignore: false},
		{
			Device:     "/dev/sdb",
			DeviceType: []string{"jmb39x-q,0", "jmb39x-q,1", "jmb39x-q,2", "jmb39x-q,3"},
			Ignore:     false,
		},
	}, scanOverrides)
}

func TestConfiguration_GetScanOverrides_DeviceTypeWhitespace(t *testing.T) {
	t.Parallel()

	//setup
	testConfig, _ := config.Create()

	//test
	err := testConfig.ReadConfig(path.Join("testdata", "device_type_whitespace.yaml"), testLogger())
	require.NoError(t, err, "should correctly load whitespace device config")
	scanOverrides := testConfig.GetDeviceOverrides()

	//assert
	require.Equal(t, []models.ScanOverride{
		{Device: "/dev/sda", DeviceType: []string{"jmb39x-q,0"}, Ignore: false},
		{Device: "/dev/sdb", DeviceType: []string{"sat,auto", "megaraid,14"}, Ignore: false},
	}, scanOverrides)
}

func TestConfiguration_GetScanOverrides_DeviceTypeEmpty(t *testing.T) {
	t.Parallel()

	//setup
	testConfig, _ := config.Create()

	//test
	err := testConfig.ReadConfig(path.Join("testdata", "device_type_empty.yaml"), testLogger())
	require.NoError(t, err, "should correctly load empty device type config")
	scanOverrides := testConfig.GetDeviceOverrides()

	//assert
	// an explicit empty type must stay non-nil, otherwise buildOverrideDeviceGroup
	// would fall back to the scanned type instead of dropping the device.
	require.Len(t, scanOverrides, 1)
	require.NotNil(t, scanOverrides[0].DeviceType)
	require.Empty(t, scanOverrides[0].DeviceType)
}

func TestConfiguration_GetScanOverrides_Ignore(t *testing.T) {
	t.Parallel()

	//setup
	testConfig, _ := config.Create()

	//test
	err := testConfig.ReadConfig(path.Join("testdata", "ignore_device.yaml"), testLogger())
	require.NoError(t, err, "should correctly load ignore device config")
	scanOverrides := testConfig.GetDeviceOverrides()

	//assert
	require.Equal(t, []models.ScanOverride{{Device: "/dev/sda", DeviceType: nil, Ignore: true}}, scanOverrides)
}

func TestConfiguration_GetScanOverrides_Raid(t *testing.T) {
	t.Parallel()

	//setup
	testConfig, _ := config.Create()

	//test
	err := testConfig.ReadConfig(path.Join("testdata", "raid_device.yaml"), testLogger())
	require.NoError(t, err, "should correctly load ignore device config")
	scanOverrides := testConfig.GetDeviceOverrides()

	//assert
	require.Equal(t, []models.ScanOverride{
		{
			Device:     "/dev/bus/0",
			DeviceType: []string{"megaraid,14", "megaraid,15", "megaraid,18", "megaraid,19", "megaraid,20", "megaraid,21"},
			Ignore:     false,
		},
		{
			Device:     "/dev/twa0",
			DeviceType: []string{"3ware,0", "3ware,1", "3ware,2", "3ware,3", "3ware,4", "3ware,5"},
			Ignore:     false,
		}}, scanOverrides)
}

func TestConfiguration_InvalidCommands_MissingJson(t *testing.T) {
	t.Parallel()

	//setup
	testConfig, _ := config.Create()

	//test
	err := testConfig.ReadConfig(path.Join("testdata", "invalid_commands_missing_json.yaml"), testLogger())
	require.EqualError(t, err, `ConfigValidationError: "configuration key 'commands.metrics_scan_args' is missing '--json' flag"`, "should throw an error because json flag is missing")
}

func TestConfiguration_InvalidCommands_IncludesDevice(t *testing.T) {
	t.Parallel()

	//setup
	testConfig, _ := config.Create()

	//test
	err := testConfig.ReadConfig(path.Join("testdata", "invalid_commands_includes_device.yaml"), testLogger())
	require.EqualError(t, err, `ConfigValidationError: "configuration key 'commands.metrics_info_args' must not contain '--device' or '-d' flag, configuration key 'commands.metrics_smart_args' must not contain '--device' or '-d' flag"`, "should throw an error because device flags detected")
}

func TestConfiguration_OverrideCommands(t *testing.T) {
	t.Parallel()

	//setup
	testConfig, _ := config.Create()

	//test
	err := testConfig.ReadConfig(path.Join("testdata", "override_commands.yaml"), testLogger())
	require.NoError(t, err, "should not throw an error")
	require.Equal(t, "--xall --json -T permissive", testConfig.GetString("commands.metrics_smart_args"))
}

func TestConfiguration_OverrideDeviceCommands_MetricsInfoArgs(t *testing.T) {
	t.Parallel()

	//setup
	testConfig, _ := config.Create()

	//test
	err := testConfig.ReadConfig(path.Join("testdata", "override_device_commands.yaml"), testLogger())
	require.NoError(t, err, "should correctly override device command")

	//assert
	require.Equal(t, "--info --json -T permissive", testConfig.GetCommandMetricsInfoArgs("/dev/sda"))
	require.Equal(t, "--info --json", testConfig.GetCommandMetricsInfoArgs("/dev/sdb"))
	//require.Equal(t, []models.ScanOverride{{Device: "/dev/sda", DeviceType: nil, Commands: {MetricsInfoArgs: "--info --json -T "}}}, scanOverrides)
}

func TestConfiguration_GetAPITimeout_Default(t *testing.T) {
	t.Parallel()

	//setup
	testConfig, _ := config.Create()

	//test - should return default timeout of 60 seconds
	timeout := testConfig.GetAPITimeout()

	//assert
	require.Equal(t, 60, timeout, "default API timeout should be 60 seconds")
}

func TestConfiguration_GetAPITimeout_FromConfig(t *testing.T) {
	t.Parallel()

	//setup
	testConfig, _ := config.Create()
	testConfig.Set("api.timeout", 120)

	//test - should return configured timeout
	timeout := testConfig.GetAPITimeout()

	//assert
	require.Equal(t, 120, timeout, "API timeout should be configurable")
}

func TestConfiguration_DeviceAllowList(t *testing.T) {
	t.Parallel()

	t.Run("present", func(t *testing.T) {
		testConfig, err := config.Create()
		require.NoError(t, err)

		require.NoError(t, testConfig.ReadConfig(path.Join("testdata", "allow_listed_devices_present.yaml"), testLogger()))

		require.True(t, testConfig.IsAllowlistedDevice("/dev/sda"), "/dev/sda should be allow listed")
		require.False(t, testConfig.IsAllowlistedDevice("/dev/sdc"), "/dev/sda should not be allow listed")
	})

	t.Run("missing", func(t *testing.T) {
		testConfig, err := config.Create()
		require.NoError(t, err)

		// Really just any other config where the key is full missing
		require.NoError(t, testConfig.ReadConfig(path.Join("testdata", "override_device_commands.yaml"), testLogger()))

		// Anything should be allow listed if the key isnt there
		require.True(t, testConfig.IsAllowlistedDevice("/dev/sda"), "/dev/sda should be allow listed")
		require.True(t, testConfig.IsAllowlistedDevice("/dev/sdc"), "/dev/sda should be allow listed")
	})
}

func TestConfiguration_EnvironmentVariableOverride(t *testing.T) {
	// Note: not using t.Parallel() because we modify environment variables

	t.Run("env var overrides default", func(t *testing.T) {
		os.Setenv("COLLECTOR_COMMANDS_METRICS_SCAN_ARGS", "--scan --json -d sat")
		defer os.Unsetenv("COLLECTOR_COMMANDS_METRICS_SCAN_ARGS")

		testConfig, err := config.Create()
		require.NoError(t, err)

		require.Equal(t, "--scan --json -d sat", testConfig.GetString("commands.metrics_scan_args"))
	})

	t.Run("env var overrides nested key", func(t *testing.T) {
		os.Setenv("COLLECTOR_API_ENDPOINT", "http://custom:9090")
		defer os.Unsetenv("COLLECTOR_API_ENDPOINT")

		testConfig, err := config.Create()
		require.NoError(t, err)

		require.Equal(t, "http://custom:9090", testConfig.GetString("api.endpoint"))
	})

	t.Run("unset env var uses default", func(t *testing.T) {
		// Ensure env var is not set
		os.Unsetenv("COLLECTOR_COMMANDS_METRICS_INFO_ARGS")

		testConfig, err := config.Create()
		require.NoError(t, err)

		require.Equal(t, "--info --json", testConfig.GetString("commands.metrics_info_args"))
	})

	t.Run("env var overrides config file", func(t *testing.T) {
		os.Setenv("COLLECTOR_COMMANDS_METRICS_SMART_ARGS", "--xall --json -T verypermissive")
		defer os.Unsetenv("COLLECTOR_COMMANDS_METRICS_SMART_ARGS")

		testConfig, err := config.Create()
		require.NoError(t, err)

		// Load config file that sets metrics_smart_args to "--xall --json -T permissive"
		err = testConfig.ReadConfig(path.Join("testdata", "override_commands.yaml"), testLogger())
		require.NoError(t, err)

		// Env var should take precedence over config file
		require.Equal(t, "--xall --json -T verypermissive", testConfig.GetString("commands.metrics_smart_args"))
	})
}

func TestConfiguration_GetAPIToken_Default(t *testing.T) {
	t.Parallel()

	testConfig, _ := config.Create()

	require.Equal(t, "", testConfig.GetAPIToken(), "default API token should be empty")
}

func TestConfiguration_GetAPIToken_Set(t *testing.T) {
	t.Parallel()

	testConfig, _ := config.Create()
	testConfig.Set("api.token", "my-secret-token")

	require.Equal(t, "my-secret-token", testConfig.GetAPIToken())
}

func TestConfiguration_GetAPIToken_EnvVar(t *testing.T) {
	os.Setenv("COLLECTOR_API_TOKEN", "env-token-value")
	defer os.Unsetenv("COLLECTOR_API_TOKEN")

	testConfig, err := config.Create()
	require.NoError(t, err)

	require.Equal(t, "env-token-value", testConfig.GetAPIToken())
}

func TestConfiguration_GetAPIToken_Precedence(t *testing.T) {
	dir := t.TempDir()
	require.NoError(t, os.WriteFile(path.Join(dir, ".auth-token"), []byte("file-token\n"), 0o600))
	t.Setenv("SCRUTINY_WEB_SECRETS_DIR", dir)
	t.Setenv("SCRUTINY_WEB_AUTH_TOKEN", "")
	t.Setenv("COLLECTOR_API_TOKEN", "")

	// only the generated file
	testConfig, err := config.Create()
	require.NoError(t, err)
	require.Equal(t, "file-token", testConfig.GetAPIToken())

	// the server token env var beats the file
	t.Setenv("SCRUTINY_WEB_AUTH_TOKEN", "web-env-token")
	testConfig, err = config.Create()
	require.NoError(t, err)
	require.Equal(t, "web-env-token", testConfig.GetAPIToken())

	// COLLECTOR_API_TOKEN beats the server token env var
	t.Setenv("COLLECTOR_API_TOKEN", "collector-env-token")
	testConfig, err = config.Create()
	require.NoError(t, err)
	require.Equal(t, "collector-env-token", testConfig.GetAPIToken())

	// explicit config beats everything
	testConfig.Set("api.token", "explicit")
	require.Equal(t, "explicit", testConfig.GetAPIToken())
}

func TestConfiguration_ExcludeAndParallelismDefaults(t *testing.T) {
	testConfig, err := config.Create()
	require.NoError(t, err)

	require.Empty(t, testConfig.GetStringSlice("exclude"))
	require.True(t, testConfig.GetBool("exclude_virtual_disks"))
	require.Equal(t, 1, testConfig.GetInt("commands.metrics_parallelism"))
}

func TestExampleMatchesDefaults(t *testing.T) {
	example := viper.New()
	example.SetConfigFile("../../../example.collector.yaml")
	require.NoError(t, example.ReadInConfig())
	defaults, err := config.Create()
	require.NoError(t, err)
	for _, key := range []string{
		"host.id", "api.endpoint", "api.timeout", "commands.metrics_parallelism", "exclude_virtual_disks",
	} {
		t.Setenv("COLLECTOR_"+strings.ToUpper(strings.ReplaceAll(key, ".", "_")), "")
		require.True(t, example.InConfig(key), key)
		require.True(t, defaults.IsSet(key), key)
		require.Equal(t, defaults.GetString(key), example.GetString(key), key)
	}
}
