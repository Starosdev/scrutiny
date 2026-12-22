package database

import (
	"context"
	"reflect"
	"testing"

	"github.com/analogj/scrutiny/webapp/backend/pkg/config"
	"github.com/analogj/scrutiny/webapp/backend/pkg/models"
	"github.com/sirupsen/logrus"
	"github.com/stretchr/testify/require"
)

// changeEverySetting gives each setting a value different from its current one.
func changeEverySetting(t *testing.T, v reflect.Value) {
	t.Helper()
	for i := 0; i < v.NumField(); i++ {
		field := v.Field(i)
		switch field.Kind() {
		case reflect.Struct:
			changeEverySetting(t, field)
		case reflect.Bool:
			field.SetBool(!field.Bool())
		case reflect.Int:
			field.SetInt(field.Int() + 1)
		case reflect.String:
			field.SetString(field.String() + "-changed")
		default:
			t.Fatalf("setting %s has unsupported kind %s", v.Type().Field(i).Name, field.Kind())
		}
	}
}

// SaveSettings only updates existing rows, so a setting that no migration seeds is lost on the
// next restart (#351, #1220). This fails for any new models.Settings field without a seeded row.
func TestEverySettingPersistsAcrossConfigReload(t *testing.T) {
	ctx := context.Background()
	repo := &scrutinyRepository{gormClient: migratedSQLite(t), logger: logrus.New()}
	var err error
	repo.appConfig, err = config.Create()
	require.NoError(t, err)
	settings, err := repo.LoadSettings(ctx)
	require.NoError(t, err)

	changeEverySetting(t, reflect.ValueOf(settings).Elem())
	require.NoError(t, repo.SaveSettings(ctx, *settings))

	repo.appConfig, err = config.Create()
	require.NoError(t, err)
	reloaded, err := repo.LoadSettings(ctx)
	require.NoError(t, err)
	require.Equal(t, settings, reloaded)

	// Re-running the migration keeps the saved values.
	require.NoError(t, migrateMissingSettings(repo.gormClient))
	var saved models.SettingEntry
	require.NoError(t, repo.gormClient.Where("setting_key_name = ?", "time_format").First(&saved).Error)
	require.Equal(t, "24-changed", saved.SettingValueString)
}
