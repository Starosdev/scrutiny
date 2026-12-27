package config

import (
	"sync"
	"testing"

	"github.com/stretchr/testify/require"
)

// Without the lock this stops the test process with "fatal error: concurrent map read and map write".
func TestConfiguration_ConcurrentReadsAndWrites(t *testing.T) {
	cfg, err := Create()
	require.NoError(t, err)

	const iterations = 20000
	work := []func(i int){
		func(i int) { cfg.SetDefault("user.metrics.notify_level", i) },
		func(i int) {
			_ = cfg.MergeConfigMap(map[string]interface{}{"user": map[string]interface{}{"line_stroke": "smooth"}})
		},
		func(int) { cfg.GetInt("user.metrics.notify_level") },
		func(int) { cfg.GetString("user.line_stroke") },
		func(int) { cfg.IsSet("user.metrics.notify_level") },
	}

	var wg sync.WaitGroup
	for _, step := range work {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for i := range iterations {
				step(i)
			}
		}()
	}
	wg.Wait()

	require.Equal(t, iterations-1, cfg.GetInt("user.metrics.notify_level"))
	require.Equal(t, "smooth", cfg.GetString("user.line_stroke"))
}
