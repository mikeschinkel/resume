package resume

import (
	"github.com/mikeschinkel/go-cliutil"
)

var _ cliutil.Options = (*Options)(nil)

// Options are the global flags; the app adds none of its own.
type Options struct {
	*cliutil.GlobalOptions
}

// NewOptions builds a fresh Options value for each run.
func NewOptions() cliutil.Options {
	return &Options{
		GlobalOptions: cliutil.NewGlobalOptions(cliutil.GlobalOptionsArgs{
			Omit: []string{cliutil.TimeoutFlagName, cliutil.ForceFlagName, cliutil.DryRunFlagName},
		}),
	}
}

var _ cliutil.Config = (*Config)(nil)

// Config is empty: everything the app needs is in resume.json or a flag.
type Config struct{}

// Config marks the type as a cliutil.Config.
func (*Config) Config() {}

// LoadConfig returns the empty config.
func LoadConfig(cliutil.ConfigArgs) (cliutil.Config, error) {
	return &Config{}, nil
}
