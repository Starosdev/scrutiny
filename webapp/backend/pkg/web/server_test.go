package web_test

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"io/ioutil"
	"net/http"
	"net/http/httptest"
	"os"
	"path"
	"strings"
	"testing"
	"time"

	"github.com/analogj/scrutiny/webapp/backend/pkg"
	"github.com/analogj/scrutiny/webapp/backend/pkg/config"
	mock_config "github.com/analogj/scrutiny/webapp/backend/pkg/config/mock"
	"github.com/analogj/scrutiny/webapp/backend/pkg/database"
	"github.com/analogj/scrutiny/webapp/backend/pkg/models"
	"github.com/analogj/scrutiny/webapp/backend/pkg/models/collector"
	"github.com/analogj/scrutiny/webapp/backend/pkg/web"
	"github.com/golang/mock/gomock"
	"github.com/sirupsen/logrus"
	"github.com/stretchr/testify/require"
	"github.com/stretchr/testify/suite"
)

/*
All tests in this file require the existance of a influxDB listening on port 8086

docker run --rm -it -p 8086:8086 \
-e DOCKER_INFLUXDB_INIT_MODE=setup \
-e DOCKER_INFLUXDB_INIT_USERNAME=admin \
-e DOCKER_INFLUXDB_INIT_PASSWORD=password12345 \
-e DOCKER_INFLUXDB_INIT_ORG=scrutiny \
-e DOCKER_INFLUXDB_INIT_BUCKET=metrics \
-e DOCKER_INFLUXDB_INIT_ADMIN_TOKEN=my-super-secret-auth-token \
influxdb:2.0
*/

//func TestMain(m *testing.M) {
//	setup()
//	code := m.Run()
//	shutdown()
//	os.Exit(code)
//}

// helperCreateFrontendFiles creates the index.html file required by the health check
func helperCreateFrontendFiles(t *testing.T, parentPath string) {
	indexPath := path.Join(parentPath, "index.html")
	err := ioutil.WriteFile(indexPath, []byte("<html></html>"), 0644)
	require.NoError(t, err)
}

func helperCreateAPIDocsFiles(t *testing.T, docsPath string) {
	err := os.MkdirAll(docsPath, 0755)
	require.NoError(t, err)

	swaggerPath := path.Join(docsPath, "swagger-ui.html")
	openAPIPath := path.Join(docsPath, "openapi.yaml")

	err = ioutil.WriteFile(swaggerPath, []byte(`<html><body>swagger<script>window.ui={url: "/api/docs/openapi.yaml"}</script></body></html>`), 0644)
	require.NoError(t, err)
	err = ioutil.WriteFile(openAPIPath, []byte("openapi: 3.0.3\ninfo:\n  title: test\n  version: 1.0.0\n"), 0644)
	require.NoError(t, err)
}

func helperCreateExecutable(t *testing.T, dir, name, content string) string {
	t.Helper()
	executablePath := path.Join(dir, name)
	err := os.WriteFile(executablePath, []byte(content), 0755)
	require.NoError(t, err)
	return executablePath
}

// InfluxDB will throw an error/ignore any submitted data with a timestamp older than the
// retention period. Lets fix this by opening test files, modifying the timestamp and returning an io.Reader
func helperReadSmartDataFileFixTimestamp(t *testing.T, smartDataFilepath string) io.Reader {
	metricsfile, err := os.Open(smartDataFilepath)
	require.NoError(t, err)

	metricsFileData, err := ioutil.ReadAll(metricsfile)
	require.NoError(t, err)

	//unmarshal because we need to change the timestamp
	var smartData collector.SmartInfo
	err = json.Unmarshal(metricsFileData, &smartData)
	require.NoError(t, err)
	smartData.LocalTime.TimeT = time.Now().Unix()
	updatedSmartDataBytes, err := json.Marshal(smartData)

	return bytes.NewReader(updatedSmartDataBytes)
}

// Define the suite, and absorb the built-in basic suite
// functionality from testify - including a T() method which
// returns the current testing context
type ServerTestSuite struct {
	suite.Suite
	Basepath   string
	InfluxHost string
}

// SetupSuite picks a reachable InfluxDB host before running integration tests, or skips the suite.
// The CI "Test Backend" job runs on the runner rather than in a job container, so its influxdb
// service is published on localhost:8086; the "influxdb" host name resolves only from inside a job
// container. Choosing "influxdb" whenever GITHUB_ACTIONS was set made this suite skip in CI.
func (suite *ServerTestSuite) SetupSuite() {
	client := &http.Client{Timeout: 2 * time.Second}
	for _, host := range []string{"localhost", "influxdb"} {
		response, err := client.Get(fmt.Sprintf("http://%s:8086/api/v2/setup", host))
		if err == nil {
			_ = response.Body.Close()
			suite.InfluxHost = host
			return
		}
	}
	if os.Getenv("SCRUTINY_REQUIRE_INFLUXDB") != "" {
		suite.T().Fatal("InfluxDB not available at localhost:8086 or influxdb:8086, and SCRUTINY_REQUIRE_INFLUXDB is set")
	}
	suite.T().Skip("Skipping integration tests: InfluxDB not available at localhost:8086 or influxdb:8086. See CLAUDE.md for setup instructions.")
}

// prepareAppEngine readies a test AppEngine for Setup. It lets config keys the test does not set return
// zero values, so a setting added to the server later does not fail every test that never mentions it;
// expectations the test already declared are matched first. It then migrates the test database through
// AppEngine.MigrateDatabase, the step Start runs before Setup. Migrations run once per process, so the
// guard is reset for each test database.
func (suite *ServerTestSuite) prepareAppEngine(ae *web.AppEngine) {
	if fakeConfig, ok := ae.Config.(*mock_config.MockInterface); ok {
		fakeConfig.EXPECT().Get(gomock.Any()).Return(nil).AnyTimes()
		fakeConfig.EXPECT().GetBool(gomock.Any()).Return(false).AnyTimes()
		fakeConfig.EXPECT().GetInt(gomock.Any()).Return(0).AnyTimes()
		fakeConfig.EXPECT().GetInt64(gomock.Any()).Return(int64(0)).AnyTimes()
		fakeConfig.EXPECT().GetIntSlice(gomock.Any()).Return(nil).AnyTimes()
		fakeConfig.EXPECT().GetString(gomock.Any()).Return("").AnyTimes()
		fakeConfig.EXPECT().GetStringSlice(gomock.Any()).Return(nil).AnyTimes()
		fakeConfig.EXPECT().IsSet(gomock.Any()).Return(false).AnyTimes()
	}
	database.ResetMigrationGuardForTests()
	suite.Require().NoError(ae.MigrateDatabase(logrus.WithField("test", suite.T().Name())))
}

// testInfluxBucket keeps this package's buckets separate from the ones pkg/database uses. Both
// packages are separate test binaries that `go test ./...` runs in parallel against one InfluxDB
// service container, so sharing a base bucket name means sharing the buckets and the data in
// them, which is what made bucket creation race in #1004.
const testInfluxBucket = "metrics_web_test"

func TestServerTestSuite_WithEmptyBasePath(t *testing.T) {
	emptyBasePathSuite := new(ServerTestSuite)
	emptyBasePathSuite.Basepath = ""
	suite.Run(t, emptyBasePathSuite)
}

func TestServerTestSuite_WithCustomBasePath(t *testing.T) {
	emptyBasePathSuite := new(ServerTestSuite)
	emptyBasePathSuite.Basepath = "/basepath"
	suite.Run(t, emptyBasePathSuite)
}

func (suite *ServerTestSuite) TestHealthRoute() {
	//setup
	parentPath, _ := ioutil.TempDir("", "")
	defer os.RemoveAll(parentPath)
	helperCreateFrontendFiles(suite.T(), parentPath)

	mockCtrl := gomock.NewController(suite.T())
	defer mockCtrl.Finish()
	fakeConfig := mock_config.NewMockInterface(mockCtrl)
	fakeConfig.EXPECT().SetDefault(gomock.Any(), gomock.Any()).AnyTimes()
	fakeConfig.EXPECT().UnmarshalKey(gomock.Any(), gomock.Any()).AnyTimes().Return(nil)
	fakeConfig.EXPECT().GetString("web.database.location").Return(path.Join(parentPath, "scrutiny_test.db")).AnyTimes()
	fakeConfig.EXPECT().GetString("web.database.journal_mode").Return("WAL").AnyTimes()
	fakeConfig.EXPECT().GetString("web.database.type").Return("sqlite").AnyTimes()
	fakeConfig.EXPECT().GetString("log.level").Return("INFO").AnyTimes()
	fakeConfig.EXPECT().GetString("web.src.frontend.path").Return(parentPath).AnyTimes()
	fakeConfig.EXPECT().GetString("web.listen.basepath").Return(suite.Basepath).AnyTimes()
	fakeConfig.EXPECT().GetBool("web.metrics.enabled").Return(false).AnyTimes()
	fakeConfig.EXPECT().GetBool("web.mqtt.enabled").Return(false).AnyTimes()
	fakeConfig.EXPECT().GetBool("web.auth.enabled").Return(false).AnyTimes()
	fakeConfig.EXPECT().GetBool("web.docs.public").Return(false).AnyTimes()
	fakeConfig.EXPECT().GetString("web.auth.token").Return("").AnyTimes()
	fakeConfig.EXPECT().GetString("web.auth.jwt_secret").Return("").AnyTimes()
	fakeConfig.EXPECT().GetInt("web.auth.jwt_expiry_hours").Return(24).AnyTimes()
	fakeConfig.EXPECT().GetString("web.metrics.token").Return("").AnyTimes()

	fakeConfig.EXPECT().GetString("web.influxdb.scheme").Return("http").AnyTimes()
	fakeConfig.EXPECT().GetString("web.influxdb.port").Return("8086").AnyTimes()
	fakeConfig.EXPECT().IsSet("web.influxdb.token").Return(true).AnyTimes()
	fakeConfig.EXPECT().GetString("web.influxdb.token").Return("my-super-secret-auth-token").AnyTimes()
	fakeConfig.EXPECT().GetString("web.influxdb.org").Return("scrutiny").AnyTimes()
	fakeConfig.EXPECT().GetString("web.influxdb.bucket").Return(testInfluxBucket).AnyTimes()
	fakeConfig.EXPECT().GetBool("web.influxdb.tls.insecure_skip_verify").Return(false).AnyTimes()
	fakeConfig.EXPECT().GetBool("web.influxdb.retention_policy").Return(false).AnyTimes()

	fakeConfig.EXPECT().GetIntSlice("failures.transient.ata").Return([]int{195}).AnyTimes()
	fakeConfig.EXPECT().GetStringSlice("failures.ignored.devstat").Return([]string{}).AnyTimes()
	fakeConfig.EXPECT().Get("smart.attribute_overrides").Return(nil).AnyTimes()
	fakeConfig.EXPECT().GetString("web.influxdb.host").Return(suite.InfluxHost).AnyTimes()

	ae := web.AppEngine{
		Config: fakeConfig,
	}

	suite.prepareAppEngine(&ae)
	router := ae.Setup(logrus.WithField("test", suite.T().Name()))

	//test
	w := httptest.NewRecorder()
	req, _ := http.NewRequest("GET", suite.Basepath+"/api/health", nil)
	router.ServeHTTP(w, req)

	//assert
	require.Equal(suite.T(), 200, w.Code)

	// Parse the JSON response to check the new structured format
	var response map[string]interface{}
	err := json.Unmarshal(w.Body.Bytes(), &response)
	require.NoError(suite.T(), err, "response should be valid JSON")
	require.Equal(suite.T(), true, response["success"], "success should be true")
	require.Equal(suite.T(), "healthy", response["status"], "status should be healthy")
	require.NotNil(suite.T(), response["checks"], "checks should be present")
}

func (suite *ServerTestSuite) TestHealthRoute_MissingFrontend() {
	//setup
	parentPath, _ := ioutil.TempDir("", "")
	defer os.RemoveAll(parentPath)

	// Do NOT create index.html to trigger the frontend check failure

	mockCtrl := gomock.NewController(suite.T())
	defer mockCtrl.Finish()
	fakeConfig := mock_config.NewMockInterface(mockCtrl)
	fakeConfig.EXPECT().SetDefault(gomock.Any(), gomock.Any()).AnyTimes()
	fakeConfig.EXPECT().UnmarshalKey(gomock.Any(), gomock.Any()).AnyTimes().Return(nil)
	fakeConfig.EXPECT().GetString("web.database.location").Return(path.Join(parentPath, "scrutiny_test.db")).AnyTimes()
	fakeConfig.EXPECT().GetString("web.database.journal_mode").Return("WAL").AnyTimes()
	fakeConfig.EXPECT().GetString("web.database.type").Return("sqlite").AnyTimes()
	fakeConfig.EXPECT().GetString("log.level").Return("INFO").AnyTimes()
	fakeConfig.EXPECT().GetString("web.src.frontend.path").Return(parentPath).AnyTimes()
	fakeConfig.EXPECT().GetString("web.listen.basepath").Return(suite.Basepath).AnyTimes()
	fakeConfig.EXPECT().GetBool("web.metrics.enabled").Return(false).AnyTimes()
	fakeConfig.EXPECT().GetBool("web.mqtt.enabled").Return(false).AnyTimes()
	fakeConfig.EXPECT().GetBool("web.auth.enabled").Return(false).AnyTimes()
	fakeConfig.EXPECT().GetBool("web.docs.public").Return(false).AnyTimes()
	fakeConfig.EXPECT().GetString("web.auth.token").Return("").AnyTimes()
	fakeConfig.EXPECT().GetString("web.auth.jwt_secret").Return("").AnyTimes()
	fakeConfig.EXPECT().GetInt("web.auth.jwt_expiry_hours").Return(24).AnyTimes()
	fakeConfig.EXPECT().GetString("web.metrics.token").Return("").AnyTimes()

	fakeConfig.EXPECT().GetString("web.influxdb.scheme").Return("http").AnyTimes()
	fakeConfig.EXPECT().GetString("web.influxdb.port").Return("8086").AnyTimes()
	fakeConfig.EXPECT().IsSet("web.influxdb.token").Return(true).AnyTimes()
	fakeConfig.EXPECT().GetString("web.influxdb.token").Return("my-super-secret-auth-token").AnyTimes()
	fakeConfig.EXPECT().GetString("web.influxdb.org").Return("scrutiny").AnyTimes()
	fakeConfig.EXPECT().GetString("web.influxdb.bucket").Return(testInfluxBucket).AnyTimes()
	fakeConfig.EXPECT().GetBool("web.influxdb.tls.insecure_skip_verify").Return(false).AnyTimes()
	fakeConfig.EXPECT().GetBool("web.influxdb.retention_policy").Return(false).AnyTimes()

	fakeConfig.EXPECT().GetIntSlice("failures.transient.ata").Return([]int{195}).AnyTimes()
	fakeConfig.EXPECT().GetStringSlice("failures.ignored.devstat").Return([]string{}).AnyTimes()
	fakeConfig.EXPECT().Get("smart.attribute_overrides").Return(nil).AnyTimes()
	fakeConfig.EXPECT().GetString("web.influxdb.host").Return(suite.InfluxHost).AnyTimes()

	ae := web.AppEngine{
		Config: fakeConfig,
	}

	suite.prepareAppEngine(&ae)
	router := ae.Setup(logrus.WithField("test", suite.T().Name()))

	//test
	w := httptest.NewRecorder()
	req, _ := http.NewRequest("GET", suite.Basepath+"/api/health", nil)
	router.ServeHTTP(w, req)

	//assert
	require.Equal(suite.T(), 500, w.Code)

	// Parse the JSON response to check the new structured format
	var response map[string]interface{}
	err := json.Unmarshal(w.Body.Bytes(), &response)
	require.NoError(suite.T(), err, "response should be valid JSON")
	require.Equal(suite.T(), false, response["success"], "success should be false")
	require.Equal(suite.T(), "unhealthy", response["status"], "status should be unhealthy")
	require.Contains(suite.T(), w.Body.String(), "Frontend files not found")
}

func (suite *ServerTestSuite) TestAPIDocsRoutes() {
	parentPath, _ := ioutil.TempDir("", "")
	defer os.RemoveAll(parentPath)

	frontendPath := path.Join(parentPath, "web")
	docsPath := path.Join(parentPath, "docs")
	err := os.MkdirAll(frontendPath, 0755)
	require.NoError(suite.T(), err)
	helperCreateFrontendFiles(suite.T(), frontendPath)
	helperCreateAPIDocsFiles(suite.T(), docsPath)

	mockCtrl := gomock.NewController(suite.T())
	defer mockCtrl.Finish()
	fakeConfig := mock_config.NewMockInterface(mockCtrl)
	fakeConfig.EXPECT().SetDefault(gomock.Any(), gomock.Any()).AnyTimes()
	fakeConfig.EXPECT().UnmarshalKey(gomock.Any(), gomock.Any()).AnyTimes().Return(nil)
	fakeConfig.EXPECT().GetString("web.database.location").Return(path.Join(parentPath, "scrutiny_test.db")).AnyTimes()
	fakeConfig.EXPECT().GetString("web.database.journal_mode").Return("WAL").AnyTimes()
	fakeConfig.EXPECT().GetString("web.database.type").Return("sqlite").AnyTimes()
	fakeConfig.EXPECT().GetString("log.level").Return("INFO").AnyTimes()
	fakeConfig.EXPECT().GetString("web.src.frontend.path").Return(frontendPath).AnyTimes()
	fakeConfig.EXPECT().GetString("web.listen.basepath").Return(suite.Basepath).AnyTimes()
	fakeConfig.EXPECT().GetBool("web.metrics.enabled").Return(false).AnyTimes()
	fakeConfig.EXPECT().GetBool("web.mqtt.enabled").Return(false).AnyTimes()
	fakeConfig.EXPECT().GetBool("web.auth.enabled").Return(false).AnyTimes()
	fakeConfig.EXPECT().GetBool("web.docs.public").Return(false).AnyTimes()
	fakeConfig.EXPECT().GetString("web.auth.token").Return("").AnyTimes()
	fakeConfig.EXPECT().GetString("web.auth.jwt_secret").Return("").AnyTimes()
	fakeConfig.EXPECT().GetInt("web.auth.jwt_expiry_hours").Return(24).AnyTimes()
	fakeConfig.EXPECT().GetString("web.metrics.token").Return("").AnyTimes()
	fakeConfig.EXPECT().GetString("web.influxdb.scheme").Return("http").AnyTimes()
	fakeConfig.EXPECT().GetString("web.influxdb.port").Return("8086").AnyTimes()
	fakeConfig.EXPECT().IsSet("web.influxdb.token").Return(true).AnyTimes()
	fakeConfig.EXPECT().GetString("web.influxdb.token").Return("my-super-secret-auth-token").AnyTimes()
	fakeConfig.EXPECT().GetString("web.influxdb.org").Return("scrutiny").AnyTimes()
	fakeConfig.EXPECT().GetString("web.influxdb.bucket").Return(testInfluxBucket).AnyTimes()
	fakeConfig.EXPECT().GetBool("web.influxdb.tls.insecure_skip_verify").Return(false).AnyTimes()
	fakeConfig.EXPECT().GetBool("web.influxdb.retention_policy").Return(false).AnyTimes()
	fakeConfig.EXPECT().GetIntSlice("failures.transient.ata").Return([]int{195}).AnyTimes()
	fakeConfig.EXPECT().GetStringSlice("failures.ignored.devstat").Return([]string{}).AnyTimes()
	fakeConfig.EXPECT().Get("smart.attribute_overrides").Return(nil).AnyTimes()
	fakeConfig.EXPECT().GetString("web.influxdb.host").Return(suite.InfluxHost).AnyTimes()

	ae := web.AppEngine{
		Config: fakeConfig,
	}
	suite.prepareAppEngine(&ae)
	router := ae.Setup(logrus.WithField("test", suite.T().Name()))

	swaggerResp := httptest.NewRecorder()
	swaggerReq, _ := http.NewRequest("GET", suite.Basepath+"/docs/api", nil)
	router.ServeHTTP(swaggerResp, swaggerReq)
	require.Equal(suite.T(), 200, swaggerResp.Code)
	require.Contains(suite.T(), swaggerResp.Body.String(), "swagger")
	require.Contains(suite.T(), swaggerResp.Body.String(), `url: "/api/docs/openapi.yaml"`)

	specResp := httptest.NewRecorder()
	specReq, _ := http.NewRequest("GET", suite.Basepath+"/api/docs/openapi.yaml", nil)
	router.ServeHTTP(specResp, specReq)
	require.Equal(suite.T(), 200, specResp.Code)
	require.Contains(suite.T(), specResp.Body.String(), "openapi: 3.0.3")
}

func (suite *ServerTestSuite) TestRegisterDevicesRoute() {
	//setup
	parentPath, _ := ioutil.TempDir("", "")
	defer os.RemoveAll(parentPath)
	helperCreateFrontendFiles(suite.T(), parentPath)
	mockCtrl := gomock.NewController(suite.T())
	defer mockCtrl.Finish()
	fakeConfig := mock_config.NewMockInterface(mockCtrl)
	fakeConfig.EXPECT().SetDefault(gomock.Any(), gomock.Any()).AnyTimes()
	fakeConfig.EXPECT().UnmarshalKey(gomock.Any(), gomock.Any()).AnyTimes().Return(nil)
	fakeConfig.EXPECT().GetString("web.database.location").Return(path.Join(parentPath, "scrutiny_test.db")).AnyTimes()
	fakeConfig.EXPECT().GetString("web.database.journal_mode").Return("WAL").AnyTimes()
	fakeConfig.EXPECT().GetString("web.database.type").Return("sqlite").AnyTimes()
	fakeConfig.EXPECT().GetString("log.level").Return("INFO").AnyTimes()
	fakeConfig.EXPECT().GetString("web.src.frontend.path").Return(parentPath).AnyTimes()
	fakeConfig.EXPECT().GetString("web.listen.basepath").Return(suite.Basepath).AnyTimes()
	fakeConfig.EXPECT().GetBool("web.metrics.enabled").Return(false).AnyTimes()
	fakeConfig.EXPECT().GetBool("web.mqtt.enabled").Return(false).AnyTimes()
	fakeConfig.EXPECT().GetBool("web.auth.enabled").Return(false).AnyTimes()
	fakeConfig.EXPECT().GetBool("web.docs.public").Return(false).AnyTimes()
	fakeConfig.EXPECT().GetString("web.auth.token").Return("").AnyTimes()
	fakeConfig.EXPECT().GetString("web.auth.jwt_secret").Return("").AnyTimes()
	fakeConfig.EXPECT().GetInt("web.auth.jwt_expiry_hours").Return(24).AnyTimes()
	fakeConfig.EXPECT().GetString("web.metrics.token").Return("").AnyTimes()
	fakeConfig.EXPECT().GetString("web.influxdb.scheme").Return("http").AnyTimes()
	fakeConfig.EXPECT().GetString("web.influxdb.port").Return("8086").AnyTimes()
	fakeConfig.EXPECT().IsSet("web.influxdb.token").Return(true).AnyTimes()
	fakeConfig.EXPECT().GetString("web.influxdb.token").Return("my-super-secret-auth-token").AnyTimes()
	fakeConfig.EXPECT().GetString("web.influxdb.org").Return("scrutiny").AnyTimes()
	fakeConfig.EXPECT().GetString("web.influxdb.bucket").Return(testInfluxBucket).AnyTimes()
	fakeConfig.EXPECT().GetBool("web.influxdb.tls.insecure_skip_verify").Return(false).AnyTimes()
	fakeConfig.EXPECT().GetBool("web.influxdb.retention_policy").Return(false).AnyTimes()
	fakeConfig.EXPECT().GetIntSlice("failures.transient.ata").Return([]int{195}).AnyTimes()
	fakeConfig.EXPECT().GetStringSlice("failures.ignored.devstat").Return([]string{}).AnyTimes()
	fakeConfig.EXPECT().Get("smart.attribute_overrides").Return(nil).AnyTimes()
	fakeConfig.EXPECT().GetString("web.influxdb.host").Return(suite.InfluxHost).AnyTimes()

	ae := web.AppEngine{
		Config: fakeConfig,
	}
	suite.prepareAppEngine(&ae)
	router := ae.Setup(logrus.WithField("test", suite.T().Name()))
	file, err := os.Open("testdata/register-devices-req.json")
	require.NoError(suite.T(), err)

	//test
	w := httptest.NewRecorder()
	req, _ := http.NewRequest("POST", suite.Basepath+"/api/devices/register", file)
	router.ServeHTTP(w, req)

	//assert
	require.Equal(suite.T(), 200, w.Code)
	var response struct {
		Success bool            `json:"success"`
		Data    []models.Device `json:"data"`
	}
	err = json.Unmarshal(w.Body.Bytes(), &response)
	require.NoError(suite.T(), err)
	require.True(suite.T(), response.Success)
	require.NotEmpty(suite.T(), response.Data)
	require.False(suite.T(), response.Data[0].SmartSupport.Available)
}

func (suite *ServerTestSuite) TestRegisterDevicesRoute_LegacySmartSupportBool() {
	parentPath, _ := ioutil.TempDir("", "")
	defer os.RemoveAll(parentPath)
	helperCreateFrontendFiles(suite.T(), parentPath)

	mockCtrl := gomock.NewController(suite.T())
	defer mockCtrl.Finish()
	fakeConfig := mock_config.NewMockInterface(mockCtrl)
	fakeConfig.EXPECT().SetDefault(gomock.Any(), gomock.Any()).AnyTimes()
	fakeConfig.EXPECT().UnmarshalKey(gomock.Any(), gomock.Any()).AnyTimes().Return(nil)
	fakeConfig.EXPECT().GetString("web.database.location").Return(path.Join(parentPath, "scrutiny_test.db")).AnyTimes()
	fakeConfig.EXPECT().GetString("web.database.journal_mode").Return("WAL").AnyTimes()
	fakeConfig.EXPECT().GetString("web.database.type").Return("sqlite").AnyTimes()
	fakeConfig.EXPECT().GetString("log.level").Return("INFO").AnyTimes()
	fakeConfig.EXPECT().GetString("web.src.frontend.path").Return(parentPath).AnyTimes()
	fakeConfig.EXPECT().GetString("web.listen.basepath").Return(suite.Basepath).AnyTimes()
	fakeConfig.EXPECT().GetBool("web.metrics.enabled").Return(false).AnyTimes()
	fakeConfig.EXPECT().GetBool("web.mqtt.enabled").Return(false).AnyTimes()
	fakeConfig.EXPECT().GetBool("web.auth.enabled").Return(false).AnyTimes()
	fakeConfig.EXPECT().GetBool("web.docs.public").Return(false).AnyTimes()
	fakeConfig.EXPECT().GetString("web.auth.token").Return("").AnyTimes()
	fakeConfig.EXPECT().GetString("web.auth.jwt_secret").Return("").AnyTimes()
	fakeConfig.EXPECT().GetInt("web.auth.jwt_expiry_hours").Return(24).AnyTimes()
	fakeConfig.EXPECT().GetString("web.metrics.token").Return("").AnyTimes()
	fakeConfig.EXPECT().GetString("web.influxdb.scheme").Return("http").AnyTimes()
	fakeConfig.EXPECT().GetString("web.influxdb.port").Return("8086").AnyTimes()
	fakeConfig.EXPECT().IsSet("web.influxdb.token").Return(true).AnyTimes()
	fakeConfig.EXPECT().GetString("web.influxdb.token").Return("my-super-secret-auth-token").AnyTimes()
	fakeConfig.EXPECT().GetString("web.influxdb.org").Return("scrutiny").AnyTimes()
	fakeConfig.EXPECT().GetString("web.influxdb.bucket").Return(testInfluxBucket).AnyTimes()
	fakeConfig.EXPECT().GetBool("web.influxdb.tls.insecure_skip_verify").Return(false).AnyTimes()
	fakeConfig.EXPECT().GetBool("web.influxdb.retention_policy").Return(false).AnyTimes()
	fakeConfig.EXPECT().GetIntSlice("failures.transient.ata").Return([]int{195}).AnyTimes()
	fakeConfig.EXPECT().GetStringSlice("failures.ignored.devstat").Return([]string{}).AnyTimes()
	fakeConfig.EXPECT().Get("smart.attribute_overrides").Return(nil).AnyTimes()
	fakeConfig.EXPECT().GetString("web.influxdb.host").Return(suite.InfluxHost).AnyTimes()

	ae := web.AppEngine{
		Config: fakeConfig,
	}
	suite.prepareAppEngine(&ae)
	router := ae.Setup(logrus.WithField("test", suite.T().Name()))
	file, err := os.Open("testdata/register-devices-req-legacy-smart-support.json")
	require.NoError(suite.T(), err)

	w := httptest.NewRecorder()
	req, _ := http.NewRequest("POST", suite.Basepath+"/api/devices/register", file)
	router.ServeHTTP(w, req)

	require.Equal(suite.T(), 200, w.Code)
	var response struct {
		Success bool            `json:"success"`
		Data    []models.Device `json:"data"`
	}
	err = json.Unmarshal(w.Body.Bytes(), &response)
	require.NoError(suite.T(), err)
	require.True(suite.T(), response.Success)
	require.Len(suite.T(), response.Data, 1)
	require.True(suite.T(), response.Data[0].SmartSupport.Available)
	require.Nil(suite.T(), response.Data[0].SmartSupport.Enabled)
}

func (suite *ServerTestSuite) TestRegisterDevicesRoute_LegacySmartSupportString() {
	parentPath, _ := ioutil.TempDir("", "")
	defer os.RemoveAll(parentPath)
	helperCreateFrontendFiles(suite.T(), parentPath)

	mockCtrl := gomock.NewController(suite.T())
	defer mockCtrl.Finish()
	fakeConfig := mock_config.NewMockInterface(mockCtrl)
	fakeConfig.EXPECT().SetDefault(gomock.Any(), gomock.Any()).AnyTimes()
	fakeConfig.EXPECT().UnmarshalKey(gomock.Any(), gomock.Any()).AnyTimes().Return(nil)
	fakeConfig.EXPECT().GetString("web.database.location").Return(path.Join(parentPath, "scrutiny_test.db")).AnyTimes()
	fakeConfig.EXPECT().GetString("web.database.journal_mode").Return("WAL").AnyTimes()
	fakeConfig.EXPECT().GetString("web.database.type").Return("sqlite").AnyTimes()
	fakeConfig.EXPECT().GetString("log.level").Return("INFO").AnyTimes()
	fakeConfig.EXPECT().GetString("web.src.frontend.path").Return(parentPath).AnyTimes()
	fakeConfig.EXPECT().GetString("web.listen.basepath").Return(suite.Basepath).AnyTimes()
	fakeConfig.EXPECT().GetBool("web.metrics.enabled").Return(false).AnyTimes()
	fakeConfig.EXPECT().GetBool("web.mqtt.enabled").Return(false).AnyTimes()
	fakeConfig.EXPECT().GetBool("web.auth.enabled").Return(false).AnyTimes()
	fakeConfig.EXPECT().GetString("web.auth.token").Return("").AnyTimes()
	fakeConfig.EXPECT().GetString("web.auth.jwt_secret").Return("").AnyTimes()
	fakeConfig.EXPECT().GetInt("web.auth.jwt_expiry_hours").Return(24).AnyTimes()
	fakeConfig.EXPECT().GetString("web.metrics.token").Return("").AnyTimes()
	fakeConfig.EXPECT().GetString("web.influxdb.scheme").Return("http").AnyTimes()
	fakeConfig.EXPECT().GetString("web.influxdb.port").Return("8086").AnyTimes()
	fakeConfig.EXPECT().IsSet("web.influxdb.token").Return(true).AnyTimes()
	fakeConfig.EXPECT().GetString("web.influxdb.token").Return("my-super-secret-auth-token").AnyTimes()
	fakeConfig.EXPECT().GetString("web.influxdb.org").Return("scrutiny").AnyTimes()
	fakeConfig.EXPECT().GetString("web.influxdb.bucket").Return(testInfluxBucket).AnyTimes()
	fakeConfig.EXPECT().GetBool("web.influxdb.tls.insecure_skip_verify").Return(false).AnyTimes()
	fakeConfig.EXPECT().GetBool("web.influxdb.retention_policy").Return(false).AnyTimes()
	fakeConfig.EXPECT().GetIntSlice("failures.transient.ata").Return([]int{195}).AnyTimes()
	fakeConfig.EXPECT().GetStringSlice("failures.ignored.devstat").Return([]string{}).AnyTimes()
	fakeConfig.EXPECT().Get("smart.attribute_overrides").Return(nil).AnyTimes()
	fakeConfig.EXPECT().GetString("web.influxdb.host").Return(suite.InfluxHost).AnyTimes()

	ae := web.AppEngine{
		Config: fakeConfig,
	}
	suite.prepareAppEngine(&ae)
	router := ae.Setup(logrus.WithField("test", suite.T().Name()))

	body := `{"data":[{"device_id":"legacy-device-id-2","wwn":"legacy-wwn-2","device_name":"sdb","manufacturer":"LegacyCorp","model_name":"Legacy Disk","interface_type":"SATA","interface_speed":"6.0 Gb/s","serial_number":"LEGACY456","firmware":"1.0","rotational_speed":7200,"capacity":1000000,"form_factor":"3.5 inches","smart_support":"true","device_protocol":"ATA","device_type":"sat","host_id":"legacy-host","collector_version":"1.52.0"}]}`
	w := httptest.NewRecorder()
	req, _ := http.NewRequest("POST", suite.Basepath+"/api/devices/register", strings.NewReader(body))
	router.ServeHTTP(w, req)

	require.Equal(suite.T(), 200, w.Code)
	var response struct {
		Success bool            `json:"success"`
		Data    []models.Device `json:"data"`
	}
	err := json.Unmarshal(w.Body.Bytes(), &response)
	require.NoError(suite.T(), err)
	require.True(suite.T(), response.Success)
	require.Len(suite.T(), response.Data, 1)
	require.True(suite.T(), response.Data[0].SmartSupport.Available)
	require.Nil(suite.T(), response.Data[0].SmartSupport.Enabled)
}

func (suite *ServerTestSuite) TestUploadDeviceMetricsRoute() {
	//setup
	parentPath, _ := ioutil.TempDir("", "")
	defer os.RemoveAll(parentPath)
	helperCreateFrontendFiles(suite.T(), parentPath)
	mockCtrl := gomock.NewController(suite.T())
	defer mockCtrl.Finish()
	fakeConfig := mock_config.NewMockInterface(mockCtrl)
	fakeConfig.EXPECT().SetDefault(gomock.Any(), gomock.Any()).AnyTimes()
	fakeConfig.EXPECT().UnmarshalKey(gomock.Any(), gomock.Any()).AnyTimes().Return(nil)
	fakeConfig.EXPECT().GetString("web.database.location").AnyTimes().Return(path.Join(parentPath, "scrutiny_test.db"))
	fakeConfig.EXPECT().GetString("web.database.journal_mode").Return("WAL").AnyTimes()
	fakeConfig.EXPECT().GetString("web.database.type").Return("sqlite").AnyTimes()
	fakeConfig.EXPECT().GetString("log.level").Return("INFO").AnyTimes()
	fakeConfig.EXPECT().GetString("web.src.frontend.path").AnyTimes().Return(parentPath)
	fakeConfig.EXPECT().GetString("web.listen.basepath").Return(suite.Basepath).AnyTimes()
	fakeConfig.EXPECT().GetBool("web.metrics.enabled").Return(false).AnyTimes()
	fakeConfig.EXPECT().GetBool("web.mqtt.enabled").Return(false).AnyTimes()
	fakeConfig.EXPECT().GetBool("web.auth.enabled").Return(false).AnyTimes()
	fakeConfig.EXPECT().GetBool("web.docs.public").Return(false).AnyTimes()
	fakeConfig.EXPECT().GetString("web.auth.token").Return("").AnyTimes()
	fakeConfig.EXPECT().GetString("web.auth.jwt_secret").Return("").AnyTimes()
	fakeConfig.EXPECT().GetInt("web.auth.jwt_expiry_hours").Return(24).AnyTimes()
	fakeConfig.EXPECT().GetString("web.metrics.token").Return("").AnyTimes()
	fakeConfig.EXPECT().GetString("web.influxdb.scheme").Return("http").AnyTimes()
	fakeConfig.EXPECT().GetString("web.influxdb.port").Return("8086").AnyTimes()
	fakeConfig.EXPECT().IsSet("web.influxdb.token").Return(true).AnyTimes()
	fakeConfig.EXPECT().GetString("web.influxdb.token").Return("my-super-secret-auth-token").AnyTimes()
	fakeConfig.EXPECT().GetString("web.influxdb.org").Return("scrutiny").AnyTimes()
	fakeConfig.EXPECT().GetString("web.influxdb.bucket").Return(testInfluxBucket).AnyTimes()
	fakeConfig.EXPECT().GetBool("user.metrics.repeat_notifications").Return(true).AnyTimes()
	fakeConfig.EXPECT().GetBool("user.collector.retrieve_sct_temperature_history").Return(true).AnyTimes()
	fakeConfig.EXPECT().GetBool("web.influxdb.tls.insecure_skip_verify").Return(false).AnyTimes()
	fakeConfig.EXPECT().GetBool("web.influxdb.retention_policy").Return(false).AnyTimes()
	fakeConfig.EXPECT().GetIntSlice("failures.transient.ata").Return([]int{195}).AnyTimes()
	fakeConfig.EXPECT().GetStringSlice("failures.ignored.devstat").Return([]string{}).AnyTimes()
	fakeConfig.EXPECT().Get("smart.attribute_overrides").Return(nil).AnyTimes()
	fakeConfig.EXPECT().GetString("web.influxdb.host").Return(suite.InfluxHost).AnyTimes()
	fakeConfig.EXPECT().GetInt(fmt.Sprintf("%s.metrics.notify_level", config.DB_USER_SETTINGS_SUBKEY)).AnyTimes().Return(int(pkg.MetricsNotifyLevelFail))
	fakeConfig.EXPECT().GetInt(fmt.Sprintf("%s.metrics.status_filter_attributes", config.DB_USER_SETTINGS_SUBKEY)).AnyTimes().Return(int(pkg.MetricsStatusFilterAttributesAll))
	fakeConfig.EXPECT().GetInt(fmt.Sprintf("%s.metrics.status_threshold", config.DB_USER_SETTINGS_SUBKEY)).AnyTimes().Return(int(pkg.MetricsStatusThresholdBoth))

	ae := web.AppEngine{
		Config: fakeConfig,
	}
	suite.prepareAppEngine(&ae)
	router := ae.Setup(logrus.WithField("test", suite.T().Name()))
	devicesfile, err := os.Open("testdata/register-devices-single-req.json")
	require.NoError(suite.T(), err)

	metricsfile := helperReadSmartDataFileFixTimestamp(suite.T(), "testdata/upload-device-metrics-req.json")

	//test
	wr := httptest.NewRecorder()
	req, _ := http.NewRequest("POST", suite.Basepath+"/api/devices/register", devicesfile)
	router.ServeHTTP(wr, req)
	require.Equal(suite.T(), 200, wr.Code)

	mr := httptest.NewRecorder()
	req, _ = http.NewRequest("POST", suite.Basepath+"/api/device/0x5000cca264eb01d7/smart", metricsfile)
	router.ServeHTTP(mr, req)
	require.Equal(suite.T(), 200, mr.Code)

	//assert
}

func (suite *ServerTestSuite) TestPopulateMultiple() {
	//setup
	parentPath, _ := ioutil.TempDir("", "")
	defer os.RemoveAll(parentPath)
	helperCreateFrontendFiles(suite.T(), parentPath)
	mockCtrl := gomock.NewController(suite.T())
	defer mockCtrl.Finish()
	fakeConfig := mock_config.NewMockInterface(mockCtrl)
	fakeConfig.EXPECT().SetDefault(gomock.Any(), gomock.Any()).AnyTimes()
	fakeConfig.EXPECT().UnmarshalKey(gomock.Any(), gomock.Any()).AnyTimes().Return(nil)
	//fakeConfig.EXPECT().GetString("web.database.location").AnyTimes().Return("testdata/scrutiny_test.db")
	fakeConfig.EXPECT().GetStringSlice("notify.urls").Return([]string{}).AnyTimes()
	fakeConfig.EXPECT().GetString("notify.urls").Return("").AnyTimes()
	fakeConfig.EXPECT().GetInt(fmt.Sprintf("%s.metrics.notify_level", config.DB_USER_SETTINGS_SUBKEY)).AnyTimes().Return(int(pkg.MetricsNotifyLevelFail))
	fakeConfig.EXPECT().GetInt(fmt.Sprintf("%s.metrics.status_filter_attributes", config.DB_USER_SETTINGS_SUBKEY)).AnyTimes().Return(int(pkg.MetricsStatusFilterAttributesAll))
	fakeConfig.EXPECT().GetInt(fmt.Sprintf("%s.metrics.status_threshold", config.DB_USER_SETTINGS_SUBKEY)).AnyTimes().Return(int(pkg.MetricsStatusThresholdBoth))
	fakeConfig.EXPECT().GetString("web.database.location").AnyTimes().Return(path.Join(parentPath, "scrutiny_test.db"))
	fakeConfig.EXPECT().GetString("web.database.journal_mode").Return("WAL").AnyTimes()
	fakeConfig.EXPECT().GetString("web.database.type").Return("sqlite").AnyTimes()
	fakeConfig.EXPECT().GetString("log.level").Return("INFO").AnyTimes()
	fakeConfig.EXPECT().GetString("web.src.frontend.path").AnyTimes().Return(parentPath)
	fakeConfig.EXPECT().GetString("web.listen.basepath").Return(suite.Basepath).AnyTimes()
	fakeConfig.EXPECT().GetBool("web.metrics.enabled").Return(false).AnyTimes()
	fakeConfig.EXPECT().GetBool("web.mqtt.enabled").Return(false).AnyTimes()
	fakeConfig.EXPECT().GetBool("web.auth.enabled").Return(false).AnyTimes()
	fakeConfig.EXPECT().GetBool("web.docs.public").Return(false).AnyTimes()
	fakeConfig.EXPECT().GetString("web.auth.token").Return("").AnyTimes()
	fakeConfig.EXPECT().GetString("web.auth.jwt_secret").Return("").AnyTimes()
	fakeConfig.EXPECT().GetInt("web.auth.jwt_expiry_hours").Return(24).AnyTimes()
	fakeConfig.EXPECT().GetString("web.metrics.token").Return("").AnyTimes()
	fakeConfig.EXPECT().GetString("web.influxdb.scheme").Return("http").AnyTimes()
	fakeConfig.EXPECT().GetString("web.influxdb.port").Return("8086").AnyTimes()
	fakeConfig.EXPECT().IsSet("web.influxdb.token").Return(true).AnyTimes()
	fakeConfig.EXPECT().GetString("web.influxdb.token").Return("my-super-secret-auth-token").AnyTimes()
	fakeConfig.EXPECT().GetString("web.influxdb.org").Return("scrutiny").AnyTimes()
	fakeConfig.EXPECT().GetString("web.influxdb.bucket").Return(testInfluxBucket).AnyTimes()
	fakeConfig.EXPECT().GetBool("user.metrics.repeat_notifications").Return(true).AnyTimes()
	fakeConfig.EXPECT().GetBool("user.collector.retrieve_sct_temperature_history").Return(true).AnyTimes()
	fakeConfig.EXPECT().GetBool("web.influxdb.tls.insecure_skip_verify").Return(false).AnyTimes()
	fakeConfig.EXPECT().GetBool("web.influxdb.retention_policy").Return(false).AnyTimes()
	fakeConfig.EXPECT().GetIntSlice("failures.transient.ata").Return([]int{195}).AnyTimes()
	fakeConfig.EXPECT().GetStringSlice("failures.ignored.devstat").Return([]string{}).AnyTimes()
	fakeConfig.EXPECT().Get("smart.attribute_overrides").Return(nil).AnyTimes()
	fakeConfig.EXPECT().GetString("web.influxdb.host").Return(suite.InfluxHost).AnyTimes()

	ae := web.AppEngine{
		Config: fakeConfig,
	}
	suite.prepareAppEngine(&ae)
	router := ae.Setup(logrus.WithField("test", suite.T().Name()))
	devicesfile, err := os.Open("testdata/register-devices-req.json")
	require.NoError(suite.T(), err)

	metricsfile := helperReadSmartDataFileFixTimestamp(suite.T(), "../models/testdata/smart-ata.json")
	failfile := helperReadSmartDataFileFixTimestamp(suite.T(), "../models/testdata/smart-fail2.json")
	nvmefile := helperReadSmartDataFileFixTimestamp(suite.T(), "../models/testdata/smart-nvme.json")
	scsifile := helperReadSmartDataFileFixTimestamp(suite.T(), "../models/testdata/smart-scsi.json")
	scsi2file := helperReadSmartDataFileFixTimestamp(suite.T(), "../models/testdata/smart-scsi2.json")

	//test
	wr := httptest.NewRecorder()
	req, _ := http.NewRequest("POST", suite.Basepath+"/api/devices/register", devicesfile)
	router.ServeHTTP(wr, req)
	require.Equal(suite.T(), 200, wr.Code)

	mr := httptest.NewRecorder()
	req, _ = http.NewRequest("POST", suite.Basepath+"/api/device/0x5000cca264eb01d7/smart", metricsfile)
	router.ServeHTTP(mr, req)
	require.Equal(suite.T(), 200, mr.Code)

	fr := httptest.NewRecorder()
	req, _ = http.NewRequest("POST", suite.Basepath+"/api/device/0x5000cca264ec3183/smart", failfile)
	router.ServeHTTP(fr, req)
	require.Equal(suite.T(), 200, fr.Code)

	nr := httptest.NewRecorder()
	req, _ = http.NewRequest("POST", suite.Basepath+"/api/device/0x5002538e40a22954/smart", nvmefile)
	router.ServeHTTP(nr, req)
	require.Equal(suite.T(), 200, nr.Code)

	sr := httptest.NewRecorder()
	req, _ = http.NewRequest("POST", suite.Basepath+"/api/device/0x5000cca252c859cc/smart", scsifile)
	router.ServeHTTP(sr, req)
	require.Equal(suite.T(), 200, sr.Code)

	s2r := httptest.NewRecorder()
	req, _ = http.NewRequest("POST", suite.Basepath+"/api/device/0x5000cca264ebc248/smart", scsi2file)
	router.ServeHTTP(s2r, req)
	require.Equal(suite.T(), 200, s2r.Code)

	//assert
}

//TODO: this test should use a recorded request/response playback.
//func TestSendTestNotificationRoute(t *testing.T) {
//	//setup
//	parentPath, _ := ioutil.TempDir("", "")
//	defer os.RemoveAll(parentPath)
//	mockCtrl := gomock.NewController(t)
//	defer mockCtrl.Finish()
//	fakeConfig := mock_config.NewMockInterface(mockCtrl)
//	fakeConfig.EXPECT().GetString("web.database.location").AnyTimes().Return(path.Join(parentPath, "scrutiny_test.db"))
//	fakeConfig.EXPECT().GetString("web.src.frontend.path").AnyTimes().Return(parentPath)
//	fakeConfig.EXPECT().GetStringSlice("notify.urls").AnyTimes().Return([]string{"https://scrutiny.requestcatcher.com/test"})
//	ae := web.AppEngine{
//		Config: fakeConfig,
//	}
//	router := ae.Setup(logrus.New())
//
//	//test
//	wr := httptest.NewRecorder()
//	req, _ := http.NewRequest("POST", "/api/health/notify", strings.NewReader("{}"))
//	router.ServeHTTP(wr, req)
//
//	//assert
//	require.Equal(t, 200, wr.Code)
//}

func (suite *ServerTestSuite) TestSendTestNotificationRoute_WebhookFailure() {
	//setup
	parentPath, _ := ioutil.TempDir("", "")
	defer os.RemoveAll(parentPath)
	helperCreateFrontendFiles(suite.T(), parentPath)
	mockCtrl := gomock.NewController(suite.T())
	defer mockCtrl.Finish()
	fakeConfig := mock_config.NewMockInterface(mockCtrl)
	fakeConfig.EXPECT().SetDefault(gomock.Any(), gomock.Any()).AnyTimes()
	fakeConfig.EXPECT().UnmarshalKey(gomock.Any(), gomock.Any()).AnyTimes().Return(nil)
	fakeConfig.EXPECT().GetString("web.database.location").AnyTimes().Return(path.Join(parentPath, "scrutiny_test.db"))
	fakeConfig.EXPECT().GetString("web.database.journal_mode").Return("WAL").AnyTimes()
	fakeConfig.EXPECT().GetString("web.database.type").Return("sqlite").AnyTimes()
	fakeConfig.EXPECT().GetString("log.level").Return("INFO").AnyTimes()
	fakeConfig.EXPECT().GetString("web.src.frontend.path").AnyTimes().Return(parentPath)
	fakeConfig.EXPECT().GetString("web.listen.basepath").Return(suite.Basepath).AnyTimes()
	fakeConfig.EXPECT().GetBool("web.metrics.enabled").Return(false).AnyTimes()
	fakeConfig.EXPECT().GetBool("web.mqtt.enabled").Return(false).AnyTimes()
	fakeConfig.EXPECT().GetBool("web.auth.enabled").Return(false).AnyTimes()
	fakeConfig.EXPECT().GetBool("web.docs.public").Return(false).AnyTimes()
	fakeConfig.EXPECT().GetString("web.auth.token").Return("").AnyTimes()
	fakeConfig.EXPECT().GetString("web.auth.jwt_secret").Return("").AnyTimes()
	fakeConfig.EXPECT().GetInt("web.auth.jwt_expiry_hours").Return(24).AnyTimes()
	fakeConfig.EXPECT().GetString("web.metrics.token").Return("").AnyTimes()
	fakeConfig.EXPECT().GetString("web.influxdb.scheme").Return("http").AnyTimes()
	fakeConfig.EXPECT().GetString("web.influxdb.port").Return("8086").AnyTimes()
	fakeConfig.EXPECT().IsSet("web.influxdb.token").Return(true).AnyTimes()
	fakeConfig.EXPECT().GetString("web.influxdb.token").Return("my-super-secret-auth-token").AnyTimes()
	fakeConfig.EXPECT().GetString("web.influxdb.org").Return("scrutiny").AnyTimes()
	fakeConfig.EXPECT().GetString("web.influxdb.bucket").Return(testInfluxBucket).AnyTimes()
	fakeConfig.EXPECT().GetBool("web.influxdb.tls.insecure_skip_verify").Return(false).AnyTimes()
	fakeConfig.EXPECT().GetBool("web.influxdb.retention_policy").Return(false).AnyTimes()
	fakeConfig.EXPECT().GetIntSlice("failures.transient.ata").Return([]int{195}).AnyTimes()
	fakeConfig.EXPECT().GetStringSlice("failures.ignored.devstat").Return([]string{}).AnyTimes()
	fakeConfig.EXPECT().Get("smart.attribute_overrides").Return(nil).AnyTimes()
	fakeConfig.EXPECT().GetStringSlice("notify.urls").AnyTimes().Return([]string{"https://unroutable.domain.example.asdfghj"})
	fakeConfig.EXPECT().GetString("notify.urls").Return("").AnyTimes()
	fakeConfig.EXPECT().GetInt(fmt.Sprintf("%s.metrics.notify_level", config.DB_USER_SETTINGS_SUBKEY)).AnyTimes().Return(int(pkg.MetricsNotifyLevelFail))
	fakeConfig.EXPECT().GetInt(fmt.Sprintf("%s.metrics.status_filter_attributes", config.DB_USER_SETTINGS_SUBKEY)).AnyTimes().Return(int(pkg.MetricsStatusFilterAttributesAll))
	fakeConfig.EXPECT().GetInt(fmt.Sprintf("%s.metrics.status_threshold", config.DB_USER_SETTINGS_SUBKEY)).AnyTimes().Return(int(pkg.MetricsStatusThresholdBoth))

	fakeConfig.EXPECT().GetString("web.influxdb.host").Return(suite.InfluxHost).AnyTimes()

	ae := web.AppEngine{
		Config: fakeConfig,
	}
	suite.prepareAppEngine(&ae)
	router := ae.Setup(logrus.WithField("test", suite.T().Name()))

	//test
	wr := httptest.NewRecorder()
	req, _ := http.NewRequest("POST", suite.Basepath+"/api/health/notify", strings.NewReader("{}"))
	router.ServeHTTP(wr, req)

	//assert
	require.Equal(suite.T(), 500, wr.Code)
}

func (suite *ServerTestSuite) TestSendTestNotificationRoute_ScriptFailure() {
	//setup
	parentPath, _ := ioutil.TempDir("", "")
	defer os.RemoveAll(parentPath)
	helperCreateFrontendFiles(suite.T(), parentPath)
	mockCtrl := gomock.NewController(suite.T())
	defer mockCtrl.Finish()
	fakeConfig := mock_config.NewMockInterface(mockCtrl)
	fakeConfig.EXPECT().SetDefault(gomock.Any(), gomock.Any()).AnyTimes()
	fakeConfig.EXPECT().UnmarshalKey(gomock.Any(), gomock.Any()).AnyTimes().Return(nil)
	fakeConfig.EXPECT().GetString("web.database.location").AnyTimes().Return(path.Join(parentPath, "scrutiny_test.db"))
	fakeConfig.EXPECT().GetString("web.database.journal_mode").Return("WAL").AnyTimes()
	fakeConfig.EXPECT().GetString("web.database.type").Return("sqlite").AnyTimes()
	fakeConfig.EXPECT().GetString("log.level").Return("INFO").AnyTimes()
	fakeConfig.EXPECT().GetString("web.src.frontend.path").AnyTimes().Return(parentPath)
	fakeConfig.EXPECT().GetString("web.listen.basepath").Return(suite.Basepath).AnyTimes()
	fakeConfig.EXPECT().GetBool("web.metrics.enabled").Return(false).AnyTimes()
	fakeConfig.EXPECT().GetBool("web.mqtt.enabled").Return(false).AnyTimes()
	fakeConfig.EXPECT().GetBool("web.auth.enabled").Return(false).AnyTimes()
	fakeConfig.EXPECT().GetBool("web.docs.public").Return(false).AnyTimes()
	fakeConfig.EXPECT().GetString("web.auth.token").Return("").AnyTimes()
	fakeConfig.EXPECT().GetString("web.auth.jwt_secret").Return("").AnyTimes()
	fakeConfig.EXPECT().GetInt("web.auth.jwt_expiry_hours").Return(24).AnyTimes()
	fakeConfig.EXPECT().GetString("web.metrics.token").Return("").AnyTimes()
	fakeConfig.EXPECT().GetString("web.influxdb.scheme").Return("http").AnyTimes()
	fakeConfig.EXPECT().GetString("web.influxdb.port").Return("8086").AnyTimes()
	fakeConfig.EXPECT().IsSet("web.influxdb.token").Return(true).AnyTimes()
	fakeConfig.EXPECT().GetString("web.influxdb.token").Return("my-super-secret-auth-token").AnyTimes()
	fakeConfig.EXPECT().GetString("web.influxdb.org").Return("scrutiny").AnyTimes()
	fakeConfig.EXPECT().GetString("web.influxdb.bucket").Return(testInfluxBucket).AnyTimes()
	fakeConfig.EXPECT().GetBool("web.influxdb.tls.insecure_skip_verify").Return(false).AnyTimes()
	fakeConfig.EXPECT().GetBool("web.influxdb.retention_policy").Return(false).AnyTimes()
	fakeConfig.EXPECT().GetIntSlice("failures.transient.ata").Return([]int{195}).AnyTimes()
	fakeConfig.EXPECT().GetStringSlice("failures.ignored.devstat").Return([]string{}).AnyTimes()
	fakeConfig.EXPECT().Get("smart.attribute_overrides").Return(nil).AnyTimes()
	fakeConfig.EXPECT().GetStringSlice("notify.urls").AnyTimes().Return([]string{"script:///missing/path/on/disk"})
	fakeConfig.EXPECT().GetString("notify.urls").Return("").AnyTimes()
	fakeConfig.EXPECT().GetInt(fmt.Sprintf("%s.metrics.notify_level", config.DB_USER_SETTINGS_SUBKEY)).AnyTimes().Return(int(pkg.MetricsNotifyLevelFail))
	fakeConfig.EXPECT().GetInt(fmt.Sprintf("%s.metrics.status_filter_attributes", config.DB_USER_SETTINGS_SUBKEY)).AnyTimes().Return(int(pkg.MetricsStatusFilterAttributesAll))
	fakeConfig.EXPECT().GetInt(fmt.Sprintf("%s.metrics.status_threshold", config.DB_USER_SETTINGS_SUBKEY)).AnyTimes().Return(int(pkg.MetricsStatusThresholdBoth))

	fakeConfig.EXPECT().GetString("web.influxdb.host").Return(suite.InfluxHost).AnyTimes()

	ae := web.AppEngine{
		Config: fakeConfig,
	}
	suite.prepareAppEngine(&ae)
	router := ae.Setup(logrus.WithField("test", suite.T().Name()))

	//test
	wr := httptest.NewRecorder()
	req, _ := http.NewRequest("POST", suite.Basepath+"/api/health/notify", strings.NewReader("{}"))
	router.ServeHTTP(wr, req)

	//assert
	require.Equal(suite.T(), 500, wr.Code)
}

func (suite *ServerTestSuite) TestSendTestNotificationRoute_ScriptSuccess() {
	//setup
	parentPath, _ := ioutil.TempDir("", "")
	defer os.RemoveAll(parentPath)
	helperCreateFrontendFiles(suite.T(), parentPath)
	mockCtrl := gomock.NewController(suite.T())
	defer mockCtrl.Finish()
	fakeConfig := mock_config.NewMockInterface(mockCtrl)
	fakeConfig.EXPECT().SetDefault(gomock.Any(), gomock.Any()).AnyTimes()
	fakeConfig.EXPECT().UnmarshalKey(gomock.Any(), gomock.Any()).AnyTimes().Return(nil)
	fakeConfig.EXPECT().GetString("web.database.location").AnyTimes().Return(path.Join(parentPath, "scrutiny_test.db"))
	fakeConfig.EXPECT().GetString("web.database.journal_mode").Return("WAL").AnyTimes()
	fakeConfig.EXPECT().GetString("web.database.type").Return("sqlite").AnyTimes()
	fakeConfig.EXPECT().GetString("log.level").Return("INFO").AnyTimes()
	fakeConfig.EXPECT().GetString("web.src.frontend.path").AnyTimes().Return(parentPath)
	fakeConfig.EXPECT().GetString("web.listen.basepath").Return(suite.Basepath).AnyTimes()
	fakeConfig.EXPECT().GetBool("web.metrics.enabled").Return(false).AnyTimes()
	fakeConfig.EXPECT().GetBool("web.mqtt.enabled").Return(false).AnyTimes()
	fakeConfig.EXPECT().GetBool("web.auth.enabled").Return(false).AnyTimes()
	fakeConfig.EXPECT().GetBool("web.docs.public").Return(false).AnyTimes()
	fakeConfig.EXPECT().GetString("web.auth.token").Return("").AnyTimes()
	fakeConfig.EXPECT().GetString("web.auth.jwt_secret").Return("").AnyTimes()
	fakeConfig.EXPECT().GetInt("web.auth.jwt_expiry_hours").Return(24).AnyTimes()
	fakeConfig.EXPECT().GetString("web.metrics.token").Return("").AnyTimes()
	fakeConfig.EXPECT().GetString("web.influxdb.scheme").Return("http").AnyTimes()
	fakeConfig.EXPECT().GetString("web.influxdb.port").Return("8086").AnyTimes()
	fakeConfig.EXPECT().IsSet("web.influxdb.token").Return(true).AnyTimes()
	fakeConfig.EXPECT().GetString("web.influxdb.token").Return("my-super-secret-auth-token").AnyTimes()
	fakeConfig.EXPECT().GetString("web.influxdb.org").Return("scrutiny").AnyTimes()
	fakeConfig.EXPECT().GetString("web.influxdb.bucket").Return(testInfluxBucket).AnyTimes()
	fakeConfig.EXPECT().GetBool("web.influxdb.tls.insecure_skip_verify").Return(false).AnyTimes()
	fakeConfig.EXPECT().GetBool("web.influxdb.retention_policy").Return(false).AnyTimes()
	fakeConfig.EXPECT().GetIntSlice("failures.transient.ata").Return([]int{195}).AnyTimes()
	fakeConfig.EXPECT().GetStringSlice("failures.ignored.devstat").Return([]string{}).AnyTimes()
	fakeConfig.EXPECT().Get("smart.attribute_overrides").Return(nil).AnyTimes()
	fakeConfig.EXPECT().GetStringSlice("notify.urls").AnyTimes().Return([]string{"script:///usr/bin/env"})
	fakeConfig.EXPECT().GetString("notify.urls").Return("").AnyTimes()
	fakeConfig.EXPECT().GetInt(fmt.Sprintf("%s.metrics.notify_level", config.DB_USER_SETTINGS_SUBKEY)).AnyTimes().Return(int(pkg.MetricsNotifyLevelFail))
	fakeConfig.EXPECT().GetInt(fmt.Sprintf("%s.metrics.status_filter_attributes", config.DB_USER_SETTINGS_SUBKEY)).AnyTimes().Return(int(pkg.MetricsStatusFilterAttributesAll))
	fakeConfig.EXPECT().GetInt(fmt.Sprintf("%s.metrics.status_threshold", config.DB_USER_SETTINGS_SUBKEY)).AnyTimes().Return(int(pkg.MetricsStatusThresholdBoth))

	fakeConfig.EXPECT().GetString("web.influxdb.host").Return(suite.InfluxHost).AnyTimes()

	ae := web.AppEngine{
		Config: fakeConfig,
	}
	suite.prepareAppEngine(&ae)
	router := ae.Setup(logrus.WithField("test", suite.T().Name()))

	//test
	wr := httptest.NewRecorder()
	req, _ := http.NewRequest("POST", suite.Basepath+"/api/health/notify", strings.NewReader("{}"))
	router.ServeHTTP(wr, req)

	//assert
	require.Equal(suite.T(), 200, wr.Code)
}

func (suite *ServerTestSuite) TestSendTestNotificationRoute_ShoutrrrFailure() {
	//setup
	parentPath, _ := ioutil.TempDir("", "")
	defer os.RemoveAll(parentPath)
	helperCreateFrontendFiles(suite.T(), parentPath)
	mockCtrl := gomock.NewController(suite.T())
	defer mockCtrl.Finish()
	fakeConfig := mock_config.NewMockInterface(mockCtrl)
	fakeConfig.EXPECT().SetDefault(gomock.Any(), gomock.Any()).AnyTimes()
	fakeConfig.EXPECT().UnmarshalKey(gomock.Any(), gomock.Any()).AnyTimes().Return(nil)
	fakeConfig.EXPECT().GetString("web.database.location").AnyTimes().Return(path.Join(parentPath, "scrutiny_test.db"))
	fakeConfig.EXPECT().GetString("web.database.journal_mode").Return("WAL").AnyTimes()
	fakeConfig.EXPECT().GetString("web.database.type").Return("sqlite").AnyTimes()
	fakeConfig.EXPECT().GetString("log.level").Return("INFO").AnyTimes()
	fakeConfig.EXPECT().GetString("web.src.frontend.path").AnyTimes().Return(parentPath)
	fakeConfig.EXPECT().GetString("web.listen.basepath").Return(suite.Basepath).AnyTimes()
	fakeConfig.EXPECT().GetBool("web.metrics.enabled").Return(false).AnyTimes()
	fakeConfig.EXPECT().GetBool("web.mqtt.enabled").Return(false).AnyTimes()
	fakeConfig.EXPECT().GetBool("web.auth.enabled").Return(false).AnyTimes()
	fakeConfig.EXPECT().GetBool("web.docs.public").Return(false).AnyTimes()
	fakeConfig.EXPECT().GetString("web.auth.token").Return("").AnyTimes()
	fakeConfig.EXPECT().GetString("web.auth.jwt_secret").Return("").AnyTimes()
	fakeConfig.EXPECT().GetInt("web.auth.jwt_expiry_hours").Return(24).AnyTimes()
	fakeConfig.EXPECT().GetString("web.metrics.token").Return("").AnyTimes()
	fakeConfig.EXPECT().GetString("web.influxdb.scheme").Return("http").AnyTimes()
	fakeConfig.EXPECT().GetString("web.influxdb.port").Return("8086").AnyTimes()
	fakeConfig.EXPECT().IsSet("web.influxdb.token").Return(true).AnyTimes()
	fakeConfig.EXPECT().GetString("web.influxdb.token").Return("my-super-secret-auth-token").AnyTimes()
	fakeConfig.EXPECT().GetString("web.influxdb.org").Return("scrutiny").AnyTimes()
	fakeConfig.EXPECT().GetString("web.influxdb.bucket").Return(testInfluxBucket).AnyTimes()
	fakeConfig.EXPECT().GetBool("web.influxdb.tls.insecure_skip_verify").Return(false).AnyTimes()
	fakeConfig.EXPECT().GetBool("web.influxdb.retention_policy").Return(false).AnyTimes()
	fakeConfig.EXPECT().GetIntSlice("failures.transient.ata").Return([]int{195}).AnyTimes()
	fakeConfig.EXPECT().GetStringSlice("failures.ignored.devstat").Return([]string{}).AnyTimes()
	fakeConfig.EXPECT().Get("smart.attribute_overrides").Return(nil).AnyTimes()
	fakeConfig.EXPECT().GetStringSlice("notify.urls").AnyTimes().Return([]string{"discord://invalidtoken@channel"})
	fakeConfig.EXPECT().GetString("notify.urls").Return("").AnyTimes()
	fakeConfig.EXPECT().GetInt(fmt.Sprintf("%s.metrics.notify_level", config.DB_USER_SETTINGS_SUBKEY)).AnyTimes().Return(int(pkg.MetricsNotifyLevelFail))
	fakeConfig.EXPECT().GetInt(fmt.Sprintf("%s.metrics.status_filter_attributes", config.DB_USER_SETTINGS_SUBKEY)).AnyTimes().Return(int(pkg.MetricsStatusFilterAttributesAll))
	fakeConfig.EXPECT().GetInt(fmt.Sprintf("%s.metrics.status_threshold", config.DB_USER_SETTINGS_SUBKEY)).AnyTimes().Return(int(pkg.MetricsStatusThresholdBoth))

	fakeConfig.EXPECT().GetString("web.influxdb.host").Return(suite.InfluxHost).AnyTimes()
	ae := web.AppEngine{
		Config: fakeConfig,
	}
	suite.prepareAppEngine(&ae)
	router := ae.Setup(logrus.WithField("test", suite.T().Name()))

	//test
	wr := httptest.NewRecorder()
	req, _ := http.NewRequest("POST", suite.Basepath+"/api/health/notify", strings.NewReader("{}"))
	router.ServeHTTP(wr, req)

	//assert
	require.Equal(suite.T(), 500, wr.Code)
}

func (suite *ServerTestSuite) TestSendTestNotificationRoute_AppriseSuccess() {
	parentPath, _ := ioutil.TempDir("", "")
	defer os.RemoveAll(parentPath)
	helperCreateFrontendFiles(suite.T(), parentPath)

	binDir := path.Join(parentPath, "bin")
	err := os.MkdirAll(binDir, 0755)
	require.NoError(suite.T(), err)
	helperCreateExecutable(suite.T(), binDir, "apprise", "#!/bin/sh\ncat >/dev/null\nexit 0\n")
	suite.T().Setenv("PATH", binDir+":"+os.Getenv("PATH"))

	mockCtrl := gomock.NewController(suite.T())
	defer mockCtrl.Finish()
	fakeConfig := mock_config.NewMockInterface(mockCtrl)
	fakeConfig.EXPECT().SetDefault(gomock.Any(), gomock.Any()).AnyTimes()
	fakeConfig.EXPECT().UnmarshalKey(gomock.Any(), gomock.Any()).AnyTimes().Return(nil)
	fakeConfig.EXPECT().GetString("web.database.location").AnyTimes().Return(path.Join(parentPath, "scrutiny_test.db"))
	fakeConfig.EXPECT().GetString("web.database.journal_mode").Return("WAL").AnyTimes()
	fakeConfig.EXPECT().GetString("web.database.type").Return("sqlite").AnyTimes()
	fakeConfig.EXPECT().GetString("log.level").Return("INFO").AnyTimes()
	fakeConfig.EXPECT().GetString("web.src.frontend.path").AnyTimes().Return(parentPath)
	fakeConfig.EXPECT().GetString("web.listen.basepath").Return(suite.Basepath).AnyTimes()
	fakeConfig.EXPECT().GetBool("web.metrics.enabled").Return(false).AnyTimes()
	fakeConfig.EXPECT().GetBool("web.mqtt.enabled").Return(false).AnyTimes()
	fakeConfig.EXPECT().GetBool("web.auth.enabled").Return(false).AnyTimes()
	fakeConfig.EXPECT().GetBool("web.docs.public").Return(false).AnyTimes()
	fakeConfig.EXPECT().GetString("web.auth.token").Return("").AnyTimes()
	fakeConfig.EXPECT().GetString("web.auth.jwt_secret").Return("").AnyTimes()
	fakeConfig.EXPECT().GetInt("web.auth.jwt_expiry_hours").Return(24).AnyTimes()
	fakeConfig.EXPECT().GetString("web.metrics.token").Return("").AnyTimes()
	fakeConfig.EXPECT().GetString("web.influxdb.scheme").Return("http").AnyTimes()
	fakeConfig.EXPECT().GetString("web.influxdb.port").Return("8086").AnyTimes()
	fakeConfig.EXPECT().IsSet("web.influxdb.token").Return(true).AnyTimes()
	fakeConfig.EXPECT().GetString("web.influxdb.token").Return("my-super-secret-auth-token").AnyTimes()
	fakeConfig.EXPECT().GetString("web.influxdb.org").Return("scrutiny").AnyTimes()
	fakeConfig.EXPECT().GetString("web.influxdb.bucket").Return(testInfluxBucket).AnyTimes()
	fakeConfig.EXPECT().GetBool("web.influxdb.tls.insecure_skip_verify").Return(false).AnyTimes()
	fakeConfig.EXPECT().GetBool("web.influxdb.retention_policy").Return(false).AnyTimes()
	fakeConfig.EXPECT().GetIntSlice("failures.transient.ata").Return([]int{195}).AnyTimes()
	fakeConfig.EXPECT().GetStringSlice("failures.ignored.devstat").Return([]string{}).AnyTimes()
	fakeConfig.EXPECT().Get("smart.attribute_overrides").Return(nil).AnyTimes()
	fakeConfig.EXPECT().GetStringSlice("notify.urls").AnyTimes().Return([]string{"apprise+mailto://example.com?to=alerts@example.com"})
	fakeConfig.EXPECT().GetString("notify.urls").Return("").AnyTimes()
	fakeConfig.EXPECT().GetInt(fmt.Sprintf("%s.metrics.notify_level", config.DB_USER_SETTINGS_SUBKEY)).AnyTimes().Return(int(pkg.MetricsNotifyLevelFail))
	fakeConfig.EXPECT().GetInt(fmt.Sprintf("%s.metrics.status_filter_attributes", config.DB_USER_SETTINGS_SUBKEY)).AnyTimes().Return(int(pkg.MetricsStatusFilterAttributesAll))
	fakeConfig.EXPECT().GetInt(fmt.Sprintf("%s.metrics.status_threshold", config.DB_USER_SETTINGS_SUBKEY)).AnyTimes().Return(int(pkg.MetricsStatusThresholdBoth))

	fakeConfig.EXPECT().GetString("web.influxdb.host").Return(suite.InfluxHost).AnyTimes()

	ae := web.AppEngine{Config: fakeConfig}
	suite.prepareAppEngine(&ae)
	router := ae.Setup(logrus.WithField("test", suite.T().Name()))

	wr := httptest.NewRecorder()
	req, _ := http.NewRequest("POST", suite.Basepath+"/api/health/notify", strings.NewReader("{}"))
	router.ServeHTTP(wr, req)

	require.Equal(suite.T(), 200, wr.Code)
}

func (suite *ServerTestSuite) TestSendTestNotificationRoute_AppriseFailure() {
	parentPath, _ := ioutil.TempDir("", "")
	defer os.RemoveAll(parentPath)
	helperCreateFrontendFiles(suite.T(), parentPath)

	binDir := path.Join(parentPath, "bin")
	err := os.MkdirAll(binDir, 0755)
	require.NoError(suite.T(), err)
	helperCreateExecutable(suite.T(), binDir, "apprise", "#!/bin/sh\necho 'simulated apprise failure' >&2\nexit 1\n")
	suite.T().Setenv("PATH", binDir+":"+os.Getenv("PATH"))

	mockCtrl := gomock.NewController(suite.T())
	defer mockCtrl.Finish()
	fakeConfig := mock_config.NewMockInterface(mockCtrl)
	fakeConfig.EXPECT().SetDefault(gomock.Any(), gomock.Any()).AnyTimes()
	fakeConfig.EXPECT().UnmarshalKey(gomock.Any(), gomock.Any()).AnyTimes().Return(nil)
	fakeConfig.EXPECT().GetString("web.database.location").AnyTimes().Return(path.Join(parentPath, "scrutiny_test.db"))
	fakeConfig.EXPECT().GetString("web.database.journal_mode").Return("WAL").AnyTimes()
	fakeConfig.EXPECT().GetString("web.database.type").Return("sqlite").AnyTimes()
	fakeConfig.EXPECT().GetString("log.level").Return("INFO").AnyTimes()
	fakeConfig.EXPECT().GetString("web.src.frontend.path").AnyTimes().Return(parentPath)
	fakeConfig.EXPECT().GetString("web.listen.basepath").Return(suite.Basepath).AnyTimes()
	fakeConfig.EXPECT().GetBool("web.metrics.enabled").Return(false).AnyTimes()
	fakeConfig.EXPECT().GetBool("web.mqtt.enabled").Return(false).AnyTimes()
	fakeConfig.EXPECT().GetBool("web.auth.enabled").Return(false).AnyTimes()
	fakeConfig.EXPECT().GetBool("web.docs.public").Return(false).AnyTimes()
	fakeConfig.EXPECT().GetString("web.auth.token").Return("").AnyTimes()
	fakeConfig.EXPECT().GetString("web.auth.jwt_secret").Return("").AnyTimes()
	fakeConfig.EXPECT().GetInt("web.auth.jwt_expiry_hours").Return(24).AnyTimes()
	fakeConfig.EXPECT().GetString("web.metrics.token").Return("").AnyTimes()
	fakeConfig.EXPECT().GetString("web.influxdb.scheme").Return("http").AnyTimes()
	fakeConfig.EXPECT().GetString("web.influxdb.port").Return("8086").AnyTimes()
	fakeConfig.EXPECT().IsSet("web.influxdb.token").Return(true).AnyTimes()
	fakeConfig.EXPECT().GetString("web.influxdb.token").Return("my-super-secret-auth-token").AnyTimes()
	fakeConfig.EXPECT().GetString("web.influxdb.org").Return("scrutiny").AnyTimes()
	fakeConfig.EXPECT().GetString("web.influxdb.bucket").Return(testInfluxBucket).AnyTimes()
	fakeConfig.EXPECT().GetBool("web.influxdb.tls.insecure_skip_verify").Return(false).AnyTimes()
	fakeConfig.EXPECT().GetBool("web.influxdb.retention_policy").Return(false).AnyTimes()
	fakeConfig.EXPECT().GetIntSlice("failures.transient.ata").Return([]int{195}).AnyTimes()
	fakeConfig.EXPECT().GetStringSlice("failures.ignored.devstat").Return([]string{}).AnyTimes()
	fakeConfig.EXPECT().Get("smart.attribute_overrides").Return(nil).AnyTimes()
	fakeConfig.EXPECT().GetStringSlice("notify.urls").AnyTimes().Return([]string{"apprise+mailto://example.com?to=alerts@example.com"})
	fakeConfig.EXPECT().GetString("notify.urls").Return("").AnyTimes()
	fakeConfig.EXPECT().GetInt(fmt.Sprintf("%s.metrics.notify_level", config.DB_USER_SETTINGS_SUBKEY)).AnyTimes().Return(int(pkg.MetricsNotifyLevelFail))
	fakeConfig.EXPECT().GetInt(fmt.Sprintf("%s.metrics.status_filter_attributes", config.DB_USER_SETTINGS_SUBKEY)).AnyTimes().Return(int(pkg.MetricsStatusFilterAttributesAll))
	fakeConfig.EXPECT().GetInt(fmt.Sprintf("%s.metrics.status_threshold", config.DB_USER_SETTINGS_SUBKEY)).AnyTimes().Return(int(pkg.MetricsStatusThresholdBoth))

	fakeConfig.EXPECT().GetString("web.influxdb.host").Return(suite.InfluxHost).AnyTimes()

	ae := web.AppEngine{Config: fakeConfig}
	suite.prepareAppEngine(&ae)
	router := ae.Setup(logrus.WithField("test", suite.T().Name()))

	wr := httptest.NewRecorder()
	req, _ := http.NewRequest("POST", suite.Basepath+"/api/health/notify", strings.NewReader("{}"))
	router.ServeHTTP(wr, req)

	require.Equal(suite.T(), 500, wr.Code)
}

func (suite *ServerTestSuite) TestGetDevicesSummaryRoute_Nvme() {
	//setup
	parentPath, _ := ioutil.TempDir("", "")
	defer os.RemoveAll(parentPath)
	helperCreateFrontendFiles(suite.T(), parentPath)
	mockCtrl := gomock.NewController(suite.T())
	defer mockCtrl.Finish()
	fakeConfig := mock_config.NewMockInterface(mockCtrl)
	fakeConfig.EXPECT().SetDefault(gomock.Any(), gomock.Any()).AnyTimes()
	fakeConfig.EXPECT().UnmarshalKey(gomock.Any(), gomock.Any()).AnyTimes().Return(nil)
	fakeConfig.EXPECT().GetString("web.database.location").AnyTimes().Return(path.Join(parentPath, "scrutiny_test.db"))
	fakeConfig.EXPECT().GetString("web.database.journal_mode").Return("WAL").AnyTimes()
	fakeConfig.EXPECT().GetString("web.database.type").Return("sqlite").AnyTimes()
	fakeConfig.EXPECT().GetString("log.level").Return("INFO").AnyTimes()
	fakeConfig.EXPECT().GetString("web.src.frontend.path").AnyTimes().Return(parentPath)
	fakeConfig.EXPECT().GetString("web.listen.basepath").Return(suite.Basepath).AnyTimes()
	fakeConfig.EXPECT().GetBool("web.metrics.enabled").Return(false).AnyTimes()
	fakeConfig.EXPECT().GetBool("web.mqtt.enabled").Return(false).AnyTimes()
	fakeConfig.EXPECT().GetBool("web.auth.enabled").Return(false).AnyTimes()
	fakeConfig.EXPECT().GetBool("web.docs.public").Return(false).AnyTimes()
	fakeConfig.EXPECT().GetString("web.auth.token").Return("").AnyTimes()
	fakeConfig.EXPECT().GetString("web.auth.jwt_secret").Return("").AnyTimes()
	fakeConfig.EXPECT().GetInt("web.auth.jwt_expiry_hours").Return(24).AnyTimes()
	fakeConfig.EXPECT().GetString("web.metrics.token").Return("").AnyTimes()
	fakeConfig.EXPECT().GetString("web.influxdb.scheme").Return("http").AnyTimes()
	fakeConfig.EXPECT().GetString("web.influxdb.port").Return("8086").AnyTimes()
	fakeConfig.EXPECT().IsSet("web.influxdb.token").Return(true).AnyTimes()
	fakeConfig.EXPECT().GetString("web.influxdb.token").Return("my-super-secret-auth-token").AnyTimes()
	fakeConfig.EXPECT().GetString("web.influxdb.org").Return("scrutiny").AnyTimes()
	fakeConfig.EXPECT().GetString("web.influxdb.bucket").Return(testInfluxBucket).AnyTimes()
	fakeConfig.EXPECT().GetBool("user.metrics.repeat_notifications").Return(true).AnyTimes()
	fakeConfig.EXPECT().GetBool("user.collector.retrieve_sct_temperature_history").Return(true).AnyTimes()
	fakeConfig.EXPECT().GetBool("web.influxdb.tls.insecure_skip_verify").Return(false).AnyTimes()
	fakeConfig.EXPECT().GetBool("web.influxdb.retention_policy").Return(false).AnyTimes()
	fakeConfig.EXPECT().GetIntSlice("failures.transient.ata").Return([]int{195}).AnyTimes()
	fakeConfig.EXPECT().GetStringSlice("failures.ignored.devstat").Return([]string{}).AnyTimes()
	fakeConfig.EXPECT().Get("smart.attribute_overrides").Return(nil).AnyTimes()
	fakeConfig.EXPECT().GetStringSlice("notify.urls").AnyTimes().Return([]string{})
	fakeConfig.EXPECT().GetString("notify.urls").Return("").AnyTimes()
	fakeConfig.EXPECT().GetInt(fmt.Sprintf("%s.metrics.notify_level", config.DB_USER_SETTINGS_SUBKEY)).AnyTimes().Return(int(pkg.MetricsNotifyLevelFail))
	fakeConfig.EXPECT().GetInt(fmt.Sprintf("%s.metrics.status_filter_attributes", config.DB_USER_SETTINGS_SUBKEY)).AnyTimes().Return(int(pkg.MetricsStatusFilterAttributesAll))
	fakeConfig.EXPECT().GetInt(fmt.Sprintf("%s.metrics.status_threshold", config.DB_USER_SETTINGS_SUBKEY)).AnyTimes().Return(int(pkg.MetricsStatusThresholdBoth))

	fakeConfig.EXPECT().GetString("web.influxdb.host").Return(suite.InfluxHost).AnyTimes()

	ae := web.AppEngine{
		Config: fakeConfig,
	}
	suite.prepareAppEngine(&ae)
	router := ae.Setup(logrus.WithField("test", suite.T().Name()))
	devicesfile, err := os.Open("testdata/register-devices-req-2.json")
	require.NoError(suite.T(), err)

	metricsfile := helperReadSmartDataFileFixTimestamp(suite.T(), "../models/testdata/smart-nvme2.json")

	//test
	wr := httptest.NewRecorder()
	req, _ := http.NewRequest("POST", suite.Basepath+"/api/devices/register", devicesfile)
	router.ServeHTTP(wr, req)
	require.Equal(suite.T(), 200, wr.Code)

	mr := httptest.NewRecorder()
	req, _ = http.NewRequest("POST", suite.Basepath+"/api/device/a4c8e8ed-11a0-4c97-9bba-306440f1b944/smart", metricsfile)
	router.ServeHTTP(mr, req)
	require.Equal(suite.T(), 200, mr.Code)

	sr := httptest.NewRecorder()
	req, _ = http.NewRequest("GET", suite.Basepath+"/api/summary", nil)
	router.ServeHTTP(sr, req)
	require.Equal(suite.T(), 200, sr.Code)
	var deviceSummary models.DeviceSummaryWrapper
	err = json.Unmarshal(sr.Body.Bytes(), &deviceSummary)
	require.NoError(suite.T(), err)

	//assert
	require.Equal(suite.T(), "a4c8e8ed-11a0-4c97-9bba-306440f1b944", deviceSummary.Data.Summary["76866f4d-73af-5e26-b9a5-6bf6451092a9"].Device.WWN)
	require.Equal(suite.T(), pkg.DeviceStatusPassed, deviceSummary.Data.Summary["76866f4d-73af-5e26-b9a5-6bf6451092a9"].Device.DeviceStatus)
}

// helperCreateTestStaticFiles creates test files with various extensions for MIME type testing
func helperCreateTestStaticFiles(t *testing.T, parentPath string, files map[string]string) {
	for filename, content := range files {
		filePath := path.Join(parentPath, filename)
		dir := path.Dir(filePath)
		err := os.MkdirAll(dir, 0755)
		require.NoError(t, err)
		err = ioutil.WriteFile(filePath, []byte(content), 0644)
		require.NoError(t, err)
	}
}

func (suite *ServerTestSuite) TestStaticFileMimeTypes() {
	//setup
	parentPath, _ := ioutil.TempDir("", "")
	defer os.RemoveAll(parentPath)
	helperCreateFrontendFiles(suite.T(), parentPath)

	// Create test static files with various extensions
	testFiles := map[string]string{
		"test.js":    "console.log('test');",
		"test.mjs":   "export default {};",
		"test.css":   "body { margin: 0; }",
		"test.json":  `{"test": true}`,
		"test.svg":   "<svg></svg>",
		"test.woff":  "fake woff content",
		"test.woff2": "fake woff2 content",
		"test.ttf":   "fake ttf content",
		"test.otf":   "fake otf content",
		"test.eot":   "fake eot content",
	}
	helperCreateTestStaticFiles(suite.T(), parentPath, testFiles)

	mockCtrl := gomock.NewController(suite.T())
	defer mockCtrl.Finish()
	fakeConfig := mock_config.NewMockInterface(mockCtrl)
	fakeConfig.EXPECT().SetDefault(gomock.Any(), gomock.Any()).AnyTimes()
	fakeConfig.EXPECT().UnmarshalKey(gomock.Any(), gomock.Any()).AnyTimes().Return(nil)
	fakeConfig.EXPECT().GetString("web.database.location").Return(path.Join(parentPath, "scrutiny_test.db")).AnyTimes()
	fakeConfig.EXPECT().GetString("web.database.journal_mode").Return("WAL").AnyTimes()
	fakeConfig.EXPECT().GetString("web.database.type").Return("sqlite").AnyTimes()
	fakeConfig.EXPECT().GetString("log.level").Return("INFO").AnyTimes()
	fakeConfig.EXPECT().GetString("web.src.frontend.path").Return(parentPath).AnyTimes()
	fakeConfig.EXPECT().GetString("web.listen.basepath").Return(suite.Basepath).AnyTimes()
	fakeConfig.EXPECT().GetBool("web.metrics.enabled").Return(false).AnyTimes()
	fakeConfig.EXPECT().GetBool("web.mqtt.enabled").Return(false).AnyTimes()
	fakeConfig.EXPECT().GetBool("web.auth.enabled").Return(false).AnyTimes()
	fakeConfig.EXPECT().GetBool("web.docs.public").Return(false).AnyTimes()
	fakeConfig.EXPECT().GetString("web.auth.token").Return("").AnyTimes()
	fakeConfig.EXPECT().GetString("web.auth.jwt_secret").Return("").AnyTimes()
	fakeConfig.EXPECT().GetInt("web.auth.jwt_expiry_hours").Return(24).AnyTimes()
	fakeConfig.EXPECT().GetString("web.metrics.token").Return("").AnyTimes()

	fakeConfig.EXPECT().GetString("web.influxdb.scheme").Return("http").AnyTimes()
	fakeConfig.EXPECT().GetString("web.influxdb.port").Return("8086").AnyTimes()
	fakeConfig.EXPECT().IsSet("web.influxdb.token").Return(true).AnyTimes()
	fakeConfig.EXPECT().GetString("web.influxdb.token").Return("my-super-secret-auth-token").AnyTimes()
	fakeConfig.EXPECT().GetString("web.influxdb.org").Return("scrutiny").AnyTimes()
	fakeConfig.EXPECT().GetString("web.influxdb.bucket").Return(testInfluxBucket).AnyTimes()
	fakeConfig.EXPECT().GetBool("web.influxdb.tls.insecure_skip_verify").Return(false).AnyTimes()
	fakeConfig.EXPECT().GetBool("web.influxdb.retention_policy").Return(false).AnyTimes()
	fakeConfig.EXPECT().GetIntSlice("failures.transient.ata").Return([]int{195}).AnyTimes()
	fakeConfig.EXPECT().GetStringSlice("failures.ignored.devstat").Return([]string{}).AnyTimes()
	fakeConfig.EXPECT().Get("smart.attribute_overrides").Return(nil).AnyTimes()
	fakeConfig.EXPECT().GetString("web.influxdb.host").Return(suite.InfluxHost).AnyTimes()

	ae := web.AppEngine{
		Config: fakeConfig,
	}
	suite.prepareAppEngine(&ae)
	router := ae.Setup(logrus.WithField("test", suite.T().Name()))

	// Expected MIME types based on registered types
	expectedMimeTypes := map[string]string{
		"test.js":    "application/javascript",
		"test.mjs":   "application/javascript",
		"test.css":   "text/css",
		"test.json":  "application/json",
		"test.svg":   "image/svg+xml",
		"test.woff":  "font/woff",
		"test.woff2": "font/woff2",
		"test.ttf":   "font/ttf",
		"test.otf":   "font/otf",
		"test.eot":   "application/vnd.ms-fontobject",
	}

	//test - verify each file is served with correct MIME type
	for filename, expectedMimeType := range expectedMimeTypes {
		w := httptest.NewRecorder()
		req, _ := http.NewRequest("GET", suite.Basepath+"/web/"+filename, nil)
		router.ServeHTTP(w, req)

		//assert
		require.Equal(suite.T(), 200, w.Code, "Failed for file: %s", filename)
		actualContentType := w.Header().Get("Content-Type")
		// Go's http.FileServer may add charset parameter (e.g., "text/css; charset=utf-8")
		// Check that Content-Type starts with expected MIME type
		require.True(suite.T(), strings.HasPrefix(actualContentType, expectedMimeType),
			"Incorrect MIME type for file: %s, expected to start with: %s, got: %s", filename, expectedMimeType, actualContentType)
	}
}

func (suite *ServerTestSuite) TestBrowserSubdirectoryDetection() {
	//setup
	parentPath, _ := ioutil.TempDir("", "")
	defer os.RemoveAll(parentPath)

	// Create browser subdirectory with index.html
	browserPath := path.Join(parentPath, "browser")
	err := os.MkdirAll(browserPath, 0755)
	require.NoError(suite.T(), err)
	indexPath := path.Join(browserPath, "index.html")
	err = ioutil.WriteFile(indexPath, []byte("<html><body>Browser subdirectory</body></html>"), 0644)
	require.NoError(suite.T(), err)

	// Create a test file in browser subdirectory
	testFilePath := path.Join(browserPath, "test.js")
	err = ioutil.WriteFile(testFilePath, []byte("console.log('test');"), 0644)
	require.NoError(suite.T(), err)

	mockCtrl := gomock.NewController(suite.T())
	defer mockCtrl.Finish()
	fakeConfig := mock_config.NewMockInterface(mockCtrl)
	fakeConfig.EXPECT().SetDefault(gomock.Any(), gomock.Any()).AnyTimes()
	fakeConfig.EXPECT().UnmarshalKey(gomock.Any(), gomock.Any()).AnyTimes().Return(nil)
	fakeConfig.EXPECT().GetString("web.database.location").Return(path.Join(parentPath, "scrutiny_test.db")).AnyTimes()
	fakeConfig.EXPECT().GetString("web.database.journal_mode").Return("WAL").AnyTimes()
	fakeConfig.EXPECT().GetString("web.database.type").Return("sqlite").AnyTimes()
	fakeConfig.EXPECT().GetString("log.level").Return("INFO").AnyTimes()
	fakeConfig.EXPECT().GetString("web.src.frontend.path").Return(parentPath).AnyTimes()
	fakeConfig.EXPECT().GetString("web.listen.basepath").Return(suite.Basepath).AnyTimes()
	fakeConfig.EXPECT().GetBool("web.metrics.enabled").Return(false).AnyTimes()
	fakeConfig.EXPECT().GetBool("web.mqtt.enabled").Return(false).AnyTimes()
	fakeConfig.EXPECT().GetBool("web.auth.enabled").Return(false).AnyTimes()
	fakeConfig.EXPECT().GetBool("web.docs.public").Return(false).AnyTimes()
	fakeConfig.EXPECT().GetString("web.auth.token").Return("").AnyTimes()
	fakeConfig.EXPECT().GetString("web.auth.jwt_secret").Return("").AnyTimes()
	fakeConfig.EXPECT().GetInt("web.auth.jwt_expiry_hours").Return(24).AnyTimes()
	fakeConfig.EXPECT().GetString("web.metrics.token").Return("").AnyTimes()

	fakeConfig.EXPECT().GetString("web.influxdb.scheme").Return("http").AnyTimes()
	fakeConfig.EXPECT().GetString("web.influxdb.port").Return("8086").AnyTimes()
	fakeConfig.EXPECT().IsSet("web.influxdb.token").Return(true).AnyTimes()
	fakeConfig.EXPECT().GetString("web.influxdb.token").Return("my-super-secret-auth-token").AnyTimes()
	fakeConfig.EXPECT().GetString("web.influxdb.org").Return("scrutiny").AnyTimes()
	fakeConfig.EXPECT().GetString("web.influxdb.bucket").Return(testInfluxBucket).AnyTimes()
	fakeConfig.EXPECT().GetBool("web.influxdb.tls.insecure_skip_verify").Return(false).AnyTimes()
	fakeConfig.EXPECT().GetBool("web.influxdb.retention_policy").Return(false).AnyTimes()
	fakeConfig.EXPECT().GetIntSlice("failures.transient.ata").Return([]int{195}).AnyTimes()
	fakeConfig.EXPECT().GetStringSlice("failures.ignored.devstat").Return([]string{}).AnyTimes()
	fakeConfig.EXPECT().Get("smart.attribute_overrides").Return(nil).AnyTimes()
	fakeConfig.EXPECT().GetString("web.influxdb.host").Return(suite.InfluxHost).AnyTimes()

	ae := web.AppEngine{
		Config: fakeConfig,
	}
	suite.prepareAppEngine(&ae)
	router := ae.Setup(logrus.WithField("test", suite.T().Name()))

	//test - verify index.html is served from browser subdirectory
	w := httptest.NewRecorder()
	req, _ := http.NewRequest("GET", suite.Basepath+"/web", nil)
	router.ServeHTTP(w, req)

	//assert
	require.Equal(suite.T(), 200, w.Code)
	require.Contains(suite.T(), w.Body.String(), "Browser subdirectory")

	//test - verify test.js file is served from browser subdirectory with correct MIME type
	w2 := httptest.NewRecorder()
	req2, _ := http.NewRequest("GET", suite.Basepath+"/web/test.js", nil)
	router.ServeHTTP(w2, req2)

	//assert
	require.Equal(suite.T(), 200, w2.Code)
	actualContentType := w2.Header().Get("Content-Type")
	require.True(suite.T(), strings.HasPrefix(actualContentType, "application/javascript"),
		"Content-Type should start with 'application/javascript', got: %s", actualContentType)
	require.Contains(suite.T(), w2.Body.String(), "console.log('test')")

	//test - index.html must be revalidated on every route that serves it, hashed files need not be
	for route, cacheControl := range map[string]string{
		"/web":           "no-cache",
		"/web/":          "no-cache",
		"/web/dashboard": "no-cache",
		"/unknown":       "no-cache",
		"/web/test.js":   "",
	} {
		w := httptest.NewRecorder()
		req, _ := http.NewRequest("GET", suite.Basepath+route, nil)
		router.ServeHTTP(w, req)
		require.Equal(suite.T(), 200, w.Code, route)
		require.Equal(suite.T(), cacheControl, w.Header().Get("Cache-Control"), route)
	}
}

func (suite *ServerTestSuite) TestBrowserSubdirectoryDetection_NoBrowserDir() {
	//setup - create index.html directly in parent path (no browser subdirectory)
	parentPath, _ := ioutil.TempDir("", "")
	defer os.RemoveAll(parentPath)
	helperCreateFrontendFiles(suite.T(), parentPath)

	// Create a test file in parent path
	testFilePath := path.Join(parentPath, "test.js")
	err := ioutil.WriteFile(testFilePath, []byte("console.log('test');"), 0644)
	require.NoError(suite.T(), err)

	mockCtrl := gomock.NewController(suite.T())
	defer mockCtrl.Finish()
	fakeConfig := mock_config.NewMockInterface(mockCtrl)
	fakeConfig.EXPECT().SetDefault(gomock.Any(), gomock.Any()).AnyTimes()
	fakeConfig.EXPECT().UnmarshalKey(gomock.Any(), gomock.Any()).AnyTimes().Return(nil)
	fakeConfig.EXPECT().GetString("web.database.location").Return(path.Join(parentPath, "scrutiny_test.db")).AnyTimes()
	fakeConfig.EXPECT().GetString("web.database.journal_mode").Return("WAL").AnyTimes()
	fakeConfig.EXPECT().GetString("web.database.type").Return("sqlite").AnyTimes()
	fakeConfig.EXPECT().GetString("log.level").Return("INFO").AnyTimes()
	fakeConfig.EXPECT().GetString("web.src.frontend.path").Return(parentPath).AnyTimes()
	fakeConfig.EXPECT().GetString("web.listen.basepath").Return(suite.Basepath).AnyTimes()
	fakeConfig.EXPECT().GetBool("web.metrics.enabled").Return(false).AnyTimes()
	fakeConfig.EXPECT().GetBool("web.mqtt.enabled").Return(false).AnyTimes()
	fakeConfig.EXPECT().GetBool("web.auth.enabled").Return(false).AnyTimes()
	fakeConfig.EXPECT().GetBool("web.docs.public").Return(false).AnyTimes()
	fakeConfig.EXPECT().GetString("web.auth.token").Return("").AnyTimes()
	fakeConfig.EXPECT().GetString("web.auth.jwt_secret").Return("").AnyTimes()
	fakeConfig.EXPECT().GetInt("web.auth.jwt_expiry_hours").Return(24).AnyTimes()
	fakeConfig.EXPECT().GetString("web.metrics.token").Return("").AnyTimes()

	fakeConfig.EXPECT().GetString("web.influxdb.scheme").Return("http").AnyTimes()
	fakeConfig.EXPECT().GetString("web.influxdb.port").Return("8086").AnyTimes()
	fakeConfig.EXPECT().IsSet("web.influxdb.token").Return(true).AnyTimes()
	fakeConfig.EXPECT().GetString("web.influxdb.token").Return("my-super-secret-auth-token").AnyTimes()
	fakeConfig.EXPECT().GetString("web.influxdb.org").Return("scrutiny").AnyTimes()
	fakeConfig.EXPECT().GetString("web.influxdb.bucket").Return(testInfluxBucket).AnyTimes()
	fakeConfig.EXPECT().GetBool("web.influxdb.tls.insecure_skip_verify").Return(false).AnyTimes()
	fakeConfig.EXPECT().GetBool("web.influxdb.retention_policy").Return(false).AnyTimes()
	fakeConfig.EXPECT().GetIntSlice("failures.transient.ata").Return([]int{195}).AnyTimes()
	fakeConfig.EXPECT().GetStringSlice("failures.ignored.devstat").Return([]string{}).AnyTimes()
	fakeConfig.EXPECT().Get("smart.attribute_overrides").Return(nil).AnyTimes()
	fakeConfig.EXPECT().GetString("web.influxdb.host").Return(suite.InfluxHost).AnyTimes()

	ae := web.AppEngine{
		Config: fakeConfig,
	}
	suite.prepareAppEngine(&ae)
	router := ae.Setup(logrus.WithField("test", suite.T().Name()))

	//test - verify index.html is served from parent path (no browser subdirectory)
	w := httptest.NewRecorder()
	req, _ := http.NewRequest("GET", suite.Basepath+"/web", nil)
	router.ServeHTTP(w, req)

	//assert
	require.Equal(suite.T(), 200, w.Code)

	//test - verify test.js file is served from parent path with correct MIME type
	w2 := httptest.NewRecorder()
	req2, _ := http.NewRequest("GET", suite.Basepath+"/web/test.js", nil)
	router.ServeHTTP(w2, req2)

	//assert
	require.Equal(suite.T(), 200, w2.Code)
	actualContentType := w2.Header().Get("Content-Type")
	require.True(suite.T(), strings.HasPrefix(actualContentType, "application/javascript"),
		"Content-Type should start with 'application/javascript', got: %s", actualContentType)
	require.Contains(suite.T(), w2.Body.String(), "console.log('test')")
}
