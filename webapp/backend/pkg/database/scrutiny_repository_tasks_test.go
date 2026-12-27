package database

import (
	"context"
	"errors"
	"fmt"
	mock_config "github.com/analogj/scrutiny/webapp/backend/pkg/config/mock"
	influxapi "github.com/influxdata/influxdb-client-go/v2/api"
	"github.com/influxdata/influxdb-client-go/v2/domain"
	"github.com/sirupsen/logrus"
	logrustest "github.com/sirupsen/logrus/hooks/test"
	"github.com/stretchr/testify/require"
	"go.uber.org/mock/gomock"
	"strings"
	"testing"
)

func Test_DownsampleScript_Weekly(t *testing.T) {
	t.Parallel()

	//setup
	mockCtrl := gomock.NewController(t)
	defer mockCtrl.Finish()
	fakeConfig := mock_config.NewMockInterface(mockCtrl)
	fakeConfig.EXPECT().GetString("web.influxdb.bucket").Return("metrics").AnyTimes()
	fakeConfig.EXPECT().GetString("web.influxdb.org").Return("scrutiny").AnyTimes()
	fakeConfig.EXPECT().GetBool("web.influxdb.retention_policy").Return(false).AnyTimes()

	deviceRepo := scrutinyRepository{
		appConfig: fakeConfig,
	}

	aggregationType := "weekly"

	//test
	influxDbScript := deviceRepo.DownsampleScript(aggregationType, "tsk-weekly-aggr", "0 1 * * 0")

	//assert
	require.Equal(t, `
import "date"

option task = { 
  name: "tsk-weekly-aggr",
  cron: "0 1 * * 0",
}

sourceBucket = "metrics"
rangeStart = date.truncate(t: -3w, unit: 1w)
rangeEnd = -1w
aggWindow = 1w
destBucket = "metrics_weekly"
destOrg = "scrutiny"

from(bucket: sourceBucket)
|> range(start: rangeStart, stop: rangeEnd)
|> filter(fn: (r) => r["_measurement"] == "smart" )
|> group(columns: ["device_id", "device_wwn", "_field"])
|> aggregateWindow(every: aggWindow, fn: last, createEmpty: false)
|> to(bucket: destBucket, org: destOrg)

from(bucket: sourceBucket)
|> range(start: rangeStart, stop: rangeEnd)
|> filter(fn: (r) => r["_measurement"] == "temp")
|> group(columns: ["device_id", "device_wwn"])
|> toInt()
|> aggregateWindow(fn: mean, every: aggWindow, createEmpty: false)
|> set(key: "_measurement", value: "temp")
|> set(key: "_field", value: "temp")
|> to(bucket: destBucket, org: destOrg)

from(bucket: sourceBucket)
|> range(start: rangeStart, stop: rangeEnd)
|> filter(fn: (r) => r["_measurement"] == "zfs_pool")
|> filter(fn: (r) => r["_field"] =~ /^(size|allocated|free|capacity_percent|fragmentation)$/)
|> group(columns: ["pool_guid", "_field"])
|> aggregateWindow(every: aggWindow, fn: last, createEmpty: false)
|> to(bucket: destBucket, org: destOrg)

from(bucket: sourceBucket)
|> range(start: rangeStart, stop: rangeEnd)
|> filter(fn: (r) => r["_measurement"] == "btrfs_filesystem")
|> filter(fn: (r) => r["_field"] =~ /^(device_size|device_allocated|device_unallocated|used|free_estimated|statfs_used|statfs_available)$/)
|> group(columns: ["filesystem_uuid", "_field"])
|> aggregateWindow(every: aggWindow, fn: last, createEmpty: false)
|> to(bucket: destBucket, org: destOrg)
		`, influxDbScript)
}

func Test_DownsampleScript_Monthly(t *testing.T) {
	t.Parallel()

	//setup
	mockCtrl := gomock.NewController(t)
	defer mockCtrl.Finish()
	fakeConfig := mock_config.NewMockInterface(mockCtrl)
	fakeConfig.EXPECT().GetString("web.influxdb.bucket").Return("metrics").AnyTimes()
	fakeConfig.EXPECT().GetString("web.influxdb.org").Return("scrutiny").AnyTimes()
	fakeConfig.EXPECT().GetBool("web.influxdb.retention_policy").Return(false).AnyTimes()

	deviceRepo := scrutinyRepository{
		appConfig: fakeConfig,
	}

	aggregationType := "monthly"

	//test
	influxDbScript := deviceRepo.DownsampleScript(aggregationType, "tsk-monthly-aggr", "30 1 1 * *")

	//assert
	require.Equal(t, `
import "date"

option task = { 
  name: "tsk-monthly-aggr",
  cron: "30 1 1 * *",
}

sourceBucket = "metrics_weekly"
rangeStart = date.truncate(t: -3mo, unit: 1mo)
rangeEnd = date.truncate(t: -1mo, unit: 1mo)
aggWindow = 1mo
destBucket = "metrics_monthly"
destOrg = "scrutiny"

from(bucket: sourceBucket)
|> range(start: rangeStart, stop: rangeEnd)
|> filter(fn: (r) => r["_measurement"] == "smart" )
|> group(columns: ["device_id", "device_wwn", "_field"])
|> aggregateWindow(every: aggWindow, fn: last, createEmpty: false)
|> to(bucket: destBucket, org: destOrg)

from(bucket: sourceBucket)
|> range(start: rangeStart, stop: rangeEnd)
|> filter(fn: (r) => r["_measurement"] == "temp")
|> group(columns: ["device_id", "device_wwn"])
|> toInt()
|> aggregateWindow(fn: mean, every: aggWindow, createEmpty: false)
|> set(key: "_measurement", value: "temp")
|> set(key: "_field", value: "temp")
|> to(bucket: destBucket, org: destOrg)

from(bucket: sourceBucket)
|> range(start: rangeStart, stop: rangeEnd)
|> filter(fn: (r) => r["_measurement"] == "zfs_pool")
|> filter(fn: (r) => r["_field"] =~ /^(size|allocated|free|capacity_percent|fragmentation)$/)
|> group(columns: ["pool_guid", "_field"])
|> aggregateWindow(every: aggWindow, fn: last, createEmpty: false)
|> to(bucket: destBucket, org: destOrg)

from(bucket: sourceBucket)
|> range(start: rangeStart, stop: rangeEnd)
|> filter(fn: (r) => r["_measurement"] == "btrfs_filesystem")
|> filter(fn: (r) => r["_field"] =~ /^(device_size|device_allocated|device_unallocated|used|free_estimated|statfs_used|statfs_available)$/)
|> group(columns: ["filesystem_uuid", "_field"])
|> aggregateWindow(every: aggWindow, fn: last, createEmpty: false)
|> to(bucket: destBucket, org: destOrg)
		`, influxDbScript)
}

func Test_DownsampleScript_Yearly(t *testing.T) {
	t.Parallel()

	//setup
	mockCtrl := gomock.NewController(t)
	defer mockCtrl.Finish()
	fakeConfig := mock_config.NewMockInterface(mockCtrl)
	fakeConfig.EXPECT().GetString("web.influxdb.bucket").Return("metrics").AnyTimes()
	fakeConfig.EXPECT().GetString("web.influxdb.org").Return("scrutiny").AnyTimes()
	fakeConfig.EXPECT().GetBool("web.influxdb.retention_policy").Return(false).AnyTimes()

	deviceRepo := scrutinyRepository{
		appConfig: fakeConfig,
	}

	aggregationType := "yearly"

	//test
	influxDbScript := deviceRepo.DownsampleScript(aggregationType, "tsk-yearly-aggr", "0 2 1 1 *")

	//assert
	require.Equal(t, `
import "date"

option task = { 
  name: "tsk-yearly-aggr",
  cron: "0 2 1 1 *",
}

sourceBucket = "metrics_monthly"
rangeStart = date.truncate(t: -3y, unit: 1y)
rangeEnd = date.truncate(t: -1y, unit: 1y)
aggWindow = 1y
destBucket = "metrics_yearly"
destOrg = "scrutiny"

from(bucket: sourceBucket)
|> range(start: rangeStart, stop: rangeEnd)
|> filter(fn: (r) => r["_measurement"] == "smart" )
|> group(columns: ["device_id", "device_wwn", "_field"])
|> aggregateWindow(every: aggWindow, fn: last, createEmpty: false)
|> to(bucket: destBucket, org: destOrg)

from(bucket: sourceBucket)
|> range(start: rangeStart, stop: rangeEnd)
|> filter(fn: (r) => r["_measurement"] == "temp")
|> group(columns: ["device_id", "device_wwn"])
|> toInt()
|> aggregateWindow(fn: mean, every: aggWindow, createEmpty: false)
|> set(key: "_measurement", value: "temp")
|> set(key: "_field", value: "temp")
|> to(bucket: destBucket, org: destOrg)

from(bucket: sourceBucket)
|> range(start: rangeStart, stop: rangeEnd)
|> filter(fn: (r) => r["_measurement"] == "zfs_pool")
|> filter(fn: (r) => r["_field"] =~ /^(size|allocated|free|capacity_percent|fragmentation)$/)
|> group(columns: ["pool_guid", "_field"])
|> aggregateWindow(every: aggWindow, fn: last, createEmpty: false)
|> to(bucket: destBucket, org: destOrg)

from(bucket: sourceBucket)
|> range(start: rangeStart, stop: rangeEnd)
|> filter(fn: (r) => r["_measurement"] == "btrfs_filesystem")
|> filter(fn: (r) => r["_field"] =~ /^(device_size|device_allocated|device_unallocated|used|free_estimated|statfs_used|statfs_available)$/)
|> group(columns: ["filesystem_uuid", "_field"])
|> aggregateWindow(every: aggWindow, fn: last, createEmpty: false)
|> to(bucket: destBucket, org: destOrg)
		`, influxDbScript)
}

// stubTasksAPI replays a scripted task list, records what it was asked for, and applies writes
// to its own state so a second lookup sees them. Only the four methods ensureDownsampleTask
// calls are implemented; the embedded interface is nil, so any other call panics rather than
// returning a wrong answer quietly.
type stubTasksAPI struct {
	influxapi.TasksAPI

	tasks     []domain.Task
	findErr   error
	deleteErr error
	// createRace adds a second task on create, as a process that raced this one would have
	createRace bool

	filters []*influxapi.TaskFilter
	creates int
	updated []domain.Task
	deleted []string
}

var _ influxapi.TasksAPI = (*stubTasksAPI)(nil)

func (s *stubTasksAPI) FindTasks(_ context.Context, filter *influxapi.TaskFilter) ([]domain.Task, error) {
	s.filters = append(s.filters, filter)
	if s.findErr != nil {
		return nil, s.findErr
	}
	return append([]domain.Task(nil), s.tasks...), nil
}

func (s *stubTasksAPI) CreateTaskByFlux(_ context.Context, flux, _ string) (*domain.Task, error) {
	s.creates++
	created := domain.Task{Id: "task-created", Name: "tsk-weekly-aggr", Flux: flux}
	s.tasks = append(s.tasks, created)
	if s.createRace {
		s.tasks = append(s.tasks, domain.Task{Id: "task-racer", Name: "tsk-weekly-aggr", Flux: flux})
	}
	return &created, nil
}

func (s *stubTasksAPI) UpdateTask(_ context.Context, task *domain.Task) (*domain.Task, error) {
	s.updated = append(s.updated, *task)
	for i := range s.tasks {
		if s.tasks[i].Id == task.Id {
			s.tasks[i].Flux = task.Flux
		}
	}
	return task, nil
}

func (s *stubTasksAPI) DeleteTaskWithID(_ context.Context, taskID string) error {
	s.deleted = append(s.deleted, taskID)
	if s.deleteErr != nil {
		return s.deleteErr
	}
	remaining := make([]domain.Task, 0, len(s.tasks))
	for _, task := range s.tasks {
		if task.Id != taskID {
			remaining = append(remaining, task)
		}
	}
	s.tasks = remaining
	return nil
}

func newTaskTestRepository(tasks influxapi.TasksAPI) *scrutinyRepository {
	logger, _ := logrustest.NewNullLogger()
	return &scrutinyRepository{logger: logger, influxTaskApi: tasks}
}

// downsampleTestScript is a stand-in for a generated downsample script: what matters to task
// ownership is the destBucket assignment, and what matters to the update is the rest changing.
func downsampleTestScript(destBucket, version string) string {
	return fmt.Sprintf("option task = {\n  name: \"tsk-weekly-aggr\",\n}\n\nsourceBucket = \"metrics\"\ndestBucket = \"%s\"\n\n// %s\n", destBucket, version)
}

var (
	ourScript    = downsampleTestScript("metrics_weekly", "current")
	ourOldScript = downsampleTestScript("metrics_weekly", "previous")
	// a second deployment in this organization, configured with a different base bucket: same
	// task name, different destination. The name deliberately starts with this deployment's,
	// so matching on the bare bucket name rather than the quoted assignment would adopt it.
	foreignScript = downsampleTestScript("metrics2_weekly", "current")
)

// the generated script carries the assignment that task ownership is matched on. If
// DownsampleScript stops emitting it, ownership silently stops being decidable, so pin the two
// together.
func TestDownsampleScriptCarriesDestBucketAssignment(t *testing.T) {
	t.Parallel()

	mockCtrl := gomock.NewController(t)
	defer mockCtrl.Finish()
	fakeConfig := mock_config.NewMockInterface(mockCtrl)
	fakeConfig.EXPECT().GetString("web.influxdb.bucket").Return("metrics").AnyTimes()
	fakeConfig.EXPECT().GetString("web.influxdb.org").Return("scrutiny").AnyTimes()
	fakeConfig.EXPECT().GetBool("web.influxdb.retention_policy").Return(false).AnyTimes()
	repo := scrutinyRepository{appConfig: fakeConfig}

	script := repo.DownsampleScript("weekly", "tsk-weekly-aggr", "0 1 * * 0")

	require.Equal(t, `destBucket = "metrics_weekly"`, downsampleDestBucketLine(script))
}

// task names are not unique in InfluxDB, so two processes starting together can both create the
// same downsample task, and every copy is scheduled and writes to the same destination bucket.
// One task survives, with the current script, and the keeper is the lowest ID so that two
// processes pruning at once converge instead of deleting each other's.
func TestEnsureDownsampleTaskUpdatesKeeperAndPrunesDuplicates(t *testing.T) {
	t.Parallel()

	tasks := &stubTasksAPI{tasks: []domain.Task{
		{Id: "task-2", Name: "tsk-weekly-aggr", Flux: ourOldScript},
		{Id: "task-1", Name: "tsk-weekly-aggr", Flux: ourOldScript},
	}}

	err := newTaskTestRepository(tasks).ensureDownsampleTask(context.Background(), "org-scrutiny", "tsk-weekly-aggr", ourScript, "weekly")

	require.NoError(t, err)
	require.Equal(t, 0, tasks.creates)
	require.Len(t, tasks.updated, 1)
	require.Equal(t, "task-1", tasks.updated[0].Id)
	require.Equal(t, ourScript, tasks.updated[0].Flux)
	require.Equal(t, []string{"task-2"}, tasks.deleted)
	require.Len(t, tasks.tasks, 1)
}

// a second deployment sharing this organization writes to its own destination bucket under the
// same task name. Its task is neither rewritten nor deleted, and this deployment creates its
// own rather than adopting it.
func TestEnsureDownsampleTaskLeavesForeignTaskAlone(t *testing.T) {
	t.Parallel()

	tasks := &stubTasksAPI{tasks: []domain.Task{
		{Id: "task-1", Name: "tsk-weekly-aggr", Flux: foreignScript},
	}}

	err := newTaskTestRepository(tasks).ensureDownsampleTask(context.Background(), "org-scrutiny", "tsk-weekly-aggr", ourScript, "weekly")

	require.NoError(t, err)
	require.Equal(t, 1, tasks.creates)
	require.Empty(t, tasks.updated)
	require.Empty(t, tasks.deleted)
	require.Len(t, tasks.tasks, 2)
	require.Equal(t, foreignScript, tasks.tasks[0].Flux)
}

// losing the create race leaves two tasks behind. They are pruned on the spot rather than left
// scheduled until some later startup.
func TestEnsureDownsampleTaskPrunesDuplicateFromCreateRace(t *testing.T) {
	t.Parallel()

	tasks := &stubTasksAPI{createRace: true}

	err := newTaskTestRepository(tasks).ensureDownsampleTask(context.Background(), "org-scrutiny", "tsk-weekly-aggr", ourScript, "weekly")

	require.NoError(t, err)
	require.Equal(t, 1, tasks.creates)
	require.Empty(t, tasks.updated)
	require.Len(t, tasks.deleted, 1)
	require.Len(t, tasks.tasks, 1)
}

// the other process pruning the same duplicate gets here first, and a duplicate that is already
// gone is the wanted end state, so the delete failure does not fail startup.
func TestEnsureDownsampleTaskToleratesDeleteFailure(t *testing.T) {
	t.Parallel()

	tasks := &stubTasksAPI{
		deleteErr: errors.New("not found: task not found"),
		tasks: []domain.Task{
			{Id: "task-1", Name: "tsk-weekly-aggr", Flux: ourScript},
			{Id: "task-2", Name: "tsk-weekly-aggr", Flux: ourScript},
		},
	}

	err := newTaskTestRepository(tasks).ensureDownsampleTask(context.Background(), "org-scrutiny", "tsk-weekly-aggr", ourScript, "weekly")

	require.NoError(t, err)
	require.Equal(t, []string{"task-2"}, tasks.deleted)
}

// the steady state: one task with the current script is left entirely alone.
func TestEnsureDownsampleTaskLeavesCurrentTaskAlone(t *testing.T) {
	t.Parallel()

	tasks := &stubTasksAPI{tasks: []domain.Task{
		{Id: "task-1", Name: "tsk-weekly-aggr", Flux: ourScript},
	}}

	err := newTaskTestRepository(tasks).ensureDownsampleTask(context.Background(), "org-scrutiny", "tsk-weekly-aggr", ourScript, "weekly")

	require.NoError(t, err)
	require.Equal(t, 0, tasks.creates)
	require.Empty(t, tasks.updated)
	require.Empty(t, tasks.deleted)
}

// a generated script with no destBucket assignment is a template defect, not a deployment
// state. Ownership cannot be decided, so nothing is deleted on a guess.
func TestEnsureDownsampleTaskWithoutDestBucketLeavesDuplicatesAlone(t *testing.T) {
	t.Parallel()

	tasks := &stubTasksAPI{tasks: []domain.Task{
		{Id: "task-1", Name: "tsk-weekly-aggr", Flux: "old script"},
		{Id: "task-2", Name: "tsk-weekly-aggr", Flux: "old script"},
	}}

	err := newTaskTestRepository(tasks).ensureDownsampleTask(context.Background(), "org-scrutiny", "tsk-weekly-aggr", "script without a destination", "weekly")

	require.NoError(t, err)
	require.Empty(t, tasks.deleted)
	require.Empty(t, tasks.updated)
	require.Equal(t, 0, tasks.creates)
}

// the lookup is scoped to this deployment's organization. An unscoped name query matches across
// every organization the token can read, and updating or deleting another organization's task
// would be worse than leaving a duplicate.
func TestEnsureDownsampleTaskScopesLookupToOrg(t *testing.T) {
	t.Parallel()

	tasks := &stubTasksAPI{}

	err := newTaskTestRepository(tasks).ensureDownsampleTask(context.Background(), "org-scrutiny", "tsk-weekly-aggr", ourScript, "weekly")

	require.NoError(t, err)
	require.NotEmpty(t, tasks.filters)
	for _, filter := range tasks.filters {
		require.Equal(t, "org-scrutiny", filter.OrgID)
		require.Equal(t, "tsk-weekly-aggr", filter.Name)
	}
	require.Equal(t, 1, tasks.creates)
}

// a lookup failure leaves the task alone rather than failing startup, since InfluxDB is already
// proven reachable by this point and the next start retries. It must not pass silently, and it
// must not be read as "no task exists" and turned into a create.
func TestEnsureDownsampleTaskWarnsAndSkipsWhenLookupFails(t *testing.T) {
	t.Parallel()

	tasks := &stubTasksAPI{findErr: errors.New("influxdb unreachable")}
	logger, hook := logrustest.NewNullLogger()
	repo := &scrutinyRepository{logger: logger, influxTaskApi: tasks}

	err := repo.ensureDownsampleTask(context.Background(), "org-scrutiny", "tsk-weekly-aggr", ourScript, "weekly")

	require.NoError(t, err)
	require.Equal(t, 0, tasks.creates)
	require.Empty(t, tasks.updated)
	require.NotNil(t, hook.LastEntry())
	require.Equal(t, logrus.WarnLevel, hook.LastEntry().Level)
	require.Contains(t, hook.LastEntry().Message, "influxdb unreachable")
}

// the placeholder script docs/TROUBLESHOOTING_INFLUXDB.md has the operator pre-create for a
// "Bring your own InfluxDB" deployment. It carries no destBucket assignment, because it is not
// configured for any bucket yet.
const byoPlaceholderFlux = "option task = {name: \"tsk-weekly-aggr\", every: 1y} \nyield now()"

// that deployment's token can only write the three tasks it was scoped to by id, so the
// placeholder has to be adopted and updated. Creating a replacement is refused and the service
// fails to start, which is what the documented contract exists to avoid.
func TestEnsureDownsampleTaskAdoptsAPlaceholderTask(t *testing.T) {
	t.Parallel()

	tasks := &stubTasksAPI{tasks: []domain.Task{
		{Id: "task-placeholder", Name: "tsk-weekly-aggr", Flux: byoPlaceholderFlux},
	}}

	err := newTaskTestRepository(tasks).ensureDownsampleTask(context.Background(), "org-scrutiny", "tsk-weekly-aggr", ourScript, "weekly")

	require.NoError(t, err)
	require.Equal(t, 0, tasks.creates, "a placeholder task has to be updated, not replaced")
	require.Len(t, tasks.updated, 1)
	require.Equal(t, "task-placeholder", tasks.updated[0].Id)
	require.Equal(t, ourScript, tasks.updated[0].Flux)
	require.Empty(t, tasks.deleted)
}

func TestNormalizeFluxIgnoresFormattingOnly(t *testing.T) {
	t.Parallel()

	generated := "\noption task = { \n  name: \"a\",\n  cron: \"0 1 * * 0\",\n}\nfrom(bucket: \"my bucket\")\n|> filter(fn: (r) => r[\"m\"] == \"smart\" )\n\t\t"
	stored := "option task = {name: \"a\", cron: \"0 1 * * 0\"}\n\nfrom(bucket: \"my bucket\")\n    |> filter(fn: (r) => r[\"m\"] == \"smart\")\n"

	require.Equal(t, normalizeFlux(generated), normalizeFlux(stored))
	// a line too long for InfluxDB's formatter is wrapped with a trailing comma
	require.Equal(t, normalizeFlux("filter(fn: (r) => r.a =~ /^(b)$/)"), normalizeFlux("filter(\n    fn:\n        (r) => r.a =~ /^(b)$/,\n)"))
	require.NotEqual(t, normalizeFlux(generated), normalizeFlux(strings.Replace(stored, "0 1 * * 0", "01 * * 0", 1)))
	require.NotEqual(t, normalizeFlux(generated), normalizeFlux(strings.Replace(stored, "my bucket", "mybucket", 1)))
	require.NotEqual(t, normalizeFlux(generated), normalizeFlux(strings.Replace(stored, "smart", "temp", 1)))
}

// adopting an unconfigured task must not extend to one that writes somewhere else: that belongs
// to another deployment, and this one creates its own.
func TestEnsureDownsampleTaskAdoptionStopsAtForeignTasks(t *testing.T) {
	t.Parallel()

	tasks := &stubTasksAPI{tasks: []domain.Task{
		{Id: "task-foreign", Name: "tsk-weekly-aggr", Flux: foreignScript},
		{Id: "task-placeholder", Name: "tsk-weekly-aggr", Flux: byoPlaceholderFlux},
	}}

	err := newTaskTestRepository(tasks).ensureDownsampleTask(context.Background(), "org-scrutiny", "tsk-weekly-aggr", ourScript, "weekly")

	require.NoError(t, err)
	require.Equal(t, 0, tasks.creates)
	require.Len(t, tasks.updated, 1)
	require.Equal(t, "task-placeholder", tasks.updated[0].Id)
	require.Empty(t, tasks.deleted, "the foreign task is left alone, not pruned as a duplicate")
}

func TestDownsampleScriptSkipsTheMissedRunWindowWithShortRetention(t *testing.T) {
	t.Parallel()
	const day = 24 * 60 * 60

	for _, tc := range []struct {
		aggregation, retentionKey string
		policy                    bool
		retention                 int
		want                      string
	}{
		{"weekly", "web.influxdb.retention.daily", true, 28 * day, "-3w, unit: 1w"},
		{"weekly", "web.influxdb.retention.daily", true, 21 * day, "-2w, unit: 1w"},
		{"monthly", "web.influxdb.retention.weekly", true, 14 * 7 * day, "-3mo, unit: 1mo"},
		{"monthly", "web.influxdb.retention.weekly", true, 13 * 7 * day, "-2mo, unit: 1mo"},
		{"yearly", "web.influxdb.retention.monthly", true, 160 * 7 * day, "-3y, unit: 1y"},
		{"yearly", "web.influxdb.retention.monthly", true, 65_318_400, "-2y, unit: 1y"},
		{"yearly", "web.influxdb.retention.monthly", true, 0, "-3y, unit: 1y"},
		{"yearly", "web.influxdb.retention.monthly", false, 65_318_400, "-3y, unit: 1y"},
	} {
		fakeConfig := mock_config.NewMockInterface(gomock.NewController(t))
		fakeConfig.EXPECT().GetString(gomock.Any()).Return("metrics").AnyTimes()
		fakeConfig.EXPECT().GetBool("web.influxdb.retention_policy").Return(tc.policy).AnyTimes()
		fakeConfig.EXPECT().GetInt(tc.retentionKey).Return(tc.retention).AnyTimes()

		repo := scrutinyRepository{appConfig: fakeConfig}
		require.Contains(t, repo.DownsampleScript(tc.aggregation, "tsk", "0 1 * * 0"), "rangeStart = date.truncate(t: "+tc.want+")", "%+v", tc)
	}
}
