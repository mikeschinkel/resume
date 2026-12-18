# Workflows for the résumé site. Run `just` to list recipes.

set shell := ["bash", "-euo", "pipefail", "-c"]

# List recipes
default:
    @{{just_executable()}} --list --unsorted

# Check resume.json against the JSON Resume schema
validate:
    go run ./cmd/resume validate

# Build the site into build/
build:
    go run ./cmd/resume build --faq FAQ.md --photo photo.jpg

# Build, then open the page and the PDF (macOS)
preview: build
    open build/index.html build/resume.pdf

# Vet and test
test:
    go vet ./...
    go test ./...
