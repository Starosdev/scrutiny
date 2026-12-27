package main

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"sort"
	"time"

	"github.com/analogj/scrutiny/pkg/startup"
	"github.com/analogj/scrutiny/pkg/utils"
	"github.com/analogj/scrutiny/webapp/backend/pkg/config"
	"github.com/analogj/scrutiny/webapp/backend/pkg/database"
	"github.com/analogj/scrutiny/webapp/backend/pkg/errors"
	"github.com/analogj/scrutiny/webapp/backend/pkg/version"
	"github.com/analogj/scrutiny/webapp/backend/pkg/web"
	"github.com/fatih/color"
	"github.com/sirupsen/logrus"
	"github.com/urfave/cli/v2"
)

var goos string
var goarch string

const (
	flagLogFile   = "log-file"
	cfgKeyLogFile = "log.file"
)

func main() {
	cfg, createErr := config.Create()
	if createErr != nil {
		fmt.Printf("FATAL: %+v\n", createErr)
		os.Exit(1)
	}

	bootstrapLogger := newBootstrapLogger(cfg)
	startup.ConfigureMaxProcs(bootstrapLogger)

	if err := readOptionalConfig(cfg, resolveWebConfigPath(), bootstrapLogger); err != nil {
		bootstrapLogger.Error(color.HiRedString("CONFIG ERROR: %v", err))
		os.Exit(1)
	}

	cli.CommandHelpTemplate = `NAME:
   {{.HelpName}} - {{.Usage}}
USAGE:
   {{if .UsageText}}{{.UsageText}}{{else}}{{.HelpName}} {{if .ArgsUsage}}{{.ArgsUsage}}{{else}}[arguments...]{{end}}{{end}}{{if .Category}}
CATEGORY:
   {{.Category}}{{end}}{{if .Description}}
DESCRIPTION:
   {{.Description}}{{end}}{{if .VisibleFlags}}
OPTIONS:
   {{range .VisibleFlags}}{{.}}
   {{end}}{{end}}
`

	app := newCLIApp(cfg, bootstrapLogger)

	if err := app.Run(os.Args); err != nil {
		bootstrapLogger.Fatal(color.HiRedString("ERROR: %v", err))
	}

}

func newBootstrapLogger(cfg config.Interface) *logrus.Entry {
	return startup.NewBootstrapLogger("web", cfg)
}

func resolveWebConfigPath() string {
	configFilePath := "/opt/scrutiny/config/scrutiny.yaml"
	configFilePathAlternative := "/opt/scrutiny/config/scrutiny.yml"
	if !utils.FileExists(configFilePath) && utils.FileExists(configFilePathAlternative) {
		return configFilePathAlternative
	}
	return configFilePath
}

func readOptionalConfig(cfg config.Interface, configFilePath string, bootstrapLogger *logrus.Entry) error {
	err := cfg.ReadConfig(configFilePath, bootstrapLogger)
	if _, ok := err.(errors.ConfigFileMissingError); ok {
		return nil
	}
	return err
}

func newCLIApp(cfg config.Interface, bootstrapLogger *logrus.Entry) *cli.App {
	return &cli.App{
		Name:     "scrutiny",
		Usage:    "WebUI for smartd S.M.A.R.T monitoring",
		Version:  version.VERSION,
		Compiled: time.Now(),
		Authors: []*cli.Author{
			{
				Name:  "Jason Kulatunga",
				Email: "jason@thesparktree.com",
			},
		},
		Before: func(c *cli.Context) error {
			if startup.ShouldPrintBanner() {
				color.New(color.FgGreen).Fprintf(c.App.Writer, "%s", scrutinyBanner("github.com/AnalogJ/scrutiny"))
			}
			return nil
		},

		Commands: []*cli.Command{
			{
				Name:  "start",
				Usage: "Start the scrutiny server",
				Action: func(c *cli.Context) error {
					if c.IsSet("config") {
						if err := cfg.ReadConfig(c.String("config"), bootstrapLogger); err != nil { // Find and read the config file
							//ignore "could not find config file"
							bootstrapLogger.Printf("Could not find config file at specified path: %s", c.String("config"))
							return err
						}
					}

					if c.Bool("debug") {
						cfg.Set("log.level", "DEBUG")
					}

					if c.IsSet(flagLogFile) {
						cfg.Set(cfgKeyLogFile, c.String(flagLogFile))
					}

					webLogger, logFile, err := CreateLogger(cfg)
					if logFile != nil {
						defer logFile.Close()
					}
					if err != nil {
						return err
					}

					webLogger.Info(c.Command.Usage)

					settingsData, err := json.Marshal(redactSecrets(cfg.AllSettings()))
					webLogger.Debug(string(settingsData), err)

					webServer := web.AppEngine{Config: cfg, Logger: webLogger}

					return webServer.Start()
				},

				Flags: []cli.Flag{
					&cli.StringFlag{
						Name:  "config",
						Usage: "Specify the path to the config file",
					},
					&cli.StringFlag{
						Name:    flagLogFile,
						Usage:   "Path to file for logging. Leave empty to use STDOUT",
						Value:   "",
						EnvVars: []string{"SCRUTINY_LOG_FILE"},
					},

					&cli.BoolFlag{
						Name:    "debug",
						Usage:   "Enable debug logging",
						EnvVars: []string{"SCRUTINY_DEBUG", "DEBUG"},
					},
				},
			},
			{
				Name:  "db",
				Usage: "Database maintenance",
				Subcommands: []*cli.Command{
					{
						Name:      "import-sqlite",
						Usage:     "Copy an existing SQLite database into the configured PostgreSQL database",
						UsageText: "scrutiny db import-sqlite --from /opt/scrutiny/config/scrutiny.db [--config scrutiny.yaml]",
						Description: "Stop Scrutiny before importing. The SQLite database must have been run by this version of " +
							"Scrutiny, and the PostgreSQL database must be new or empty. InfluxDB data is not copied; " +
							"keep using the same InfluxDB.",
						Action: func(c *cli.Context) error {
							if c.IsSet("config") {
								if err := cfg.ReadConfig(c.String("config"), bootstrapLogger); err != nil {
									return err
								}
							}
							summary, err := database.ImportSQLite(c.Context, cfg, c.String("from"), bootstrapLogger)
							if err != nil {
								return err
							}
							tables := make([]string, 0, len(summary))
							for table := range summary {
								tables = append(tables, table)
							}
							sort.Strings(tables)
							for _, table := range tables {
								fmt.Fprintf(c.App.Writer, "%-28s %d rows\n", table, summary[table])
							}
							fmt.Fprintln(c.App.Writer, "Import complete. Start Scrutiny with web.database.type set to postgres.")
							return nil
						},
						Flags: []cli.Flag{
							&cli.StringFlag{
								Name:     "from",
								Usage:    "Path to the SQLite database to import",
								Required: true,
							},
							&cli.StringFlag{
								Name:  "config",
								Usage: "Specify the path to the config file",
							},
						},
					},
				},
			},
		},
	}
}

func scrutinyBanner(projectName string) string {
	versionInfo := "dev-" + version.VERSION
	if len(goos) > 0 && len(goarch) > 0 {
		versionInfo = fmt.Sprintf("%s.%s-%s", goos, goarch, version.VERSION)
	}
	subtitle := projectName + utils.LeftPad2Len(versionInfo, " ", 65-len(projectName))
	return fmt.Sprintf(utils.StripIndent(
		`
		 ___   ___  ____  __  __  ____  ____  _  _  _  _
		/ __) / __)(  _ \(  )(  )(_  _)(_  _)( \( )( \/ )
		\__ \( (__  )   / )(__)(   )(   _)(_  )  (  \  /
		(___/ \___)(_)\_)(______) (__) (____)(_)\_) (__)
		%s

		`), subtitle)
}

func CreateLogger(appConfig config.Interface) (*logrus.Entry, *os.File, error) {
	logger := logrus.WithFields(logrus.Fields{
		"type": "web",
	})
	//set default log level
	if level, err := logrus.ParseLevel(appConfig.GetString("log.level")); err == nil {
		logger.Logger.SetLevel(level)
	} else {
		logger.Logger.SetLevel(logrus.InfoLevel)
	}

	var logFile *os.File
	var err error
	if appConfig.IsSet(cfgKeyLogFile) && len(appConfig.GetString(cfgKeyLogFile)) > 0 {
		logFile, err = os.OpenFile(appConfig.GetString(cfgKeyLogFile), os.O_CREATE|os.O_WRONLY, 0644)
		if err != nil {
			logger.Logger.Errorf("Failed to open log file %s for output: %s", appConfig.GetString(cfgKeyLogFile), err)
			return nil, logFile, err
		}
		logger.Logger.SetOutput(io.MultiWriter(os.Stderr, logFile))
	}
	return logger, logFile, nil
}

// secretSettingPaths are config keys whose values must never reach a log.
var secretSettingPaths = [][]string{
	{"web", "database", "dsn"},
	{"web", "auth", "token"},
	{"web", "auth", "jwt_secret"},
	{"web", "auth", "admin_password"},
	{"web", "influxdb", "token"},
	{"web", "influxdb", "init_password"},
	{"web", "metrics", "token"},
	{"web", "mqtt", "password"},
	{"web", "uptime_kuma", "push_url"},
	{"notify", "urls"},
}

// redactSecrets replaces secret values in a settings tree from Viper's AllSettings.
func redactSecrets(settings map[string]interface{}) map[string]interface{} {
	for _, path := range secretSettingPaths {
		node := settings
		for i, key := range path {
			if i == len(path)-1 {
				if value, ok := node[key]; ok && value != "" {
					node[key] = "REDACTED"
				}
				break
			}
			child, ok := node[key].(map[string]interface{})
			if !ok {
				break
			}
			node = child
		}
	}
	return settings
}
