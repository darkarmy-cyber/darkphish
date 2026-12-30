# Changelog

## 0.34.0 - 2026-12-30

### Changed

- Add test-only coverage for local secret recovery across provider reinitialization and signed audit restoration checks, using synthetic data and making no runtime changes.
- Update webpack, the build tool of the console scripts, from 5.113.0 to 5.114.2.
- Update `golang.org/x/crypto` from v0.60.0 to v0.62.0, `golang.org/x/net` from v0.64.0 to v0.65.0, and the indirect module `golang.org/x/text` from v0.44.0 to v0.45.0.
- Update the SQLite driver `github.com/mattn/go-sqlite3` from v1.14.53 to v1.14.55.


## 0.33.0 - 2026-12-18

### Security

- Update Gulp's optional build dependency `semver` to 6.3.2 to address GHSA-rfgr-cjwv-66j6.
- Use `terser` 5.51.4 throughout the build to respect source map privacy settings (GHSA-6jpm-p5cq-9q44).

## 0.32.0 - 2026-12-12

### Changed

- Update the Go module `golang.org/x/sys` from 0.50.0 to 0.51.0 (Dependabot). The module is linked into the binary; no change of behaviour is expected.
- Update the development dependency `webpack-cli` from 7.2.3 to 7.3.3 (Dependabot), the command line that builds the console's bundles. No source file of the console is changed.

### Fixed

- Ship `https://www.fsociety.sk/wp-json/darkphish-license/v1`, the canonical address of the licence server, as the default `license.service_url` in `config.json`, `docker/config.json` and the configuration `install.sh` writes, and say in the documents why the host has to be the canonical one. A Professional or Enterprise edition installed over this one keeps `config.json`: it receives its updates through links the licence service builds on that address, and its client refuses a link on another host.

## 0.31.0 - 2026-12-10

### Changed

- Update the MySQL driver to v1.11.0. The driver supports MySQL 8.0 and MariaDB 10.11 as its oldest server versions.
- Update the database migration tool goose to v3.30.2, which no longer depends on `github.com/sethvargo/go-retry`.
- Update webpack, the build tool of the console scripts, to 5.113.0.

### Security

- Update the Go toolchain from 1.27.4 to 1.27.5 and `golang.org/x/net` from 0.63.0 to 0.64.0 (which brings `golang.org/x/crypto` 0.60.0) to remediate six advisories of the Go standard library — GO-2026-7037, GO-2026-7038, GO-2026-7039, GO-2026-7049, GO-2026-7051 and GO-2026-7052 (excessive CPU or memory use while parsing headers, forms and JSON, and an HTTPS proxy connection-pooling issue in the HTTP client); two of them affect `golang.org/x/net` as well.

## 0.30.0 - 2026-12-04

### Changed

- The licensing client declares the `artifact_sig_url` and `paid_sig_url` response fields, which the licensing service will attach to the paid-artifact offer for Professional and Enterprise licenses. The Community edition does not act on them. Clients reject responses with a field they do not know, so every edition has to declare a new field before the service sends it; a Community installation that holds such a lease would otherwise stop activating and refreshing. No behavior changes until the service starts sending the fields.
- The licensing client names its process architecture in the `X-DarkPhish-Architecture` request header of every activation and refresh. The licensing service offers the signed paid release bundle only to a client that names its architecture, and a service that does not know the header answers as before, so this may ship in either order. The Community edition does not act on the offer.

## 0.29.0 - 2026-11-23

### Changed

- Releases are checked with a real Chromium. A new smoke test renders two public pages through the renderer on pull requests that change it, every Monday and on demand (`scripts/render-smoke.sh` does the same on a Linux host). The unit suite never starts a browser, which is how a renderer limit that aborted Chromium 158 reached the 0.28.0 to 0.28.2 releases unnoticed. The application itself is unchanged.

## 0.28.3 - 2026-11-22

### Fixed

- Rendered Import Site works again with Chromium 158 and later (stable since 17 November 2026). The renderer was allowed 128 processes and threads; current Chromium holds 140 threads before it receives the first command, so it aborted at once and every rendered import silently fell back to the static HTML response. The limit is now 512, more than twice the 221 threads measured while rendering YouTube, the Google sign-in page, BBC and GitHub. The 512 MiB memory cap per render is unchanged.

### Security

- Rendered Import Site no longer hands the DarkPhish service environment to Chromium. The renderer received every variable of the service, including secrets configured through the environment (`DARKPHISH_SECRET_*`, `DARKPHISH_VAULT_TOKEN`, `DARKPHISH_POSTGRES_PASSWORD`, `DARKPHISH_AUDIT_SIGNING_KEY*`), on installations that run Chromium without a sandbox. It now receives only `PATH`, the locale and time zone variables, the temp location, `LD_LIBRARY_PATH` and `CHROME_DEVEL_SANDBOX`; its home directories stay inside the render profile as before.

## 0.28.2 - 2026-11-22

### Fixed

- The Community edition again activates and refreshes licenses issued for Professional and Enterprise editions. Since the licensing service began advertising the latest paid version, its responses for those licenses carried a `latest_paid_version` field that the Community client rejected, so the lease was never renewed and would have expired on its signed date. The same release repairs it without operator action.
- The licensing client now states which step failed when a lease refresh is rejected (service HTTP status, response validation or lease verification). It previously logged only that the refresh had failed.

## 0.28.1 - 2026-11-22

### Fixed

- Rendered Import Site no longer lets Chromium write cache directories into the service account's home directory. On native installations that home is the installation directory, so the first rendered import added `.cache`, `.config` and `.local` there and one-click updates refused to run with `unmanaged runtime files`. Chromium now keeps everything outside its profile inside the bounded, temporary profile directory.
- Removed the unused Entra ID group preview source left in the free edition after the paid directory code was removed. It had no callers; the free edition ships no directory-sync implementation.

## 0.28.0 - 2026-11-21

### Changed

- Update the HTML parsing dependency to goquery v1.14.0 and cascadia v1.3.5.
- Update the Go network dependency to v0.63.0 for upstream HTTP/2 fixes.

### Security

- Update the MySQL driver to v1.10.2 to address malformed handshake handling, connection reuse after failed local file uploads, and unsafe charset interpolation.
- Update the PostgreSQL driver to pgx v5.13.0 to handle malformed result rows safely and avoid unsafe query retries after connection failures.

## 0.27.3 - 2026-11-21

### Security

- Patch the transitive frontend build dependency fast-uri to 3.1.9, addressing URI scheme spoofing, host canonicalization confusion, and relative-reference parsing advisories.

## 0.27.2 - 2026-11-19

### Security

- Refresh Go cryptography and system dependencies, including upstream SSH handling fixes.
- Update SQLite and goose migration dependencies, along with their compatible PostgreSQL and transitive modules.
- Restore the v0.27.2 release publication path by requiring a new generated release pull request with complete pre-merge security and maintainer review attestations; the original unreviewed release merge remains unpublished.
- Restore the v0.27.2 trusted publication path after generated release PR #248 was merged without its required pre-merge independent security review and exact-head maintainer approval; require a fresh protected generated release PR with authentic review and provenance evidence.
- Reopen the protected v0.27.2 publication path after generated release PR #250 merged without its required pre-merge maintainer attestation; require a fresh generated release PR with authentic exact-head review before native publication.
- Restore the protected v0.27.2 publication path after generated release PR #252 merged before its required maintainer approval; a fresh bot-authored release PR must receive genuine exact-head approval before the native release workflow may publish.
- Restore the protected v0.27.2 publication path after generated release PR #254 merged with only a COMMENTED review; a fresh bot-authored release PR must receive genuine exact-head maintainer APPROVED review before the native release workflow may publish.
- Recognize the Codex connector's authenticated review receipt wrapper while preserving exact-head, reviewer identity, completion chronology, and clean-result checks for protected release merges.


## 0.27.1 - 2026-11-16

### Fixed

- Restored Import Site fidelity for modern pages such as the Google sign-in flow: sanitized imports now keep stylesheet blocks (with @import stripped and every url() resolved through the HTTPS-only policy), a curated passive SVG subset so logos survive, srcset image candidates, framework class names, and CSS custom properties such as var()/calc() in inline styles. Forms remain forced back to the landing-page endpoint, scripts, event handlers and active SVG content stay removed, and inline remote url() references stay blocked.
- Rendered (Chromium snapshot) imports work with Chromium 111+: the DevTools websocket handshake now announces a fixed loopback origin and the launcher passes --remote-allow-origins for exactly that origin, the render settle window was extended so heavy pages reach the load event, and the renderer now logs which stage failed (port, dial, setup, navigate, settle, capture) plus the Chromium stderr tail and observed response status to the application log, instead of a single opaque warning.

## 0.27.0 - 2026-11-16

### Changed

- The free edition now numbers releases on its own 0.x line; the 1.0.0 version line belongs to the Professional/Enterprise editions and is not used for free releases.
- Simplified the update experience: the version selector dropdown has been removed. Settings → Update now shows the current version, the latest available version, and a single "Update to [version]" button that always targets the latest stable release.
- Release notes and publication date are displayed directly on the update page for the latest release.
- Update documentation links now point to docs.darkphish.eu.
- Update `golang.org/x/sys` from 0.48.0 to 0.49.0.

### Added

- Paginated campaign results API: `GET /api/campaigns/{id}/results?limit=50&cursor=<token>` returns one page of results (default 50, max 200) with an opaque next cursor, alongside the unchanged legacy full-detail response.
- Database connection pool defaults increased to 8 connections for better concurrent admin performance.
- Add an optional rendered-snapshot path for Import Site so modern JavaScript-rendered pages can be captured before sanitization, with a static HTML fallback when Chromium is unavailable.
- Preserve rendered page styles and source-relative assets while continuing to strip executable scripts and force imported forms back to Darkphish.
- Bound each Chromium process tree to 512 MiB with Linux cgroup v2 and require a bounded tmpfs profile root; Windows and other deployments without an enforceable profile-storage boundary fail closed to the static HTML importer.

### Fixed

- MFA (multi-factor authentication) is now optional by default. Administrators can enable it under Settings → MFA, but it is no longer forced during first login. A recommendation banner is shown when MFA is not configured.
- Retention settings page no longer shows "unavailable for this session" when MFA is not configured.
- Browser sessions without MFA factors are now considered valid for API access.
- Pause scheduled Dependabot merge reconciliation cleanly while a release normalization hold is active, avoiding repeated false failure notifications without weakening merge protections.
- Hold ambiguous held-release recovery attempts at the reviewed merged release source so scheduled reconciliation exits cleanly without publishing or sending repeated failure notifications.
- Update the Go toolchain to 1.27.2 and `golang.org/x/net` to 0.60.0 to remediate newly disclosed standard-library and HTTP/2 vulnerabilities, and pin Staticcheck to the upstream unified-v5 export-data compatibility fix.
- Preserve `http.ResponseController` capabilities through API audit middleware so Import Site can enforce its connection read deadline before decoding request bodies.

### Security

- Update `golang.org/x/net` from 0.60.0 to 0.62.0 and the Go toolchain from 1.27.2 to 1.27.4 to remediate GO-2026-6860 (quadratic text-node coalescing in x/net/html), the related x/net/html rendering finding, and GO-2026-6859 (HTTP/1 server crash via MaxBytesReader header race in net/http).
- Stop reflecting request-owned CORS origin values by emitting only canonical, validated origins from server configuration.

## 0.26.0 - 2026-10-04

### Changed

- Replace the static dark/light icon with an accessible animated day/night switch while preserving the existing saved-theme preference and accessibility behavior.
- Update the frontend build toolchain to webpack 5.111.1 and keep SBOM compatibility checks aligned with the resolved transitive dependency graph.

### Fixed

- Restore the audited v0.25.2 release recovery path after its generated release PR merged without the required exact-head maintainer attestation.

## 0.25.2 - 2026-10-03

### Fixed

- Allow the audited v0.25.1-to-v0.25.2 repair bridge to be recognized by scheduled release preparation without weakening normal patch publication checks.

### Security

- Document and narrowly suppress GHSA-vfj7-8cjw-p6xm for the development-only Gulp dependency chain because the braces package has no patched release; keep the exception scoped to that advisory until upstream publishes a fix.

## 0.25.1 - 2026-10-02

### Changed

- Attribute future generated release commits to the GitHub account `oliverkko` instead of `github-actions[bot]` so new contributor attribution stays on the maintainer account.

## 0.25.0 - 2026-10-02

### Fixed

- Recover and publish the audited tagless v0.24.0 release with exact post-merge attestation and immutable Native release provenance.
- Align recovery publication with GitHub's draft-release lifecycle by requiring the tag to remain absent during staging and verifying it only after publication.
- Align recovery invariant tests with the verified draft-reuse and post-publication tag lifecycle.
- Publish the verified update path after the v0.23.x/v0.24.0 release-gate recovery work, preserving the removed training functionality and compatibility update handling.
- Restore visual fidelity for imported landing pages by preserving safe HTTPS stylesheets and raster images while keeping scripts, event handlers, unsafe URLs and remote form actions blocked.
- When an imported page contains a form, automatically enable submitted-data capture controls and preselect password capture only when the imported form contains a password field.


## 0.24.0 - 2026-10-02

### Fixed

- Resume protected publication by bridging the unrecoverable tagless v0.23.1 line to v0.24.0 from current protected main.
- Recover the audited tagless v0.23.1 release after its protected publication gate failed before artifact creation.
- Repair the protected release gate for the audited v0.23.1 post-merge maintainer attestation without weakening normal pre-merge approval requirements.
- Create a missing immutable recovery tag through the GitHub release endpoint at the exact verified source after direct ref creation is denied.

## 0.23.1 - 2026-10-02

### Fixed

- Restore one-click updates from v0.22.3 with zero-byte, packaging-only placeholders for the retired training assets while preserving custom-file protection.

## 0.23.0 - 2026-10-02

### Changed

- Remove the retired static training landing-page mode, its flags, notices, response restrictions and image helper.
- Keep forms and ordinary controls when Import Site sanitizes downloaded HTML, while forcing submissions to the DarkPhish landing-page endpoint.
- Remove the static training landing-page mode while retaining sanitized site imports with functional forms and automatic legacy-markup cleanup.

### Security

- Continue removing scripts, embedded active content, event handlers, unsafe URLs and remote form actions from imported sites.
- Keep imported template delimiters literal, reserve recipient routing identifiers to the URL query, and remove all successful-control names when submitted-data capture is disabled.

### Migration

- Automatically remove legacy landing-page mode markers and notices at startup while preserving page content.

### Fixed

- Fix Google Chrome execution timeout in browser regression tests.
- Clarify safe landing-page import fields and use an HTTPS redirect example.

## 0.22.3 - 2026-10-01

### Security

- Limit administrative API requests to 100 per minute per browser user or personal token, with separate admission budgets for unverified credentials, anonymous failures and browser preflight abuse; defer API body decoding until admission, return capacity and retry information, and prevent concurrent first requests from creating independent authentication rate-limit buckets.
- Limit personal token creation to five requests per minute per user and 100 active tokens, and update admission recognition incrementally so creating tokens cannot force repeated full database scans or obtain unlimited fresh creation capacity.

## 0.22.2 - 2026-09-30

### Changed

- Remove the Email Templates “Load external images” control and automatically preview eligible public HTTPS raster images in the editor while preserving original URLs and existing private-network, size and format restrictions.
- Remove the manual “Load verified images” step from landing-page import and automatically localize eligible public HTTPS raster images after a static training import, while retaining private-network, active-content, size and format protections.
- Remove the redundant DarkPhish version row from Settings > Account; version and update information remains available through the dedicated update and CLI surfaces.

### Fixed

- Bind retained SMTP passwords to the saved server, username and TLS settings for test sends and profile updates; changed connections require an explicitly entered password.
- Complete automatic image batches, preview newly entered template images, and prevent saving imported training pages before image localization finishes.
- Treat GitHub CRLF-normalized release notes as the same canonical source-derived body during trusted release recovery and post-publication verification.
- Unify patch-release titles across native publication, recovery and post-publication verification, and safely normalize the duplicate v0.22.1 staging drafts before rebuilding one canonical release.
- Allow test emails from an edited saved sending profile to reuse its encrypted stored SMTP password server-side while keeping the password write-only and absent from browser/API responses.
- Reduce update catalogue checks to the release listing request by reading the canonical immutable source marker from trusted release notes, avoiding one GitHub API tag lookup per historical release and preventing avoidable HTTP 403 rate-limit failures.
- Restore the exact v0.22.1 draft tag together with its canonical title before trusted release recovery.
- Normalize GitHub release-body line endings before the one-time v0.22.1 draft metadata repair.
- Repair the withdrawn v0.22.1 draft title under exact release-source, body, actor and asset invariants so the existing trusted recovery path can republish it.

## 0.22.1 - 2026-09-29

### Fixed

- Verify the exact successful release attempt and automation-triggered main checks when recovering a published release after a workflow retry.
- Restore the compact, readable update version summary and align the sidebar credit and theme switch in the classic administration layout.

## 0.22.0 - 2026-09-29

### Added

- Add route-addressable email-template and landing-page editors with unsaved-change navigation protection while preserving the classic editor UI and existing APIs.
- Replace manual email-image preview loading with automatic, bounded import of inline and public external email images, and refresh the Import Email workflow.
- Add a four-step campaign setup and final review flow while preserving existing launch confirmation, licensing gates and campaign API behavior.
- Keep wizard navigation and launch buttons visually hidden outside their applicable steps, with browser regression coverage for review and licensing behavior.
- Verify dark-theme contrast with actual browser styles, including action states, status labels, striped tables, Select2 and CKEditor; preserve reduced motion and storage-failure fallback.
- Add an opt-in, persisted dark administration theme with accessible focus states, reduced-motion support, CKEditor readability and production image packaging.

### Changed

- Restructure the dashboard into operational overview, engagement trend and aggregate outcome sections with text-only KPI summaries derived from existing campaign metrics.
- Refresh the public README with the compact official DarkPhish fish logo, release and documentation links, and security-reporting guidance.

### Fixed

- Enforce pre-release CI and CodeQL chronology for audited recovery failures and detect private draft releases across the complete authenticated release inventory.
- Recover the exact reviewed v0.21.1 generated release merge through an immutable one-time provenance exception without weakening pre-merge attestation requirements for future releases.
- Include the v0.22 dashboard KPI controller in production Docker images so operational metrics render outside source checkouts.
- Refresh KPI values when summary statistics change and reset them for empty results, with browser coverage across mobile, tablet and desktop layouts.
- Add an explicit analytics refresh that fetches a new authorized summary and updates KPI cards, charts and the campaign table together.

## 0.21.1 - 2026-09-29

### Fixed

- Recover a withdrawn release draft only when its GitHub lifecycle timestamps are canonical, ordered, and not future-dated.

## 0.21.0 - 2026-09-28

### Fixed

- Recover the exact generated v0.20.2 release merge through a one-time audited provenance exception without weakening review requirements for any future release.
- Fix release source verification for GitHub releases and add a server-validated target version selector for verified updates.
- Fail closed when immutable release-tag lookup fails and verify an explicitly selected update by fetching only that release instead of rebuilding the full release catalogue.

## 0.20.2 - 2026-09-27

### Fixed

- Recover the exact generated v0.20.1 release merge through a one-time audited provenance exception without weakening review requirements for any future release.
- Correct the one-time v0.20.1 recovery provenance manifest to include the immutable Native release run's final job-completion step.

## 0.20.1 - 2026-09-27

### Fixed

- Restore release recovery for immutable tags whose historical source changed workflow files relative to current main.
- Verify redacted Actions ruleset data against a maintainer-reviewed configuration snapshot and fail closed after any policy update.
- Allow release recovery to verify immutable tag rulesets independently of GitHub's token-contextual bypass hint while still requiring active update and deletion protection with no configured bypass actors.

### Security

- Harden tenant isolation, browser-session revocation, proxy address trust, sensitive PAT issuance, stored-value rendering, recipient ownership, and TLS private-key permissions.

## 0.20.0 - 2026-09-19

### Security

- Make new site imports inert, visibly labelled training pages: remove active forms, scripts and field values; persist the restricted mode through edits and render literal text under a sandboxed policy. Existing legacy pages are not automatically converted.
- Embed explicitly requested, verified raster images in static training pages without relaxing destination or administrative browser protections. Dynamic stylesheets, executable content and unsupported image formats remain unavailable.
- Remove the redundant Workspace heading, give import actions a distinct high-contrast teal style, and clarify SMTP authentication failures without changing sending behavior.

## 0.19.0 - 2026-09-19

### Fixed

- Restore the approved classic administrative appearance: dark header, proportional grey sidebar, white canvas and large headings, while retaining the current login, licensing protections, update progress and navigation links.

## 0.18.0 - 2026-09-19

### Fixed

- Align sign-in with the DarkPhish website, remove the login footer and keep typed/autofilled credentials readable on white fields. Version authentication and administrative styles to avoid stale release styling.
- Add the Dark Army developer credit and open documentation links in a separate tab.
- Keep update feedback in a progress dialog through verification and restart, with verified success, failure diagnostics and an explicit unconfirmed state when the server cannot be reached.

## 0.17.0 - 2026-09-19

### Fixed

- Block campaign creation and every test-email entry point without a valid activated license, with clear activation guidance and disabled sending controls.
- Recheck licensing before SMTP connections and each message, retaining unsent campaign recipients for retry after license restoration.

## 0.16.0 - 2026-09-18

### Changed

- Introduce the warm-graphite administrative design system, responsive workspace navigation and labelled sign-in/password-reset forms with the original transparent DarkPhish mark. Apply consistent typography, controls, tables, alerts and settings styling across the platform without changing authorization or sending policies.
- Expand email and landing-page editors into spacious workspaces while preserving existing import, save and external-image privacy controls.

### Fixed

- Keep account actions and notifications visible in narrow administrative windows, with a transparent background behind the existing DarkPhish fish mark.
- Provide explicit, bounded external-image previews in the email template editor without relaxing administrative CSP or changing saved image URLs. Reject internal destinations, unsafe redirects, non-raster content and oversized images.
- Return a clear validation error for malformed imported email instead of continuing with an invalid parser result.

## 0.15.0 - 2026-09-18

### Fixed

- Explain disabled one-click updates separately from release notifications, with verifier prerequisites and service-restart guidance. Recheck server state after failed update confirmation before allowing a retry, without repeating the apply request or weakening verification.
- Use the official DarkPhish spelling consistently in application pages, notifications, command-line messages and maintained documentation while preserving technical identifiers and historical release records.
- Include the official bundled public license keyring in the native updater's validated runtime, verified backup, installation and rollback. Existing affected updaters require a verified manual upgrade to receive this fix; do not delete the keyring or bypass eligibility checks.
- Require the bundled keyring before stopping the application, verify complete backup manifest coverage before install or rollback, and reject recovery database paths overlapping any managed runtime entry.

## 0.14.0 - 2026-09-17

### Fixed

- Harden native and recovery release uploads with a bounded three-minute deadline and exact asset read-back after ambiguous transport or server errors, without replaying uploads or replacing existing artifacts.

## 0.13.0 - 2026-09-17

### Fixed

- Preserve waiting protected release and merge operations in a shared bounded queue, with strict workflow-policy validation and unchanged publication safeguards.
- Retire automatic historical release repairs in favor of explicitly confirmed main-only maintenance; exclude retained drafts from public metadata reconciliation without deleting or publishing them.
- Keep authenticated, non-required GitBook previews informational without bypassing required checks, code/security reviews, or protected exact-head merges.
- Reserve distinct loopback ports for native multi-process audit tests and preserve bounded, redacted startup diagnostics; retain concurrent MySQL/PostgreSQL writers and fail on any child startup failure.
- Use the existing DarkPhish fish-and-hook artwork for sign-in, password reset, navigation and favicons, with responsive authentication layouts and accessible input labels.
- Point User Guide and API Documentation to https://docs.darkphish.sk/.
- Stop stale release-provenance checks without withdrawing published artifacts; revalidate protected-main execution before every publication-guard withdrawal target and retry.
- Compare review-summary metadata at its reported timestamp precision without rounding finding chronology or pre-merge review boundaries.
- Revalidate immutable recovery execution before every tagless-release withdrawal and retry, stopping stale operations without changing release visibility.
- Preserve nanosecond review chronology and compare summary metadata at its actual reported decimal precision.


## 0.12.0 - 2026-09-17

### Fixed

- Preserve the trusted release PR creation date in both validation and actual changelog generation, preventing date-only head changes across UTC midnight without relaxing review or publication checks.

## 0.11.0 - 2026-09-17

### Added

- Add the Community licensing protocol, signed lease verification, activation persistence, entitlement checks, and administrative license API foundation.
- Add an installable WordPress Community licensing service with verified registration, Ed25519 leases, transactional activation binding, administrative lifecycle controls, and integration tests.
- Allow an HTTPS administrator to initialize a private signing file outside the web root without SSH, with permission/CSRF checks and exclusive creation that never replaces an existing key.
- Support static HTML registration on an explicitly trusted HTTPS origin, with scoped credential-free CORS, hostname-bound Turnstile validation, public configuration and real HTTP/browser-flow tests.
- Add the Darkphish Licenses dashboard below Zeus, edition-filtered management, editable plan defaults, manual Professional/Enterprise issuance, signed edition claims and additive upgrade tests.

### Security

- Enforce Community licensing at server startup, serialize entitlement checks across database writers, reject caller-supplied creation IDs, and recheck license validity before queued campaign delivery.
- Reject licensing redirects and incomplete activation responses, preserve existing recipient identities in degraded mode, and add administrator activation controls with periodic signed-lease refresh.
- Distribute the maintainer-provided fsociety.sk public verification key and API configuration with native archives, the source installer and Docker, retaining license state on persistent storage.
- Accept authenticated Professional and Enterprise edition claims with the same installation, expiry and signed entitlement enforcement; reject unknown editions.
- Harden the WordPress licensing service: invalidate sibling recovery links atomically, remove incomplete newly created signing files, reject signing keys beneath either public root, strip shortcode verification fragments before DOM readiness, require signing/storage readiness before public registration, and use an additive indexed canonical-email lookup that preserves legacy duplicate records.
- Create Windows licensing state with a protected owner-only DACL before writing credentials, including every atomic replacement, so shared-directory permissions cannot expose refresh tokens. Unix file-mode protections remain unchanged.

### Migration

- Add the license coordination table without rewriting existing customer data; configure the approved licensing API, public verification keyring and persistent license state path before activating Community installations.

## 0.10.0 - 2026-09-15

### Added

- Add a hardened `./install.sh` for fresh systemd-based Linux deployments that verifies the host and pinned Go toolchain, builds only the exact tracked source snapshot, creates a dedicated service account, generates production security material, installs the native runtime, validates application readiness, and rolls back installer-created artifacts on failure.

### Fixed

- Harden the native Linux installer against inherited command-bearing environments, require systemd 245+ with a reachable manager, reject unusable `noexec` build locations before persistent mutation, and require stable readiness from both the administrative and simulation listeners before reporting success.
- Report merged releases without a tag or staging draft as blocked recovery, identify missing maintainer attestations directly, and require verified current-version publication before preparing any subsequent version.

### Security

- Require the existing exact-head maintainer release attestation before a generated release can merge, and revalidate it immediately before the protected merge. Missing, stale, forged, revoked or unresolved approval now stops the merge instead of stranding publication afterward.

## 0.9.0 - 2026-09-15

### Fixed

- Discover unpublished release drafts through authenticated, paginated release listings and immutable IDs; reject ambiguous or changed metadata and generate canonical notes before staging without replacing existing artifacts.

## 0.8.0 - 2026-09-15

### Added

- Centralize administrative navigation in Settings with permission-gated tabs and stable release notifications.
- Add reauthenticated native Linux/SQLite updates with release evidence verification, offline backups, supervised restart and application/database rollback. Other platforms and database engines report why one-click apply is unavailable.
- Require independently verified Sigstore workflow attestations before executing update payloads, using an administrator-installed GitHub CLI and embedded trust roots without GitHub credentials.

### Changed

- Configure GitBook Site Git Sync for the maintained documentation, contributor-agreement, and changelog-fragment directories.
- Updated github.com/mattn/go-sqlite3 from 1.14.32 to 1.14.52.
- Updated github.com/pressly/goose/v3 from 3.27.3 to 3.28.0 together with its synchronized migration-engine dependencies.
- Updated github.com/gorilla/context from 1.1.1 to 1.1.2.
- Updated golang.org/x/crypto to 0.57.0 together with its synchronized x/sys, x/sync, and x/text dependency set.

### Fixed

- Verify the single audited pre-attestation v0.7.0 release merge using its immutable PR/head/base/merge identity and both authentic exact-head code and security reviews completed before merge, instead of inferring provenance from merge-script substrings or accepting missing reviews. Keep modern maintainer attestation enforcement unchanged.
- Repair a trusted GitHub rollback draft that was automatically detached from its canonical release tag by metadata-only editing, while preserving the immutable source, draft state, title, canonical notes and exact release asset identities.
- Recognize the exact historical v0.7.0 release footer generated by its immutable source publisher during metadata reconciliation, while keeping the compatibility path bound to that source SHA and rejecting altered or additional release text.
- Trigger release-metadata reconciliation from either successful main CI or CodeQL completion so the later trust workflow can safely proceed once every required check for the exact protected-main SHA is green.
- Recognize CRLF-encoded trusted release descriptions as the same immutable source-derived metadata before canonicalizing them to the standard release-note format, without accepting content changes.
- Treat a withdrawn draft whose GitHub-generated URL is already `untagged-*` as detached during trusted tag repair even if the release-list `tag_name` field is stale, while retaining fail-closed checks for real tag conflicts.
- Serialize release reconciliation with publication workflows and enforce a trusted normalization hold so a verified recovery publication cannot race historical release metadata repair.
- Canonicalize every trusted GitHub release description to the v0.5.0 Changed, Fixed, Security, Migration structure while preserving release state, immutable tags, sources, and binary artifacts.
- Verify receipt-backed staged release artifacts from exact-green protected-main recovery runs and immutable source-bound attestations before reconciling release metadata.
- Restore the verified v0.7.1 release through a narrowly scoped, reviewed recovery path, preserving immutable tags, original attested artifacts and all publication checks.
- Validate GitHub-generated publication timestamp transitions while preserving original signed release artifacts and strict post-publication checks.

### Security

- Verify signed audit export readers one event at a time, require complete input and strict chain/checkpoint checks, and reject sequence overflow while preserving existing export formats and byte-array callers.
- Recognize the review connector's exact optional Resolved display suffix while preserving historical finding identities, fresh code/security reviews, provenance checks and independent resolved-thread verification before merging.

## 0.7.1 - 2026-09-13

### Fixed

- Report exact rule and source-location identities for trusted generated-release CodeQL results while preserving fail-closed behavior, so blocked releases can be diagnosed without suppressing findings.
- Preserve an existing protected IMAP password when administrators update other reporting settings without entering a replacement password.
- Recover generated release checks that GitHub marks `action_required` before any job executes, while preserving fail-closed behavior for real CI or CodeQL failures and bounding each exact-head recovery dispatch to a single attempt.
- Reproduce historical generated-release changelog dates from the existing GitHub release PR creation timestamp so safe release recovery remains deterministic across calendar days without trusting branch-controlled date content.
- Fetch release tags before native patch-release validation so the publication workflow recognizes the already-published current version instead of failing on a shallow checkout.
- Keep development-version regression tests valid when a generated patch release advances `VERSION` within the same minor line.

### Security

- Require authenticated, completed code and explicit security reviews of the current head and resolved review threads before automated engineering or generated-release merges; fail closed on stale, edited, ambiguous or unavailable evidence.
- Replace queued merge permissions with a single protected squash merge matching the complete head SHA, preserve label-removal pauses during release recovery, and recheck pre-merge review evidence before native publication.
- Reconcile trusted generated-release full-head CodeQL results only against the unchanged protected-main baseline for generated-only release PRs, preserving local SARIF evidence while continuing to fail closed on unresolved alerts, unexpected files, or target/base changes.
- Allow generated release publication to use an exact-head, exact-base maintainer approval from the repository owner instead of Codex review evidence, while preserving generated-file scope, protected-main checks, CodeQL baseline verification and fail-closed review semantics.

## 0.7.0 - 2026-09-07

### Changed

- Read audit event and checkpoint history in bounded keyset pages during startup, chain verification, retention, and signed export construction, preserving transactional chain coordination and existing hashes, signatures, and export bytes.
- Exercise page-boundary corruption, rollback, typed retry, legacy receipt backfill, and multi-page MySQL/PostgreSQL multi-process history without weakening audit verification. Signed export payloads remain buffered by the existing byte-array interface; full streaming export and shorter writer-lock duration remain future work.
- Extend native archive and downloaded-release audit smoke to 270 denied loopback requests, proving page traversal, exact durable coverage, restart and signed export on packaged binaries.

## 0.6.0 - 2026-09-06

### Security

- Coordinate audit appends, checkpoints, verification, exports and retention through the database, preserving the existing signed audit formats.

### Migration

- Stop 0.5 writers, back up the database and signing keys, and run Goose migrations through one 0.6 instance before starting peers. Set audit.multi_instance on every MySQL/PostgreSQL instance and distribute the same persistent signing keyring; SQLite remains single-instance. Mixed-version writers and lossless downgrade after 0.6 retention are not supported.
- Legacy checkpoints with ambiguous ephemeral key IDs require the original keyring or explicit development-only audit.allow_legacy_ephemeral_recovery consent; configured persistent signing cannot silently downgrade when its configuration is omitted.
- Startup audit verification/initialization has a separate configurable deadline (30 minutes by default, up to 24 hours); ordinary audit operations remain bounded to 30 seconds.

## 0.5.0 - 2026-09-06

### Changed

- Introduce maintained GORM v2 database adapters and a pgx-backed PostgreSQL connection layer, preserving verified TLS, explicit pool limits, Goose schema ownership and secret-free connection errors.
- Establish shared persistence and security regression contracts for SQLite, strict MySQL and PostgreSQL before modernizing the ORM, preserving explicit Goose schema management and existing database compatibility.
- Move all application persistence to GORM v2 and the maintained pgx-backed PostgreSQL driver; remove legacy GORM and lib/pq without changing the Goose-managed schema.
- Preserve explicit zero-value writes, nullable timestamp hooks, missing-record errors, ownership predicates and manually maintained associations; isolate reused query statements and propagate aggregate errors.

### Fixed

- Restore default server startup after adding administrative CLI commands; bare invocation and explicit `serve` now start the configured servers while version, migration, secret and audit commands remain distinct.
- Reject permanent database trust/configuration errors immediately instead of delaying startup through transient connection retries; connection errors remain free of credentials and connection strings.
- Validate configured PostgreSQL CA files before opening the database, so unreadable or malformed trust files fail immediately with a redacted configuration error instead of transient connection retries.

### Security

- Preserve security transaction rollback on outbox failure and harden panic/commit handling; retain unscoped-write protection with explicit join-table inserts and scoped mail-lock updates.
- Extend the shared database contract with nested transactions, cancellation, failed PAT/reviewer/account changes, ciphertext-write failure, secret-rotation rollback, summary ownership and unchanged campaign-association checks.

### Migration

- Verify direct upgrade from real v0.4-created SQLite, MySQL and PostgreSQL data, including unchanged startup schema/data, encrypted credential bytes, authorization, signed audit records, normal writes and restart read-back.
- Existing v0.4 integration settings may contain plaintext left by automatic association saves. GORM v2 campaign persistence prevents new association rewrites; inspect existing data with `secrets status` and explicitly repair it with `secrets migrate` after backing up and configuring the key provider. Startup preserves existing bytes and does not silently rotate secrets.

## 0.4.0 - 2026-09-06

### Fixed

- Make generated vendor-bundle file permissions deterministic across Windows and Linux builds instead of inheriting mixed vendored source permissions.

### Security

- Constrain post-login navigation to known administrative pages and numeric campaign details; reject external, ambiguous, unknown and action-triggering return destinations without changing simulation redirects.
- Require a read-only, zero-open-CodeQL-alert baseline from current protected default-branch analyses before release preparation and native publication; fail closed on unavailable, stale or inconsistent security evidence.
- Replace incomplete pattern-based rewriting in administrative date and spellcheck helpers with strict date parsing and literal query-name matching, preserving encoded spellcheck values.
- Restrict template-name autocomplete to the intended alphabetic character range.
- Use an explicit parameterized recipient identity query, including empty fields, with SQLite, strict MySQL and PostgreSQL regression coverage for input and ownership isolation.
- Require trusted TLS certificates and explicit HTTP(S) URL validation for administrative site imports; retain connect-time egress restrictions on every redirect and bound request time, headers, and decompressed page size.
- Encode imported URL metadata as HTML attributes and return bounded, secret-free upstream errors without altering authorized simulation page content.

All notable changes to Darkphish are documented here. The project follows
Semantic Versioning while the public API and schema are still pre-1.0.

## 0.3.0 - 2026-09-05

### Added

- Added provider-neutral v3 envelope encryption with HashiCorp Vault Transit wrapping, local v1/v2 read compatibility, fail-closed provider handling, and resumable cross-provider re-encryption tooling.
- Added first-class PostgreSQL configuration, migrations, pooled runtime support, TLS verification policy, and hosted migration/security-model CI coverage alongside SQLite and MySQL.

### Changed

- Sensitive multi-write operations now use focused repositories, service boundaries, database transactions, and a durable audit outbox so partial credential, reviewer, token, user-role, or audit state is rolled back safely.
- Restore secret scanning with SHA-pinned Trivy Action v0.36.0, grant CodeQL the private-repository Actions read permission, and exercise bootstrap, nullable timestamps, PAT revocation, signed audit round trips, and injected transaction failures on all three databases.
- Make release preparation restartable with protected-main preflight, verification of generated branch history, safe fast-forward refresh, PR reuse, and explicit CI dispatch using GitHub's ephemeral token.
- Gate native publication on the protected release merge and all required checks; retain incomplete drafts for recovery, compare existing asset digests before reuse, and never overwrite release tags or binaries.
- Record standalone-repository ownership, required checks, single-maintainer protection, conservative dependency updates, and private-plan provenance limitations.

### Fixed

- Non-retainable repeat credential submissions now atomically purge any older ciphertext for the same result, preventing stale plaintext from remaining revealable.
- Runtime configuration now resolves each database prefix to its real `migrations` directory, so native binary startup and maintenance commands apply the packaged schema history.
- Compute audit hashes from the persisted database representation and sign checkpoint timestamps at portable microsecond precision so MySQL/PostgreSQL timestamp rounding cannot invalidate an untampered chain.
- Handle already-green release and maintenance pull requests with GitHub's protected merge-when-ready operation, pinning the exact head commit and retaining every check, review-conversation, and no-bypass requirement.
- Store absent user/IMAP last-login and campaign completion/send-by timestamps as SQL NULL across SQLite, strict MySQL, and PostgreSQL; show no last-login date for accounts that have never authenticated.
- Reconcile native publication on an independent schedule when GitHub suppresses downstream completion events from bot-dispatched checks, without relaxing protected-source, release-PR, or required-check gates.
- Default required modification timestamps in the persistence layer for groups, templates, pages, and mail settings, including callers outside HTTP handlers, without changing strict MySQL validation or existing real timestamps.
- Normalize legacy zero optional dates in every campaign-summary API while preserving real historical timestamps.
- Select release metadata from validated changelog targets, preserve the reserved manual patch-release path, and prevent preparation runs from replacing pending publication runs.

### Deprecated

- Legacy GOPHISH_* environment fallbacks and the single encryption-key path now emit bounded warnings; new migrate-check and secret-status/migrate commands identify and remediate compatibility hazards without exposing values.

### Security

- Credential reveal from a browser now requires a fresh, server-side, session-bound password reauthentication window in addition to account state, campaign access, RBAC, and credential permission checks.
- Added the narrow Security Reviewer role with expiring per-campaign assignments, centrally enforced access, audited assignment lifecycle, and no campaign ownership or administrative authority.
- Audit records now use deterministic SHA-256 hash chaining, rotating Ed25519-signed checkpoints, retention anchors, chain verification, and signed/verifiable JSON export manifests.
- Resolve initial-administrator password files independently of network database DSNs, require explicit production bootstrap configuration, create owner-only files without overwriting existing files, and redact all filesystem diagnostics.

### Migration

- Added reversible, data-preserving SQLite and MySQL 0.3 upgrade migrations plus a complete PostgreSQL fresh-install history, with up/down/up schema checks for all three backends.

## 0.2.0 - 2026-09-04

### Added

- Campaign credential modes: disabled, irreversible policy-only evaluation, and explicitly authorized encrypted review.
- Versioned AES-256-GCM secret envelopes, active key IDs, online re-encryption, and automated credential retention cleanup.
- Scoped, expiring, revocable personal access tokens whose raw value is shown once and never stored.
- Persistent, indexed, filterable administrative audit records with audited CSV/JSON export.
- Changelog fragments and protected-branch release preparation for native binaries, checksums, SBOM, and provenance.

### Security

- Added policy-only and explicitly authorized encrypted credential-review modes, per-result reveal authorization, bounded retention, scoped expiring personal access tokens, Argon2id password hashing, versioned secret-key rotation, and persistent security audit records.
- Password hashes now use Argon2id; successful legacy bcrypt logins are upgraded in place.
- Credential reveal requires both `credentials:view` role permission and `credentials:view` PAT scope, uses a dedicated POST endpoint, defaults to masked state, and is excluded from normal APIs, webhooks, and exports.
- Legacy permanent API keys are disabled during migration.

### Changed

- Docker is no longer part of required CI or the release path; supported release artifacts are native binaries.
- The CLI reports the display version, authoritative SemVer, commit SHA, and build timestamp; local builds identify themselves as `0.2-dev`.
- The deprecated single `DARKPHISH_SECRET_ENCRYPTION_KEY` remains accepted for one release and is mapped to the `legacy` key ID; operators should migrate to the active-key/keyring variables before rotating.

### Breaking

- Existing permanent API keys stop authenticating. Create a scoped personal access token in Account Settings.

## 0.1.0 - 2026-09-04

### Added

- Darkphish module, binary, product identity, configuration defaults, and assets.
- Persistent production session keys and AES-256-GCM integration-secret storage.
- Request IDs, structured audit events, health/readiness endpoints, explicit CORS,
  administrative security headers, HTTP timeouts, and request-body limits.
- Resource limits for Office attachment templating.
- Go 1.27.1, deterministic pnpm frontend builds, hardened multi-stage container,
  PR CI, CodeQL, dependency updates, scanning, and release-candidate automation.

### Security

- Locked or password-reset-required accounts can no longer use API credentials.
- Query-string API authentication is rejected and API credentials are removed
  from browser-rendered state.
- Non-administrators cannot clear account lifecycle or role controls.
- SMTP, IMAP, and webhook secrets are redacted from API responses and encrypted
  on write when the required production key is configured.
- Credential form values are no longer retained; only submitted field names are
  recorded for awareness measurement.
- Internal-network and metadata destinations are denied by the restricted dialer
  while explicit administrator allowlists continue to work.

### Fixed

- Campaign result state advances only after its matching event is persisted.
- Campaign events use deterministic `time ASC, id ASC` ordering.

### Breaking

- External API callers must send `Authorization: Bearer`; `?api_key=` is rejected.
- Campaign completion now uses a cross-origin-protected `POST` instead of a state-changing `GET`.
- Administrative CORS is disabled unless exact origins are configured.
- Passwords must contain at least 12 characters.
- Production startup now fails without persistent session and integration-secret keys.
- Credential submission values are discarded even for legacy pages configured to
  capture passwords.
- Runtime names and defaults changed from Gophish to Darkphish. Transitional
  `GOPHISH_*` secret environment variables remain deprecated fallbacks for one release.
