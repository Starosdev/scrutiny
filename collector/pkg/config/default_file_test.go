package config_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/analogj/scrutiny/collector/pkg/config"
	"github.com/sirupsen/logrus"
	"github.com/sirupsen/logrus/hooks/test"
	"github.com/stretchr/testify/require"
)

func TestDefaultFilePaths(t *testing.T) {
	t.Parallel()

	require.Equal(t, []string{
		"/opt/scrutiny/config/collector.yaml",
		"/opt/scrutiny/config/collector.yml",
	}, config.DefaultFilePaths(""))
	require.Equal(t, []string{
		"/opt/scrutiny/config/collector-zfs.yaml",
		"/opt/scrutiny/config/collector-zfs.yml",
		"/opt/scrutiny/config/collector.yaml",
		"/opt/scrutiny/config/collector.yml",
	}, config.DefaultFilePaths("zfs"))
}

func TestReadDefaultFile(t *testing.T) {
	t.Parallel()

	const missingMessage = "No config file found at"
	first := func(dir string) string { return filepath.Join(dir, "collector-zfs.yaml") }
	second := func(dir string) string { return filepath.Join(dir, "collector.yaml") }

	for name, tc := range map[string]struct {
		files       map[string]string
		wantHost    string
		wantMissing bool
		wantErr     bool
	}{
		"no file":             {wantMissing: true},
		"fallback only":       {files: map[string]string{"collector.yaml": "host:\n  id: shared\n"}, wantHost: "shared"},
		"own file wins":       {files: map[string]string{"collector-zfs.yaml": "host:\n  id: own\n", "collector.yaml": "host:\n  id: shared\n"}, wantHost: "own"},
		"invalid file errors": {files: map[string]string{"collector.yaml": "host: [\n"}, wantErr: true},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			dir := t.TempDir()
			for file, content := range tc.files {
				require.NoError(t, os.WriteFile(filepath.Join(dir, file), []byte(content), 0o600))
			}
			cfg, err := config.Create()
			require.NoError(t, err)
			logger, hook := test.NewNullLogger()

			err = config.ReadDefaultFile(cfg, []string{first(dir), second(dir)}, logger.WithField("type", "test"))

			if tc.wantErr {
				require.Error(t, err)
				return
			}
			require.NoError(t, err)
			require.Equal(t, tc.wantHost, cfg.GetString(config.KeyHostID))
			entry := hook.LastEntry()
			require.NotNil(t, entry)
			require.Equal(t, logrus.InfoLevel, entry.Level)
			if tc.wantMissing {
				require.Contains(t, entry.Message, missingMessage)
				require.Contains(t, entry.Message, first(dir))
				require.Contains(t, entry.Message, second(dir))
				require.Contains(t, entry.Message, "--config")
			} else {
				require.NotContains(t, entry.Message, missingMessage)
			}
		})
	}
}
