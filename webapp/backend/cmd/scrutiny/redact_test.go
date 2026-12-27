package main

import (
	"encoding/json"
	"testing"

	"github.com/analogj/scrutiny/webapp/backend/pkg/config"
	"github.com/stretchr/testify/require"
)

func TestRedactSecrets(t *testing.T) {
	settings := map[string]interface{}{
		"web": map[string]interface{}{
			"database": map[string]interface{}{"dsn": "postgres://u:secret@db/x", "type": "postgres"},
			"auth":     map[string]interface{}{"token": ""},
			"influxdb": map[string]interface{}{"token": "influx-secret", "host": "influx"},
		},
	}
	redacted := redactSecrets(settings)
	web := redacted["web"].(map[string]interface{})
	require.Equal(t, "REDACTED", web["database"].(map[string]interface{})["dsn"])
	require.Equal(t, "postgres", web["database"].(map[string]interface{})["type"])
	require.Equal(t, "", web["auth"].(map[string]interface{})["token"], "an empty secret stays visibly empty")
	require.Equal(t, "REDACTED", web["influxdb"].(map[string]interface{})["token"])
	require.Equal(t, "influx", web["influxdb"].(map[string]interface{})["host"])
}

func TestRedactSecrets_CoversEverySecretSetting(t *testing.T) {
	cfg, err := config.Create()
	require.NoError(t, err)
	for _, key := range []string{
		"web.database.dsn",
		"web.auth.token",
		"web.auth.jwt_secret",
		"web.auth.admin_password",
		"web.influxdb.token",
		"web.influxdb.init_password",
		"web.metrics.token",
		"web.mqtt.password",
		"web.uptime_kuma.push_url",
	} {
		cfg.Set(key, "hunter2")
	}

	// The config file gives a list, and the environment variable a string.
	for _, urls := range []interface{}{[]string{"ntfy://:hunter2@ntfy.sh/topic"}, "ntfy://:hunter2@ntfy.sh/topic"} {
		cfg.Set("notify.urls", urls)
		dump, err := json.Marshal(redactSecrets(cfg.AllSettings()))
		require.NoError(t, err)
		require.NotContains(t, string(dump), "hunter2")
	}
}
