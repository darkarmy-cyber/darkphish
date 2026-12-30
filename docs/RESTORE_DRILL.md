# Restore drill runbook

Use a single-writer disposable lab on temporary storage. Allow loopback only,
deny egress and use generated lab keys and synthetic data. Exclude production
systems and credentials, campaigns, delivery and changes to licensing.

See [deployment](DEPLOYMENT.md) and [audit integrity](AUDIT_INTEGRITY.md).

## 1. Prepare before backup

Use a disposable host with no route except loopback. Stage an isolated lab-only
binary and config at /srv/darkphish-lab/config.json. Generate separate session,
envelope, and audit keys and retain them outside the database. Create a
synthetic dataset with one protected dummy integration value before backup.

## 2. Quiesce, stop all writers, and verify the source chain

Pause scheduled work and confirm no process can write. Stop the application and
every other writer. Keep the database available only to the recovery tools. Run
`darkphish --config /srv/darkphish-lab/config.json audit verify`. Stop on
failure and never export or back up an unverified chain.

## 3. Create and verify the signed export before baseline

Run `darkphish --config /srv/darkphish-lab/config.json audit export --output /srv/darkphish-lab/audit-pre-backup.json`, then `darkphish --config /srv/darkphish-lab/config.json audit verify-export /srv/darkphish-lab/audit-pre-backup.json /srv/darkphish-lab/audit-pre-backup.manifest.json`. Both must pass before the
final baseline and consistent backup.

## 4. Baseline and consistent backup

Repeat `audit verify` and record the event count, ID range, final hash and
checkpoint ID. Record the signed export digest, signing key ID and UTC time. Take one consistent backup. SQLite needs an exclusive, offline,
filesystem-consistent copy after all writers stop. MySQL and PostgreSQL need a
transactionally consistent dump or snapshot with protected replication or WAL data.

## 5. Restore and verify offline

Restore only into a fresh target with a separate retained copy of the same lab
keys. Before service start or new writes, run `audit verify` with the restored
config and compare its event count, ID range, final hash and checkpoint ID
to the baseline. Run `audit verify-export` against the pre-backup export and
manifest using the restored configuration.
Any mismatch fails the drill.

## 6. Verify the synthetic integration value

Run `darkphish --config /srv/darkphish-restore/config.json secrets status`.
Counts alone cannot establish successful decryption. Use the authorized
lab-only test to decrypt the dummy value and compare it in memory without
logging it. If no authorized test exists, mark the value unproven and do not
claim success.

## 7. Start, check readiness, and record

Only then start the isolated service in admin mode with delivery disabled and
no campaigns. Run `darkphish --config /srv/darkphish-restore/config.json --mode admin --disable-mailer serve`. Require HTTP 200 on loopback `/healthz` and `/readyz`. Stop
before exclusive database CLI access. Record pass or fail, UTC timing, chain
head, export digest, key ID, and readiness as sanitized evidence. Never record
secrets, credentials, or raw data. Stop on failure and mark the drill failed.
