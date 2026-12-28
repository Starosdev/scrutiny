package database

import (
	"context"
	"crypto/tls"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/url"
	"os"
	"strings"
	"sync"
	"time"

	"github.com/analogj/scrutiny/webapp/backend/pkg/config"
	"github.com/analogj/scrutiny/webapp/backend/pkg/models"
	"github.com/analogj/scrutiny/webapp/backend/pkg/models/collector"
	"github.com/glebarez/sqlite"
	influxdb2 "github.com/influxdata/influxdb-client-go/v2"
	"github.com/influxdata/influxdb-client-go/v2/api"
	"github.com/influxdata/influxdb-client-go/v2/domain"
	"github.com/sirupsen/logrus"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	gormLogger "gorm.io/gorm/logger"
)

const (
	// Default retention periods (in seconds) - can be overridden via config
	// These constants are kept for backwards compatibility and migration code
	DEFAULT_RETENTION_PERIOD_15_DAYS_IN_SECONDS   = 1_296_000  // 60*60*24*15
	DEFAULT_RETENTION_PERIOD_9_WEEKS_IN_SECONDS   = 5_443_200  // 60*60*24*7*9
	DEFAULT_RETENTION_PERIOD_25_MONTHS_IN_SECONDS = 65_318_400 // 60*60*24*7*(52+52+4)

	DURATION_KEY_DAY     = "day"
	DURATION_KEY_WEEK    = "week"
	DURATION_KEY_MONTH   = "month"
	DURATION_KEY_YEAR    = "year"
	DURATION_KEY_FOREVER = "forever"

	// InfluxDB time range literals
	INFLUX_DURATION_1_DAY    = "-1d"
	INFLUX_DURATION_1_WEEK   = "-1w"
	INFLUX_DURATION_1_MONTH  = "-1mo"
	INFLUX_DURATION_1_YEAR   = "-1y"
	INFLUX_DURATION_10_YEARS = "-10y"
	INFLUX_NOW               = "now()"

	// bucketPageSize is the page size for listing an organization's buckets. The API's own
	// default is 20, which a shared InfluxDB can exceed.
	bucketPageSize = 100

	// Aggregation window resolutions
	RESOLUTION_10_MINUTES = "10m"
	RESOLUTION_1_HOUR     = "1h"
	RESOLUTION_1_DAY      = "1d"
)

var migrationOnce sync.Once
var migrationOnceErr error

func NewScrutinyRepository(appConfig config.Interface, globalLogger logrus.FieldLogger) (DeviceRepo, error) {
	return newScrutinyRepository(appConfig, globalLogger, true)
}

func NewScrutinyRepositoryWithoutMigration(appConfig config.Interface, globalLogger logrus.FieldLogger) (DeviceRepo, error) {
	return newScrutinyRepository(appConfig, globalLogger, false)
}

func ResetMigrationGuardForTests() {
	migrationOnce = sync.Once{}
	migrationOnceErr = nil
}

// openGormDatabase opens the configured relational database: SQLite (the default) or PostgreSQL.
func openGormDatabase(appConfig config.Interface, globalLogger logrus.FieldLogger) (*gorm.DB, error) {
	if appConfig.GetString(cfgDatabaseType) == dialectPostgres {
		return openPostgresDatabase(appConfig, globalLogger)
	}
	return openSQLiteDatabase(appConfig, globalLogger)
}

// newGormConfig returns the GORM settings shared by both databases. In debug mode every SQL
// statement is logged; otherwise GORM logging is off.
func newGormConfig(appConfig config.Interface, globalLogger logrus.FieldLogger) *gorm.Config {
	var dbLogLevel gormLogger.LogLevel
	if strings.ToLower(appConfig.GetString("log.level")) == "debug" {
		dbLogLevel = gormLogger.Info
		globalLogger.Debug("GORM database query logging enabled")
	} else {
		dbLogLevel = gormLogger.Silent
	}
	return &gorm.Config{
		Logger: gormLogger.New(
			log.New(os.Stdout, "\r\n", log.LstdFlags),
			gormLogger.Config{
				SlowThreshold:             time.Second,
				LogLevel:                  dbLogLevel,
				IgnoreRecordNotFoundError: true,
				Colorful:                  true,
			},
		),
		DisableForeignKeyConstraintWhenMigrating: true,
	}
}

// openPostgresDatabase connects to PostgreSQL. The simple query protocol and no prepared statement
// cache keep it working behind pgbouncer in transaction pooling mode, where a statement prepared on
// one server connection is missing on the next.
func openPostgresDatabase(appConfig config.Interface, globalLogger logrus.FieldLogger) (*gorm.DB, error) {
	globalLogger.Infoln("Trying to connect to scrutiny postgres db")
	database, err := gorm.Open(postgres.New(postgres.Config{
		DSN:                  appConfig.GetString(cfgDatabaseDSN),
		PreferSimpleProtocol: true,
	}), newGormConfig(appConfig, globalLogger))
	if err != nil {
		return nil, fmt.Errorf("failed to connect to postgres database: %w", err)
	}
	sqlDB, err := database.DB()
	if err != nil {
		return nil, err
	}
	sqlDB.SetMaxOpenConns(appConfig.GetInt(cfgDatabaseMaxOpenConns))
	sqlDB.SetMaxIdleConns(appConfig.GetInt(cfgDatabaseMaxIdleConns))
	if err := sqlDB.Ping(); err != nil {
		_ = sqlDB.Close()
		return nil, fmt.Errorf("failed to connect to postgres database: %w", err)
	}
	globalLogger.Infoln("Successfully connected to scrutiny postgres db")
	return database, nil
}

// openSQLiteDatabase opens the SQLite database with the configured journal mode and pragmas,
// returning a descriptive error for the common read-only/cap_drop Docker failure mode.
func openSQLiteDatabase(appConfig config.Interface, globalLogger logrus.FieldLogger) (*gorm.DB, error) {
	globalLogger.Infof("Trying to connect to scrutiny sqlite db: %s\n", appConfig.GetString(cfgDatabaseLocation))

	// When a transaction cannot lock the database, because it is already locked by another one,
	// SQLite by default throws an error: database is locked. This behavior is usually not appropriate when
	// concurrent access is needed, typically when multiple processes write to the same database.
	// PRAGMA busy_timeout lets you set a timeout or a handler for these events. When setting a timeout,
	// SQLite will try the transaction multiple times within this timeout.
	// fixes #341
	// https://rsqlite.r-dbi.org/reference/sqlitesetbusyhandler
	// retrying for 30000 milliseconds, 30seconds - this would be unreasonable for a distributed multi-tenant application,
	// but should be fine for local usage.
	//
	// WAL (Write-Ahead Logging) mode is used by default to reduce filesystem operations and improve
	// compatibility with Docker containers running with restricted capabilities (cap_drop: [ALL]).
	// fixes #772 (upstream), #25
	// https://www.sqlite.org/wal.html
	journalMode := appConfig.GetString("web.database.journal_mode")
	if journalMode == "" {
		journalMode = "WAL"
	}

	database, err := gorm.Open(sqlite.Open(appConfig.GetString(cfgDatabaseLocation)+sqliteDSNQuery(journalMode)), newGormConfig(appConfig, globalLogger))
	if err != nil {
		if strings.Contains(err.Error(), "readonly database") ||
			strings.Contains(err.Error(), "attempt to write") {
			return nil, fmt.Errorf("Database write error: %v\n\n"+
				"This often occurs when running Docker with 'cap_drop: [ALL]'.\n"+
				"Solutions:\n"+
				"1. Ensure database directory has write permissions\n"+
				"2. If using cap_drop, add: cap_add: [CHOWN, DAC_OVERRIDE, FOWNER]\n"+
				"3. Set 'web.database.journal_mode: DELETE' in scrutiny.yaml if WAL causes issues", err)
		}
		return nil, fmt.Errorf("Failed to connect to database! - %v", err)
	}
	globalLogger.Infof("Successfully connected to scrutiny sqlite db: %s\n", appConfig.GetString(cfgDatabaseLocation))
	return database, nil
}

// setupInfluxClient creates the InfluxDB client and runs first-time setup when the server is
// un-initialized. Credentials come from resolveInfluxToken/resolveInfluxPassword: generated at first
// setup, and the configured or legacy token for an InfluxDB that was already onboarded.
// The server opens several repositories, so only the startup one, which runs the migrations, sets
// checkToken and logs token problems.
func setupInfluxClient(ctx context.Context, appConfig config.Interface, globalLogger logrus.FieldLogger, checkToken bool) (influxdb2.Client, error) {
	// Create a new client using an InfluxDB server base URL and an authentication token
	influxdbUrl := fmt.Sprintf("%s://%s:%s", appConfig.GetString("web.influxdb.scheme"), appConfig.GetString("web.influxdb.host"), appConfig.GetString("web.influxdb.port"))
	globalLogger.Debugf("InfluxDB url: %s", influxdbUrl)

	tlsConfig := &tls.Config{
		InsecureSkipVerify: appConfig.GetBool("web.influxdb.tls.insecure_skip_verify"),
	}
	globalLogger.Infof("InfluxDB certificate verification: %t\n", !tlsConfig.InsecureSkipVerify)

	globalLogger.Debugf("Determine Influxdb setup status...")
	influxSetupComplete, err := InfluxSetupComplete(influxdbUrl, tlsConfig)
	if err != nil {
		return nil, fmt.Errorf("failed to check influxdb setup status - %w", err)
	}

	token, tokenSource, err := resolveInfluxToken(appConfig, globalLogger, influxSetupComplete)
	if err != nil {
		return nil, err
	}
	if checkToken {
		warnIfLegacyInfluxToken(token, tokenSource, globalLogger)
	}
	client := influxdb2.NewClientWithOptions(
		influxdbUrl,
		token,
		influxdb2.DefaultOptions().SetTLSConfig(tlsConfig),
	)

	if !influxSetupComplete {
		globalLogger.Debugf("Influxdb un-initialized, running first-time setup...")

		password, err := resolveInfluxPassword(appConfig, globalLogger)
		if err != nil {
			client.Close()
			return nil, err
		}

		// The metrics bucket is created with infinite retention here; EnsureBuckets applies the
		// configured retention right after (see web.influxdb.retention.*).
		_, err = client.SetupWithToken(
			ctx,
			appConfig.GetString("web.influxdb.init_username"),
			password,
			appConfig.GetString(cfgInfluxDBOrg),
			appConfig.GetString(cfgInfluxDBBucket),
			0,
			token,
		)
		if err != nil {
			client.Close()
			return nil, err
		}
	} else if checkToken {
		warnIfInfluxRejectsToken(ctx, client, appConfig.GetString(cfgInfluxDBOrg), tokenSource, globalLogger)
	}
	return client, nil
}

func newScrutinyRepository(appConfig config.Interface, globalLogger logrus.FieldLogger, runMigrations bool) (_ DeviceRepo, err error) {
	backgroundContext := context.Background()

	// Refuse a too-old SQLite database before the connection pragmas (journal_mode=WAL) or the
	// InfluxDB setup touch anything.
	if runMigrations && appConfig.GetString(cfgDatabaseType) != dialectPostgres {
		if precheckErr := precheckSQLiteDatabase(appConfig.GetString(cfgDatabaseLocation), globalLogger); precheckErr != nil {
			return nil, precheckErr
		}
	}

	database, err := openGormDatabase(appConfig, globalLogger)
	if err != nil {
		return nil, err
	}
	deviceRepo := scrutinyRepository{
		appConfig:  appConfig,
		logger:     globalLogger,
		gormClient: database,
	}
	// Release the SQL pool (and the influx client, once set) on any failed setup step.
	defer func() {
		if err != nil {
			_ = deviceRepo.Close()
		}
	}()

	client, err := setupInfluxClient(backgroundContext, appConfig, globalLogger, runMigrations)
	if err != nil {
		return nil, err
	}
	deviceRepo.influxClient = client

	// Use blocking write client for writes to desired bucket
	writeAPI := client.WriteAPIBlocking(appConfig.GetString(cfgInfluxDBOrg), appConfig.GetString(cfgInfluxDBBucket))

	// Get query client
	queryAPI := client.QueryAPI(appConfig.GetString(cfgInfluxDBOrg))

	// Get task client
	taskAPI := client.TasksAPI()

	if writeAPI == nil || queryAPI == nil || taskAPI == nil {
		return nil, fmt.Errorf("Failed to connect to influxdb!")
	}

	deviceRepo.influxWriteApi = writeAPI
	deviceRepo.influxQueryApi = queryAPI
	deviceRepo.influxTaskApi = taskAPI

	orgInfo, err := client.OrganizationsAPI().FindOrganizationByName(backgroundContext, appConfig.GetString(cfgInfluxDBOrg))
	if err != nil {
		return nil, err
	}

	// Initialize Buckets (if necessary)
	err = deviceRepo.EnsureBuckets(backgroundContext, orgInfo)
	if err != nil {
		return nil, err
	}

	// Initialize Background Tasks
	err = deviceRepo.EnsureTasks(backgroundContext, *orgInfo.Id)
	if err != nil {
		return nil, err
	}

	////////////////////////////////////////////////////////////////////////////////////////////////////////////////////
	// InfluxDB & SQLite migrations
	////////////////////////////////////////////////////////////////////////////////////////////////////////////////////
	if runMigrations {
		migrationOnce.Do(func() {
			migrationOnceErr = deviceRepo.Migrate(backgroundContext)
		})
		if migrationOnceErr != nil {
			return nil, migrationOnceErr
		}
	}

	return &deviceRepo, nil
}

type scrutinyRepository struct {
	appConfig config.Interface
	logger    logrus.FieldLogger

	influxWriteApi api.WriteAPIBlocking
	influxQueryApi api.QueryAPI
	influxTaskApi  api.TasksAPI
	influxClient   influxdb2.Client

	gormClient *gorm.DB
}

// Close releases the InfluxDB client and the SQL connection pool. Every repository opens its
// own pool, so skipping the SQL close leaks connections and file handles per repository.
func (sr *scrutinyRepository) Close() error {
	if sr.influxClient != nil {
		sr.influxClient.Close()
	}
	if sr.gormClient == nil {
		return nil
	}
	sqlDB, err := sr.gormClient.DB()
	if err != nil {
		return err
	}
	return sqlDB.Close()
}

func (sr *scrutinyRepository) HealthCheck(ctx context.Context) (*HealthCheckResult, error) {
	result := &HealthCheckResult{
		Status: "healthy",
		Checks: make(map[string]HealthCheckStatus),
	}

	// Check InfluxDB health with latency measurement
	influxStart := time.Now()
	status, err := sr.influxClient.Health(ctx)
	influxLatency := time.Since(influxStart).Milliseconds()

	if err != nil {
		result.Status = "unhealthy"
		result.Checks["influxdb"] = HealthCheckStatus{
			Status:    "error",
			LatencyMs: influxLatency,
			Error:     err.Error(),
		}
	} else if status.Status != "pass" {
		result.Status = "unhealthy"
		result.Checks["influxdb"] = HealthCheckStatus{
			Status:    "error",
			LatencyMs: influxLatency,
			Error:     fmt.Sprintf("influxdb status: %s", status.Status),
		}
	} else {
		result.Checks["influxdb"] = HealthCheckStatus{
			Status:    "ok",
			LatencyMs: influxLatency,
		}
	}

	// Check the relational database (SQLite or PostgreSQL) with a real query, not just a ping
	dbStart := time.Now()
	// Execute a simple query to verify database is responsive
	var count int64
	err = sr.gormClient.WithContext(ctx).Table("settings").Count(&count).Error
	dbLatency := time.Since(dbStart).Milliseconds()

	if err != nil {
		result.Status = "unhealthy"
		result.Checks[sr.gormClient.Name()] = HealthCheckStatus{
			Status:    "error",
			LatencyMs: dbLatency,
			Error:     err.Error(),
		}
	} else {
		result.Checks[sr.gormClient.Name()] = HealthCheckStatus{
			Status:    "ok",
			LatencyMs: dbLatency,
		}
	}

	// Return error only if critically unhealthy (for backwards compatibility with existing callers)
	if result.Status == "unhealthy" {
		// Build error message from failed checks
		var errMsgs []string
		for name, check := range result.Checks {
			if check.Status == "error" {
				errMsgs = append(errMsgs, fmt.Sprintf("%s: %s", name, check.Error))
			}
		}
		return result, fmt.Errorf("health check failed: %s", strings.Join(errMsgs, "; "))
	}

	return result, nil
}

func InfluxSetupComplete(influxEndpoint string, tlsConfig *tls.Config) (bool, error) {
	influxUri, err := url.Parse(influxEndpoint)
	if err != nil {
		return false, err
	}
	influxUri, err = influxUri.Parse("/api/v2/setup")
	if err != nil {
		return false, err
	}

	client := &http.Client{
		Transport: &http.Transport{TLSClientConfig: tlsConfig},
		Timeout:   10 * time.Second,
	}
	res, err := client.Get(influxUri.String())
	if err != nil {
		return false, err
	}
	defer res.Body.Close()

	body, err := io.ReadAll(res.Body)
	if err != nil {
		return false, err
	}

	type SetupStatus struct {
		Allowed bool `json:"allowed"`
	}
	var data SetupStatus
	err = json.Unmarshal(body, &data)
	if err != nil {
		return false, err
	}
	return !data.Allowed, nil
}

func (sr *scrutinyRepository) EnsureBuckets(ctx context.Context, org *domain.Organization) error {
	// in tests, we may not want to set a retention policy. If "false", we can set data with old timestamps,
	// then manually run the down sampling scripts. This should be true for production environments.
	applyRetention := sr.appConfig.GetBool(cfgInfluxDBRetentionPolicy)

	var mainRule, weeklyRule, monthlyRule domain.RetentionRule
	if applyRetention {
		mainRule = domain.RetentionRule{EverySeconds: int64(sr.appConfig.GetInt("web.influxdb.retention.daily"))}
		weeklyRule = domain.RetentionRule{EverySeconds: int64(sr.appConfig.GetInt("web.influxdb.retention.weekly"))}
		monthlyRule = domain.RetentionRule{EverySeconds: int64(sr.appConfig.GetInt("web.influxdb.retention.monthly"))}
	}

	baseBucket := sr.appConfig.GetString(cfgInfluxDBBucket)
	// main bucket plus the weekly/monthly down-sampling buckets
	if err := sr.ensureRetentionBucket(ctx, org, baseBucket, mainRule, applyRetention); err != nil {
		return err
	}
	if err := sr.ensureRetentionBucket(ctx, org, baseBucket+"_weekly", weeklyRule, applyRetention); err != nil {
		return err
	}
	if err := sr.ensureRetentionBucket(ctx, org, baseBucket+"_monthly", monthlyRule, applyRetention); err != nil {
		return err
	}

	// metrics_yearly bucket will have an infinite retention period
	yearlyBucket := baseBucket + "_yearly"
	if _, foundErr := findBucketInOrg(ctx, sr.influxClient.BucketsAPI(), org.Name, yearlyBucket); foundErr != nil {
		if _, err := ensureBucketExists(ctx, sr.influxClient.BucketsAPI(), org, yearlyBucket); err != nil {
			return err
		}
	}

	return nil
}

// ensureRetentionBucket creates bucketName with the given retention rule when it does not exist,
// or (when applyRetention is set) updates the existing bucket's retention rule.
func (sr *scrutinyRepository) ensureRetentionBucket(ctx context.Context, org *domain.Organization, bucketName string, retentionRule domain.RetentionRule, applyRetention bool) error {
	found, foundErr := findBucketInOrg(ctx, sr.influxClient.BucketsAPI(), org.Name, bucketName)
	if foundErr != nil {
		created, err := ensureBucketExists(ctx, sr.influxClient.BucketsAPI(), org, bucketName, retentionRule)
		if err != nil {
			return err
		}
		// losing the create race still has to apply this process's retention rule, otherwise the
		// bucket silently keeps whatever rule the winner created it with.
		found = created
	}
	if found == nil {
		// a 2xx carrying an empty body, which no InfluxDB does, would otherwise panic below
		return nil
	}
	if applyRetention {
		// correctly set the retention period (may not be able to do it during setup/creation)
		found.RetentionRules = domain.RetentionRules{retentionRule}
		if _, err := sr.influxClient.BucketsAPI().UpdateBucket(ctx, found); err != nil {
			// not fatal, the bucket is usable with the retention it has, but a bucket quietly
			// keeping a different period than the configuration asks for is worth saying
			sr.logger.Warnf("could not set the retention period on bucket %s: %s", bucketName, err.Error())
		}
	}
	return nil
}

// ensureBucketExists creates bucketName and returns the bucket, treating a bucket that already
// exists as success. Check-then-create has no tolerance for a second creator: two Scrutiny
// processes pointed at one InfluxDB, or the pkg/web and pkg/database test binaries sharing one
// service container, can both find the bucket missing and both create it, and the loser gets a
// 409 conflict. The desired end state is that the bucket exists, so re-read it and continue.
//
// A failed create is tolerated only when the bucket then turns out to exist in this
// organization, which findBucketInOrg is what establishes. The create error is not classified
// by status code: the generated REST client turns a non-2xx into a plain
// fmt.Errorf("code: message") carrying neither status code nor wrapped error (see decodeError in
// the client's domain package), so there is nothing to match on, and the lookup answers the only
// question that matters.
func ensureBucketExists(ctx context.Context, bucketsAPI api.BucketsAPI, org *domain.Organization, bucketName string, retentionRules ...domain.RetentionRule) (*domain.Bucket, error) {
	created, err := bucketsAPI.CreateBucketWithName(ctx, org, bucketName, retentionRules...)
	if err == nil {
		return created, nil
	}
	found, foundErr := findBucketInOrg(ctx, bucketsAPI, org.Name, bucketName)
	if foundErr != nil {
		// both halves matter: the create said the bucket is there and the lookup could not
		// confirm it, which reads as a contradiction without the second error
		return nil, errors.Join(err, foundErr)
	}
	return found, nil
}

// findBucketInOrg returns the bucket named bucketName belonging to orgName.
//
// The client's FindBucketByName is not usable here: it queries by name with no organization
// filter and returns the first match, while bucket names are unique per organization. A
// deployment sharing an InfluxDB with another organization could therefore read, update the
// retention of, and down-sample into that organization's bucket, and never create its own.
//
// Listing the organization's buckets and matching the name here costs more than one filtered
// query would, and there is no cheaper call available: domain.GetBucketsParams carries both Name
// and Org, but no BucketsAPI method sets both. Do not swap this back to FindBucketByName.
func findBucketInOrg(ctx context.Context, bucketsAPI api.BucketsAPI, orgName, bucketName string) (*domain.Bucket, error) {
	var found *domain.Bucket
	err := forEachOrgBucket(ctx, bucketsAPI, orgName, func(bucket *domain.Bucket) bool {
		if bucket.Name != bucketName {
			return true
		}
		found = bucket
		return false
	})
	if err != nil {
		return nil, err
	}
	if found == nil {
		return nil, fmt.Errorf("bucket '%s' not found in organization '%s'", bucketName, orgName)
	}
	return found, nil
}

// forEachOrgBucket calls visit for every bucket belonging to orgName, a page at a time, and stops
// early when visit returns false. The API returns 20 buckets per page by default, which an
// organization can exceed, so every walk of an organization's buckets has to page.
//
// Both callers route through here so the offset advances in exactly one place. That matters
// because the offset is not observable from a stub: api.Paging's fields are unexported, so a
// stub BucketsAPI sees opaque api.PagingOption values and cannot assert what they carry. A
// second copy of this loop would therefore be untestable through the stubs the rest of the
// bucket tests use. TestOrgBucketPagingAdvancesTheOffset drives the offset over the wire.
//
// A constant or non-advancing offset returns a full page forever rather than a wrong answer, and
// findBucketInOrg runs during MigrateDatabase, so the symptom is a startup that never completes
// and never errors (#1015).
func forEachOrgBucket(ctx context.Context, bucketsAPI api.BucketsAPI, orgName string, visit func(bucket *domain.Bucket) bool) error {
	for offset := 0; ; offset += bucketPageSize {
		page, err := bucketsAPI.FindBucketsByOrgName(ctx, orgName, api.PagingWithOffset(offset), api.PagingWithLimit(bucketPageSize))
		if err != nil {
			return err
		}
		if page == nil {
			return nil
		}
		for i := range *page {
			if !visit(&(*page)[i]) {
				return nil
			}
		}
		if len(*page) < bucketPageSize {
			return nil
		}
	}
}

////////////////////////////////////////////////////////////////////////////////////////////////////////////////////
// DeviceSummary
////////////////////////////////////////////////////////////////////////////////////////////////////////////////////

// get a map of all devices and associated SMART data
func (sr *scrutinyRepository) GetSummary(ctx context.Context) (map[string]*models.DeviceSummary, error) {
	return sr.getSummary(ctx, true)
}

func (sr *scrutinyRepository) getSummary(ctx context.Context, includeTemperatureHistory bool) (map[string]*models.DeviceSummary, error) {
	devices, err := sr.GetDevices(ctx)
	if err != nil {
		return nil, err
	}

	summaries := map[string]*models.DeviceSummary{}
	for _, device := range devices {
		summaries[device.DeviceID] = &models.DeviceSummary{Device: device}
	}
	owners := newHistoryOwners(devices)

	result, err := sr.influxQueryApi.Query(ctx, summaryFluxQuery(sr.appConfig.GetString(cfgInfluxDBBucket)))
	if err != nil {
		return nil, err
	}
	defer result.Close()
	// Use Next() to iterate over query result lines
	for result.Next() {
		sr.applySummaryRecord(summaries, owners, result.Record().Values())
	}
	// A Flux runtime error surfaces here rather than from Query(). Returning the summaries
	// anyway would show every device on the dashboard as having no SMART data, which reads
	// as healthy-but-quiet instead of as a failure (#995).
	if result.Err() != nil {
		return nil, fmt.Errorf("device summary query failed: %w", result.Err())
	}

	if includeTemperatureHistory {
		sr.attachTemperatureHistory(ctx, summaries)
	}

	sr.attachFilesystems(ctx, summaries)

	return summaries, nil
}

// attachFilesystems adds each drive's mounted filesystems to its summary.
//
// A failure here is logged and dropped rather than returned: filesystem
// capacity comes from an optional collector, and a dashboard that refuses to
// render because that collector's table could not be read would be a worse
// outcome than a dashboard without free-space figures.
func (sr *scrutinyRepository) attachFilesystems(ctx context.Context, summaries map[string]*models.DeviceSummary) {
	byHostDevice, err := sr.filesystemsByHostDevice(ctx)
	if err != nil {
		sr.logger.Errorln("could not attach filesystem capacity to device summaries", err)
		return
	}
	if len(byHostDevice) == 0 {
		return
	}

	for _, summary := range summaries {
		byDevice, found := byHostDevice[summary.Device.HostId]
		if !found {
			continue
		}
		if filesystems, found := byDevice[summary.Device.DeviceName]; found {
			summary.Filesystems = filesystems
		}
	}
}

// summaryFluxQuery builds the flux query that fetches the latest summary metrics (basic metrics +
// SSD health + risk indicator attributes) per device across the daily/weekly/monthly/yearly buckets.
func summaryFluxQuery(bucketBaseName string) string {
	return fmt.Sprintf(`
  	import "influxdata/influxdb/schema"
  	bucketBaseName = "%s"

	// Fields to retrieve for summary (basic metrics + SSD health + risk indicator attributes)
	summaryFields = (r) =>
		r["_field"] == "temp" or
		r["_field"] == "power_on_hours" or
		r["_field"] == "date" or
		r["_field"] == "attr.percentage_used.value" or
		r["_field"] == "attr.devstat_7_8.raw_value" or
		r["_field"] == "attr.177.value" or
		r["_field"] == "attr.233.value" or
		r["_field"] == "attr.231.value" or
		r["_field"] == "attr.232.value" or
		r["_field"] == "attr.5.raw_value" or
		r["_field"] == "attr.197.raw_value" or
		r["_field"] == "attr.198.raw_value" or
		r["_field"] == "attr.media_errors.value" or
		r["_field"] == "attr.scsi_grown_defect_list.value" or
		r["_field"] == "attr.life_time_a.value" or
		r["_field"] == "attr.life_time_b.value" or
		r["_field"] == "attr.pre_eol_info.value"

	dailyData = from(bucket: bucketBaseName)
	|> range(start: -10y, stop: now())
	|> filter(fn: (r) => r["_measurement"] == "smart" )
	|> filter(fn: summaryFields)
	|> last()
	|> schema.fieldsAsCols()
	|> group(columns: ["device_id", "device_wwn"])

	weeklyData = from(bucket: bucketBaseName + "_weekly")
	|> range(start: -10y, stop: now())
	|> filter(fn: (r) => r["_measurement"] == "smart" )
	|> filter(fn: summaryFields)
	|> last()
	|> schema.fieldsAsCols()
	|> group(columns: ["device_id", "device_wwn"])

	monthlyData = from(bucket: bucketBaseName + "_monthly")
	|> range(start: -10y, stop: now())
	|> filter(fn: (r) => r["_measurement"] == "smart" )
	|> filter(fn: summaryFields)
	|> last()
	|> schema.fieldsAsCols()
	|> group(columns: ["device_id", "device_wwn"])

	yearlyData = from(bucket: bucketBaseName + "_yearly")
	|> range(start: -10y, stop: now())
	|> filter(fn: (r) => r["_measurement"] == "smart" )
	|> filter(fn: summaryFields)
	|> last()
	|> schema.fieldsAsCols()
	|> group(columns: ["device_id", "device_wwn"])

	union(tables: [dailyData, weeklyData, monthlyData, yearlyData])
	|> sort(columns: ["_time"], desc: false)
	|> group(columns: ["device_id", "device_wwn"])
	|> tail(n: 1)
	|> yield(name: "last")
		`,
		bucketBaseName,
	)
}

// applySummaryRecord parses a single summary query record and populates the matching device summary.
func (sr *scrutinyRepository) applySummaryRecord(summaries map[string]*models.DeviceSummary, owners historyOwners, values map[string]interface{}) {
	devID, ok := owners.deviceFor(values)
	if !ok {
		return
	}
	if _, exists := summaries[devID]; !exists {
		// history left behind by a device that is no longer registered
		return
	}
	deviceWWN, _ := values["device_wwn"].(string)

	// Every field here is optional. summaryFluxQuery unions the daily, weekly,
	// monthly and yearly buckets and pivots with schema.fieldsAsCols(), so a
	// device whose winning row never had one of these fields written yields a
	// map with that key absent. An unchecked assertion on a nil value panics,
	// and because this runs in the goroutine started by loadInitialMetrics it
	// takes down the whole web process before it finishes binding.
	temp, hasTemp := values["temp"].(int64)
	powerOnHours, hasPowerOnHours := values["power_on_hours"].(int64)
	collectorDate, hasCollectorDate := values["_time"].(time.Time)

	// A device can produce two rows: one from device_id-tagged points and one from older
	// untagged points attributed through its WWN. Keep the newest.
	if existing := summaries[devID].SmartResults; existing != nil && (!hasCollectorDate || existing.CollectorDate.After(collectorDate)) {
		return
	}

	if missing := missingSummaryFields(hasTemp, hasPowerOnHours, hasCollectorDate); len(missing) > 0 {
		sr.logger.Debugf("summary record for device %s is missing %s; using zero values", deviceWWN, strings.Join(missing, ", "))
	}

	smartSummary := &models.SmartSummary{
		PowerOnHours:  powerOnHours,
		CollectorDate: collectorDate,
	}
	if hasTemp && !summaries[devID].Device.IsEmmc() {
		smartSummary.Temp = &temp
	}
	smartSummary.PercentageUsed = extractPercentageUsed(values)
	smartSummary.WearoutValue = extractWearoutValue(values)
	smartSummary.EmmcHealth = extractEmmcHealth(values)
	smartSummary.Reallocated = asInt64Ptr(values["attr.5.raw_value"])
	smartSummary.Pending = asInt64Ptr(values["attr.197.raw_value"])
	smartSummary.Uncorrectable = asInt64Ptr(values["attr.198.raw_value"])
	smartSummary.MediaErrors = asInt64Ptr(values["attr.media_errors.value"])
	smartSummary.GrownDefects = asInt64Ptr(values["attr.scsi_grown_defect_list.value"])

	if riskScore := summaries[devID].Device.ReplacementRiskScore; riskScore != nil {
		smartSummary.RiskScore = riskScore
		smartSummary.RiskCategory = string(models.ScoreToRiskCategory(*riskScore))
	}

	summaries[devID].SmartResults = smartSummary
}

// missingSummaryFields names the summary fields that were absent from a record,
// for the diagnostic log in applySummaryRecord.
func missingSummaryFields(hasTemp, hasPowerOnHours, hasCollectorDate bool) []string {
	missing := []string{}
	if !hasTemp {
		missing = append(missing, "temp")
	}
	if !hasPowerOnHours {
		missing = append(missing, "power_on_hours")
	}
	if !hasCollectorDate {
		missing = append(missing, "_time")
	}
	return missing
}

// extractPercentageUsed returns the "percentage used" wear metric from NVMe (percentage_used) or
// ATA device statistics (devstat_7_8), where higher means more worn. Returns nil when absent.
func extractPercentageUsed(values map[string]interface{}) *int64 {
	if val, ok := values["attr.percentage_used.value"]; ok && val != nil {
		return asInt64Ptr(val)
	}
	if val, ok := values["attr.devstat_7_8.raw_value"]; ok && val != nil {
		return asInt64Ptr(val)
	}
	return nil
}

// extractWearoutValue returns the first present ATA wearout "health remaining" attribute, in
// priority order 177 (Samsung/Crucial), 233 (Intel), 231 (Life Left), 232 (Endurance).
func extractWearoutValue(values map[string]interface{}) *int64 {
	for _, attrId := range []string{"177", "233", "231", "232"} {
		if val, ok := values[fmt.Sprintf("attr.%s.value", attrId)]; ok && val != nil {
			if intVal, ok := val.(int64); ok {
				return &intVal
			}
		}
	}
	return nil
}

// extractEmmcHealth returns the health values of an eMMC chip, or nil when it reported none. A value
// that is missing on its own stays 0, which means not reported.
func extractEmmcHealth(values map[string]interface{}) *collector.EmmcHealth {
	lifeTimeA, _ := values["attr.life_time_a.value"].(int64)
	lifeTimeB, _ := values["attr.life_time_b.value"].(int64)
	preEOLInfo, _ := values["attr.pre_eol_info.value"].(int64)
	health := collector.EmmcHealth{LifeTimeA: lifeTimeA, LifeTimeB: lifeTimeB, PreEOLInfo: preEOLInfo}
	if health == (collector.EmmcHealth{}) {
		return nil
	}
	return &health
}

// asInt64Ptr returns a pointer to val when it is an int64, otherwise nil.
func asInt64Ptr(val interface{}) *int64 {
	if intVal, ok := val.(int64); ok {
		return &intVal
	}
	return nil
}

// attachTemperatureHistory loads forever-range temperature history and attaches it to each summary.
func (sr *scrutinyRepository) attachTemperatureHistory(ctx context.Context, summaries map[string]*models.DeviceSummary) {
	deviceTempHistory, err := sr.GetSmartTemperatureHistory(ctx, DURATION_KEY_FOREVER)
	if err != nil {
		sr.logger.Errorf("Error getting temperature history: %v", err)
	}
	for devID, tempHistory := range deviceTempHistory {
		if summary, exists := summaries[devID]; exists {
			summary.TempHistory = tempHistory
		}
	}
}

// GetDevicesLastSeenTimes returns a map of device_id to the timestamp of the device's last SMART submission.
// This queries InfluxDB for the most recent submission time for each device, which is more efficient
// than calling GetSummary when only timestamps are needed.
func (sr *scrutinyRepository) GetDevicesLastSeenTimes(ctx context.Context) (map[string]time.Time, error) {
	devices, err := sr.GetDevices(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to get devices for last seen times: %w", err)
	}
	owners := newHistoryOwners(devices)

	result, err := sr.influxQueryApi.Query(ctx, lastSeenFluxQuery(sr.appConfig.GetString(cfgInfluxDBBucket)))
	if err != nil {
		return nil, fmt.Errorf("failed to query last seen times: %w", err)
	}
	defer result.Close()

	lastSeenTimes := map[string]time.Time{}
	for result.Next() {
		applyLastSeenRecord(lastSeenTimes, owners, result.Record().Values())
	}

	if result.Err() != nil {
		return nil, fmt.Errorf("query result error: %w", result.Err())
	}

	return lastSeenTimes, nil
}

// lastSeenFluxQuery builds the flux query that returns the most recent SMART submission time per
// device across all buckets. The "temp" field is used because it is always present in SMART data
// (Date is stored as the point timestamp _time, not a field).
func lastSeenFluxQuery(bucketBaseName string) string {
	return fmt.Sprintf(`
import "influxdata/influxdb/schema"
bucketBaseName = "%s"

dailyData = from(bucket: bucketBaseName)
|> range(start: -10y, stop: now())
|> filter(fn: (r) => r["_measurement"] == "smart")
|> filter(fn: (r) => r["_field"] == "temp")
|> last()
|> group(columns: ["device_id", "device_wwn"])

weeklyData = from(bucket: bucketBaseName + "_weekly")
|> range(start: -10y, stop: now())
|> filter(fn: (r) => r["_measurement"] == "smart")
|> filter(fn: (r) => r["_field"] == "temp")
|> last()
|> group(columns: ["device_id", "device_wwn"])

monthlyData = from(bucket: bucketBaseName + "_monthly")
|> range(start: -10y, stop: now())
|> filter(fn: (r) => r["_measurement"] == "smart")
|> filter(fn: (r) => r["_field"] == "temp")
|> last()
|> group(columns: ["device_id", "device_wwn"])

yearlyData = from(bucket: bucketBaseName + "_yearly")
|> range(start: -10y, stop: now())
|> filter(fn: (r) => r["_measurement"] == "smart")
|> filter(fn: (r) => r["_field"] == "temp")
|> last()
|> group(columns: ["device_id", "device_wwn"])

union(tables: [dailyData, weeklyData, monthlyData, yearlyData])
|> group(columns: ["device_id", "device_wwn"])
|> sort(columns: ["_time"], desc: false)
|> last()
|> yield(name: "last_seen")
	`, bucketBaseName)
}

// applyLastSeenRecord attributes a last-seen query record to a device (see historyOwners.deviceFor)
// and keeps the most recent timestamp seen for that device. Records that cannot be attributed are
// dropped; keying them by WWN would put WWNs into a map callers read by device_id.
func applyLastSeenRecord(lastSeenTimes map[string]time.Time, owners historyOwners, values map[string]interface{}) {
	key, ok := owners.deviceFor(values)
	if !ok {
		return
	}
	lastTime, ok := values["_time"].(time.Time)
	if !ok {
		return
	}

	// Keep the most recent time if we've seen this device before
	if existing, exists := lastSeenTimes[key]; !exists || lastTime.After(existing) {
		lastSeenTimes[key] = lastTime
	}
}

// GetAvailableInfluxDBBuckets returns a list of bucket names available in InfluxDB.
// This is used for diagnostics to verify required buckets exist.
func (sr *scrutinyRepository) GetAvailableInfluxDBBuckets(ctx context.Context) ([]string, error) {
	bucketNames := []string{}
	err := forEachOrgBucket(ctx, sr.influxClient.BucketsAPI(), sr.appConfig.GetString(cfgInfluxDBOrg), func(bucket *domain.Bucket) bool {
		bucketNames = append(bucketNames, bucket.Name)
		return true
	})
	if err != nil {
		return nil, fmt.Errorf("failed to query InfluxDB buckets: %w", err)
	}

	return bucketNames, nil
}

////////////////////////////////////////////////////////////////////////////////////////////////////////////////////
// Helper Methods
////////////////////////////////////////////////////////////////////////////////////////////////////////////////////

func (sr *scrutinyRepository) lookupBucketName(durationKey string) string {
	switch durationKey {
	case DURATION_KEY_DAY:
	case DURATION_KEY_WEEK:
		//data stored in the last week
		return sr.appConfig.GetString(cfgInfluxDBBucket)
	case DURATION_KEY_MONTH:
		// data stored in the last month (after the first week)
		return fmt.Sprintf("%s_weekly", sr.appConfig.GetString(cfgInfluxDBBucket))
	case DURATION_KEY_YEAR:
		// data stored in the last year (after the first month)
		return fmt.Sprintf("%s_monthly", sr.appConfig.GetString(cfgInfluxDBBucket))
	case DURATION_KEY_FOREVER:
		//data stored before the last year
		return fmt.Sprintf("%s_yearly", sr.appConfig.GetString(cfgInfluxDBBucket))
	}
	return sr.appConfig.GetString(cfgInfluxDBBucket)
}

func (sr *scrutinyRepository) lookupDuration(durationKey string) []string {
	switch durationKey {
	case DURATION_KEY_DAY:
		//data stored in the last day
		return []string{INFLUX_DURATION_1_DAY, INFLUX_NOW}
	case DURATION_KEY_WEEK:
		//data stored in the last week
		return []string{INFLUX_DURATION_1_WEEK, INFLUX_NOW}
	case DURATION_KEY_MONTH:
		// data stored in the last month (after the first week)
		return []string{INFLUX_DURATION_1_MONTH, INFLUX_DURATION_1_WEEK}
	case DURATION_KEY_YEAR:
		// data stored in the last year (after the first month)
		return []string{INFLUX_DURATION_1_YEAR, INFLUX_DURATION_1_MONTH}
	case DURATION_KEY_FOREVER:
		//data stored before the last year
		return []string{INFLUX_DURATION_10_YEARS, INFLUX_DURATION_1_YEAR}
	}
	return []string{INFLUX_DURATION_1_WEEK, INFLUX_NOW}
}

func (sr *scrutinyRepository) lookupResolution(durationKey string) string {
	switch durationKey {
	case DURATION_KEY_DAY:
		// Return raw data for daily view so tooltip timestamps match actual collection times
		return ""
	default:
		// Return data with 1h resolution for other summaries
		return RESOLUTION_1_HOUR
	}
}

func (sr *scrutinyRepository) lookupNestedDurationKeys(durationKey string) []string {
	switch durationKey {
	case DURATION_KEY_DAY:
		//all data is stored in a single bucket, but we want a finer resolution
		return []string{DURATION_KEY_DAY}
	case DURATION_KEY_WEEK:
		//all data is stored in a single bucket
		return []string{DURATION_KEY_WEEK}
	case DURATION_KEY_MONTH:
		//data is stored in the week bucket and the month bucket
		return []string{DURATION_KEY_WEEK, DURATION_KEY_MONTH}
	case DURATION_KEY_YEAR:
		// data stored in the last year (after the first month)
		return []string{DURATION_KEY_WEEK, DURATION_KEY_MONTH, DURATION_KEY_YEAR}
	case DURATION_KEY_FOREVER:
		//data stored before the last year
		return []string{DURATION_KEY_WEEK, DURATION_KEY_MONTH, DURATION_KEY_YEAR, DURATION_KEY_FOREVER}
	}
	return []string{DURATION_KEY_WEEK}
}

// sqliteDSNQuery returns the connection query used for the SQLite database.
//
// _txlock=immediate starts every transaction with BEGIN IMMEDIATE. A default (deferred)
// transaction that reads first and writes later, such as RegisterDevice, has to upgrade its
// lock mid-transaction; if another connection committed a write in between, SQLite returns
// SQLITE_BUSY at once and busy_timeout does not apply. Taking the write lock at BEGIN lets
// busy_timeout queue the transaction behind the other writer instead.
func sqliteDSNQuery(journalMode string) string {
	return sqlitePragmaString(map[string]string{
		"busy_timeout": "30000",
		"journal_mode": journalMode,
		"temp_store":   "MEMORY",
		"synchronous":  "NORMAL",
	}) + "&_txlock=immediate"
}

func sqlitePragmaString(pragmas map[string]string) string {
	q := url.Values{}
	for key, val := range pragmas {
		q.Add("_pragma", key+"="+val)
	}

	queryStr := q.Encode()
	if len(queryStr) > 0 {
		return "?" + queryStr
	}
	return ""
}
