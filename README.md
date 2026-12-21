# Mike Schinkel's résumé

The source of [hire.mikeschinkel.com](https://hire.mikeschinkel.com/): a
[JSON Resume](https://jsonresume.org/) document and the small Go app that turns
it into a web page and a PDF.

| File | What |
|---|---|
| [`resume.json`](resume.json) | The résumé, in JSON Resume schema 1.11.0 |
| [`FAQ.md`](FAQ.md) | Answers for recruiters and hiring managers, published at `/faq/` |
| `photo.jpg` | The photo beside the name, on the web page only |
| `cmd/resume`, `resumepkg/` | The Go app |
| `resumepkg/resume/theme/` | Templates, CSS and JavaScript, embedded in the app |
| `resumepkg/resume/schema/` | The pinned schema that `resume.json` is checked against |

## Build

Needs [Go](https://go.dev/) 1.27 or later, and Chrome or Chromium for the PDF.
[just](https://github.com/casey/just) is optional.

```bash
just preview
```

Without just:

```bash
go run ./cmd/resume build --faq FAQ.md --photo photo.jpg
```

That validates `resume.json`, then writes the site to `build/`: `index.html`,
`faq/index.html`, `download/index.html`, `resume.json`, `photo.jpg` and `Mike-Schinkel-Resume.pdf`,
with a copy at its old name, `resume.pdf`. It also writes `sitemap.xml` and
`robots.txt` for search engines. Add `--no-pdf` to skip the PDF and
the need for Chrome.

The PDF links go to `/download/`, which leads straight on to the PDF, so that
Cloudflare Web Analytics can count them as page views.

## Edit

- The PDF shows the first four highlights of each job and the first four
  projects; the web page shows them all. Put the strongest first.
- To keep a whole job off the PDF, give it `"custom": {"resume": {"pdf": false}}`.
- The description that search engines show is `custom.resume.description` at the
  end of `resume.json`.
- Jobs that ended before 2010 go under "Earlier career".
- Leave out `endDate` for something current.
- Change `meta.lastModified` when the content changes. The PDF shows it at the
  bottom of each page.
- Summaries and highlights may use inline Markdown.

## Publish

Pushing `main` runs `.github/workflows/deploy.yml`, which tests, builds and
deploys to GitHub Pages. Pushing `dev` only tests and builds.

## Thanks

- [Eric Riese](https://github.com/er2) for
  [inspiring me](https://www.codementor.io/@ericriese/how-i-maintain-my-resume-and-why-2ac7ensiqk)
  to keep my résumé on GitHub, [too](https://github.com/er2/resume).
- Everyone who has contributed to [JSON Resume](https://jsonresume.org/).
- [Source Code Pro](https://github.com/adobe-fonts/source-code-pro), used under
  the [SIL Open Font License](resumepkg/resume/theme/assets/fonts/OFL.txt).
