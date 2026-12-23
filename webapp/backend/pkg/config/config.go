package config

import (
	"os"
	"strings"

	"github.com/analogj/scrutiny/pkg/utils"
	"github.com/analogj/scrutiny/webapp/backend/pkg/errors"
	"github.com/sirupsen/logrus"
	"github.com/spf13/viper"
)

const DB_USER_SETTINGS_SUBKEY = "user"

// WebZFSAllowPoolModificationsKey controls whether user-facing ZFS pool mutation endpoints are enabled.
const WebZFSAllowPoolModificationsKey = "web.zfs.allow_pool_modifications"

// WebUptimeKumaEnabledKey overrides the saved Uptime Kuma setting. It has no default, so IsSet reports whether the user set it.
const WebUptimeKumaEnabledKey = "web.uptime_kuma.enabled"

// WebUptimeKumaPushURLKey overrides the saved Uptime Kuma push URL.
const WebUptimeKumaPushURLKey = "web.uptime_kuma.push_url"

// WebZFSPoolStaleAfterMinutesKey controls when a ZFS pool host is considered stale.
const WebZFSPoolStaleAfterMinutesKey = "web.zfs.pool_stale_after_minutes"

// When initializing this class the following methods must be called:
// Config.New
// Config.Init
// This is done automatically when created via the Factory.
type configuration struct {
	*viper.Viper
}

//Viper uses the following precedence order. Each item takes precedence over the item below it:
// explicit call to Set
// flag
// env
// config
// key/value store
// default

func (c *configuration) Init() error {
	c.Viper = viper.New()
	//set defaults
	c.SetDefault("web.listen.port", "8080")
	c.SetDefault("web.listen.host", "0.0.0.0")
	c.SetDefault("web.listen.basepath", "")
	c.SetDefault("web.listen.read_timeout_seconds", 10)
	c.SetDefault("web.listen.write_timeout_seconds", 30)
	c.SetDefault("web.listen.idle_timeout_seconds", 60)
	c.SetDefault("web.src.frontend.path", "/opt/scrutiny/web")
	c.SetDefault("web.database.location", "/opt/scrutiny/config/scrutiny.db")
	c.SetDefault("web.database.journal_mode", "WAL")
	c.SetDefault("web.database.type", "sqlite")
	c.SetDefault("web.database.dsn", "")
	c.SetDefault("web.database.max_open_conns", 10)
	c.SetDefault("web.database.max_idle_conns", 5)
	c.SetDefault(WebZFSAllowPoolModificationsKey, true)
	c.SetDefault(WebZFSPoolStaleAfterMinutesKey, 60)

	c.SetDefault("log.level", "INFO")
	c.SetDefault("log.file", "")

	c.SetDefault("notify.urls", []string{})

	c.SetDefault("web.influxdb.scheme", "http")
	c.SetDefault("web.influxdb.host", "localhost")
	c.SetDefault("web.influxdb.port", "8086")
	c.SetDefault("web.influxdb.org", "scrutiny")
	c.SetDefault("web.influxdb.bucket", "metrics")
	c.SetDefault("web.influxdb.init_username", "admin")
	c.SetDefault("web.influxdb.init_password", "password12345")
	c.SetDefault("web.influxdb.token", "scrutiny-default-admin-token")
	c.SetDefault("web.influxdb.tls.insecure_skip_verify", false)
	c.SetDefault("web.influxdb.retention_policy", true)

	// InfluxDB retention period settings (in seconds)
	// daily bucket: 15 days = 60*60*24*15 = 1,296,000 seconds
	c.SetDefault("web.influxdb.retention.daily", 1_296_000)
	// weekly bucket: 9 weeks = 60*60*24*7*9 = 5,443,200 seconds
	c.SetDefault("web.influxdb.retention.weekly", 5_443_200)
	// monthly bucket: 25 months = 60*60*24*7*(52+52+4) = 65,318,400 seconds
	c.SetDefault("web.influxdb.retention.monthly", 65_318_400)

	c.SetDefault("failures.transient.ata", []int{195})

	// SMART attribute overrides - allows users to ignore, force status, or set custom thresholds
	c.SetDefault("smart.attribute_overrides", []map[string]interface{}{})

	// Metrics settings
	c.SetDefault("web.metrics.enabled", true)
	// Optional bearer token for securing the Prometheus /api/metrics endpoint independently.
	// When empty (default), the endpoint is open (or protected by web.auth if enabled).
	c.SetDefault("web.metrics.token", "")

	// Uptime Kuma push monitor
	c.SetDefault("web.uptime_kuma.insecure_skip_verify", false)

	// MQTT / Home Assistant integration
	c.SetDefault("web.mqtt.enabled", false)
	c.SetDefault("web.mqtt.broker", "tcp://localhost:1883")
	c.SetDefault("web.mqtt.username", "")
	c.SetDefault("web.mqtt.password", "")
	c.SetDefault("web.mqtt.client_id", "scrutiny")
	c.SetDefault("web.mqtt.topic_prefix", "homeassistant")
	c.SetDefault("web.mqtt.qos", 1)
	c.SetDefault("web.mqtt.retain", true)

	// Authentication settings
	// Auth is disabled by default for backward compatibility with existing deployments.
	// When enabled, all API endpoints (except /api/health and /api/auth/*) require
	// a valid Bearer token in the Authorization header.
	c.SetDefault("web.auth.enabled", false)
	c.SetDefault("web.auth.token", "")
	c.SetDefault("web.auth.jwt_secret", "")
	c.SetDefault("web.auth.jwt_expiry_hours", 24)
	// API docs are private by default. Set to true to expose /docs/api and
	// /api/docs/openapi.yaml without authentication.
	c.SetDefault("web.docs.public", false)
	// Admin credentials for password-based login (optional).
	// Token login (web.auth.token) is always available when auth is enabled.
	// Password login is only available when admin_password is set.
	c.SetDefault("web.auth.admin_username", "admin")
	c.SetDefault("web.auth.admin_password", "")

	//c.SetDefault("disks.include", []string{})
	//c.SetDefault("disks.exclude", []string{})

	//if you want to load a non-standard location system config file (~/drawbridge.yml), use ReadConfig
	c.SetConfigType("yaml")
	//c.SetConfigName("drawbridge")
	//c.AddConfigPath("$HOME/")

	//configure env variable parsing.
	c.SetEnvPrefix("SCRUTINY")
	c.SetEnvKeyReplacer(strings.NewReplacer("-", "_", ".", "_"))
	c.AutomaticEnv()

	//CLI options will be added via the `Set()` function
	return c.ValidateConfig()
}

func (c *configuration) SubKeys(key string) []string {
	return c.Sub(key).AllKeys()
}

func (c *configuration) Sub(key string) Interface {
	config := configuration{
		Viper: c.Viper.Sub(key),
	}
	return &config
}

func (c *configuration) ReadConfig(configFilePath string, logger *logrus.Entry) error {
	//make sure that we specify that this is the correct config path (for eventual WriteConfig() calls)
	c.SetConfigFile(configFilePath)

	configFilePath, err := utils.ExpandPath(configFilePath)
	if err != nil {
		return err
	}

	if !utils.FileExists(configFilePath) {
		logger.Infof("No configuration file found at %v. Using Defaults.", configFilePath)
		return errors.ConfigFileMissingError("The configuration file could not be found.")
	}

	//validate config file contents
	//err = c.ValidateConfigFile(configFilePath)
	//if err != nil {
	//	logger.Errorf("Config file at `%v` is invalid: %s", configFilePath, err)
	//	return err
	//}

	logger.Infof("Loading configuration file: %s", configFilePath)

	config_data, err := os.Open(configFilePath)
	if err != nil {
		logger.Errorf("Error reading configuration file: %s", err)
		return err
	}

	err = c.MergeConfig(config_data)
	if err != nil {
		return err
	}

	return c.ValidateConfig()
}

// This function ensures that the merged config works correctly.
func (c *configuration) ValidateConfig() error {

	//the following keys are deprecated, and no longer supported
	/*
		- notify.filter_attributes (replaced by metrics.status.filter_attributes SETTING)
		- notify.level (replaced by metrics.notify.level and metrics.status.threshold SETTING)
	*/
	//TODO add docs and upgrade doc.
	if c.IsSet("notify.filter_attributes") {
		return errors.ConfigValidationError("`notify.filter_attributes` configuration option is deprecated. Replaced by option in Dashboard Settings page")
	}
	if c.IsSet("notify.level") {
		return errors.ConfigValidationError("`notify.level` configuration option is deprecated. Replaced by option in Dashboard Settings page")
	}

	switch c.GetString("web.database.type") {
	case "sqlite":
	case "postgres":
		if c.GetString("web.database.dsn") == "" {
			return errors.ConfigValidationError("`web.database.dsn` is required when `web.database.type` is postgres. Set it in scrutiny.yaml or via SCRUTINY_WEB_DATABASE_DSN env var.")
		}
	default:
		return errors.ConfigValidationError("`web.database.type` must be sqlite or postgres")
	}

	// When authentication is enabled, a master API token must be provided.
	// Without a token, there would be no way to authenticate.
	if c.GetBool("web.auth.enabled") && c.GetString("web.auth.token") == "" {
		return errors.ConfigValidationError("`web.auth.token` is required when `web.auth.enabled` is true. Set it in scrutiny.yaml or via SCRUTINY_WEB_AUTH_TOKEN env var.")
	}

	return nil
}
