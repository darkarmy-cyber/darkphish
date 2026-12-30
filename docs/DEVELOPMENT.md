# Development setup

## Prerequisites

- Go 1.27.0 minimum from `go.mod`, with `toolchain go1.27.5` and CI on Go 1.27.5
- A C compiler supported by Go (SQLite uses CGO)
- Node.js 24.0.0 minimum, with Node 24.19.0 in CI and the optional container
- pnpm 11.19.0 through Corepack

`install.sh` pins Go 1.27.2 and the optional container base uses Go 1.27.2. These pins
do not change the module minimum of Go 1.27.0 or the repository toolchain go1.27.5.

## Build and test

```sh
export GOTOOLCHAIN=go1.27.5
go version # confirm go1.27.5 before continuing
corepack enable
pnpm install --frozen-lockfile
pnpm run build
go test ./...
go test -race ./...
go vet ./...
go build -trimpath ./...
```

Tests on selected files or a single package are only partial checks and do not replace
the full suite above. `export GOTOOLCHAIN=go1.27.5` applies to every later Go command in
this shell, not just `go version`. Go must find that toolchain locally or download it
automatically. Automatic download requires network access and fails in offline or
restricted environments, so install Go 1.27.5 first there. Confirm the version before
continuing.

CI additionally runs staticcheck, govulncheck, CodeQL, pnpm audit, Trivy secret
scanning, SQLite/MySQL/PostgreSQL migration tests, MySQL/PostgreSQL core security-
model tests, and changelog-fragment validation. Generated assets under `static/*/dist` are
committed and CI verifies that a fresh frontend build does not change them.

Container builds are optional compatibility tooling and are not required CI or
release gates. Releases contain native binaries, checksums, an SBOM, and build
provenance.

`staticcheck.conf` temporarily excludes ST1000, ST1003, and ST1005. The inherited
package comments and public identifiers predate those style rules, while several
exported errors double as stable user-facing API messages. They will be normalized
under an explicit compatibility plan. All correctness, deprecation,
simplification, and unused-code checks remain enabled.

The default `config.json` is for loopback development. It intentionally allows
ephemeral session keys and plaintext integration-secret compatibility and logs a
warning for the latter. Never use those defaults for a network-exposed system.

## Tests and changes

Security and correctness fixes require a regression test demonstrating allowed,
blocked, and edge behavior. Preserve existing SQLite/MySQL data and add explicit,
reversible, database-specific migrations for persistent changes. PostgreSQL's
fresh-install history starts with a consolidated inherited baseline because it was
introduced in 0.3. Keep simulation-page policies separate from administrative
policies.

Rendered Import Site needs a real browser, which the unit suite never starts.
Before a release that touches `controllers/api/import_render*`, run
`scripts/render-smoke.sh` on Linux: it mounts a small tmpfs, starts a delegated
transient unit and renders two public pages with the Chromium of the host. The
"Rendered import smoke" workflow does the same in CI for pull requests that
change the renderer, every Monday and on demand. On the hosted runner Chromium
runs without its sandbox (`DARKPHISH_CHROMIUM_NO_SANDBOX=true`), as on
installations that cannot provide one.

Runtime changes require a fragment under `changes/`. Validate it with
`node scripts/changelog.mjs validate`; release preparation aggregates fragments
and advances root `VERSION` to the fragments' next-minor target before creating
the protected release pull request. `VERSION` remains the authoritative SemVer
source after preparation.

Use the legal upstream name only in attribution, dependency import paths,
historical migrations, or documented deprecated compatibility identifiers.
Run `rg -n -i 'gophish' .` before submitting a rebrand-related change and
classify every remaining match.

See `CONTRIBUTING.md` for conduct and disclosure guidance.
