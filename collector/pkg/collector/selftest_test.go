package collector

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"testing"
	"time"

	mock_shell "github.com/analogj/scrutiny/collector/pkg/common/shell/mock"
	"github.com/analogj/scrutiny/collector/pkg/models"
	"github.com/stretchr/testify/require"
	"go.uber.org/mock/gomock"
)

type loggedTest struct{ kind, status, hour int }

// selfTestPayload is the self-test part of an ATA drive's smartctl --xall output.
func selfTestPayload(serial string, powerOnHours, status int, log ...loggedTest) string {
	rows := make([]string, 0, len(log))
	for _, entry := range log {
		rows = append(rows, fmt.Sprintf(`{"type":{"value":%d},"status":{"value":%d},"lifetime_hours":%d}`, entry.kind, entry.status, entry.hour))
	}
	return fmt.Sprintf(`{"device":{"protocol":"ATA"},"serial_number":%q,"power_on_time":{"hours":%d},
		"ata_smart_data":{"self_test":{"status":{"value":%d}},"capabilities":{"self_tests_supported":true}},
		"ata_smart_self_test_log":{"extended":{"revision":1,"count":%d,"table":[%s]}}}`,
		serial, powerOnHours, status, len(log), strings.Join(rows, ","))
}

type selfTestRun struct {
	started []string // "<kind> <device>" in start order
	errors  []string // error messages sent to the server
}

// runSelfTests runs one collection over sda, sdb, ... with the given payloads.
func runSelfTests(t *testing.T, settings map[string]any, start func(args []string) (string, error), payloads ...string) selfTestRun {
	t.Helper()
	var run selfTestRun
	fakeShell := mock_shell.NewMockInterface(gomock.NewController(t))
	fakeShell.EXPECT().
		CommandContext(gomock.Any(), gomock.Any(), "smartctl", gomock.Any(), "", gomock.Any()).
		DoAndReturn(func(_ any, _ any, _ string, args []string, _ string, _ []string) (string, error) {
			device := strings.TrimPrefix(args[len(args)-1], "/dev/")
			if args[0] != "-t" {
				return payloads[device[2]-'a'], nil
			}
			run.started = append(run.started, args[1]+" "+device)
			if start != nil {
				return start(args)
			}
			return "Testing has begun.", nil
		}).AnyTimes()

	mc := newTestCollectCollector(t, fakeShell, func(req *http.Request) {
		if !strings.HasSuffix(req.URL.Path, "-error") {
			return
		}
		body, err := io.ReadAll(req.Body)
		require.NoError(t, err)
		var sent collectorErrorPayload
		require.NoError(t, json.Unmarshal(body, &sent))
		require.Equal(t, "selftest", sent.ErrorType)
		run.errors = append(run.errors, sent.ErrorMessage)
	})
	for key, value := range settings {
		mc.config.Set("self_test."+key, value)
	}
	devices := make([]models.Device, 0, len(payloads))
	for i := range payloads {
		name := "sd" + string(rune('a'+i))
		devices = append(devices, models.Device{DeviceID: "id-" + name, DeviceName: name})
	}
	mc.collectAll(devices)
	return run
}

func weeklyShort() map[string]any { return map[string]any{"short_interval_days": 7} }
func monthlyLong() map[string]any { return map[string]any{"long_interval_days": 30} }

func TestSelfTests_OffByDefault(t *testing.T) {
	run := runSelfTests(t, nil, nil, selfTestPayload("A", 5000, 0))
	require.Empty(t, run.started)
	require.Empty(t, run.errors)
}

func TestSelfTests_Due(t *testing.T) {
	both := map[string]any{"short_interval_days": 7, "long_interval_days": 30}
	for name, tc := range map[string]struct {
		settings map[string]any
		payload  string
		want     []string
	}{
		"never tested":                          {weeklyShort(), selfTestPayload("A", 5000, 0), []string{"short sda"}},
		"long replaces short":                   {both, selfTestPayload("A", 5000, 0), []string{"long sda"}},
		"short is recent":                       {weeklyShort(), selfTestPayload("A", 5000, 0, loggedTest{1, 0, 4900}), nil},
		"short is due after a week":             {weeklyShort(), selfTestPayload("A", 5000, 0, loggedTest{1, 0, 4833}), []string{"short sda"}},
		"a recent long covers short":            {both, selfTestPayload("A", 5000, 0, loggedTest{2, 0, 4900}), nil},
		"a short does not cover long":           {both, selfTestPayload("A", 5000, 0, loggedTest{1, 0, 4990}, loggedTest{2, 0, 3000}), []string{"long sda"}},
		"a failed test was still done":          {monthlyLong(), selfTestPayload("A", 5000, 0x79, loggedTest{2, 0x79, 4900}), nil},
		"aborted today, wait":                   {monthlyLong(), selfTestPayload("A", 5000, 0x19, loggedTest{2, 0x19, 4990}), nil},
		"aborted yesterday, again":              {monthlyLong(), selfTestPayload("A", 5000, 0x19, loggedTest{2, 0x19, 4970}, loggedTest{2, 0, 4900}), nil},
		"aborted yesterday, was due":            {monthlyLong(), selfTestPayload("A", 5000, 0x19, loggedTest{2, 0x19, 4970}, loggedTest{2, 0, 3000}), []string{"long sda"}},
		"conveyance tests do not count":         {weeklyShort(), selfTestPayload("A", 5000, 0, loggedTest{3, 0, 4999}), []string{"short sda"}},
		"already running":                       {both, selfTestPayload("A", 5000, 0xf9), nil},
		"hour counter wrapped, recent":          {weeklyShort(), selfTestPayload("A", 67301, 0, loggedTest{1, 0, 1735}), nil},
		"hour counter wrapped, due":             {weeklyShort(), selfTestPayload("A", 67301, 0, loggedTest{1, 0, 1500}), []string{"short sda"}},
		"log is one hour ahead":                 {weeklyShort(), selfTestPayload("A", 5000, 0, loggedTest{1, 0, 5001}), nil},
		"NVMe is not supported":                 {both, `{"device":{"protocol":"NVMe"},"power_on_time":{"hours":5000}}`, nil},
		"no self-test log, could never be due":  {both, strings.Replace(selfTestPayload("A", 5000, 0), `"revision":1`, `"revision":0`, 1), nil},
		"older unknown entry does not block it": {weeklyShort(), selfTestPayload("A", 5000, 0, loggedTest{1, 0, 4000}, loggedTest{1, 0, 9000}), []string{"short sda"}},
	} {
		t.Run(name, func(t *testing.T) {
			run := runSelfTests(t, tc.settings, nil, tc.payload)
			require.Equal(t, tc.want, run.started)
			require.Empty(t, run.errors)
		})
	}
}

// Without a known age, a test would be started again on every run.
func TestSelfTests_UnknownAgeIsReportedAndStartsNothing(t *testing.T) {
	for name, payload := range map[string]string{
		"hour counter stopped":     selfTestPayload("A", 73946, 0, loggedTest{1, 0, 65535}),
		"hour is in the future":    selfTestPayload("A", 5000, 0, loggedTest{1, 0, 9000}),
		"no power-on hours":        selfTestPayload("A", 0, 0, loggedTest{1, 0, 10}),
		"every test logged as one": selfTestPayload("A", 5000, 0, loggedTest{1, 0, 0}, loggedTest{1, 0, 0}, loggedTest{1, 0, 0}),
	} {
		t.Run(name, func(t *testing.T) {
			run := runSelfTests(t, weeklyShort(), nil, payload)
			require.Empty(t, run.started)
			require.Len(t, run.errors, 1)
			require.Contains(t, run.errors[0], "unknown")
		})
	}
}

func TestSelfTests_LimitsLongTestsAndPicksTheOldestFirst(t *testing.T) {
	drives := []string{
		selfTestPayload("A", 5000, 0, loggedTest{2, 0, 3000}),
		selfTestPayload("B", 5000, 0, loggedTest{2, 0, 1000}),
		selfTestPayload("C", 5000, 0),
	}
	settings := monthlyLong()
	require.Equal(t, []string{"long sdc"}, runSelfTests(t, settings, nil, drives...).started)

	settings["max_concurrent_long"] = 2
	require.Equal(t, []string{"long sdc", "long sdb"}, runSelfTests(t, settings, nil, drives...).started)

	// A running test takes a place, also on a drive that is left out here.
	drives[2] = selfTestPayload("C", 5000, 0xf5)
	settings["exclude"] = []string{"C"}
	require.Equal(t, []string{"long sdb"}, runSelfTests(t, settings, nil, drives...).started)

	// A drive that waits for its long test still gets a due short test.
	settings["max_concurrent_long"] = 1
	settings["short_interval_days"] = 7
	require.Equal(t, []string{"short sdb", "short sda"}, runSelfTests(t, settings, nil, drives...).started)
}

func TestSelfTests_ExcludeAndShortOnly(t *testing.T) {
	run := runSelfTests(t, map[string]any{
		"short_interval_days": 7,
		"long_interval_days":  30,
		"max_concurrent_long": 5,
		"exclude":             []string{"serial-a"},
		"short_only":          []string{"SERIAL-B", "/dev/sdc"},
	}, nil, selfTestPayload("SERIAL-A", 5000, 0), selfTestPayload("SERIAL-B", 5000, 0),
		selfTestPayload("SERIAL-C", 5000, 0), selfTestPayload("SERIAL-D", 5000, 0))
	require.Equal(t, []string{"short sdb", "short sdc", "long sdd"}, run.started)
}

func TestSelfTests_StartFailure(t *testing.T) {
	refuse := func(output string) func([]string) (string, error) {
		return func([]string) (string, error) { return output, collectExitErrorWithCode(t, 4) }
	}
	drives := []string{selfTestPayload("A", 5000, 0), selfTestPayload("B", 5000, 0)}

	// A test that did not start is reported and does not use the only place.
	run := runSelfTests(t, monthlyLong(), refuse("smartctl 7.4\nCommand failed: Input/output error\n"), drives...)
	require.Equal(t, []string{"long sda", "long sdb"}, run.started)
	require.Len(t, run.errors, 2)
	require.Contains(t, run.errors[0], "the long self-test did not start")
	require.Contains(t, run.errors[0], "Input/output error")

	// A test started by another program is no failure, and does use it.
	run = runSelfTests(t, monthlyLong(), refuse("Can't start self-test without aborting current test (90% remaining),\nadd '-t force' option"), drives...)
	require.Equal(t, []string{"long sda"}, run.started)
	require.Empty(t, run.errors)
}

func TestSelfTests_InvalidSettingsAreReportedAndStartNothing(t *testing.T) {
	for name, settings := range map[string]map[string]any{
		"negative":               {"short_interval_days": -1},
		"long falls off the log": {"short_interval_days": 1, "long_interval_days": 30},
		"no long tests allowed":  {"long_interval_days": 30, "max_concurrent_long": 0},
		"bad window":             {"short_interval_days": 7, "window": "at night"},
		"empty window":           {"short_interval_days": 7, "window": "06:00-06:00"},
	} {
		t.Run(name, func(t *testing.T) {
			run := runSelfTests(t, settings, nil, selfTestPayload("A", 5000, 0))
			require.Empty(t, run.started)
			require.Len(t, run.errors, 1)
		})
	}
}

func TestSelfTestWindow(t *testing.T) {
	at := func(clock string) time.Time {
		parsed, err := time.Parse("15:04", clock)
		require.NoError(t, err)
		return parsed
	}
	night, err := parseSelfTestWindow("22:00-06:00")
	require.NoError(t, err)
	day, err := parseSelfTestWindow("01:30 - 05:00")
	require.NoError(t, err)
	for clock, want := range map[string][2]bool{
		"22:00": {true, false}, "01:29": {true, false}, "01:30": {true, true},
		"05:00": {true, false}, "06:00": {false, false}, "21:59": {false, false},
	} {
		require.Equal(t, want, [2]bool{night.contains(at(clock)), day.contains(at(clock))}, clock)
	}
	always, err := parseSelfTestWindow("")
	require.NoError(t, err)
	require.True(t, always.contains(at("12:00")))
}

func TestSelfTests_NothingStartsOutsideTheWindow(t *testing.T) {
	now := time.Now()
	window := now.Add(2*time.Hour).Format("15:04") + "-" + now.Add(3*time.Hour).Format("15:04")
	settings := weeklyShort()
	settings["window"] = window
	require.Empty(t, runSelfTests(t, settings, nil, selfTestPayload("A", 5000, 0)).started)
}
