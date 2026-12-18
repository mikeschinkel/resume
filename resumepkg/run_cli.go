// Package resumepkg runs the resume command line.
package resumepkg

import (
	"errors"
	"log/slog"

	"github.com/mikeschinkel/go-cliutil"
	"github.com/mikeschinkel/resume/resumepkg/resume"
)

// RunCLI runs one command line and returns the process exit code.
func RunCLI(words []string) (code int) {
	var err error
	var runner *cliutil.CmdRunner

	err = cliutil.Initialize()
	if err != nil {
		cliutil.Stderrf("Error: %v\n", err)
		code = cliutil.ExitInitializationError
		goto end
	}
	runner = cliutil.NewCmdRunner(cliutil.CmdRunnerArgs{
		AppInfo: resume.AppInfo(),
		Logger:  slog.New(slog.DiscardHandler),
		Config:  resume.LoadConfig,
		Options: resume.NewOptions,
	})
	err = runner.Run(words)
	if err != nil && !errors.Is(err, cliutil.ErrOmitUserNotify) {
		cliutil.Stderrf("Error: %v\n", err)
	}
	code = cliutil.ExitCode(err)
end:
	return code
}
