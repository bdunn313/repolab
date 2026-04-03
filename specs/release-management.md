# Release Management

## Problem

There is no release process. Users must clone and `go build` manually. There are no versioned binaries, no changelog, and no `--version` flag.

## Goal

Pushing a semver tag (`v*`) to GitHub triggers an automated release that produces cross-platform binaries, a changelog, and a GitHub Release — using GoReleaser and GitHub Actions.

## Design

### Version embedding

Add a `version` variable to `cmd/root.go` set via `-ldflags` at build time:

```go
var version = "dev"
```

Register `rootCmd.Version = version` so `repolab --version` works out of the box (Cobra handles the flag automatically).

GoReleaser sets this via its default ldflags: `-s -w -X github.com/bdunn313/repolab/cmd.version={{.Version}}`.

### GoReleaser config (`.goreleaser.yml`)

```yaml
version: 2

builds:
  - env:
      - CGO_ENABLED=0
    goos:
      - linux
      - darwin
    goarch:
      - amd64
      - arm64

archives:
  - format: tar.gz
    name_template: "{{ .ProjectName }}_{{ .Version }}_{{ .Os }}_{{ .Arch }}"

changelog:
  sort: asc
  filters:
    exclude:
      - "^docs:"
      - "^test:"
      - "^chore:"

checksum:
  name_template: "checksums.txt"
```

Key choices:
- **No Windows** — repolab shells out to git and uses Unix path conventions; Windows support is out of scope today.
- **CGO_ENABLED=0** — pure Go, no C dependencies, fully static binaries.
- **Changelog filters** — exclude noise commits; keep feat/fix/refactor.
- **Checksum file** — standard practice for verifying downloads.

### GitHub Actions workflow (`.github/workflows/release.yml`)

```yaml
name: Release

on:
  push:
    tags:
      - "v*"

permissions:
  contents: write

jobs:
  release:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v4
        with:
          fetch-depth: 0

      - uses: actions/setup-go@v5
        with:
          go-version-file: go.mod

      - name: Run tests
        run: go test ./internal/...

      - uses: goreleaser/goreleaser-action@v6
        with:
          version: "~> v2"
          args: release --clean
        env:
          GITHUB_TOKEN: ${{ secrets.GITHUB_TOKEN }}
```

Key choices:
- **fetch-depth: 0** — GoReleaser needs full history for changelog generation.
- **Tests run before release** — tagged commits still get a test gate; release fails if tests fail.
- **`GITHUB_TOKEN`** — the default token has `contents: write` via the permissions block; no PAT needed.
- **GoReleaser v2** — current stable major version.

### CI test workflow (`.github/workflows/ci.yml`)

Add a basic CI workflow that runs on PRs and pushes to `main`, so test failures are caught before tagging:

```yaml
name: CI

on:
  push:
    branches: [main]
  pull_request:
    branches: [main]

jobs:
  test:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v4

      - uses: actions/setup-go@v5
        with:
          go-version-file: go.mod

      - run: go test ./internal/...
```

### Release process

1. Ensure `main` is green.
2. Tag: `git tag v0.1.0 && git push origin v0.1.0`
3. GitHub Actions runs tests, then GoReleaser builds binaries and creates a GitHub Release with changelog and artifacts.

No manual steps beyond tagging.

## Changes

| File | What |
|---|---|
| `.goreleaser.yml` | GoReleaser v2 config (builds, archives, changelog, checksum) |
| `.github/workflows/release.yml` | Tag-triggered release workflow |
| `.github/workflows/ci.yml` | PR/push test workflow |
| `cmd/root.go` | Add `version` var, set `rootCmd.Version` |

## Out of scope

- **Homebrew tap** — can be added to `.goreleaser.yml` later once there's a tap repo.
- **Docker images** — repolab is a local CLI tool, not a service.
- **Windows builds** — repolab uses Unix shell conventions; no demand yet.
- **Signing** — checksums are sufficient for now; GPG/cosign can be layered on later.
