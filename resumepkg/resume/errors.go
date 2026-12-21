package resume

import (
	"errors"
)

var (
	ErrReadingResume     = errors.New("reading resume")
	ErrInvalidJSON       = errors.New("invalid JSON")
	ErrInvalidResume     = errors.New("resume does not match the JSON Resume schema")
	ErrInvalidSchema     = errors.New("invalid embedded schema")
	ErrInvalidDate       = errors.New("invalid date")
	ErrInvalidPath       = errors.New("invalid path")
	ErrReadingPhoto      = errors.New("reading photo")
	ErrReadingFAQ        = errors.New("reading FAQ")
	ErrConvertingMD      = errors.New("converting Markdown")
	ErrParsingTemplates  = errors.New("parsing templates")
	ErrRenderingPage     = errors.New("rendering page")
	ErrMarshalingJSONLD  = errors.New("marshaling JSON-LD")
	ErrMarshalingSitemap = errors.New("marshaling sitemap")
	ErrWritingOutput     = errors.New("writing output")
	ErrChromeNotFound    = errors.New("no Chrome or Chromium found; pass --chrome or --no-pdf")
	ErrPrintingPDF       = errors.New("printing PDF")
)
