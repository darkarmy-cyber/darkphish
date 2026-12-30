package models

import (
	"crypto/ed25519"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"

	"github.com/darkarmy-cyber/darkphish/internal/audit"
	"gopkg.in/check.v1"
)

// auditRecoverySeed generates a fresh ephemeral Ed25519 seed for one test.
func auditRecoverySeed(c *check.C) string {
	_, private, err := ed25519.GenerateKey(rand.Reader)
	c.Assert(err, check.IsNil)
	return "hex:" + hex.EncodeToString(private.Seed())
}

func auditRecoveryKeyring(c *check.C, id, seed string) *audit.SigningKeyring {
	keyring, err := audit.NewSigningKeyring(id, map[string]string{id: seed})
	c.Assert(err, check.IsNil)
	return keyring
}

// TestAuditExportRecoversWithFreshVerifier covers offline recovery: an intact
// signed export must verify after its serialized bytes and key material are
// loaded into a new verifier, while wrong or missing keys and incomplete or
// unsupported exports must fail closed. The export verifier lives in models,
// so this regression test stays with the verifier instead of internal/audit.
func (s *ModelsSuite) TestAuditExportRecoversWithFreshVerifier(c *check.C) {
	previousSigner := auditSigner
	defer func() { auditSigner = previousSigner }()

	signingSeed := auditRecoverySeed(c)
	auditSigner = auditRecoveryKeyring(c, "recovery-test", signingSeed)
	appendIntegrityEvents(c, 3)
	content, manifest, err := BuildAuditExport("0.7.0", "recovery-test")
	c.Assert(err, check.IsNil)
	manifestContent, err := json.Marshal(manifest)
	c.Assert(err, check.IsNil)

	// Simulate a new process that reloads only the saved key material and files.
	auditSigner = auditRecoveryKeyring(c, "recovery-test", signingSeed)
	verified, err := VerifyAuditExport(content, manifestContent)
	c.Assert(err, check.IsNil)
	c.Assert(verified, check.DeepEquals, manifest)

	// A wrong key under the expected key ID must not authenticate the export.
	auditSigner = auditRecoveryKeyring(c, "recovery-test", auditRecoverySeed(c))
	_, err = VerifyAuditExport(content, manifestContent)
	c.Assert(errors.Is(err, audit.ErrInvalidSignature), check.Equals, true)

	// Valid key material under a different key ID is a missing verification key.
	auditSigner = auditRecoveryKeyring(c, "other-key", signingSeed)
	_, err = VerifyAuditExport(content, manifestContent)
	c.Assert(errors.Is(err, audit.ErrInvalidSignature), check.Equals, true)

	// Restore the correct verifier for the incomplete-export checks.
	auditSigner = auditRecoveryKeyring(c, "recovery-test", signingSeed)
	_, err = VerifyAuditExport(content[:len(content)-2], manifestContent)
	c.Assert(err, check.NotNil)
	_, err = VerifyAuditExport(content, nil)
	c.Assert(err, check.NotNil)

	// Boundary: unsupported manifest versions fail before signature checks.
	unsupported := manifest
	unsupported.FormatVersion++
	unsupportedManifest, err := json.Marshal(unsupported)
	c.Assert(err, check.IsNil)
	_, err = VerifyAuditExport(content, unsupportedManifest)
	c.Assert(errors.Is(err, audit.ErrUnsupportedCheckpoint), check.Equals, true)
}
