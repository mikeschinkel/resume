package resume

import (
	"bytes"
	"context"
	"html/template"
	"io/fs"
	"strings"
	"time"
	"unicode"

	"github.com/mikeschinkel/go-cliutil"
	"github.com/mikeschinkel/go-dt"
)

const (
	resumeFile = dt.Filename("resume.json")
	photoFile  = dt.Filename("photo.jpg")
	// oldPDFFile is the PDF's first address. It gets a copy, because GitHub
	// Pages cannot redirect a PDF.
	oldPDFFile  = dt.Filename("resume.pdf")
	indexFile   = dt.Filename("index.html")
	faqDir      = "faq"
	downloadDir = "download"

	dirMode  = 0o755
	fileMode = 0o644
)

// BuildArgs is the input to Build.
type BuildArgs struct {
	Context  context.Context
	Writer   cliutil.Writer
	Renderer Renderer
	Resume   dt.Filepath
	FAQ      dt.Filepath // Empty means no FAQ page.
	Photo    dt.Filepath // JPEG shown beside the name; empty means no photo.
	OutDir   dt.DirPath
	Chrome   dt.Filepath
	NoPDF    bool
	// Analytics is a Cloudflare Web Analytics site token; empty means none.
	Analytics string
}

// Build validates the resume, then writes the site: index.html, the PDF
// (named after the person, such as Ann-Lee-Resume.pdf), resume.json, the photo,
// the FAQ page, the page that leads to the PDF, the theme's assets and, when the
// resume gives the site's address, sitemap.xml and robots.txt. It adds and
// overwrites files in the output directory but never deletes any.
func Build(args BuildArgs) (err error) {
	var r *Resume
	var raw, faq, photo, pdf []byte
	var page Page
	var body template.HTML
	var out dt.DirPath
	var pdfPath dt.Filepath
	var public []dt.URL // Pages for the sitemap; not the download page.

	r, raw, err = Load(args.Resume)
	if err != nil {
		goto end
	}
	out, err = args.OutDir.Abs()
	if err != nil {
		err = NewErr(ErrInvalidPath, "dir", args.OutDir, err)
		goto end
	}
	page = Page{
		Title:       r.Basics.Name + " — Résumé",
		Description: r.Description(),
		Canonical:   r.Basics.URL,
		HasFAQ:      args.FAQ != "",
		Analytics:   args.Analytics,
		Resume:      r,
	}
	if !args.NoPDF {
		page.PDF = pdfName(r.Basics.Name)
	}
	page.Person, err = personJSON(r.Basics)
	if err != nil {
		goto end
	}
	page.Recent, page.Earlier, err = splitWork(r.Work)
	if err != nil {
		goto end
	}
	err = writeAssets(out)
	if err != nil {
		goto end
	}
	err = writeFile(dt.FilepathJoin(out, resumeFile), raw)
	if err != nil {
		goto end
	}
	if args.Photo != "" {
		photo, err = args.Photo.ReadFile()
		if err != nil {
			err = NewErr(ErrReadingPhoto, "file", args.Photo, err)
			goto end
		}
		err = writeFile(dt.FilepathJoin(out, photoFile), photo)
		if err != nil {
			goto end
		}
		page.Photo = string(photoFile)
	}
	err = writePage(args.Renderer, dt.FilepathJoin(out, indexFile), ResumePage, page)
	if err != nil {
		goto end
	}
	public = append(public, page.Canonical)
	if args.FAQ != "" {
		faq, err = args.FAQ.ReadFile()
		if err != nil {
			err = NewErr(ErrReadingFAQ, "file", args.FAQ, err)
			goto end
		}
		body, err = pageMarkdown(faq)
		if err != nil {
			goto end
		}
		err = writePage(args.Renderer, dt.FilepathJoin3(out, faqDir, indexFile), FAQPage, Page{
			Title:       "FAQ — " + r.Basics.Name,
			Description: "Questions recruiters and hiring managers ask " + r.Basics.Name,
			Canonical:   dt.URL(string(r.Basics.URL) + faqDir + "/"),
			Root:        "../",
			PDF:         page.PDF,
			Analytics:   args.Analytics,
			Resume:      r,
			Body:        body,
		})
		if err != nil {
			goto end
		}
		public = append(public, dt.URL(string(r.Basics.URL)+faqDir+"/"))
	}
	if r.Basics.URL != "" {
		err = writeSitemap(out, r.Basics.URL, public, time.Now())
		if err != nil {
			goto end
		}
	}
	if !args.NoPDF {
		err = writePage(args.Renderer, dt.FilepathJoin3(out, downloadDir, indexFile), DownloadPage, Page{
			Title:       page.Title + " PDF",
			Description: page.Description,
			Canonical:   dt.URL(string(r.Basics.URL) + downloadDir + "/"),
			Root:        "../",
			PDF:         page.PDF,
			Analytics:   args.Analytics,
			Resume:      r,
		})
		if err != nil {
			goto end
		}
		pdfPath = dt.FilepathJoin(out, page.PDF)
		err = PrintPDF(PDFArgs{
			Context: args.Context,
			Chrome:  args.Chrome,
			Page:    dt.FilepathJoin(out, indexFile),
			Output:  pdfPath,
		})
		if err != nil {
			goto end
		}
		pdf, err = pdfPath.ReadFile()
		if err != nil {
			err = NewErr(ErrPrintingPDF, "file", pdfPath, err)
			goto end
		}
		err = writeFile(dt.FilepathJoin(out, oldPDFFile), pdf)
		if err != nil {
			goto end
		}
	}
	args.Writer.Printf("Built %s\n", out)
end:
	return err
}

// pdfName names the PDF after the person, so a downloaded copy needs no
// renaming: "Ann Lee" gives Ann-Lee-Resume.pdf.
func pdfName(name string) dt.Filename {
	words := strings.FieldsFunc(name, func(r rune) bool {
		return !unicode.IsLetter(r) && !unicode.IsDigit(r)
	})
	return dt.Filename(strings.Join(append(words, "Resume.pdf"), "-"))
}

func writePage(renderer Renderer, fp dt.Filepath, name PageName, page Page) (err error) {
	var buf bytes.Buffer

	err = renderer.Render(&buf, name, page)
	if err != nil {
		goto end
	}
	err = writeFile(fp, buf.Bytes())
end:
	return err
}

// writeAssets copies the theme's CSS, JavaScript, font and icon.
func writeAssets(out dt.DirPath) (err error) {
	root := themeDir + "/" + assetsDir
	err = fs.WalkDir(themeFS, root, func(path string, d fs.DirEntry, err error) error {
		var data []byte

		if err != nil || d.IsDir() {
			goto end
		}
		data, err = themeFS.ReadFile(path)
		if err != nil {
			goto end
		}
		err = writeFile(dt.FilepathJoin(out, path[len(themeDir)+1:]), data)
	end:
		return err
	})
	if err != nil {
		err = NewErr(ErrWritingOutput, "dir", out, err)
	}
	return err
}

func writeFile(fp dt.Filepath, data []byte) (err error) {
	err = fp.Dir().MkdirAll(dirMode)
	if err != nil {
		goto end
	}
	err = fp.WriteFile(data, fileMode)
end:
	if err != nil {
		err = NewErr(ErrWritingOutput, "file", fp, err)
	}
	return err
}
