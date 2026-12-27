package database

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/analogj/scrutiny/webapp/backend/pkg"
	"github.com/analogj/scrutiny/webapp/backend/pkg/database/migrations/m20201107210306"
	"github.com/analogj/scrutiny/webapp/backend/pkg/database/migrations/m20220503120000"
	"github.com/analogj/scrutiny/webapp/backend/pkg/database/migrations/m20220509170100"
	"github.com/analogj/scrutiny/webapp/backend/pkg/database/migrations/m20220716214900"
	"github.com/analogj/scrutiny/webapp/backend/pkg/database/migrations/m20250221084400"
	"github.com/analogj/scrutiny/webapp/backend/pkg/database/migrations/m20251108044508"
	"github.com/analogj/scrutiny/webapp/backend/pkg/database/migrations/m20260108000000"
	"github.com/analogj/scrutiny/webapp/backend/pkg/database/migrations/m20260122000000"
	"github.com/analogj/scrutiny/webapp/backend/pkg/database/migrations/m20260129000000"
	"github.com/analogj/scrutiny/webapp/backend/pkg/database/migrations/m20260131000000"
	"github.com/analogj/scrutiny/webapp/backend/pkg/database/migrations/m20260202000000"
	"github.com/analogj/scrutiny/webapp/backend/pkg/database/migrations/m20260225000000"
	"github.com/analogj/scrutiny/webapp/backend/pkg/database/migrations/m20260226000000"
	"github.com/analogj/scrutiny/webapp/backend/pkg/database/migrations/m20260301000000"
	"github.com/analogj/scrutiny/webapp/backend/pkg/database/migrations/m20260315000000"
	_ "github.com/analogj/scrutiny/webapp/backend/pkg/database/migrations/m20260401000000"
	"github.com/analogj/scrutiny/webapp/backend/pkg/database/migrations/m20260421000000"
	"github.com/analogj/scrutiny/webapp/backend/pkg/database/migrations/m20260508000000"
	"github.com/analogj/scrutiny/webapp/backend/pkg/database/migrations/m20260510000000"
	"github.com/analogj/scrutiny/webapp/backend/pkg/database/migrations/m20260514000000"
	"github.com/analogj/scrutiny/webapp/backend/pkg/database/migrations/m20260516000000"
	"github.com/analogj/scrutiny/webapp/backend/pkg/database/migrations/m20260523000000"
	m20260608000000 "github.com/analogj/scrutiny/webapp/backend/pkg/database/migrations/m20260608000000"
	m20260610000000 "github.com/analogj/scrutiny/webapp/backend/pkg/database/migrations/m20260610000000"
	m20260616000000 "github.com/analogj/scrutiny/webapp/backend/pkg/database/migrations/m20260616000000"
	m20260907000000 "github.com/analogj/scrutiny/webapp/backend/pkg/database/migrations/m20260907000000"
	m20260910000000 "github.com/analogj/scrutiny/webapp/backend/pkg/database/migrations/m20260910000000"
	m20260924000000 "github.com/analogj/scrutiny/webapp/backend/pkg/database/migrations/m20260924000000"
	m20260925000000 "github.com/analogj/scrutiny/webapp/backend/pkg/database/migrations/m20260925000000"
	m20260930000000 "github.com/analogj/scrutiny/webapp/backend/pkg/database/migrations/m20260930000000"
	m20261002000000 "github.com/analogj/scrutiny/webapp/backend/pkg/database/migrations/m20261002000000"
	m20261013000000 "github.com/analogj/scrutiny/webapp/backend/pkg/database/migrations/m20261013000000"
	m20261013000001 "github.com/analogj/scrutiny/webapp/backend/pkg/database/migrations/m20261013000001"
	"github.com/analogj/scrutiny/webapp/backend/pkg/database/migrations/m20261027000000"
	m20261223000000 "github.com/analogj/scrutiny/webapp/backend/pkg/database/migrations/m20261223000000"
	m20261225000000 "github.com/analogj/scrutiny/webapp/backend/pkg/database/migrations/m20261225000000"
	m20261227000000 "github.com/analogj/scrutiny/webapp/backend/pkg/database/migrations/m20261227000000"
	"github.com/analogj/scrutiny/webapp/backend/pkg/deviceid"
	"github.com/analogj/scrutiny/webapp/backend/pkg/models"
	"github.com/analogj/scrutiny/webapp/backend/pkg/models/collector"
	"github.com/analogj/scrutiny/webapp/backend/pkg/models/measurements"
	_ "github.com/glebarez/sqlite"
	"github.com/go-gormigrate/gormigrate/v2"
	"github.com/influxdata/influxdb-client-go/v2/api/http"
	"gorm.io/gorm"
)

////////////////////////////////////////////////////////////////////////////////////////////////////////////////////
// SQLite migrations
////////////////////////////////////////////////////////////////////////////////////////////////////////////////////
//database.AutoMigrate(&models.Device{})

// bucketMaxDates holds the oldest timestamp eligible for each down-sampling bucket during the
// legacy GORM -> InfluxDB data migration (migration 20220503113100).
type bucketMaxDates struct {
	daily   time.Time
	weekly  time.Time
	monthly time.Time
	year    int
}

// bucketLookups tracks which week/month/year buckets have already received a datapoint for a device
// so each down-sampling bucket gets at most one point per period.
type bucketLookups struct {
	weekly  map[string]bool
	monthly map[string]bool
	yearly  map[string]bool
}

func newBucketLookups() bucketLookups {
	return bucketLookups{weekly: map[string]bool{}, monthly: map[string]bool{}, yearly: map[string]bool{}}
}

// migrationDatapoint bundles the smart and temperature points written for a single legacy measurement.
type migrationDatapoint struct {
	wwn         string
	date        time.Time
	smartTags   map[string]string
	smartFields map[string]interface{}
	tempTags    map[string]string
	tempFields  map[string]interface{}
}

// migrateSmartDataToInfluxDB performs the v0.4.0 schema change and migrates historical GORM SMART
// data into the daily/weekly/monthly/yearly InfluxDB buckets.
func (sr *scrutinyRepository) migrateSmartDataToInfluxDB(ctx context.Context, tx *gorm.DB) error {
	// delete unnecessary table.
	if err := tx.Migrator().DropTable("self_tests"); err != nil {
		return err
	}
	// add columns to the Device schema, so we can start adding data to the database & influxdb
	if err := tx.Migrator().AddColumn(&models.Device{}, "Label"); err != nil {
		return err
	}
	if err := tx.Migrator().AddColumn(&models.Device{}, "DeviceStatus"); err != nil {
		return err
	}

	preDevices := []m20201107210306.Device{} // pre-migration device information
	if err := tx.Preload("SmartResults", func(db *gorm.DB) *gorm.DB {
		return db.Order("smarts.created_at ASC")
	}).Find(&preDevices).Error; err != nil {
		sr.logger.Errorln("Could not get device summary from DB", err)
		return err
	}

	// calculate bucket oldest dates
	today := time.Now()
	maxes := bucketMaxDates{
		daily:   today.Add(-DEFAULT_RETENTION_PERIOD_15_DAYS_IN_SECONDS * time.Second),   // 15 days
		weekly:  today.Add(-DEFAULT_RETENTION_PERIOD_9_WEEKS_IN_SECONDS * time.Second),   // 9 weeks
		monthly: today.Add(-DEFAULT_RETENTION_PERIOD_25_MONTHS_IN_SECONDS * time.Second), // 25 months
		year:    today.Year(),
	}

	for i := range preDevices {
		if err := sr.migratePreDeviceData(ctx, tx, &preDevices[i], maxes); err != nil {
			return err
		}
	}
	return nil
}

// migratePreDeviceData migrates all of a single legacy device's SMART results into InfluxDB.
func (sr *scrutinyRepository) migratePreDeviceData(ctx context.Context, tx *gorm.DB, preDevice *m20201107210306.Device, maxes bucketMaxDates) error {
	sr.logger.Debugf("====================================")
	sr.logger.Infof("begin processing device: %s", preDevice.WWN)

	// weekly, monthly, yearly lookup storage, so we don't add more data to the buckets than necessary.
	lookups := newBucketLookups()
	for i := range preDevice.SmartResults {
		if err := sr.migrateSmartResultToBuckets(ctx, tx, preDevice, preDevice.SmartResults[i], maxes, lookups); err != nil {
			return err
		}
	}
	sr.logger.Infof("finished processing device %s. weekly: %d, monthly: %d, yearly: %d", preDevice.WWN, len(lookups.weekly), len(lookups.monthly), len(lookups.yearly))
	return nil
}

// migrateSmartResultToBuckets converts one legacy SMART result and writes it to whichever
// down-sampling buckets it qualifies for (looping oldest-to-newest).
func (sr *scrutinyRepository) migrateSmartResultToBuckets(ctx context.Context, tx *gorm.DB, preDevice *m20201107210306.Device, preSmartResult m20201107210306.Smart, maxes bucketMaxDates, lookups bucketLookups) error {
	err, postSmartResults := m20201107210306_FromPreInfluxDBSmartResultsCreatePostInfluxDBSmartResults(tx, *preDevice, preSmartResult)
	if err != nil {
		return err
	}
	smartTags, smartFields := postSmartResults.Flatten()

	err, postSmartTemp := m20201107210306_FromPreInfluxDBTempCreatePostInfluxDBTemp(*preDevice, preSmartResult)
	if err != nil {
		return err
	}
	tempTags, tempFields := postSmartTemp.Flatten()
	tempTags["device_wwn"] = preDevice.WWN

	point := migrationDatapoint{
		wwn:         preDevice.WWN,
		date:        postSmartResults.Date,
		smartTags:   smartTags,
		smartFields: smartFields,
		tempTags:    tempTags,
		tempFields:  tempFields,
	}

	year, week := postSmartResults.Date.ISOWeek()
	month := postSmartResults.Date.Month()
	yearStr := strconv.Itoa(year)
	yearMonthStr := fmt.Sprintf("%d-%d", year, month)
	yearWeekStr := fmt.Sprintf("%d-%d", year, week)
	baseBucket := sr.appConfig.GetString(cfgInfluxDBBucket)

	// write data to daily bucket if in the last 15 days
	if point.date.After(maxes.daily) {
		sr.logger.Debugf("device (%s) smart data added to bucket: daily", preDevice.WWN)
		if err := sr.migrateWriteDatapoint(ctx, baseBucket, point); err != nil {
			return err
		}
	}

	// write data to the weekly bucket if in the last 9 weeks, once per week/year pair
	if err := sr.migrateBucketIfNew(ctx, fmt.Sprintf("%s_weekly", baseBucket), "weekly", yearWeekStr, lookups.weekly, point.date.After(maxes.weekly), point); err != nil {
		return err
	}

	// write data to the monthly bucket if in the last 25 months, once per month/year pair
	if err := sr.migrateBucketIfNew(ctx, fmt.Sprintf("%s_monthly", baseBucket), "monthly", yearMonthStr, lookups.monthly, point.date.After(maxes.monthly), point); err != nil {
		return err
	}

	// write data to the yearly bucket once per past year
	if err := sr.migrateBucketIfNew(ctx, fmt.Sprintf("%s_yearly", baseBucket), "yearly", yearStr, lookups.yearly, year != maxes.year, point); err != nil {
		return err
	}
	return nil
}

// migrateBucketIfNew writes point to bucketName when the period key has not been seen yet and the
// point is eligible for that bucket, recording the key so each period is written at most once.
func (sr *scrutinyRepository) migrateBucketIfNew(ctx context.Context, bucketName, label, key string, seen map[string]bool, eligible bool, point migrationDatapoint) error {
	if seen[key] || !eligible {
		return nil
	}
	sr.logger.Debugf("device (%s) smart data added to bucket: %s", point.wwn, label)
	seen[key] = true
	return sr.migrateWriteDatapoint(ctx, bucketName, point)
}

// migrateWriteDatapoint writes the smart and temperature points for a single datapoint to the named
// bucket, tolerating past-retention-policy write errors.
func (sr *scrutinyRepository) migrateWriteDatapoint(ctx context.Context, bucketName string, point migrationDatapoint) error {
	writeAPI := sr.influxClient.WriteAPIBlocking(sr.appConfig.GetString(cfgInfluxDBOrg), bucketName)
	if err := sr.saveDatapoint(writeAPI, "smart", point.smartTags, point.smartFields, point.date, ctx); sr.ignorePastRetentionPolicyError(err) != nil {
		return err
	}
	if err := sr.saveDatapoint(writeAPI, "temp", point.tempTags, point.tempFields, point.date, ctx); sr.ignorePastRetentionPolicyError(err) != nil {
		return err
	}
	return nil
}

// Migrate brings the database to the current schema.
//
// An empty SQLite database gets the baseline schema and default settings, and every migration in
// the history is recorded as applied, so a fresh install never runs the history (BRK-02). A
// database that already has history runs the migrations it is missing, unless it is a Scrutiny
// database older than the minimum upgrade-from version, which is refused before anything is
// written. PostgreSQL databases follow migratePostgres.
func (sr *scrutinyRepository) Migrate(ctx context.Context) error {
	if sr.gormClient.Name() == dialectPostgres {
		return sr.migratePostgres(ctx)
	}

	fresh, err := classifySQLiteDatabase(sr.gormClient.WithContext(ctx))
	if err != nil {
		sr.logger.Errorf("Database migration refused: %v", err)
		return err
	}
	return sr.migrateSQLite(ctx, fresh)
}

// migrateSQLite runs the SQLite migrations. With baseline set, the gormigrate InitSchema hook
// creates the baseline schema instead of running the history; callers set it only for a database
// classifySQLiteDatabase found empty, since gormigrate would also treat a database with tables
// but no recorded migrations as new.
func (sr *scrutinyRepository) migrateSQLite(ctx context.Context, baseline bool) error {
	sr.logger.Infoln("Database migration starting. Please wait, this process may take a long time....")

	// Copy the options: gormigrate.DefaultOptions is a shared pointer, and the baseline runs a
	// nested migration on its reference database that would otherwise flip UseTransaction under
	// this run and leave its transaction uncommitted.
	gormMigrateOptions := *gormigrate.DefaultOptions
	gormMigrateOptions.UseTransaction = true

	m := gormigrate.New(sr.gormClient, &gormMigrateOptions, sr.schemaMigrations(ctx))
	if baseline {
		m.InitSchema(func(tx *gorm.DB) error {
			sr.logger.Infoln("New SQLite database: creating baseline schema and default settings")
			return initializeBaseline(ctx, tx, sr.logger)
		})
	}

	if err := m.Migrate(); err != nil {
		if strings.Contains(err.Error(), "readonly database") ||
			strings.Contains(err.Error(), "attempt to write") {
			sr.logger.Errorf("Database migration failed: unable to write to database.\n\n"+
				"This error commonly occurs in Docker containers with restricted capabilities.\n"+
				"Solutions:\n"+
				"1. Check file permissions on the database directory\n"+
				"2. If using 'cap_drop: [ALL]', add necessary capabilities back\n"+
				"3. Verify the volume mount has correct ownership\n\n"+
				"Original error: %v", err)
		} else {
			sr.logger.Errorf("Database migration failed with error.\nPlease open a github issue at https://github.com/Starosdev/scrutiny and attach a copy of your scrutiny.db file.\n%v", err)
		}
		return err
	}

	if err := sr.ensureDeviceModelFamilyColumn(); err != nil {
		sr.logger.Errorf("Database schema verification failed.\nPlease open a github issue at https://github.com/Starosdev/scrutiny and attach a copy of your scrutiny.db file.\n%v", err)
		return err
	}
	sr.logger.Infoln("Database migration completed successfully")

	//these migrations cannot be done within a transaction, so they are done as a separate group, with `UseTransaction = false`
	sr.logger.Infoln("SQLite global configuration migrations starting. Please wait....")
	globalMigrateOptions := *gormigrate.DefaultOptions
	globalMigrateOptions.UseTransaction = false
	gm := gormigrate.New(sr.gormClient, &globalMigrateOptions, []*gormigrate.Migration{
		{
			ID: "g20220802211500",
			Migrate: func(tx *gorm.DB) error {
				return sr.migrateG20220802211500(tx)
			},
		},
	})

	if err := gm.Migrate(); err != nil {
		if strings.Contains(err.Error(), "readonly database") ||
			strings.Contains(err.Error(), "attempt to write") {
			sr.logger.Errorf("SQLite global configuration migrations failed: unable to write to database.\n\n"+
				"This error commonly occurs in Docker containers with restricted capabilities.\n"+
				"Solutions:\n"+
				"1. Check file permissions on the database directory\n"+
				"2. If using 'cap_drop: [ALL]', add necessary capabilities back\n"+
				"3. Verify the volume mount has correct ownership\n\n"+
				"Original error: %v", err)
		} else {
			sr.logger.Errorf("SQLite global configuration migrations failed with error.\nPlease open a github issue at https://github.com/Starosdev/scrutiny and attach a copy of your scrutiny.db file.\n%v", err)
		}
		return err
	}
	sr.logger.Infoln("SQLite global configuration migrations completed successfully")

	return nil
}

// migrate20220503120000 cleans up legacy GORM SMART tables and migrates the device schema.
func (sr *scrutinyRepository) migrate20220503120000(tx *gorm.DB) error {
	// delete unnecessary tables.
	err := tx.Migrator().DropTable(
		&m20201107210306.Smart{},
		&m20201107210306.SmartAtaAttribute{},
		&m20201107210306.SmartNvmeAttribute{},
		&m20201107210306.SmartScsiAttribute{},
	)
	if err != nil {
		return err
	}

	//migrate the device database
	return tx.AutoMigrate(m20220503120000.Device{})
}

func (sr *scrutinyRepository) migrateM20221115214900(tx *gorm.DB) error {
	//add line_stroke setting default.
	var defaultSettings = []m20220716214900.Setting{
		{
			SettingKeyName:        "line_stroke",
			SettingKeyDescription: "Temperature chart line stroke ('smooth' | 'straight' | 'stepline')",
			SettingDataType:       "string",
			SettingValueString:    "smooth",
		},
	}
	return tx.Create(&defaultSettings).Error
}

func (sr *scrutinyRepository) migrateM20231123123300(tx *gorm.DB) error {
	//add repeat_notifications setting default.
	var defaultSettings = []m20220716214900.Setting{
		{
			SettingKeyName:        "metrics.repeat_notifications",
			SettingKeyDescription: "Whether to repeat all notifications or just when values change (true | false)",
			SettingDataType:       "bool",
			SettingValueBool:      true,
		},
	}
	return tx.Create(&defaultSettings).Error
}

func (sr *scrutinyRepository) migrateM20240722082740(tx *gorm.DB) error {
	//add powered_on_hours_unit setting default.
	var defaultSettings = []m20220716214900.Setting{
		{
			SettingKeyName:        "powered_on_hours_unit",
			SettingKeyDescription: "Presentation format for device powered on time ('humanize' | 'device_hours')",
			SettingDataType:       "string",
			SettingValueString:    "humanize",
		},
	}
	return tx.Create(&defaultSettings).Error
}

func (sr *scrutinyRepository) migrateM20250609210800(tx *gorm.DB) error {
	//add retrieve_sct_history setting default.
	var defaultSettings = []m20220716214900.Setting{
		{
			SettingKeyName:        "collector.retrieve_sct_temperature_history",
			SettingKeyDescription: "Whether to retrieve SCT Temperature history (true | false)",
			SettingDataType:       "bool",
			SettingValueBool:      true,
		},
	}
	return tx.Create(&defaultSettings).Error
}

func (sr *scrutinyRepository) migrateM20260124000000(tx *gorm.DB) error {
	// Add missed ping notification settings with defaults
	var defaultSettings = []m20220716214900.Setting{
		{
			SettingKeyName:        "metrics.notify_on_missed_ping",
			SettingKeyDescription: "Enable notifications when collectors miss their scheduled pings (true | false)",
			SettingDataType:       "bool",
			SettingValueBool:      false,
		},
		{
			SettingKeyName:        "metrics.missed_ping_timeout_minutes",
			SettingKeyDescription: "Minutes to wait before considering a collector missed (default: 60)",
			SettingDataType:       "numeric",
			SettingValueNumeric:   60,
		},
		{
			SettingKeyName:        "metrics.missed_ping_check_interval_mins",
			SettingKeyDescription: "How often to check for missed pings in minutes (default: 5)",
			SettingDataType:       "numeric",
			SettingValueNumeric:   5,
		},
	}
	return tx.Create(&defaultSettings).Error
}

func (sr *scrutinyRepository) migrateM20260207000000(tx *gorm.DB) error {
	// Add heartbeat notification settings with defaults
	var defaultSettings = []m20220716214900.Setting{
		{
			SettingKeyName:        "metrics.heartbeat_enabled",
			SettingKeyDescription: "Enable periodic heartbeat notifications when all drives are healthy (true | false)",
			SettingDataType:       "bool",
			SettingValueBool:      false,
		},
		{
			SettingKeyName:        "metrics.heartbeat_interval_hours",
			SettingKeyDescription: "Hours between heartbeat notifications (default: 24)",
			SettingDataType:       "numeric",
			SettingValueNumeric:   24,
		},
	}
	return tx.Create(&defaultSettings).Error
}

func (sr *scrutinyRepository) migrateM20260217000000(tx *gorm.DB) error {
	var defaultSettings = []m20220716214900.Setting{
		{
			SettingKeyName:        "metrics.report_enabled",
			SettingKeyDescription: "Enable scheduled health reports (true | false)",
			SettingDataType:       "bool",
			SettingValueBool:      false,
		},
		{
			SettingKeyName:        "metrics.report_daily_enabled",
			SettingKeyDescription: "Enable daily reports (true | false)",
			SettingDataType:       "bool",
			SettingValueBool:      false,
		},
		{
			SettingKeyName:        "metrics.report_daily_time",
			SettingKeyDescription: "Time of day for daily report in 24h format (default: 08:00)",
			SettingDataType:       "string",
			SettingValueString:    "08:00",
		},
		{
			SettingKeyName:        "metrics.report_weekly_enabled",
			SettingKeyDescription: "Enable weekly reports (true | false)",
			SettingDataType:       "bool",
			SettingValueBool:      false,
		},
		{
			SettingKeyName:        "metrics.report_weekly_day",
			SettingKeyDescription: "Day of week for weekly report (0=Sunday, 1=Monday, default: 1)",
			SettingDataType:       "numeric",
			SettingValueNumeric:   1,
		},
		{
			SettingKeyName:        "metrics.report_weekly_time",
			SettingKeyDescription: "Time of day for weekly report in 24h format (default: 08:00)",
			SettingDataType:       "string",
			SettingValueString:    "08:00",
		},
		{
			SettingKeyName:        "metrics.report_monthly_enabled",
			SettingKeyDescription: "Enable monthly reports (true | false)",
			SettingDataType:       "bool",
			SettingValueBool:      false,
		},
		{
			SettingKeyName:        "metrics.report_monthly_day",
			SettingKeyDescription: "Day of month for monthly report (1-28, default: 1)",
			SettingDataType:       "numeric",
			SettingValueNumeric:   1,
		},
		{
			SettingKeyName:        "metrics.report_monthly_time",
			SettingKeyDescription: "Time of day for monthly report in 24h format (default: 08:00)",
			SettingDataType:       "string",
			SettingValueString:    "08:00",
		},
		{
			SettingKeyName:        "metrics.report_pdf_enabled",
			SettingKeyDescription: "Generate PDF alongside notification report (true | false)",
			SettingDataType:       "bool",
			SettingValueBool:      false,
		},
		{
			SettingKeyName:        "metrics.report_pdf_path",
			SettingKeyDescription: "Directory to save PDF reports (default: /opt/scrutiny/reports)",
			SettingDataType:       "string",
			SettingValueString:    "/opt/scrutiny/reports",
		},
	}
	return tx.Create(&defaultSettings).Error
}

func (sr *scrutinyRepository) migrateM20260219000000(tx *gorm.DB) error {
	var defaultSettings = []m20220716214900.Setting{
		{
			SettingKeyName:        "metrics.report_last_daily_run",
			SettingKeyDescription: "Timestamp of last daily report run (internal, do not edit)",
			SettingDataType:       "string",
			SettingValueString:    "",
		},
		{
			SettingKeyName:        "metrics.report_last_weekly_run",
			SettingKeyDescription: "Timestamp of last weekly report run (internal, do not edit)",
			SettingDataType:       "string",
			SettingValueString:    "",
		},
		{
			SettingKeyName:        "metrics.report_last_monthly_run",
			SettingKeyDescription: "Timestamp of last monthly report run (internal, do not edit)",
			SettingDataType:       "string",
			SettingValueString:    "",
		},
	}
	return tx.Create(&defaultSettings).Error
}

func (sr *scrutinyRepository) migrateM20260301000000(tx *gorm.DB) error {
	// Add missed_ping_timeout_override column to devices table
	if err := tx.AutoMigrate(m20260301000000.Device{}); err != nil {
		return err
	}

	// Add notification cooldown, rate limiting, and quiet hours settings
	var defaultSettings = []m20220716214900.Setting{
		{
			SettingKeyName:        "metrics.missed_ping_cooldown_minutes",
			SettingKeyDescription: "Minutes between repeated missed ping notifications for the same device (0 = use timeout value)",
			SettingDataType:       "numeric",
			SettingValueNumeric:   0,
		},
		{
			SettingKeyName:        "metrics.notification_rate_limit",
			SettingKeyDescription: "Maximum notifications per hour across all types (0 = unlimited)",
			SettingDataType:       "numeric",
			SettingValueNumeric:   0,
		},
		{
			SettingKeyName:        "metrics.notification_quiet_start",
			SettingKeyDescription: "Time to stop sending notifications in HH:MM 24h format (empty = disabled)",
			SettingDataType:       "string",
			SettingValueString:    "",
		},
		{
			SettingKeyName:        "metrics.notification_quiet_end",
			SettingKeyDescription: "Time to resume sending notifications in HH:MM 24h format (empty = disabled)",
			SettingDataType:       "string",
			SettingValueString:    "",
		},
	}
	return tx.Create(&defaultSettings).Error
}

func (sr *scrutinyRepository) migrateM20260315000000(tx *gorm.DB) error {
	// Add device_id column to devices table
	if err := tx.AutoMigrate(m20260315000000.Device{}); err != nil {
		return err
	}

	// Backfill: compute device_id for all existing devices
	var devices []struct {
		RowID        int64 `gorm:"column:row_id"`
		WWN          string
		ModelName    string
		SerialNumber string
	}
	if err := tx.Raw("SELECT rowid AS row_id, COALESCE(wwn, '') AS wwn, model_name, serial_number FROM devices").Scan(&devices).Error; err != nil {
		return fmt.Errorf("could not query devices for backfill: %w", err)
	}

	for _, dev := range devices {
		id := deviceid.Generate(dev.ModelName, dev.SerialNumber, dev.WWN)
		if err := tx.Exec("UPDATE devices SET device_id = ? WHERE rowid = ?", id, dev.RowID).Error; err != nil {
			return fmt.Errorf("could not backfill device_id for %s: %w", dev.WWN, err)
		}
	}

	return nil
}

func (sr *scrutinyRepository) migrateM20260401000000(tx *gorm.DB) error {
	// Safety: ensure every device has a device_id before proceeding.
	var nullCount int64
	if err := tx.Raw("SELECT COUNT(*) FROM devices WHERE device_id IS NULL OR device_id = ''").Scan(&nullCount).Error; err != nil {
		return fmt.Errorf("could not check for null device_ids: %w", err)
	}
	if nullCount > 0 {
		return fmt.Errorf("found %d devices with NULL/empty device_id; run m20260315000000 backfill first", nullCount)
	}

	// Step 1: Create new table with device_id as PRIMARY KEY
	createSQL := `CREATE TABLE devices_new (
device_id TEXT PRIMARY KEY,
wwn TEXT,
created_at DATETIME,
updated_at DATETIME,
deleted_at DATETIME,
device_name TEXT,
device_uuid TEXT,
device_serial_id TEXT,
device_label TEXT,
manufacturer TEXT,
model_name TEXT,
interface_type TEXT,
interface_speed TEXT,
serial_number TEXT,
firmware TEXT,
rotation_speed INTEGER,
capacity INTEGER,
form_factor TEXT,
smart_support NUMERIC,
device_protocol TEXT,
device_type TEXT,
label TEXT,
host_id TEXT,
collector_version TEXT,
smart_display_mode TEXT DEFAULT scrutiny,
device_status INTEGER,
has_forced_failure NUMERIC DEFAULT 0,
archived NUMERIC,
muted NUMERIC,
missed_ping_timeout_override INTEGER DEFAULT 0
)`
	if err := tx.Exec(createSQL).Error; err != nil {
		return fmt.Errorf("failed to create devices_new: %w", err)
	}

	// Step 2: Copy all data from old table
	copySQL := `INSERT INTO devices_new (
		device_id, wwn, created_at, updated_at, deleted_at,
		device_name, device_uuid, device_serial_id, device_label,
		manufacturer, model_name, interface_type, interface_speed,
		serial_number, firmware, rotation_speed, capacity,
		form_factor, smart_support, device_protocol, device_type,
		label, host_id, collector_version, smart_display_mode,
		device_status, has_forced_failure, archived, muted,
		missed_ping_timeout_override
	) SELECT
		device_id, wwn, created_at, updated_at, deleted_at,
		device_name, device_uuid, device_serial_id, device_label,
		manufacturer, model_name, interface_type, interface_speed,
		serial_number, firmware, rotation_speed, capacity,
		form_factor, smart_support, device_protocol, device_type,
		label, host_id, collector_version, smart_display_mode,
		device_status, has_forced_failure, archived, muted,
		missed_ping_timeout_override
	FROM devices`
	if err := tx.Exec(copySQL).Error; err != nil {
		return fmt.Errorf("failed to copy data to devices_new: %w", err)
	}

	// Step 3: Drop old table
	if err := tx.Exec("DROP TABLE devices").Error; err != nil {
		return fmt.Errorf("failed to drop old devices table: %w", err)
	}

	// Step 4: Rename new table
	if err := tx.Exec("ALTER TABLE devices_new RENAME TO devices").Error; err != nil {
		return fmt.Errorf("failed to rename devices_new: %w", err)
	}

	// Step 5: Plain index on wwn. Drives can share a WWN (#314, #851), and an
	// AnalogJ 0.9.x database can already hold two rows for one drive (#1056), so a
	// unique index here aborts the whole migration chain.
	if err := tx.Exec("CREATE INDEX idx_devices_wwn ON devices(wwn)").Error; err != nil {
		return fmt.Errorf("failed to create wwn index: %w", err)
	}

	// Step 6: Index on deleted_at (GORM soft-delete convention)
	if err := tx.Exec("CREATE INDEX idx_devices_deleted_at ON devices(deleted_at)").Error; err != nil {
		return fmt.Errorf("failed to create deleted_at index: %w", err)
	}

	return nil
}

func (sr *scrutinyRepository) migrateM20260402000000(tx *gorm.DB) error {
	// Drop the unique index
	if err := tx.Exec("DROP INDEX IF EXISTS idx_devices_wwn").Error; err != nil {
		return fmt.Errorf("failed to drop unique wwn index: %w", err)
	}
	// Create a regular (non-unique) index for lookup performance
	if err := tx.Exec("CREATE INDEX idx_devices_wwn ON devices(wwn)").Error; err != nil {
		return fmt.Errorf("failed to create wwn index: %w", err)
	}
	return nil
}

func (sr *scrutinyRepository) migrateM20260410000000(tx *gorm.DB) error {
	var defaultSettings = []m20220716214900.Setting{
		{
			SettingKeyName:        "metrics.notify_on_collector_error",
			SettingKeyDescription: "Enable notifications when the collector encounters smartctl errors (true | false)",
			SettingDataType:       "bool",
			SettingValueBool:      true,
		},
	}
	return tx.Create(&defaultSettings).Error
}

func (sr *scrutinyRepository) migrateM20260411000000(tx *gorm.DB) error {
	// Remove any duplicate overrides, keeping the row with the lowest id
	// for each (protocol, attribute_id, wwn) combination.
	if err := tx.Exec(`
		DELETE FROM attribute_overrides
		WHERE id NOT IN (
			SELECT MIN(id)
			FROM attribute_overrides
			GROUP BY protocol, attribute_id, wwn
		)
	`).Error; err != nil {
		return fmt.Errorf("failed to remove duplicate attribute overrides: %w", err)
	}
	// Drop the existing non-unique composite index so we can replace it.
	if err := tx.Exec("DROP INDEX IF EXISTS idx_override_lookup").Error; err != nil {
		return fmt.Errorf("failed to drop old attribute_overrides index: %w", err)
	}
	// Create a unique composite index to prevent future duplicates.
	if err := tx.Exec("CREATE UNIQUE INDEX idx_override_lookup ON attribute_overrides (protocol, attribute_id, wwn)").Error; err != nil {
		return fmt.Errorf("failed to create unique attribute_overrides index: %w", err)
	}
	return nil
}

func (sr *scrutinyRepository) migrateM20260413000000(tx *gorm.DB) error {
	var defaultSettings = []m20220716214900.Setting{
		{
			SettingKeyName:        "metrics.uptime_kuma_enabled",
			SettingKeyDescription: "Enable Uptime Kuma push monitor (true | false)",
			SettingDataType:       "bool",
			SettingValueBool:      false,
		},
		{
			SettingKeyName:        "metrics.uptime_kuma_push_url",
			SettingKeyDescription: "Uptime Kuma push monitor URL",
			SettingDataType:       "string",
			SettingValueString:    "",
		},
		{
			SettingKeyName:        "metrics.uptime_kuma_interval_seconds",
			SettingKeyDescription: "Seconds between Uptime Kuma pushes (default: 60)",
			SettingDataType:       "numeric",
			SettingValueNumeric:   60,
		},
	}
	return tx.Create(&defaultSettings).Error
}

func (sr *scrutinyRepository) migrateM20260414000000(tx *gorm.DB) error {
	// Step 1: Purge any soft-deleted rows so they don't block future inserts.
	if err := tx.Exec(`DELETE FROM attribute_overrides WHERE deleted_at IS NOT NULL`).Error; err != nil {
		return fmt.Errorf("failed to purge soft-deleted attribute overrides: %w", err)
	}

	// Step 2: Recreate table without deleted_at column (SQLite lacks DROP COLUMN on older versions).
	createSQL := `CREATE TABLE attribute_overrides_new (
id INTEGER PRIMARY KEY AUTOINCREMENT,
created_at DATETIME,
updated_at DATETIME,
protocol TEXT NOT NULL,
attribute_id TEXT NOT NULL,
wwn TEXT DEFAULT '',
action TEXT DEFAULT '',
status TEXT DEFAULT '',
warn_above INTEGER,
fail_above INTEGER,
source TEXT DEFAULT ui
)`
	if err := tx.Exec(createSQL).Error; err != nil {
		return fmt.Errorf("failed to create attribute_overrides_new: %w", err)
	}

	// Step 3: Copy live data (deleted_at rows already purged in step 1).
	copySQL := `INSERT INTO attribute_overrides_new (
		id, created_at, updated_at,
		protocol, attribute_id, wwn,
		action, status, warn_above, fail_above, source
	) SELECT
		id, created_at, updated_at,
		protocol, attribute_id, wwn,
		action, status, warn_above, fail_above, source
	FROM attribute_overrides`
	if err := tx.Exec(copySQL).Error; err != nil {
		return fmt.Errorf("failed to copy attribute_overrides data: %w", err)
	}

	// Step 4: Swap tables.
	if err := tx.Exec("DROP TABLE attribute_overrides").Error; err != nil {
		return fmt.Errorf("failed to drop old attribute_overrides table: %w", err)
	}
	if err := tx.Exec("ALTER TABLE attribute_overrides_new RENAME TO attribute_overrides").Error; err != nil {
		return fmt.Errorf("failed to rename attribute_overrides_new: %w", err)
	}

	// Step 5: Recreate the unique composite index.
	if err := tx.Exec("CREATE UNIQUE INDEX idx_override_lookup ON attribute_overrides (protocol, attribute_id, wwn)").Error; err != nil {
		return fmt.Errorf("failed to create unique attribute_overrides index: %w", err)
	}

	return nil
}

func (sr *scrutinyRepository) migrateM20260508000000(tx *gorm.DB) error {
	createSQL := `CREATE TABLE devices_new (
device_id TEXT PRIMARY KEY,
wwn TEXT,
created_at DATETIME,
updated_at DATETIME,
deleted_at DATETIME,
device_name TEXT,
device_uuid TEXT,
device_serial_id TEXT,
device_label TEXT,
manufacturer TEXT,
model_name TEXT,
interface_type TEXT,
interface_speed TEXT,
serial_number TEXT,
firmware TEXT,
rotation_speed INTEGER,
capacity INTEGER,
form_factor TEXT,
smart_support TEXT,
device_protocol TEXT,
device_type TEXT,
label TEXT,
host_id TEXT,
collector_version TEXT,
smart_display_mode TEXT DEFAULT scrutiny,
device_status INTEGER,
has_forced_failure NUMERIC DEFAULT 0,
archived NUMERIC,
muted NUMERIC,
missed_ping_timeout_override INTEGER DEFAULT 0
)`
	if err := tx.Exec(createSQL).Error; err != nil {
		return fmt.Errorf("failed to create devices_new for smart_support migration: %w", err)
	}

	copySQL := `INSERT INTO devices_new (
		device_id, wwn, created_at, updated_at, deleted_at,
		device_name, device_uuid, device_serial_id, device_label,
		manufacturer, model_name, interface_type, interface_speed,
		serial_number, firmware, rotation_speed, capacity,
		form_factor, smart_support, device_protocol, device_type,
		label, host_id, collector_version, smart_display_mode,
		device_status, has_forced_failure, archived, muted,
		missed_ping_timeout_override
	) SELECT
		device_id, wwn, created_at, updated_at, deleted_at,
		device_name, device_uuid, device_serial_id, device_label,
		manufacturer, model_name, interface_type, interface_speed,
		serial_number, firmware, rotation_speed, capacity,
		form_factor,
		CASE
			WHEN smart_support IS NULL THEN '{"available":false}'
			WHEN typeof(smart_support) IN ('integer', 'real') THEN
				CASE WHEN CAST(smart_support AS INTEGER) <> 0 THEN '{"available":true}' ELSE '{"available":false}' END
			WHEN lower(trim(CAST(smart_support AS TEXT))) IN ('true', '1') THEN '{"available":true}'
			WHEN lower(trim(CAST(smart_support AS TEXT))) IN ('false', '0', '') THEN '{"available":false}'
			ELSE CAST(smart_support AS TEXT)
		END,
		device_protocol, device_type,
		label, host_id, collector_version, smart_display_mode,
		device_status, has_forced_failure, archived, muted,
		missed_ping_timeout_override
	FROM devices`
	if err := tx.Exec(copySQL).Error; err != nil {
		return fmt.Errorf("failed to copy devices for smart_support migration: %w", err)
	}

	if err := tx.Exec("DROP TABLE devices").Error; err != nil {
		return fmt.Errorf("failed to drop devices during smart_support migration: %w", err)
	}
	if err := tx.Exec("ALTER TABLE devices_new RENAME TO devices").Error; err != nil {
		return fmt.Errorf("failed to rename devices during smart_support migration: %w", err)
	}
	// Plain, not unique: see m20260401000000 step 5 and m20260914000000.
	if err := tx.Exec("CREATE INDEX idx_devices_wwn ON devices(wwn)").Error; err != nil {
		return fmt.Errorf("failed to recreate idx_devices_wwn: %w", err)
	}
	if err := tx.Exec("CREATE INDEX idx_devices_deleted_at ON devices(deleted_at)").Error; err != nil {
		return fmt.Errorf("failed to recreate idx_devices_deleted_at: %w", err)
	}

	return tx.AutoMigrate(&m20260508000000.Device{})
}

func (sr *scrutinyRepository) migrateM20260523000000(tx *gorm.DB) error {
	if tx.Migrator().HasColumn(&m20260523000000.Device{}, "model_family") {
		return tx.AutoMigrate(&m20260523000000.Device{})
	}
	if err := tx.Exec("ALTER TABLE devices ADD COLUMN model_family TEXT").Error; err != nil {
		return fmt.Errorf("failed to add model_family column: %w", err)
	}

	return tx.AutoMigrate(&m20260523000000.Device{})
}

func (sr *scrutinyRepository) migrateM20260524000000(tx *gorm.DB) error {
	var count int64
	if err := tx.Model(&m20220716214900.Setting{}).Where("setting_key_name = ?", "metrics.consumer_drive_profiles_enabled").Count(&count).Error; err != nil {
		return err
	}
	if count > 0 {
		return nil
	}

	defaultSetting := m20220716214900.Setting{
		SettingKeyName:        "metrics.consumer_drive_profiles_enabled",
		SettingKeyDescription: "Enable consumer ATA model-family SMART profile overrides for status and replacement-risk scoring (true | false)",
		SettingDataType:       "bool",
		SettingValueBool:      true,
	}
	return tx.Create(&defaultSetting).Error
}

func (sr *scrutinyRepository) migrateM20260528000000(tx *gorm.DB) error {
	return tx.Exec(`
		DELETE FROM devices
		WHERE (device_name IS NULL OR TRIM(device_name) = '')
		  AND (model_name  IS NULL OR TRIM(model_name)  = '')
		  AND (serial_number IS NULL OR TRIM(serial_number) = '')
		  AND (wwn IS NULL OR TRIM(wwn) = '')
	`).Error
}

func (sr *scrutinyRepository) migrateM20260609000000(tx *gorm.DB) error {
	var defaultSettings = []m20220716214900.Setting{
		{
			SettingKeyName:        "navigation.show_zfs_pools",
			SettingKeyDescription: "Whether to show the ZFS Pools navigation link (true | false)",
			SettingDataType:       "bool",
			SettingValueBool:      true,
		},
		{
			SettingKeyName:        "navigation.show_mdadm",
			SettingKeyDescription: "Whether to show the MDADM RAID navigation link (true | false)",
			SettingDataType:       "bool",
			SettingValueBool:      true,
		},
		{
			SettingKeyName:        "navigation.show_btrfs",
			SettingKeyDescription: "Whether to show the Btrfs navigation link (true | false)",
			SettingDataType:       "bool",
			SettingValueBool:      true,
		},
		{
			SettingKeyName:        "navigation.show_workload",
			SettingKeyDescription: "Whether to show the Workload navigation link (true | false)",
			SettingDataType:       "bool",
			SettingValueBool:      true,
		},
	}
	return tx.Create(&defaultSettings).Error
}

func (sr *scrutinyRepository) migrateG20220802211500(tx *gorm.DB) error {
	//shrink the Database (maybe necessary after 20220503113100)
	if err := tx.Exec("VACUUM;").Error; err != nil {
		return err
	}
	return nil
}

func (sr *scrutinyRepository) ensureDeviceModelFamilyColumn() error {
	if sr.gormClient.Migrator().HasColumn(&models.Device{}, "model_family") {
		return nil
	}

	if err := sr.gormClient.Exec("ALTER TABLE devices ADD COLUMN model_family TEXT").Error; err != nil {
		return fmt.Errorf("failed to self-heal missing devices.model_family column: %w", err)
	}

	return sr.gormClient.AutoMigrate(&models.Device{})
}

// helpers

// When adding data to influxdb, an error may be returned if the data point is outside the range of the retention policy.
// This function will ignore retention policy errors, and allow the migration to continue.
func (sr *scrutinyRepository) ignorePastRetentionPolicyError(err error) error {
	var influxDbWriteError *http.Error
	if errors.As(err, &influxDbWriteError) {
		if influxDbWriteError.StatusCode == 422 {
			sr.logger.Infoln("ignoring error: attempted to writePoint past retention period duration")
			return nil
		}
	}
	return err
}

// Deprecated
func m20201107210306_FromPreInfluxDBTempCreatePostInfluxDBTemp(preDevice m20201107210306.Device, preSmartResult m20201107210306.Smart) (error, measurements.SmartTemperature) {
	//extract temperature data for every datapoint
	postSmartTemp := measurements.SmartTemperature{
		Date: preSmartResult.TestDate,
		Temp: preSmartResult.Temp,
	}

	return nil, postSmartTemp
}

// Deprecated
func m20201107210306_FromPreInfluxDBSmartResultsCreatePostInfluxDBSmartResults(database *gorm.DB, preDevice m20201107210306.Device, preSmartResult m20201107210306.Smart) (error, measurements.Smart) {
	//create a measurements.Smart object (which we will then push to the InfluxDB)
	postDeviceSmartData := measurements.Smart{
		Date:            preSmartResult.TestDate,
		DeviceWWN:       preDevice.WWN,
		DeviceProtocol:  preDevice.DeviceProtocol,
		Temp:            preSmartResult.Temp,
		PowerOnHours:    preSmartResult.PowerOnHours,
		PowerCycleCount: preSmartResult.PowerCycleCount,

		// this needs to be populated using measurements.Smart.ProcessAtaSmartInfo, ProcessScsiSmartInfo or ProcessNvmeSmartInfo
		// because those functions will take into account thresholds (which we didn't consider correctly previously)
		Attributes: map[string]measurements.SmartAttribute{},
	}

	result := database.Preload("AtaAttributes").Preload("NvmeAttributes").Preload("ScsiAttributes").Find(&preSmartResult)
	if result.Error != nil {
		return result.Error, postDeviceSmartData
	}

	if preDevice.IsAta() {
		postDeviceSmartData.ProcessAtaSmartInfo(nil, "", preDevice.ModelName, preDevice.RotationSpeed == 0, buildLegacyAtaAttributesTable(&preSmartResult))

	} else if preDevice.IsNvme() {
		postDeviceSmartData.ProcessNvmeSmartInfo(nil, buildLegacyNvmeHealthLog(&preSmartResult))

	} else if preDevice.IsScsi() {
		defectList, errorLog := buildLegacyScsiErrorLog(&preSmartResult)
		postDeviceSmartData.ProcessScsiSmartInfo(nil, defectList, &errorLog)
	} else {
		return fmt.Errorf("unknown device protocol: %s", preDevice.DeviceProtocol), postDeviceSmartData
	}

	return nil, postDeviceSmartData
}

// buildLegacyAtaAttributesTable converts pre-InfluxDB ATA attributes into the collector table form.
func buildLegacyAtaAttributesTable(preSmartResult *m20201107210306.Smart) []collector.AtaSmartAttributesTableItem {
	preAtaSmartAttributesTable := []collector.AtaSmartAttributesTableItem{}
	for _, preAtaAttribute := range preSmartResult.AtaAttributes {
		preAtaSmartAttributesTable = append(preAtaSmartAttributesTable, collector.AtaSmartAttributesTableItem{
			ID:         preAtaAttribute.AttributeId,
			Name:       preAtaAttribute.Name,
			Value:      int64(preAtaAttribute.Value),
			Worst:      int64(preAtaAttribute.Worst),
			Thresh:     int64(preAtaAttribute.Threshold),
			WhenFailed: preAtaAttribute.WhenFailed,
			Flags: struct {
				Value         int    `json:"value"`
				String        string `json:"string"`
				Prefailure    bool   `json:"prefailure"`
				UpdatedOnline bool   `json:"updated_online"`
				Performance   bool   `json:"performance"`
				ErrorRate     bool   `json:"error_rate"`
				EventCount    bool   `json:"event_count"`
				AutoKeep      bool   `json:"auto_keep"`
			}{
				Value:         0,
				String:        "",
				Prefailure:    false,
				UpdatedOnline: false,
				Performance:   false,
				ErrorRate:     false,
				EventCount:    false,
				AutoKeep:      false,
			},
			Raw: struct {
				Value  int64  `json:"value"`
				String string `json:"string"`
			}{
				Value:  preAtaAttribute.RawValue,
				String: preAtaAttribute.RawString,
			},
		})
	}
	return preAtaSmartAttributesTable
}

// buildLegacyNvmeHealthLog converts pre-InfluxDB NVMe attributes into the collector health log.
func buildLegacyNvmeHealthLog(preSmartResult *m20201107210306.Smart) collector.NvmeSmartHealthInformationLog {
	postNvmeSmartHealthInformation := collector.NvmeSmartHealthInformationLog{}

	for _, preNvmeAttribute := range preSmartResult.NvmeAttributes {
		switch preNvmeAttribute.AttributeId {
		case "critical_warning":
			postNvmeSmartHealthInformation.CriticalWarning = int64(preNvmeAttribute.Value)
		case "temperature":
			postNvmeSmartHealthInformation.Temperature = int64(preNvmeAttribute.Value)
		case "available_spare":
			postNvmeSmartHealthInformation.AvailableSpare = int64(preNvmeAttribute.Value)
		case "available_spare_threshold":
			postNvmeSmartHealthInformation.AvailableSpareThreshold = int64(preNvmeAttribute.Value)
		case "percentage_used":
			postNvmeSmartHealthInformation.PercentageUsed = int64(preNvmeAttribute.Value)
		case "data_units_read":
			postNvmeSmartHealthInformation.DataUnitsWritten = int64(preNvmeAttribute.Value)
		case "data_units_written":
			postNvmeSmartHealthInformation.DataUnitsWritten = int64(preNvmeAttribute.Value)
		case "host_reads":
			postNvmeSmartHealthInformation.HostReads = int64(preNvmeAttribute.Value)
		case "host_writes":
			postNvmeSmartHealthInformation.HostWrites = int64(preNvmeAttribute.Value)
		case "controller_busy_time":
			postNvmeSmartHealthInformation.ControllerBusyTime = int64(preNvmeAttribute.Value)
		case "power_cycles":
			postNvmeSmartHealthInformation.PowerCycles = int64(preNvmeAttribute.Value)
		case "power_on_hours":
			postNvmeSmartHealthInformation.PowerOnHours = int64(preNvmeAttribute.Value)
		case "unsafe_shutdowns":
			postNvmeSmartHealthInformation.UnsafeShutdowns = int64(preNvmeAttribute.Value)
		case "media_errors":
			postNvmeSmartHealthInformation.MediaErrors = int64(preNvmeAttribute.Value)
		case "num_err_log_entries":
			postNvmeSmartHealthInformation.NumErrLogEntries = int64(preNvmeAttribute.Value)
		case "warning_temp_time":
			postNvmeSmartHealthInformation.WarningTempTime = int64(preNvmeAttribute.Value)
		case "critical_comp_time":
			postNvmeSmartHealthInformation.CriticalCompTime = int64(preNvmeAttribute.Value)
		}
	}

	return postNvmeSmartHealthInformation
}

// buildLegacyScsiErrorLog converts pre-InfluxDB SCSI attributes into the grown-defect count and
// collector error-counter log.
func buildLegacyScsiErrorLog(preSmartResult *m20201107210306.Smart) (int64, collector.ScsiErrorCounterLog) {
	var postScsiGrownDefectList int64
	var postScsiErrorCounterLog collector.ScsiErrorCounterLog

	for _, preScsiAttribute := range preSmartResult.ScsiAttributes {
		switch preScsiAttribute.AttributeId {
		case "scsi_grown_defect_list":
			postScsiGrownDefectList = int64(preScsiAttribute.Value)
		case "read.errors_corrected_by_eccfast":
			postScsiErrorCounterLog.Read.ErrorsCorrectedByEccfast = int64(preScsiAttribute.Value)
		case "read.errors_corrected_by_eccdelayed":
			postScsiErrorCounterLog.Read.ErrorsCorrectedByEccdelayed = int64(preScsiAttribute.Value)
		case "read.errors_corrected_by_rereads_rewrites":
			postScsiErrorCounterLog.Read.ErrorsCorrectedByRereadsRewrites = int64(preScsiAttribute.Value)
		case "read.total_errors_corrected":
			postScsiErrorCounterLog.Read.TotalErrorsCorrected = int64(preScsiAttribute.Value)
		case "read.correction_algorithm_invocations":
			postScsiErrorCounterLog.Read.CorrectionAlgorithmInvocations = int64(preScsiAttribute.Value)
		case "read.total_uncorrected_errors":
			postScsiErrorCounterLog.Read.TotalUncorrectedErrors = int64(preScsiAttribute.Value)
		case "write.errors_corrected_by_eccfast":
			postScsiErrorCounterLog.Write.ErrorsCorrectedByEccfast = int64(preScsiAttribute.Value)
		case "write.errors_corrected_by_eccdelayed":
			postScsiErrorCounterLog.Write.ErrorsCorrectedByEccdelayed = int64(preScsiAttribute.Value)
		case "write.errors_corrected_by_rereads_rewrites":
			postScsiErrorCounterLog.Write.ErrorsCorrectedByRereadsRewrites = int64(preScsiAttribute.Value)
		case "write.total_errors_corrected":
			postScsiErrorCounterLog.Write.TotalErrorsCorrected = int64(preScsiAttribute.Value)
		case "write.correction_algorithm_invocations":
			postScsiErrorCounterLog.Write.CorrectionAlgorithmInvocations = int64(preScsiAttribute.Value)
		case "write.total_uncorrected_errors":
			postScsiErrorCounterLog.Write.TotalUncorrectedErrors = int64(preScsiAttribute.Value)
		}
	}
	return postScsiGrownDefectList, postScsiErrorCounterLog
}

// migrateM20260701000000 seeds the consumer drive profile family denylist setting (#552).
func (sr *scrutinyRepository) migrateM20260701000000(tx *gorm.DB) error {
	var count int64
	if err := tx.Model(&m20220716214900.Setting{}).Where("setting_key_name = ?", "metrics.consumer_drive_profiles_denylist").Count(&count).Error; err != nil {
		return err
	}
	if count > 0 {
		return nil
	}

	defaultSetting := m20220716214900.Setting{
		SettingKeyName:        "metrics.consumer_drive_profiles_denylist",
		SettingKeyDescription: "Comma-separated consumer drive profile families excluded from profile matching (empty = none)",
		SettingDataType:       "string",
		SettingValueString:    "",
	}
	return tx.Create(&defaultSetting).Error
}

// Existing rows have no reliable epoch or controller position. Preserve their
// raw values and IDs; the next collection can supply chronology for matching rows.
func migrateSelfTestChronology(tx *gorm.DB) error {
	if err := tx.Exec("DROP INDEX IF EXISTS idx_device_self_tests_identity").Error; err != nil {
		return err
	}
	if err := tx.Exec("DROP INDEX IF EXISTS idx_device_self_tests_history").Error; err != nil {
		return err
	}
	return tx.AutoMigrate(&models.DeviceSelfTest{})
}

// Keep an existing canonical value if an installation already repaired the key.
func migrateTemperatureStorageKey(tx *gorm.DB) error {
	const legacyKey = "store_temperature_history"
	const canonicalKey = "collector.store_temperature_history"
	var count int64
	if err := tx.Model(&models.SettingEntry{}).Where("setting_key_name = ?", canonicalKey).Count(&count).Error; err != nil {
		return err
	}
	if count > 0 {
		return tx.Unscoped().Where("setting_key_name = ?", legacyKey).Delete(&models.SettingEntry{}).Error
	}
	return tx.Model(&models.SettingEntry{}).Where("setting_key_name = ?", legacyKey).Update("setting_key_name", canonicalKey).Error
}

func migrateTemperatureNotificationSettings(tx *gorm.DB) error {
	entries := []models.SettingEntry{
		{SettingKeyName: "metrics.notify_on_temperature", SettingKeyDescription: "Notify when drive temperature stays at or above the threshold", SettingDataType: "bool", SettingValueBool: false},
		{SettingKeyName: "metrics.temperature_threshold_celsius", SettingKeyDescription: "Temperature notification threshold in Celsius", SettingDataType: "numeric", SettingValueNumeric: models.DefaultTemperatureThresholdCelsius},
		{SettingKeyName: "metrics.temperature_duration_minutes", SettingKeyDescription: "Sustained hot duration in minutes (0 = immediate)", SettingDataType: "numeric", SettingValueNumeric: models.DefaultTemperatureDurationMinutes},
	}
	for _, entry := range entries {
		if err := tx.Where("setting_key_name = ?", entry.SettingKeyName).FirstOrCreate(&entry).Error; err != nil {
			return err
		}
	}
	return nil
}

// migrateFilesystemUsageThresholdSetting seeds the Btrfs and ZFS usage alert
// threshold row. SaveSettings only updates rows that exist, so without this
// row a saved threshold lives only in memory until the next restart.
func migrateFilesystemUsageThresholdSetting(tx *gorm.DB) error {
	entry := models.SettingEntry{
		SettingKeyName:        "metrics.filesystem_usage_threshold_percent",
		SettingKeyDescription: "Notify when Btrfs or ZFS usage reaches this percent (0 = disabled)",
		SettingDataType:       "numeric",
		SettingValueNumeric:   0,
	}
	return tx.Where("setting_key_name = ?", entry.SettingKeyName).FirstOrCreate(&entry).Error
}

// migrateAutoArchiveSetting seeds the auto-archive setting so SaveSettings has a row to update.
func migrateAutoArchiveSetting(tx *gorm.DB) error {
	entry := models.SettingEntry{
		SettingKeyName:        "metrics.auto_archive_stale_days",
		SettingKeyDescription: "Archive a device that has not reported for this many days (0 = disabled)",
		SettingDataType:       "numeric",
		SettingValueNumeric:   0,
	}
	return tx.Where("setting_key_name = ?", entry.SettingKeyName).FirstOrCreate(&entry).Error
}

// migrateSelfTestMaxAgeSetting seeds the self-test age limit so SaveSettings has a row to update.
func migrateSelfTestMaxAgeSetting(tx *gorm.DB) error {
	entry := models.SettingEntry{
		SettingKeyName:        "metrics.self_test_max_age_days",
		SettingKeyDescription: "Warn when the last completed short or long self-test is older than this many days of power-on time (0 = disabled)",
		SettingDataType:       "numeric",
		SettingValueNumeric:   0,
	}
	return tx.Where("setting_key_name = ?", entry.SettingKeyName).FirstOrCreate(&entry).Error
}

// migrateMissingSettings seeds the settings that shipped without a row.
// SaveSettings only updates existing rows, so changes to them were lost on restart.
func migrateMissingSettings(tx *gorm.DB) error {
	entries := []models.SettingEntry{
		{
			SettingKeyName:        "time_format",
			SettingKeyDescription: "Time format (12 | 24)",
			SettingDataType:       "string",
			SettingValueString:    "24",
		},
		{
			SettingKeyName:        "metrics.notify_on_replacement_risk",
			SettingKeyDescription: "Notify when a drive reaches the replacement risk category (true | false)",
			SettingDataType:       "bool",
			SettingValueBool:      false,
		},
		{
			SettingKeyName:        "metrics.replacement_risk_notify_category",
			SettingKeyDescription: "Lowest replacement risk category that triggers a notification",
			SettingDataType:       "string",
			SettingValueString:    "replace_soon",
		},
	}
	for i := range entries {
		if err := tx.Where("setting_key_name = ?", entries[i].SettingKeyName).FirstOrCreate(&entries[i]).Error; err != nil {
			return err
		}
	}
	return nil
}

// schemaMigrations is the full relational migration history, in order.
func (sr *scrutinyRepository) schemaMigrations(ctx context.Context) []*gormigrate.Migration {
	return []*gormigrate.Migration{
		{
			ID: "20201107210306", // v0.3.13 (pre-influxdb schema). 9fac3c6308dc6cb6cd5bbc43a68cd93e8fb20b87
			Migrate: func(tx *gorm.DB) error {
				// it's a good practice to copy the struct inside the function,

				return tx.AutoMigrate(
					&m20201107210306.Device{},
					&m20201107210306.Smart{},
					&m20201107210306.SmartAtaAttribute{},
					&m20201107210306.SmartNvmeAttribute{},
					&m20201107210306.SmartNvmeAttribute{},
				)
			},
		},
		{
			ID: "20220503113100", // backwards compatible - influxdb schema
			Migrate: func(tx *gorm.DB) error {
				return sr.migrateSmartDataToInfluxDB(ctx, tx)
			},
		},
		{
			ID: "20220503120000", // cleanup - v0.4.0 - influxdb schema
			Migrate: func(tx *gorm.DB) error {
				return sr.migrate20220503120000(tx)
			},
		},
		{
			ID: "m20220509170100", // addl udev device data
			Migrate: func(tx *gorm.DB) error {

				//migrate the device database.
				// adding addl columns (device_label, device_uuid, device_serial_id)
				return tx.AutoMigrate(m20220509170100.Device{})
			},
		},
		{
			ID: "m20220709181300",
			Migrate: func(tx *gorm.DB) error {

				// delete devices with empty `wwn` field (they are impossible to delete manually), and are invalid.
				return tx.Where("wwn = ?", "").Delete(&models.Device{}).Error
			},
		},
		{
			ID: "m20220716214900", // add settings table.
			Migrate: func(tx *gorm.DB) error {

				// adding the settings table.
				err := tx.AutoMigrate(m20220716214900.Setting{})
				if err != nil {
					return err
				}
				//add defaults.

				var defaultSettings = []m20220716214900.Setting{
					{
						SettingKeyName:        "theme",
						SettingKeyDescription: "Frontend theme ('light' | 'dark' | 'system')",
						SettingDataType:       "string",
						SettingValueString:    "system", // options: 'light' | 'dark' | 'system'
					},
					{
						SettingKeyName:        "layout",
						SettingKeyDescription: "Frontend layout ('material')",
						SettingDataType:       "string",
						SettingValueString:    "material",
					},
					{
						SettingKeyName:        "dashboard_display",
						SettingKeyDescription: "Frontend device display title ('name' | 'serial_id' | 'uuid' | 'label')",
						SettingDataType:       "string",
						SettingValueString:    "name",
					},
					{
						SettingKeyName:        "dashboard_sort",
						SettingKeyDescription: "Frontend device sort by ('status' | 'title' | 'age')",
						SettingDataType:       "string",
						SettingValueString:    "status",
					},
					{
						SettingKeyName:        "temperature_unit",
						SettingKeyDescription: "Frontend temperature unit ('celsius' | 'fahrenheit')",
						SettingDataType:       "string",
						SettingValueString:    "celsius",
					},
					{
						SettingKeyName:        "file_size_si_units",
						SettingKeyDescription: "File size in SI units (true | false)",
						SettingDataType:       "bool",
						SettingValueBool:      false,
					},
					{
						SettingKeyName:        "line_stroke",
						SettingKeyDescription: "Temperature chart line stroke ('smooth' | 'straight' | 'stepline')",
						SettingDataType:       "string",
						SettingValueString:    "smooth",
					},
					{
						SettingKeyName:        "metrics.notify_level",
						SettingKeyDescription: "Determines which device status will cause a notification (fail or warn)",
						SettingDataType:       "numeric",
						SettingValueNumeric:   int(pkg.MetricsNotifyLevelFail), // options: 'fail' or 'warn'
					},
					{
						SettingKeyName:        "metrics.status_filter_attributes",
						SettingKeyDescription: "Determines which attributes should impact device status",
						SettingDataType:       "numeric",
						SettingValueNumeric:   int(pkg.MetricsStatusFilterAttributesAll), // options: 'all' or  'critical'
					},
					{
						SettingKeyName:        "metrics.status_threshold",
						SettingKeyDescription: "Determines which threshold should impact device status",
						SettingDataType:       "numeric",
						SettingValueNumeric:   int(pkg.MetricsStatusThresholdBoth), // options: 'scrutiny', 'smart', 'both'
					},
				}
				return tx.Create(&defaultSettings).Error
			},
		},
		{
			ID: "m20221115214900", // add line_stroke setting.
			Migrate: func(tx *gorm.DB) error {
				return sr.migrateM20221115214900(tx)
			},
		},
		{
			ID: "m20231123123300", // add repeat_notifications setting.
			Migrate: func(tx *gorm.DB) error {
				return sr.migrateM20231123123300(tx)
			},
		},
		{
			ID: "m20240722082740", // add powered_on_hours_unit setting.
			Migrate: func(tx *gorm.DB) error {
				return sr.migrateM20240722082740(tx)
			},
		},
		{
			ID: "m20250221084400", // add archived to device data
			Migrate: func(tx *gorm.DB) error {

				//migrate the device database.
				// adding column (archived)
				return tx.AutoMigrate(m20250221084400.Device{})
			},
		},
		{
			ID: "m20250609210800", // add retrieve_sct_history setting.
			Migrate: func(tx *gorm.DB) error {
				return sr.migrateM20250609210800(tx)
			},
		},
		{
			ID: "m20251108044508", // add muted to device data
			Migrate: func(tx *gorm.DB) error {
				//migrate the device database.
				// adding column (muted)
				return tx.AutoMigrate(m20251108044508.Device{})
			},
		},
		{
			ID: "m20260108000000", // add ZFS pool and vdev tables
			Migrate: func(tx *gorm.DB) error {
				// Create ZFS pool and vdev tables
				return tx.AutoMigrate(
					&m20260108000000.ZFSPool{},
					&m20260108000000.ZFSVdev{},
				)
			},
		},
		{
			ID: "m20260122000000", // add attribute_overrides table for UI-configurable SMART overrides
			Migrate: func(tx *gorm.DB) error {
				return tx.AutoMigrate(&m20260122000000.AttributeOverride{})
			},
		},
		{
			ID: "m20260124000000", // add missed ping notification settings
			Migrate: func(tx *gorm.DB) error {
				return sr.migrateM20260124000000(tx)
			},
		},
		{
			ID: "m20260129000000", // add smart_display_mode to device data
			Migrate: func(tx *gorm.DB) error {
				// adding column (smart_display_mode)
				return tx.AutoMigrate(m20260129000000.Device{})
			},
		},
		{
			ID: "m20260131000000", // add has_forced_failure to device data
			Migrate: func(tx *gorm.DB) error {
				// adding column (has_forced_failure)
				return tx.AutoMigrate(m20260131000000.Device{})
			},
		},
		{
			ID: "m20260202000000", // add collector_version to device data
			Migrate: func(tx *gorm.DB) error {
				// adding column (collector_version)
				return tx.AutoMigrate(m20260202000000.Device{})
			},
		},
		{
			ID: "m20260207000000", // add heartbeat notification settings
			Migrate: func(tx *gorm.DB) error {
				return sr.migrateM20260207000000(tx)
			},
		},
		{
			ID: "m20260217000000", // add scheduled report settings
			Migrate: func(tx *gorm.DB) error {
				return sr.migrateM20260217000000(tx)
			},
		},
		{
			ID: "m20260219000000", // add scheduler last-run timestamp settings
			Migrate: func(tx *gorm.DB) error {
				return sr.migrateM20260219000000(tx)
			},
		},
		{
			ID: "m20260225000000", // add api_tokens table for authentication
			Migrate: func(tx *gorm.DB) error {
				return tx.AutoMigrate(&m20260225000000.ApiToken{})
			},
		},
		{
			ID: "m20260226000000", // add notify_urls table for UI-configurable notification endpoints
			Migrate: func(tx *gorm.DB) error {
				return tx.AutoMigrate(&m20260226000000.NotifyUrl{})
			},
		},
		{
			ID: "m20260301000000", // add notification cooldown, quiet hours, and per-device timeout override
			Migrate: func(tx *gorm.DB) error {
				return sr.migrateM20260301000000(tx)
			},
		},
		{
			ID: "m20260315000000", // add device_id (UUIDv5) column and backfill existing devices
			Migrate: func(tx *gorm.DB) error {
				return sr.migrateM20260315000000(tx)
			},
		},
		{
			ID: "m20260401000000", // swap primary key from wwn to device_id
			Migrate: func(tx *gorm.DB) error {
				return sr.migrateM20260401000000(tx)
			},
		},
		// Rebuild idx_devices_wwn as a plain index. m20260401000000 and
		// m20260508000000 once created it UNIQUE, which made INSERT fail for devices
		// sharing a non-empty WWN (e.g. multiple disks reporting
		// 0x0000000000000000) and aborted the chain on an AnalogJ 0.9.x database that
		// already held two rows for one drive. Both now create the plain index, so
		// this entry and m20260914000000 are no-ops for a fresh run and still repair
		// a database that applied the earlier UNIQUE definition.
		// Fixes: https://github.com/Staros-Labs/scrutiny/issues/314
		// Fixes: https://github.com/Starosdev/scrutiny/issues/1056
		{
			ID: "m20260402000000",
			Migrate: func(tx *gorm.DB) error {
				return sr.migrateM20260402000000(tx)
			},
		},
		{
			ID: "m20260410000000", // add notify_on_collector_error setting
			Migrate: func(tx *gorm.DB) error {
				return sr.migrateM20260410000000(tx)
			},
		},
		{
			ID: "m20260411000000", // enforce unique constraint on (protocol, attribute_id, wwn) in attribute_overrides
			Migrate: func(tx *gorm.DB) error {
				return sr.migrateM20260411000000(tx)
			},
		},
		{
			ID: "m20260413000000", // add Uptime Kuma push monitor settings (#351)
			Migrate: func(tx *gorm.DB) error {
				return sr.migrateM20260413000000(tx)
			},
		},
		{
			ID: "m20260414000000", // remove soft-delete from attribute_overrides; drop deleted_at column
			Migrate: func(tx *gorm.DB) error {
				return sr.migrateM20260414000000(tx)
			},
		},
		{
			ID: "m20260421000000", // add mdadm_arrays table
			Migrate: func(tx *gorm.DB) error {
				return m20260421000000.Migrate(tx)
			},
		},
		{
			ID: "m20260508000000", // store device smart_support as structured JSON
			Migrate: func(tx *gorm.DB) error {
				return sr.migrateM20260508000000(tx)
			},
		},
		{
			ID: "m20260510000000", // add filesystem capacity snapshots and host visibility state
			Migrate: func(tx *gorm.DB) error {
				return tx.AutoMigrate(
					&m20260510000000.FilesystemCapacity{},
					&m20260510000000.FilesystemHostStatus{},
				)
			},
		},
		{
			ID: "m20260514000000", // add Btrfs filesystem and device tables
			Migrate: func(tx *gorm.DB) error {
				return tx.AutoMigrate(
					&m20260514000000.BtrfsFilesystem{},
					&m20260514000000.BtrfsDevice{},
				)
			},
		},
		{
			ID: "m20260516000000", // add per-device endurance overrides
			Migrate: func(tx *gorm.DB) error {
				return tx.AutoMigrate(&m20260516000000.DeviceEnduranceOverride{})
			},
		},
		{
			ID: "m20260523000000", // add model_family to devices
			Migrate: func(tx *gorm.DB) error {
				return sr.migrateM20260523000000(tx)
			},
		},
		{
			ID: "m20260524000000", // add consumer ATA profile override setting
			Migrate: func(tx *gorm.DB) error {
				return sr.migrateM20260524000000(tx)
			},
		},
		{
			ID: "m20260528000000", // remove orphan blank device rows (#567)
			// Devices with no identifying information (all of device_name, model_name,
			// serial_number, and wwn empty or NULL) are invalid and cannot be tracked
			// or removed via the UI. This migration removes any such rows that may have
			// been inserted by legacy collector runs or backfill migrations.
			Migrate: func(tx *gorm.DB) error {
				return sr.migrateM20260528000000(tx)
			},
		},
		{
			ID: "m20260608000000", // add heartbeat_enabled to notify_urls table
			Migrate: func(tx *gorm.DB) error {
				return tx.AutoMigrate(&m20260608000000.NotifyUrl{})
			},
		},
		{
			ID: "m20260609000000", // add navigation visibility settings (#588)
			Migrate: func(tx *gorm.DB) error {
				return sr.migrateM20260609000000(tx)
			},
		},
		{
			ID:      "m20260610000000", // add host_id column to mdadm_arrays table (#579)
			Migrate: m20260610000000.Migrate,
		},
		{
			ID:      "m20260616000000", // add ATA SMART self-test history table (#491)
			Migrate: m20260616000000.Migrate,
		},
		{
			ID: "m20260617000000", // add dashboard layout density settings (#471)
			Migrate: func(tx *gorm.DB) error {
				var defaultSettings = []m20220716214900.Setting{
					{
						SettingKeyName:        "dashboard_columns",
						SettingKeyDescription: "Maximum dashboard card columns on wide screens (2 | 3 | 4 | 5)",
						SettingDataType:       "numeric",
						SettingValueNumeric:   2,
					},
					{
						SettingKeyName:        "dashboard_density",
						SettingKeyDescription: "Dashboard card spacing density ('comfortable' | 'compact')",
						SettingDataType:       "string",
						SettingValueString:    "comfortable",
					},
				}
				return tx.Create(&defaultSettings).Error
			},
		},
		{
			ID:      "m20260701000000", // add consumer drive profile family denylist setting (#552)
			Migrate: sr.migrateM20260701000000,
		},
		{
			ID: "m20260728000000", // add dashboard page size setting (#682)
			Migrate: func(tx *gorm.DB) error {
				return tx.Create(&m20220716214900.Setting{
					SettingKeyName:        "dashboard_page_size",
					SettingKeyDescription: "Number of SMART dashboard devices per page (25 | 50 | 100 | 250)",
					SettingDataType:       "numeric",
					SettingValueNumeric:   25,
				}).Error
			},
		},
		{
			ID: "m20260729000000", // add temperature history storage setting (#683)
			Migrate: func(tx *gorm.DB) error {
				return tx.Create(&m20220716214900.Setting{
					SettingKeyName:        "store_temperature_history",
					SettingKeyDescription: "Store new temperature history points",
					SettingDataType:       "bool",
					SettingValueBool:      true,
				}).Error
			},
		},
		{
			ID: "m20260803000000", // repair AnalogJ/scrutiny 0.9.x device identity and history (#694)
			Migrate: func(tx *gorm.DB) error {
				return sr.migrateM20260803000000(ctx, tx)
			},
		},
		{
			ID: "m20260809000000", // add host-count dashboard page size setting (#674)
			Migrate: func(tx *gorm.DB) error {
				return tx.Create(&m20220716214900.Setting{
					SettingKeyName:        "dashboard_host_page_size",
					SettingKeyDescription: "Number of SMART dashboard hosts per page (5 | 10 | 25 | 50)",
					SettingDataType:       "numeric",
					SettingValueNumeric:   10,
				}).Error
			},
		},
		{
			ID: "m20260823000000", // add stable device selector to attribute overrides (#755)
			Migrate: func(tx *gorm.DB) error {
				if err := tx.Exec("ALTER TABLE attribute_overrides ADD COLUMN device_id TEXT NOT NULL DEFAULT ''").Error; err != nil {
					return fmt.Errorf("failed to add attribute override device_id: %w", err)
				}
				if err := tx.Exec("DROP INDEX IF EXISTS idx_override_lookup").Error; err != nil {
					return fmt.Errorf("failed to replace attribute override index: %w", err)
				}
				return tx.Exec("CREATE UNIQUE INDEX idx_override_lookup ON attribute_overrides (protocol, attribute_id, device_id, wwn)").Error
			},
		},
		{ID: "m20260905000000", Migrate: migrateSelfTestChronology},
		{
			ID: "m20260906000000", // add pinned_value to attribute overrides for acknowledge action (#775)
			Migrate: func(tx *gorm.DB) error {
				if err := tx.Exec("ALTER TABLE attribute_overrides ADD COLUMN pinned_value INTEGER").Error; err != nil {
					return fmt.Errorf("failed to add attribute override pinned_value: %w", err)
				}
				return nil
			},
		},
		{
			ID:      "m20260907000000", // add usable capacity columns to zfs_pools table (#754)
			Migrate: m20260907000000.Migrate,
		},
		{ID: "m20260908000000", Migrate: migrateTemperatureStorageKey},
		{ID: "m20260908000001", Migrate: migrateTemperatureNotificationSettings},
		{ID: "m20260910000000", Migrate: m20260910000000.Migrate},
		// device_id is the identity, and drives behind one controller or with
		// vendor-default WWNs can share a WWN (#851). m20260508000000 recreated
		// idx_devices_wwn as UNIQUE while rebuilding the devices table, undoing
		// m20260402000000; it now creates the plain index, so this entry only repairs
		// a database that applied that earlier definition.
		{ID: "m20260914000000", Migrate: func(tx *gorm.DB) error {
			return sr.migrateM20260402000000(tx)
		}},
		// Self-test history was keyed by WWN whenever a device had one, so drives sharing a
		// WWN shared one history (#851). Re-key existing rows by the device_id they were
		// written for; deviceSelfTestIdentity now returns device_id.
		{ID: "m20260914000001", Migrate: func(tx *gorm.DB) error {
			if !tx.Migrator().HasTable(&models.DeviceSelfTest{}) {
				return nil
			}
			return tx.Model(&models.DeviceSelfTest{}).
				Where("device_id <> ''").
				Update("device_identity", gorm.Expr("device_id")).Error
		}},
		{ID: "m20260924000000", Migrate: m20260924000000.Migrate},                // add scheduler_leases table (#880)
		{ID: "m20260925000000", Migrate: m20260925000000.Migrate},                // add notification_outbox table (#880)
		{ID: "m20260926000000", Migrate: migrateSettingsUniqueKey},               // one settings row per key, unique key (#889)
		{ID: "m20260930000000", Migrate: m20260930000000.Migrate},                // add btrfs statfs used/available columns
		{ID: "m20261002000000", Migrate: m20261002000000.Migrate},                // drop btrfs free_statfs column (#929)
		{ID: "m20261013000000", Migrate: m20261013000000.Migrate},                // drop legacy 'full' api_tokens.scope default (#965)
		{ID: "m20261013000001", Migrate: m20261013000001.Migrate},                // add devices.auto_archived (#965)
		{ID: "m20261027000000", Migrate: m20261027000000.Migrate},                // add filesystem_devices table (#470)
		{ID: "m20261105000000", Migrate: migrateFilesystemUsageThresholdSetting}, // seed the Btrfs/ZFS usage alert threshold (#1132)
		{ID: "m20261222000000", Migrate: migrateMissingSettings},                 // seed time format and replacement risk settings (#1220)
		{ID: "m20261223000000", Migrate: m20261223000000.Migrate},                // add devices.replacement_risk_score (#1260)
		{ID: "m20261225000000", Migrate: m20261225000000.Migrate},                // add acknowledged_errors to zfs_pools and btrfs_filesystems (#1136)
		{ID: "m20261226000000", Migrate: migrateAutoArchiveSetting},              // seed the auto-archive setting (#973)
		{ID: "m20261227000000", Migrate: m20261227000000.Migrate},                // add device_error_logs table (#919)
		{ID: "m20261228000000", Migrate: migrateSelfTestMaxAgeSetting},           // seed the self-test age limit (#1322)
	}
}

// migrationLockKey identifies the PostgreSQL advisory lock that serializes migrations.
const migrationLockKey int64 = 0x5343525554494e59 // "SCRUTINY"

// migratePostgres migrates a PostgreSQL database. A new database gets the baseline schema and
// default settings, and every migration in the history is recorded as applied, since those
// migrations target SQLite. Later migrations run as usual and must work on both databases.
//
// The whole run holds a transaction-scoped advisory lock, so replicas that start together migrate
// one at a time. The lock ends with the transaction, which keeps it safe behind a transaction-pooling
// proxy such as pgbouncer, where a session-level lock could outlive the connection that took it.
//
// The SQLite-only global migrations (VACUUM) do not apply and are not run.
func (sr *scrutinyRepository) migratePostgres(ctx context.Context) error {
	sr.logger.Infoln("Database migration starting (PostgreSQL)")
	err := sr.gormClient.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Exec("SELECT pg_advisory_xact_lock(?)", migrationLockKey).Error; err != nil {
			return err
		}
		options := *gormigrate.DefaultOptions
		options.UseTransaction = false
		m := gormigrate.New(tx, &options, sr.schemaMigrations(ctx))
		m.InitSchema(func(tx *gorm.DB) error {
			sr.logger.Infoln("New PostgreSQL database: creating baseline schema and default settings")
			return initializeBaseline(ctx, tx, sr.logger)
		})
		return m.Migrate()
	})
	if err != nil {
		sr.logger.Errorf("Database migration failed.\nPlease open a github issue at https://github.com/Starosdev/scrutiny with this error.\n%v", err)
		return err
	}
	sr.logger.Infoln("Database migration completed successfully")
	return nil
}
