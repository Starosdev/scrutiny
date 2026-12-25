package detect

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/analogj/scrutiny/collector/pkg/zfs/models"
	"github.com/sirupsen/logrus"
)

func newTestDetect() *Detect {
	logger := logrus.New()
	return &Detect{
		Logger: logrus.NewEntry(logger),
	}
}

func TestListPoolsTreatsNoPoolsAsEmpty(t *testing.T) {
	dir := t.TempDir()
	zpoolPath := filepath.Join(dir, "zpool")
	script := "#!/bin/sh\nprintf 'no pools available\\n' >&2\nexit 1\n"
	if err := os.WriteFile(zpoolPath, []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", dir+string(os.PathListSeparator)+os.Getenv("PATH"))

	pools, err := newTestDetect().listPools()
	if err != nil {
		t.Fatalf("listPools returned unexpected error: %v", err)
	}
	if len(pools) != 0 {
		t.Fatalf("listPools returned %d pools, want none", len(pools))
	}
}

func TestListPoolsReturnsUnexpectedCommandErrors(t *testing.T) {
	dir := t.TempDir()
	zpoolPath := filepath.Join(dir, "zpool")
	script := "#!/bin/sh\nprintf 'permission denied\\n' >&2\nexit 1\n"
	if err := os.WriteFile(zpoolPath, []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", dir+string(os.PathListSeparator)+os.Getenv("PATH"))

	_, err := newTestDetect().listPools()
	if err == nil {
		t.Fatal("listPools returned nil error for unexpected command failure")
	}
}

func TestStartMarksPoolWhenStatusFails(t *testing.T) {
	for name, statusExit := range map[string]string{"status fails": "1", "status works": "0"} {
		t.Run(name, func(t *testing.T) {
			dir := t.TempDir()
			script := "#!/bin/sh\ncase \"$1\" in\nlist) printf 'tank\\t123\\t100\\t50\\t50\\t0\\t50\\tONLINE\\t12\\n' ;;\nstatus) exit " + statusExit + " ;;\nesac\n"
			if err := os.WriteFile(filepath.Join(dir, "zpool"), []byte(script), 0o755); err != nil {
				t.Fatal(err)
			}
			t.Setenv("PATH", dir+string(os.PathListSeparator)+os.Getenv("PATH"))

			pools, err := newTestDetect().Start()
			if err != nil {
				t.Fatal(err)
			}
			if len(pools) != 1 {
				t.Fatalf("Start returned %d pools, want 1", len(pools))
			}
			if want := statusExit == "1"; pools[0].StatusUnread != want {
				t.Fatalf("StatusUnread = %v, want %v", pools[0].StatusUnread, want)
			}
		})
	}
}

// --- parseZFSBytes tests ---

func TestParseZFSBytes(t *testing.T) {
	tests := []struct {
		input    string
		expected int64
	}{
		{"0B", 0},
		{"0", 0},
		{"", 0},
		{"512B", 512},
		{"1K", 1024},
		{"1.5K", 1536},
		{"2M", 2 * 1024 * 1024},
		{"2.3M", 2411724},
		{"1G", 1024 * 1024 * 1024},
		{"1T", 1024 * 1024 * 1024 * 1024},
		{"1P", 1024 * 1024 * 1024 * 1024 * 1024},
		{"invalid", 0},
	}

	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			result := parseZFSBytes(tt.input)
			if result != tt.expected {
				t.Errorf("parseZFSBytes(%q) = %d, want %d", tt.input, result, tt.expected)
			}
		})
	}
}

// --- parseUsableSpace tests ---

func TestParseUsableSpace(t *testing.T) {
	tests := []struct {
		name              string
		input             string
		expectedUsed      int64
		expectedAvailable int64
		expectError       bool
	}{
		{
			name:              "raidz3 pool",
			input:             "11213524992\t55071744000\n",
			expectedUsed:      11213524992,
			expectedAvailable: 55071744000,
		},
		{
			name:              "empty pool",
			input:             "0\t66285268992",
			expectedAvailable: 66285268992,
		},
		{name: "single column", input: "11213524992", expectError: true},
		{name: "no output", input: "", expectError: true},
		{name: "non-numeric used", input: "10.4G\t51.3G", expectError: true},
		{name: "non-numeric available", input: "11213524992\t51.3G", expectError: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			used, available, err := parseUsableSpace(tt.input)
			if tt.expectError {
				if err == nil {
					t.Fatalf("parseUsableSpace(%q) expected an error, got none", tt.input)
				}
				return
			}
			if err != nil {
				t.Fatalf("parseUsableSpace(%q) returned unexpected error: %v", tt.input, err)
			}
			if used != tt.expectedUsed {
				t.Errorf("used = %d, want %d", used, tt.expectedUsed)
			}
			if available != tt.expectedAvailable {
				t.Errorf("available = %d, want %d", available, tt.expectedAvailable)
			}
		})
	}
}

// --- parseScrubStatus tests ---

func TestParseScrubStatus_ScrubFinishedShortDuration(t *testing.T) {
	pinLocalEST(t)
	d := newTestDetect()
	pool := &models.ZFSPool{}

	output := `  pool: tank
 state: ONLINE
  scan: scrub repaired 0B in 00:10:30 with 0 errors on Sun Jan  5 00:34:31 2026
config:

	NAME        STATE     READ WRITE CKSUM
	tank        ONLINE       0     0     0
`
	d.parseScrubStatus(pool, output)

	if pool.ScrubState != models.ZFSScrubStateFinished {
		t.Errorf("expected ScrubState=finished, got %q", pool.ScrubState)
	}
	if pool.ScrubIssuedBytes != 0 {
		t.Errorf("expected ScrubIssuedBytes=0, got %d", pool.ScrubIssuedBytes)
	}
	if pool.ScrubErrorsCount != 0 {
		t.Errorf("expected ScrubErrorsCount=0, got %d", pool.ScrubErrorsCount)
	}
	if pool.ScrubPercentComplete != 100.0 {
		t.Errorf("expected ScrubPercentComplete=100, got %f", pool.ScrubPercentComplete)
	}
	if pool.ScrubEndTime == nil {
		t.Fatal("expected ScrubEndTime to be set")
	}
	expectedDate := time.Date(2026, time.January, 5, 0, 34, 31, 0, time.Local)
	if !pool.ScrubEndTime.Equal(expectedDate) {
		t.Errorf("expected ScrubEndTime=%v, got %v", expectedDate, *pool.ScrubEndTime)
	}
}

func TestParseScrubStatus_ScrubFinishedMultiDayDuration(t *testing.T) {
	pinLocalEST(t)
	d := newTestDetect()
	pool := &models.ZFSPool{}

	output := `  pool: tank
 state: ONLINE
  scan: scrub repaired 0B in 1 days 00:12:08 with 0 errors on Mon Jan 12 00:36:38 2026
config:

	NAME        STATE     READ WRITE CKSUM
	tank        ONLINE       0     0     0
`
	d.parseScrubStatus(pool, output)

	if pool.ScrubState != models.ZFSScrubStateFinished {
		t.Errorf("expected ScrubState=finished, got %q", pool.ScrubState)
	}
	if pool.ScrubErrorsCount != 0 {
		t.Errorf("expected ScrubErrorsCount=0, got %d", pool.ScrubErrorsCount)
	}
	if pool.ScrubEndTime == nil {
		t.Fatal("expected ScrubEndTime to be set")
	}
	expectedDate := time.Date(2026, time.January, 12, 0, 36, 38, 0, time.Local)
	if !pool.ScrubEndTime.Equal(expectedDate) {
		t.Errorf("expected ScrubEndTime=%v, got %v", expectedDate, *pool.ScrubEndTime)
	}
}

func TestParseScrubStatus_ScrubFinishedWithRepairs(t *testing.T) {
	d := newTestDetect()
	pool := &models.ZFSPool{}

	output := `  pool: tank
 state: ONLINE
  scan: scrub repaired 1.5K in 00:10:30 with 2 errors on Sun Jan  5 00:34:31 2026
config:

	NAME        STATE     READ WRITE CKSUM
	tank        ONLINE       0     0     0
`
	d.parseScrubStatus(pool, output)

	if pool.ScrubState != models.ZFSScrubStateFinished {
		t.Errorf("expected ScrubState=finished, got %q", pool.ScrubState)
	}
	if pool.ScrubIssuedBytes != 1536 {
		t.Errorf("expected ScrubIssuedBytes=1536, got %d", pool.ScrubIssuedBytes)
	}
	if pool.ScrubErrorsCount != 2 {
		t.Errorf("expected ScrubErrorsCount=2, got %d", pool.ScrubErrorsCount)
	}
}

func TestParseScrubStatus_ScrubInProgress(t *testing.T) {
	d := newTestDetect()
	pool := &models.ZFSPool{}

	output := `  pool: tank
 state: ONLINE
  scan: scrub in progress since Sun Jan  5 00:24:01 2026
	tank        ONLINE       0     0     0
	  mirror-0  ONLINE       0     0     0
	42.5% done, 0 days 00:05:12 to go
`
	d.parseScrubStatus(pool, output)

	if pool.ScrubState != models.ZFSScrubStateScanning {
		t.Errorf("expected ScrubState=scanning, got %q", pool.ScrubState)
	}
	if pool.ScrubStartTime == nil {
		t.Fatal("expected ScrubStartTime to be set")
	}
	if pool.ScrubPercentComplete != 42.5 {
		t.Errorf("expected ScrubPercentComplete=42.5, got %f", pool.ScrubPercentComplete)
	}
}

func TestParseScrubStatus_ScrubCanceled(t *testing.T) {
	d := newTestDetect()
	pool := &models.ZFSPool{}

	output := `  pool: tank
 state: ONLINE
  scan: scrub canceled on Sun Jan  5 00:30:00 2026
config:

	NAME        STATE     READ WRITE CKSUM
	tank        ONLINE       0     0     0
`
	d.parseScrubStatus(pool, output)

	if pool.ScrubState != models.ZFSScrubStateCanceled {
		t.Errorf("expected ScrubState=canceled, got %q", pool.ScrubState)
	}
	if pool.ScrubEndTime == nil {
		t.Fatal("expected ScrubEndTime to be set")
	}
}

func TestParseScrubStatus_NoneRequested(t *testing.T) {
	d := newTestDetect()
	pool := &models.ZFSPool{}

	output := `  pool: tank
 state: ONLINE
  scan: none requested
config:

	NAME        STATE     READ WRITE CKSUM
	tank        ONLINE       0     0     0
`
	d.parseScrubStatus(pool, output)

	if pool.ScrubState != "" {
		t.Errorf("expected ScrubState to be empty, got %q", pool.ScrubState)
	}
}

func TestParseScrubStatus_ResilverFinished(t *testing.T) {
	d := newTestDetect()
	pool := &models.ZFSPool{}

	output := `  pool: tank
 state: ONLINE
  scan: resilver repaired 1.5K in 00:05:30 with 0 errors on Tue Jan  6 12:00:00 2026
config:

	NAME        STATE     READ WRITE CKSUM
	tank        ONLINE       0     0     0
`
	d.parseScrubStatus(pool, output)

	if pool.ScrubState != models.ZFSScrubStateFinished {
		t.Errorf("expected ScrubState=finished, got %q", pool.ScrubState)
	}
	if pool.ScrubIssuedBytes != 1536 {
		t.Errorf("expected ScrubIssuedBytes=1536, got %d", pool.ScrubIssuedBytes)
	}
	if pool.ScrubEndTime == nil {
		t.Fatal("expected ScrubEndTime to be set")
	}
}

func TestParseScrubStatus_ResilverInProgress(t *testing.T) {
	d := newTestDetect()
	pool := &models.ZFSPool{}

	output := `  pool: tank
 state: DEGRADED
  scan: resilver in progress since Tue Jan  6 11:54:30 2026
	tank        DEGRADED     0     0     0
	  mirror-0  DEGRADED     0     0     0
	15.3% done, 0 days 00:02:45 to go
`
	d.parseScrubStatus(pool, output)

	if pool.ScrubState != models.ZFSScrubStateScanning {
		t.Errorf("expected ScrubState=scanning, got %q", pool.ScrubState)
	}
	if pool.ScrubStartTime == nil {
		t.Fatal("expected ScrubStartTime to be set")
	}
	if pool.ScrubPercentComplete != 15.3 {
		t.Errorf("expected ScrubPercentComplete=15.3, got %f", pool.ScrubPercentComplete)
	}
}

func TestParseScrubStatus_ResilverCanceled(t *testing.T) {
	d := newTestDetect()
	pool := &models.ZFSPool{}

	output := `  pool: tank
 state: ONLINE
  scan: resilver canceled on Tue Jan  6 12:30:00 2026
config:

	NAME        STATE     READ WRITE CKSUM
	tank        ONLINE       0     0     0
`
	d.parseScrubStatus(pool, output)

	if pool.ScrubState != models.ZFSScrubStateCanceled {
		t.Errorf("expected ScrubState=canceled, got %q", pool.ScrubState)
	}
}

// --- parseZFSDate tests ---

// pinLocalEST sets time.Local to a fixed non-UTC zone for one test. zpool status prints local
// time, so a parse that ignored time.Local would be off by five hours here on any CI zone.
func pinLocalEST(t *testing.T) {
	t.Helper()
	saved := time.Local
	time.Local = time.FixedZone("EST", -5*60*60)
	t.Cleanup(func() { time.Local = saved })
}

func TestParseZFSDate(t *testing.T) {
	pinLocalEST(t)
	d := newTestDetect()

	tests := []struct {
		name     string
		input    string
		expected time.Time
		wantErr  bool
	}{
		{
			name:     "single digit day with double space",
			input:    "Sun Jan  5 00:34:31 2026",
			expected: time.Date(2026, time.January, 5, 0, 34, 31, 0, time.Local),
		},
		{
			name:     "double digit day",
			input:    "Mon Jan 12 00:36:38 2026",
			expected: time.Date(2026, time.January, 12, 0, 36, 38, 0, time.Local),
		},
		{
			name:     "different month",
			input:    "Tue Feb 14 10:15:30 2026",
			expected: time.Date(2026, time.February, 14, 10, 15, 30, 0, time.Local),
		},
		{
			name:    "invalid date",
			input:   "not a date",
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := d.parseZFSDate(tt.input)
			if tt.wantErr {
				if err == nil {
					t.Errorf("expected error, got nil")
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if !result.Equal(tt.expected) {
				t.Errorf("parseZFSDate(%q) = %v, want %v", tt.input, result, tt.expected)
			}
		})
	}
}
