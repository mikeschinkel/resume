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
    open build/index.html build/*-Resume.pdf

# Vet and test
test:
    go vet ./...
    go test ./...

# Push dev, and publish it by pushing it to main too
publish:
    git push origin dev dev:main

# Show the last publish run, the custom domain and the certificate state
pages-status:
    @gh run list --branch main --limit 1
    @gh api repos/mikeschinkel/resume/pages --jq '"domain:         \(.cname // "none")", "certificate:    \(.https_certificate.state // "not issued yet")", "HTTPS enforced: \(.https_enforced)"'

# Check every 30 seconds until GitHub has issued the HTTPS certificate
wait-cert:
    #!/usr/bin/env bash
    set -euo pipefail
    while true; do
      state="$(gh api repos/mikeschinkel/resume/pages --jq '.https_certificate.state // "not issued yet"')" || state="GitHub did not answer"
      echo "$(date +%H:%M:%S) ${state}"
      [[ "${state}" != "approved" ]] || break
      sleep 30
    done

# Build, then check every outgoing link; fails if any are dead
check-links: build
    #!/usr/bin/env bash
    set -euo pipefail
    check() {
      local code rc=0
      code="$(curl -sL -o /dev/null -m 30 --retry 1 -A 'Mozilla/5.0' -w '%{http_code}' "$1")" || rc=$?
      case "${rc}:${code}" in
      6:*|*:404|*:410) echo "DEAD           $1" ;;
      0:2??) echo "ok             $1" ;;
      # Many big sites refuse scripts or drop the connection.
      *) echo "check by hand  $1 (${code}, curl ${rc})" ;;
      esac
    }
    export -f check
    results="$(grep -ho 'href="https\{0,1\}://[^"]*"' build/index.html build/faq/index.html \
      | sed -e 's/^href="//' -e 's/"$//' -e 's/&amp;/\&/g' -e 's/&#43;/+/g' | sort -u \
      | tr '\n' '\0' | xargs -0 -P 8 -n 1 bash -c 'check "$1"' _ | sort)"
    echo "$(wc -l <<<"${results}" | tr -d ' ') links checked"
    grep -v '^ok ' <<<"${results}" || true
    ! grep -q '^DEAD ' <<<"${results}"
