package secrets

import (
	"crypto/rand"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"strings"
	"testing"
)

func randomKeyMaterial(t *testing.T) []byte {
	t.Helper()
	key := make([]byte, 32)
	_, _ = rand.Read(key) // crypto/rand.Read never returns an error
	return key
}

// freshLocalStore models a process restart: a new keyring and routing store
// are built from the same configuration, with no shared in-memory state.
func freshLocalStore(t *testing.T, activeKeyID string, keys map[string][]byte) VersionedStore {
	t.Helper()
	local, err := NewKeyring(activeKeyID, keys, nil)
	if err != nil {
		t.Fatal("failed to create keyring after restart")
	}
	store, err := NewRoutingStore("local", local)
	if err != nil {
		t.Fatal("failed to create routing store after restart")
	}
	return store
}

func openEqual(t *testing.T, store VersionedStore, sealed, want string) {
	t.Helper()
	if got, err := store.Open(sealed); err != nil || got != want {
		t.Fatal("local recovery after restart did not return the synthetic secret")
	}
}

func assertFailClosed(t *testing.T, err, want error, secret string, keys ...[]byte) {
	t.Helper()
	if !errors.Is(err, want) {
		t.Fatalf("decryption did not fail closed with %v", want)
	}
	materials := []string{secret}
	for _, key := range keys {
		materials = append(materials, string(key), base64.StdEncoding.EncodeToString(key), hex.EncodeToString(key))
	}
	for _, material := range materials {
		if strings.Contains(err.Error(), material) {
			t.Fatal("decryption error leaked test material")
		}
	}
}

func TestLocalRestartRecoveryAndRotation(t *testing.T) {
	v1, v2 := randomKeyMaterial(t), randomKeyMaterial(t)
	secret := "synthetic-integration-" + base64.RawURLEncoding.EncodeToString(randomKeyMaterial(t))
	keys := map[string][]byte{"v1": v1, "v2": v2}

	sealed, err := freshLocalStore(t, "v1", keys).Seal(secret)
	if err != nil {
		t.Fatal("failed to seal the synthetic secret")
	}
	metadata, err := InspectEnvelope(sealed)
	if err != nil || !metadata.Encrypted || metadata.Provider != "local" || metadata.KeyID != "v1" {
		t.Fatal("sealed envelope metadata was not a local v1 envelope")
	}

	// Fresh provider/keyring instances model successive process restarts.
	for restart := 0; restart < 2; restart++ {
		openEqual(t, freshLocalStore(t, "v2", keys), sealed, secret)
	}

	// Rotation retains the old key until the rewrap completes.
	rotating := freshLocalStore(t, "v2", keys)
	if !rotating.NeedsRewrap(sealed) {
		t.Fatal("old-key envelope was not marked for rewrap")
	}
	opened, err := rotating.Open(sealed)
	if err != nil {
		t.Fatal("old-key envelope was not readable during rotation")
	}
	rewrapped, err := rotating.Seal(opened)
	if err != nil {
		t.Fatal("failed to rewrap the synthetic secret")
	}
	if rotating.NeedsRewrap(rewrapped) {
		t.Fatal("rewrapped envelope still needs rewrap")
	}
	if metadata, err = InspectEnvelope(rewrapped); err != nil || metadata.KeyID != "v2" {
		t.Fatal("rewrap did not use the active key")
	}

	// Removing the old key keeps rotated data recoverable and old data closed.
	afterRemoval := freshLocalStore(t, "v2", map[string][]byte{"v2": v2})
	openEqual(t, afterRemoval, rewrapped, secret)
	_, err = afterRemoval.Open(sealed)
	assertFailClosed(t, err, ErrUnknownKey, secret, v1, v2)

	// The same key ID with different material must also fail closed.
	wrongKey := randomKeyMaterial(t)
	_, err = freshLocalStore(t, "v2", map[string][]byte{"v2": wrongKey}).Open(rewrapped)
	assertFailClosed(t, err, ErrInvalidCiphertext, secret, v1, v2, wrongKey)
}
