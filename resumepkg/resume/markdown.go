package resume

import (
	"bytes"
	"html/template"
	"regexp"
	"strings"

	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/parser"
	"github.com/yuin/goldmark/util"
)

// goldmark escapes raw HTML and drops javascript: links by default, so its
// output is safe to mark as template.HTML.
var (
	inlineMD = goldmark.New(goldmark.WithParser(parser.NewParser(
		// Paragraphs only: JSON Resume allows inline syntax, so a summary that
		// starts with "#" or "1." must stay text.
		parser.WithBlockParsers(util.Prioritized(parser.NewParagraphParser(), 1000)),
		parser.WithInlineParsers(parser.DefaultInlineParsers()...),
	)))
	pageMD = goldmark.New(goldmark.WithParserOptions(parser.WithAutoHeadingID()))
)

// reEmptyLink matches a link whose address was never filled in.
var reEmptyLink = regexp.MustCompile(`(?s)<a href="">(.*?)</a>`)

// inlineMarkdown renders the inline Markdown JSON Resume allows in prose.
func inlineMarkdown(s string) (html template.HTML, err error) {
	var buf bytes.Buffer
	var out string

	err = inlineMD.Convert([]byte(s), &buf)
	if err != nil {
		err = NewErr(ErrConvertingMD, err)
		goto end
	}
	out = strings.TrimSpace(buf.String())
	if strings.Count(out, "<p>") == 1 {
		out = strings.TrimSuffix(strings.TrimPrefix(out, "<p>"), "</p>")
	}
	html = template.HTML(out)
end:
	return html, err
}

// pageMarkdown renders a whole Markdown page. Links with no address become
// plain text.
func pageMarkdown(src []byte) (html template.HTML, err error) {
	var buf bytes.Buffer

	err = pageMD.Convert(src, &buf)
	if err != nil {
		err = NewErr(ErrConvertingMD, err)
		goto end
	}
	html = template.HTML(reEmptyLink.ReplaceAllString(buf.String(), "$1"))
end:
	return html, err
}
