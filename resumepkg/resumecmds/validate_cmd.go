// Package resumecmds holds the resume commands.
package resumecmds

import (
	"github.com/mikeschinkel/go-cliutil"
	"github.com/mikeschinkel/go-dt"
	"github.com/mikeschinkel/resume/resumepkg/resume"
)

const defaultResume = "resume.json"

var _ cliutil.CommandHandler = (*ValidateCmd)(nil)

func init() {
	cliutil.RegisterCommand(NewValidateCmd)
}

// ValidateCmd checks a resume against the embedded schema.
type ValidateCmd struct {
	*cliutil.CmdBase
	file string
}

// NewValidateCmd builds the validate command.
func NewValidateCmd() cliutil.Command {
	c := &ValidateCmd{}
	c.CmdBase = cliutil.NewCmdBase(cliutil.CmdArgs{
		Name:        "validate",
		Usage:       "validate [resume.json]",
		Description: "Check a resume against JSON Resume schema " + resume.SchemaVersion,
		Order:       1,
		ArgDefs: []*cliutil.ArgDef{
			{Name: "file", Usage: "Resume to check", String: &c.file, DefaultString: defaultResume, Example: defaultResume},
		},
	})
	return c
}

// Handle validates.
func (c *ValidateCmd) Handle(args cliutil.HandleArgs) (err error) {
	_, _, err = resume.Load(dt.Filepath(c.file))
	if err != nil {
		goto end
	}
	args.Writer.Printf("%s is valid (JSON Resume schema %s)\n", c.file, resume.SchemaVersion)
end:
	return err
}
