# Community capabilities

Status: current behavior in the pinned source snapshot (`VERSION` 0.33.0).
Tracking: issue 297. This document records implemented behavior and verified
configuration defaults only.

## Community edition

Community Edition (CE) is the free edition and uses a signed license lease.
Activation and manual refresh are available in **Settings → Licensing**, which
is restricted to administrators. Without a valid lease, existing data remains
viewable but licensed expansion is blocked. Settings tabs are gated by role
permission, not by license edition.

## Settings tabs

The fixed tab list is in `templates/settings_tabs.html` and `auth/settings.go`:

- Every signed-in user: **Account**, **UI**, **Reporting/IMAP**, **API/PATs**.
- Users with `modify_system` (administrators): **Users**, **Webhooks**,
  **Audit**, **Update**, **Licensing**.

Unknown tab names return 404, and a non-administrator requesting an
administrative tab receives 403 (`controllers/route.go`,
`controllers/settings.go`). The **Audit** tab provides filters, pagination and
CSV/JSON export; it does not expose retention controls. The **Licensing** tab
shows edition, status, license and installation identifiers, validity and
usage.

## Reauthentication and MFA

Privileged reauthentication is password-only:

- `POST /api/reauthenticate` accepts browser sessions only, defaults to
  `method: "password"`, and `PasswordReauthenticator` rejects every other
  method (`controllers/api/security.go`, `models/privileged.go`).
- A successful proof creates a server-side privileged grant bound to the
  current browser session. The window is `privileged_access.window_minutes`
  (default 5, allowed 1–15; `config/config.go`). Password change and logout
  revoke it.
- No MFA is implemented: there is no TOTP, WebAuthn or OIDC factor, no MFA
  settings tab and no factor storage.

MFA is not implemented in this snapshot; the snapshot contains no roadmap or
product-decision record for it. The only forward-looking code reference is a
design comment on the `Reauthenticator` interface noting that such proofs can
be added without changing reveal code; that comment is not a decision status.

## Retention and audit retention

There is no centralized retention settings page or API in this snapshot, and no
Retention tab under Settings. Audit retention is configured only through
`audit.retention_days` in `config.json`, read at startup; it is not exposed in
the web UI. Object-level retention settings (for example per-campaign
credential retention) remain on the object's own form, not through a central
page. The snapshot contains no roadmap or product-decision record for a
centralized retention UI.

Audit retention behavior:

- `audit.retention_days` defaults to 365; 0 is treated as unset; values below 1
  are rejected (`config/config.go`, `config.json`).
- `CleanupSecurityRetention` runs at startup (`darkphish.go`) and then on the
  background worker's one-minute loop (`worker/worker.go`).
- For audit events, cleanup deletes the oldest contiguous event prefix older
  than the configured cutoff, after verifying the chain. It writes a signed
  checkpoint/anchor before deletion and updates the retired boundary
  (`models/audit.go`, `models/retention.go`).
- Retention is not a substitute for signed exports. The last sequence/hash
  remains available for verification, and delivery receipts are intentionally
  retained.

## Documentation note

Historical changelog entries (for example 0.27.0) that mention an MFA settings
page or a retention settings page are not backed by code in this snapshot; they
are not current capabilities.

## Verification

Checked against `templates/settings_tabs.html`, `templates/settings.html`,
`auth/settings.go`, `controllers/settings.go`, `controllers/route.go`,
`controllers/api/security.go`, `models/privileged.go`, `config/config.go`,
`models/retention.go`, `models/audit.go`, `models/audit_scan.go` and
`worker/worker.go`. Historical changelog text was not treated as evidence of
current behavior.
