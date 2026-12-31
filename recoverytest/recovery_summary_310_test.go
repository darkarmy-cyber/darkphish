package recoverytest

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"path/filepath"
	"strings"
	"testing"

	"github.com/darkarmy-cyber/darkphish/internal/licensing"
	"github.com/darkarmy-cyber/darkphish/internal/update"
)

const fixtureVersion = "0.0.1"

func baseFiles() map[string][]byte {
	return map[string][]byte{
		"darkphish":                []byte(`{"installation_id":"base-binary"}`),
		"VERSION":                  []byte(fixtureVersion + "\n"),
		"LICENSE":                  []byte(`{"installation_id":"base-license"}`),
		"NOTICE.md":                []byte(`{"installation_id":"base-notice"}`),
		"README.md":                []byte(`{"installation_id":"base-readme"}`),
		"CHANGELOG.md":             []byte(`{"installation_id":"base-changelog"}`),
		"license-public-keys.json": []byte(`{"installation_id":"base-keyring"}`),
		"config.json":              []byte(`{"installation_id":"base-config"}`),
		"db/fixture":               []byte(`{"installation_id":"base-db"}`),
		"templates/fixture":        []byte(`{"installation_id":"base-templates"}`),
		"static/fixture":           []byte(`{"installation_id":"base-static"}`),
	}
}

func backupFiles() map[string][]byte {
	files := baseFiles()
	files["darkphish"] = []byte(`{"installation_id":"restored-binary"}`)
	files["VERSION"] = []byte(`{"installation_id":"restored-version"}`)
	files["LICENSE"] = []byte(`{"installation_id":"restored-license"}`)
	files["NOTICE.md"] = []byte(`{"installation_id":"restored-notice"}`)
	files["README.md"] = []byte(`{"installation_id":"restored-readme"}`)
	files["CHANGELOG.md"] = []byte(`{"installation_id":"restored-changelog"}`)
	files["license-public-keys.json"] = []byte(`{"installation_id":"restored-keyring"}`)
	files["config.json"] = []byte(`{"installation_id":"restored-config"}`)
	files["darkphish.db"] = []byte(`{"installation_id":"restored-db"}`)
	files["db/fixture"] = []byte(`{"installation_id":"restored-dbdir"}`)
	files["templates/fixture"] = []byte(`{"installation_id":"restored-templates"}`)
	files["static/fixture"] = []byte(`{"installation_id":"restored-static"}`)
	return files
}

func buildArchive(t *testing.T, files map[string][]byte) []byte {
	t.Helper()
	var buffer bytes.Buffer
	gzipWriter := gzip.NewWriter(&buffer)
	tarWriter := tar.NewWriter(gzipWriter)
	for name, data := range files {
		header := &tar.Header{Name: "darkphish-v" + fixtureVersion + "-linux-amd64/" + name, Typeflag: tar.TypeReg, Mode: 0600, Size: int64(len(data))}
		if name == "darkphish" {
			header.Mode = 0700
		}
		if err := tarWriter.WriteHeader(header); err != nil {
			t.Fatal(err)
		}
		if _, err := tarWriter.Write(data); err != nil {
			t.Fatal(err)
		}
	}
	if err := tarWriter.Close(); err != nil {
		t.Fatal(err)
	}
	if err := gzipWriter.Close(); err != nil {
		t.Fatal(err)
	}
	return buffer.Bytes()
}

func extractTree(t *testing.T, dest string, files map[string][]byte) {
	t.Helper()
	if err := update.Extract(buildArchive(t, files), dest, fixtureVersion, "amd64"); err != nil {
		t.Fatal(err)
	}
}

func manifestFor(t *testing.T, files map[string][]byte, schema string, empty bool) []byte {
	t.Helper()
	hashes := map[string]string{}
	if !empty {
		for name, data := range files {
			sum := sha256.Sum256(data)
			hashes[name] = hex.EncodeToString(sum[:])
		}
	}
	value := map[string]any{"files": hashes}
	if schema != "" {
		value["schema"] = schema
	}
	encoded, err := json.Marshal(value)
	if err != nil {
		t.Fatal(err)
	}
	return encoded
}

func layoutFixture(t *testing.T) update.Layout {
	t.Helper()
	layout := update.Layout{Root: t.TempDir(), Config: "config.json", Database: "darkphish.db"}
	files := baseFiles()
	files["darkphish"] = []byte(`{"installation_id":"layout-binary"}`)
	files["config.json"] = []byte(`{"installation_id":"layout-config"}`)
	extractTree(t, layout.Root, files)
	return layout
}

func transactionFixture(t *testing.T, layout update.Layout, manifest []byte) (update.Transaction, string, string) {
	t.Helper()
	txRoot := t.TempDir()
	files := baseFiles()
	for name, data := range backupFiles() {
		files["db/backup/"+name] = data
	}
	files["db/backup/backup-manifest.json"] = manifest
	extractTree(t, txRoot, files)
	sentinel := filepath.Join(txRoot, "db", "rollback-reserve")
	if err := licensing.SaveState(sentinel, licensing.LocalState{InstallationID: "sentinel-reserve"}); err != nil {
		t.Fatal(err)
	}
	return update.Transaction{Layout: layout, Directory: filepath.Join(txRoot, "db")}, txRoot, sentinel
}

func assertID(t *testing.T, path, want string) {
	t.Helper()
	state, err := licensing.LoadState(path)
	if err != nil {
		t.Fatal(err)
	}
	if state.InstallationID != want {
		t.Fatalf("%s changed: got %q want %q", filepath.Base(path), state.InstallationID, want)
	}
}

func TestRecoveryBackupManifestSchema(t *testing.T) {
	t.Run("complete v1", func(t *testing.T) {
		layout := layoutFixture(t)
		manifest := manifestFor(t, backupFiles(), "darkphish-pre-update-backup/v1", false)
		tx, _, _ := transactionFixture(t, layout, manifest)
		if err := tx.Rollback(); err != nil {
			t.Fatal("complete v1 backup rejected:", err)
		}
		assertID(t, filepath.Join(layout.Root, "darkphish"), "restored-binary")
		assertID(t, filepath.Join(layout.Root, "VERSION"), "restored-version")
		assertID(t, filepath.Join(layout.Root, "db", "fixture"), "restored-dbdir")
		assertID(t, filepath.Join(layout.Root, "darkphish.db"), "restored-db")
	})
	for _, variant := range []struct {
		name   string
		schema string
		empty  bool
	}{
		{"missing schema", "", false},
		{"unsupported schema", "darkphish-pre-update-backup/v2", false},
		{"empty files map", "darkphish-pre-update-backup/v1", true},
	} {
		t.Run(variant.name, func(t *testing.T) {
			layout := layoutFixture(t)
			manifest := manifestFor(t, backupFiles(), variant.schema, variant.empty)
			tx, txRoot, sentinel := transactionFixture(t, layout, manifest)
			assertID(t, filepath.Join(layout.Root, "darkphish"), "layout-binary")
			assertID(t, sentinel, "sentinel-reserve")
			if err := tx.Install(txRoot); err == nil || !strings.Contains(err.Error(), "completed backup required before install") {
				t.Fatal("install did not reject the invalid manifest")
			}
			if _, err := licensing.LoadState(filepath.Join(txRoot, "db", "install-started.json")); err == nil || !strings.Contains(err.Error(), "no such file") {
				t.Fatal("invalid backup began installation")
			}
			assertID(t, filepath.Join(layout.Root, "darkphish"), "layout-binary")
			assertID(t, sentinel, "sentinel-reserve")
			if err := tx.Rollback(); err == nil || !strings.Contains(err.Error(), "invalid backup manifest") {
				t.Fatal("rollback did not reject the invalid manifest")
			}
			assertID(t, filepath.Join(layout.Root, "darkphish"), "layout-binary")
			assertID(t, sentinel, "sentinel-reserve")
		})
	}
}
