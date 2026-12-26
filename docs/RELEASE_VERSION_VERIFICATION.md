# Release Version Verification

This note documents how release binaries get their version string and how to verify that a published release is showing the expected semantic version instead of a development-style value.

## Source Of Truth

- `webapp/backend/pkg/version/version.go` stores the shared `VERSION` constant used by the web binary, collector banners, and API `server_version`.
- `.releaserc.json` updates that constant during the semantic-release prepare step.
- `.github/workflows/release.yaml` builds binaries from `ref: v${{ needs.release.outputs.new_release_version }}`, which means the release job compiles the tagged release commit after the version constant has been updated.
- That same workflow is manual-only via `workflow_dispatch` and generates raw release notes from `master` PR merge commits in the tagged range. Promotion PRs must provide `## Product changes` followed by `## Summary`; use `None.` for an operational-only promotion. When every PR in the range is `None.`, the notes list the range's commits under "No user-facing changes" rather than only linking to the commit history.
- `Makefile` passes only `main.goos` and `main.goarch` through `-ldflags`. It does not overwrite `version.VERSION`.

## Verified Paths

Issue `#496` was investigated against the current release flow on May 10, 2026.

- Downloaded `v1.53.0` and `v1.53.1` release assets for:
  - `scrutiny-web-darwin-arm64`
  - `scrutiny-collector-metrics-darwin-arm64`
  - `scrutiny-collector-zfs-darwin-arm64`
  - `scrutiny-collector-btrfs-darwin-arm64`
  - `scrutiny-collector-performance-darwin-arm64`
- Ran each binary with no arguments and confirmed the startup banner showed the expected semantic version, for example `darwin.arm64-1.53.1`. This check assumes `SCRUTINY_NO_LOGO` is unset, because banner suppression is opt-in.
- Built the same five binaries locally from the `v1.53.1` tag using:

```bash
GOOS=darwin GOARCH=arm64 go build -buildvcs=false \
  -ldflags '-X main.goos=darwin -X main.goarch=arm64' \
  -o <output> <package>
```

- Confirmed the local tagged builds produced the same semantic-version banner output as the published assets.

## How To Re-Check A Release

1. Download the target asset with `gh release download <tag> -p '<asset-name>' -D <dir>`.
2. Mark it executable with `chmod +x`.
3. Run the binary with no arguments and inspect the banner line.
4. Confirm the suffix matches `<goos>.<goarch>-<semver>`.
5. If needed, build from the release tag locally with `STATIC=true` and the same `-buildvcs=false`, `-trimpath` and `main.goos` / `main.goarch` ldflags used by the Makefile.

## Reproducing A Build

Releases after 2.0.0 build the Go binaries with `-trimpath`, so the build directory no longer changes the result. To compare a binary with `SHA256SUMS.txt`, check out the release tag, use the Go version named in `go.mod`, and run the same command as the release workflow:

```bash
STATIC=true GOOS=<goos> GOARCH=<goarch> make binary-clean binary-all
```

Set `GOARM` too for 32-bit ARM. `STATIC=true` turns cgo off and changes the build tags. Without it the binary works but does not match the published one. Plain `go build` does not match either, because `make` builds from vendored dependencies.

The Docker base images are pinned by digest in `docker/Dockerfile*`, and Dependabot proposes updates. The images themselves are not reproducible: they install the current Debian packages and the current `apprise` release at build time.

## Notes

- Development builds may still show `dev-<version>` when `goos` and `goarch` are not injected.
- If `SCRUTINY_NO_LOGO=true` is set, the banner check above will be suppressed by design. Unset it before using the no-arguments startup path for release verification.
- A local `scrutiny start` check may fail before `/api/settings` is reachable if the environment does not provide the required SQLite path or InfluxDB dependency. That startup failure is separate from release-version injection.
