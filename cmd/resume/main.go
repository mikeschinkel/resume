// Command resume validates resume.json and builds the résumé site from it.
package main

import (
	"os"

	"github.com/mikeschinkel/resume/resumepkg"
)

func main() {
	os.Exit(resumepkg.RunCLI(os.Args[1:]))
}
