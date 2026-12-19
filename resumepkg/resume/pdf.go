package resume

import (
	"context"
	"net/url"
	"os/exec"
	"path/filepath"
	"time"

	"github.com/mikeschinkel/go-dt"
)

const pdfTimeout = 60 * time.Second

// chromeNames are tried in order when --chrome is not given.
var chromeNames = []dt.Filepath{
	"google-chrome",
	"google-chrome-stable",
	"chromium",
	"chromium-browser",
	"/Applications/Google Chrome.app/Contents/MacOS/Google Chrome",
	"/Applications/Chromium.app/Contents/MacOS/Chromium",
}

// PDFArgs is the input to PrintPDF.
type PDFArgs struct {
	Context context.Context
	Chrome  dt.Filepath // Empty means look for an installed Chrome or Chromium.
	Page    dt.Filepath // Absolute path of the HTML page to print.
	Output  dt.Filepath // Absolute path of the PDF to write.
}

// PrintPDF prints a page with headless Chrome, so the PDF comes from the same
// HTML as the site, styled by the theme's print rules.
func PrintPDF(args PDFArgs) (err error) {
	var chrome dt.Filepath
	var profile dt.DirPath
	var out []byte
	var ctx context.Context
	var cancel context.CancelFunc
	var page url.URL
	var cmd *exec.Cmd

	chrome, err = findChrome(args.Chrome)
	if err != nil {
		goto end
	}
	// A profile of its own keeps the run apart from the user's open Chrome.
	profile, err = dt.MkdirTemp(dt.TempDir(), "resume-chrome-*")
	if err != nil {
		err = NewErr(ErrPrintingPDF, err)
		goto end
	}
	ctx, cancel = context.WithTimeout(args.Context, pdfTimeout)
	defer cancel()
	page = url.URL{Scheme: "file", Path: filepath.ToSlash(string(args.Page))}
	cmd = exec.CommandContext(ctx, string(chrome),
		"--headless",
		"--disable-gpu",
		"--no-first-run",
		"--no-pdf-header-footer",
		// Print offline, so a build never counts as a visit in the analytics.
		"--host-resolver-rules=MAP * ~NOTFOUND",
		"--user-data-dir="+string(profile),
		"--print-to-pdf="+string(args.Output),
		page.String(),
	)
	// Give up on output pipes a lingering Chrome helper still holds open.
	cmd.WaitDelay = 5 * time.Second
	out, err = cmd.CombinedOutput()
	if err != nil {
		err = NewErr(ErrPrintingPDF, "chrome", chrome, "output", string(out), err)
	}
	err = CombineErrs(AppendErr(AppendErr(nil, err), profile.RemoveAll()))
end:
	return err
}

func findChrome(given dt.Filepath) (chrome dt.Filepath, err error) {
	names := chromeNames
	if given != "" {
		names = []dt.Filepath{given}
	}
	for _, name := range names {
		chrome, err = name.LookPath()
		if err == nil {
			goto end
		}
	}
	err = NewErr(ErrChromeNotFound, err)
end:
	return chrome, err
}
