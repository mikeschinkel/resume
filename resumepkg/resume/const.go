// Package resume loads, validates and renders a JSON Resume document.
package resume

import (
	"github.com/mikeschinkel/go-dt"
	"github.com/mikeschinkel/go-dt/appinfo"
)

const (
	AppName    = "resume"
	AppDescr   = "Validate resume.json and build the résumé site from it"
	AppSlug    = dt.PathSegment("resume")
	ConfigSlug = dt.PathSegment("resume")
	ConfigFile = dt.RelFilepath("config.json")
	ExeName    = dt.Filename("resume")
	InfoURL    = dt.URL("https://github.com/mikeschinkel/resume")
)

// Version is set at build time with -ldflags "-X ...resume.Version=v1.2.3".
var Version = "v0.0.0-dev"

// AppInfo describes the app for help output.
func AppInfo() appinfo.AppInfo {
	return appinfo.New(appinfo.Args{
		Name:        AppName,
		Description: AppDescr,
		Version:     dt.Version(Version),
		AppSlug:     AppSlug,
		ConfigSlug:  ConfigSlug,
		ConfigFile:  ConfigFile,
		ExeName:     ExeName,
		InfoURL:     InfoURL,
	})
}
