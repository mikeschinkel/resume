package resumecmds

import (
	"github.com/mikeschinkel/go-cliutil"
	"github.com/mikeschinkel/go-dt"
	"github.com/mikeschinkel/resume/resumepkg/resume"
)

var _ cliutil.CommandHandler = (*BuildCmd)(nil)

func init() {
	cliutil.RegisterCommand(NewBuildCmd)
}

// BuildCmd builds the site.
type BuildCmd struct {
	*cliutil.CmdBase
	file      string
	faq       string
	photo     string
	out       string
	chrome    string
	analytics string
	noPDF     bool
}

// NewBuildCmd builds the build command.
func NewBuildCmd() cliutil.Command {
	c := &BuildCmd{}
	c.CmdBase = cliutil.NewCmdBase(cliutil.CmdArgs{
		Name:        "build",
		Usage:       "build [--out <dir>] [--faq <file>] [--photo <file>] [--no-pdf] [--chrome <path>] [--analytics <token>] [resume.json]",
		Description: "Validate a resume and build its web page, PDF and FAQ page",
		Order:       2,
		ArgDefs: []*cliutil.ArgDef{
			{Name: "file", Usage: "Resume to build", String: &c.file, DefaultString: defaultResume, Example: defaultResume},
		},
		FlagSets: []*cliutil.FlagSet{
			{
				Name: "build",
				FlagDefs: []cliutil.FlagDef{
					{Name: "out", Shortcut: 'o', Usage: "Directory to write into", DefaultString: "build", String: &c.out},
					{Name: "faq", Usage: "Markdown file for the FAQ page; none means no FAQ page", String: &c.faq, Example: "FAQ.md"},
					{Name: "photo", Usage: "JPEG to show beside the name on the web page", String: &c.photo, Example: "photo.jpg"},
					{Name: "no-pdf", Usage: "Skip the PDF, so Chrome is not needed", Bool: &c.noPDF},
					{Name: "chrome", Usage: "Chrome or Chromium to print the PDF with; default is to look for one", String: &c.chrome},
					{Name: "analytics", Usage: "Cloudflare Web Analytics site token; none means no analytics", String: &c.analytics},
				},
			},
		},
	})
	return c
}

// Handle builds.
func (c *BuildCmd) Handle(args cliutil.HandleArgs) (err error) {
	var renderer *resume.HTMLRenderer

	renderer, err = resume.NewHTMLRenderer()
	if err != nil {
		goto end
	}
	err = resume.Build(resume.BuildArgs{
		Context:   args.Context,
		Writer:    args.Writer,
		Renderer:  renderer,
		Resume:    dt.Filepath(c.file),
		FAQ:       dt.Filepath(c.faq),
		Photo:     dt.Filepath(c.photo),
		OutDir:    dt.DirPath(c.out),
		Chrome:    dt.Filepath(c.chrome),
		NoPDF:     c.noPDF,
		Analytics: c.analytics,
	})
end:
	return err
}
