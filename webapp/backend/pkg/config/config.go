package config

import (
	"io"
	"os"
	"strconv"
	"strings"
	"sync"

	"github.com/analogj/scrutiny/pkg/secrets"
	"github.com/analogj/scrutiny/pkg/utils"
	"github.com/analogj/scrutiny/webapp/backend/pkg/errors"
	"github.com/sirupsen/logrus"
	"github.com/spf13/viper"
)

const DB_USER_SETTINGS_SUBKEY = "user"

// DefaultMaxBodyBytes is the default web.listen.max_body_bytes (16 MiB).
const DefaultMaxBodyBytes int64 = 16 << 20

const webListenMaxBodyBytesKey = "web.listen.max_body_bytes"

// WebZFSAllowPoolModificationsKey controls whether user-facing ZFS pool mutation endpoints are enabled.
const WebZFSAllowPoolModificationsKey = "web.zfs.allow_pool_modifications"

// WebDevicesAutoArchiveStaleDaysKey overrides the saved metrics.auto_archive_stale_days when it is above 0.
const WebDevicesAutoArchiveStaleDaysKey = "web.devices.auto_archive_stale_days"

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

	// mu guards Viper, which is not safe for concurrent use: requests read settings while others
	// load or save them. The locked methods must not call each other, because a nested read lock
	// deadlocks when a writer is waiting.
	mu sync.RWMutex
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
	// Reverse proxies whose X-Forwarded-For header is trusted for the client IP (login rate limiting, logs).
	// Empty (default) trusts no proxy, so the TCP peer address is always used.
	c.SetDefault("web.listen.trusted_proxies", []string{})
	// Largest accepted request body, in bytes. The biggest realistic collector payload (a FARM-merged
	// smartctl report) is a few hundred KiB; 16 MiB leaves two orders of magnitude of headroom.
	c.SetDefault(webListenMaxBodyBytesKey, DefaultMaxBodyBytes)
	c.SetDefault(WebDevicesAutoArchiveStaleDaysKey, 0) // 0 = use the saved setting, which is off by default
	// Directory for generated PDF reports. Not settable through the API.
	c.SetDefault("web.reports.path", "/opt/scrutiny/reports")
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
	c.SetDefault("notify.subject_prefix", "")

	c.SetDefault("web.influxdb.scheme", "http")
	c.SetDefault("web.influxdb.host", "localhost")
	c.SetDefault("web.influxdb.port", "8086")
	c.SetDefault("web.influxdb.org", "scrutiny")
	c.SetDefault("web.influxdb.bucket", "metrics")
	c.SetDefault("web.influxdb.init_username", "admin")
	// Empty by default: at first InfluxDB setup Scrutiny generates both and saves them under
	// web.secrets.dir. Installs initialized by 1.x/2.0-beta still authenticate with the legacy
	// default token (see database.LegacyInfluxToken).
	c.SetDefault("web.influxdb.init_password", "")
	c.SetDefault("web.influxdb.token", "")
	c.SetDefault("web.influxdb.tls.insecure_skip_verify", false)
	c.SetDefault("web.influxdb.retention_policy", true)

	// InfluxDB retention period settings (in seconds)
	// daily bucket: 28 days = 60*60*24*28 = 2,419,200 seconds. The weekly downsample task reads up to
	// 24 days back, so the next run still finds the data of a missed one.
	c.SetDefault("web.influxdb.retention.daily", 2_419_200)
	// weekly bucket: 14 weeks = 60*60*24*7*14 = 8,467,200 seconds. The monthly task reads up to
	// 3 months back.
	c.SetDefault("web.influxdb.retention.weekly", 8_467_200)
	// monthly bucket: 160 weeks (about 37 months) = 60*60*24*7*160 = 96,768,000 seconds. The yearly
	// task reads up to 3 years back.
	c.SetDefault("web.influxdb.retention.monthly", 96_768_000)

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
	c.SetDefault("web.mqtt.pools", true)

	// Authentication settings
	// Auth is disabled by default. When enabled, all API endpoints (except /api/health and /api/auth/*)
	// require a valid Bearer token in the Authorization header. The omnibus image generates a token when
	// none is set; hub/spoke deployments must set web.auth.token.
	c.SetDefault("web.auth.enabled", false)
	// Directory where generated secrets (auth token, JWT secret) are persisted with mode 0600.
	c.SetDefault("web.secrets.dir", secrets.DefaultDir)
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
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.Viper.Sub(key).AllKeys()
}

// Sub returns the settings below key. They share memory with c but not its lock, so use the result
// only while nothing writes to c.
func (c *configuration) Sub(key string) Interface {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return &configuration{Viper: c.Viper.Sub(key)}
}

func (c *configuration) Set(key string, value interface{}) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.Viper.Set(key, value)
}

func (c *configuration) SetDefault(key string, value interface{}) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.Viper.SetDefault(key, value)
}

func (c *configuration) MergeConfig(in io.Reader) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.Viper.MergeConfig(in)
}

func (c *configuration) MergeConfigMap(cfg map[string]interface{}) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.Viper.MergeConfigMap(cfg)
}

// WriteConfig takes the write lock so that two calls cannot write the file at the same time.
func (c *configuration) WriteConfig() error {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.Viper.WriteConfig()
}

func (c *configuration) AllSettings() map[string]interface{} {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.Viper.AllSettings()
}

func (c *configuration) AllKeys() []string {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.Viper.AllKeys()
}

func (c *configuration) IsSet(key string) bool {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.Viper.IsSet(key)
}

func (c *configuration) Get(key string) interface{} {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.Viper.Get(key)
}

func (c *configuration) GetBool(key string) bool {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.Viper.GetBool(key)
}

func (c *configuration) GetInt(key string) int {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.Viper.GetInt(key)
}

func (c *configuration) GetInt64(key string) int64 {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.Viper.GetInt64(key)
}

func (c *configuration) GetString(key string) string {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.Viper.GetString(key)
}

func (c *configuration) GetStringSlice(key string) []string {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.Viper.GetStringSlice(key)
}

func (c *configuration) GetIntSlice(key string) []int {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.Viper.GetIntSlice(key)
}

func (c *configuration) UnmarshalKey(key string, rawVal interface{}, decoderOpts ...viper.DecoderConfigOption) error {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.Viper.UnmarshalKey(key, rawVal, decoderOpts...)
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

	switch c.GetString("web.database.type") {
	case "sqlite":
	case "postgres":
		if c.GetString("web.database.dsn") == "" {
			return errors.ConfigValidationError("`web.database.dsn` is required when `web.database.type` is postgres. Set it in scrutiny.yaml or via SCRUTINY_WEB_DATABASE_DSN env var.")
		}
	default:
		return errors.ConfigValidationError("`web.database.type` must be sqlite or postgres")
	}

	// GetInt64 turns text such as "16MB" into 0, which would disable the limit.
	if n, err := strconv.ParseInt(c.GetString(webListenMaxBodyBytesKey), 10, 64); err != nil || n < 0 {
		return errors.ConfigValidationError("`web.listen.max_body_bytes` must be a whole number of bytes, for example 16777216. Use 0 to disable the limit.")
	}

	return nil
}
