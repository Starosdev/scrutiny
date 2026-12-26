package config

import (
	"fmt"
	"strings"

	"github.com/analogj/scrutiny/pkg/utils"
	"github.com/sirupsen/logrus"
)

const defaultConfigDir = "/opt/scrutiny/config"

// DefaultFilePaths lists the config files a collector looks for when --config is not set, in order
// of preference. Pass an empty collectorName for a collector that has no config file of its own.
func DefaultFilePaths(collectorName string) []string {
	shared := []string{defaultConfigDir + "/collector.yaml", defaultConfigDir + "/collector.yml"}
	if collectorName == "" {
		return shared
	}
	own := fmt.Sprintf("%s/collector-%s", defaultConfigDir, collectorName)
	return append([]string{own + ".yaml", own + ".yml"}, shared...)
}

// ReadDefaultFile loads the first of paths that exists. Running without a config file is valid, so
// when none exists it logs where it looked and returns nil.
func ReadDefaultFile(cfg Interface, paths []string, logger *logrus.Entry) error {
	for _, path := range paths {
		if utils.FileExists(path) {
			return cfg.ReadConfig(path, logger)
		}
	}
	logger.Infof("No config file found at %s; using defaults. To load a file from another location, pass --config.", strings.Join(paths, ", "))
	return nil
}
