package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestStoreSaveListGetDelete(t *testing.T) {
	dir := t.TempDir()
	s := NewStoreAt(filepath.Join(dir, "profiles.json"))
	p := Profile{Name: "webhook", Port: 3000, Mode: "public", TTLMins: 15}
	if err := s.Save(p); err != nil {
		t.Fatal(err)
	}
	list, err := s.List()
	if err != nil || len(list) != 1 {
		t.Fatalf("list: %v %d", err, len(list))
	}
	got, ok, err := s.Get("webhook")
	if err != nil || !ok || got.Port != 3000 {
		t.Fatalf("get: %v %v %+v", err, ok, got)
	}
	// overwrite
	p2 := p
	p2.Port = 4000
	if err := s.Save(p2); err != nil {
		t.Fatal(err)
	}
	got2, _, _ := s.Get("webhook")
	if got2.Port != 4000 {
		t.Fatalf("overwrite failed: %d", got2.Port)
	}
	if err := s.Delete("webhook"); err != nil {
		t.Fatal(err)
	}
	list2, _ := s.List()
	if len(list2) != 0 {
		t.Fatalf("expected empty, got %d", len(list2))
	}
	// delete missing
	if err := s.Delete("nope"); err == nil {
		t.Fatal("expected error")
	}
	_ = os.Remove(filepath.Join(dir, "profiles.json"))
}

func testConfigDir(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	t.Setenv("HOME", dir)
	t.Setenv("XDG_CONFIG_HOME", dir)
	t.Setenv("APPDATA", dir)
	cfg, err := os.UserConfigDir()
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(cfg, dir) {
		t.Fatalf("config dir %q not under temp dir %q", cfg, dir)
	}
	return cfg
}

func TestNewStoreMigratesLegacyProfiles(t *testing.T) {
	cfg := testConfigDir(t)
	legacyDir := filepath.Join(cfg, "flashport-mcp")
	if err := os.MkdirAll(legacyDir, 0o755); err != nil {
		t.Fatal(err)
	}
	legacy := `{"profiles":[{"name":"hook","port":3000,"mode":"public","ttl_minutes":15}]}`
	if err := os.WriteFile(filepath.Join(legacyDir, "profiles.json"), []byte(legacy), 0o600); err != nil {
		t.Fatal(err)
	}
	st, err := NewStore()
	if err != nil {
		t.Fatal(err)
	}
	if want := filepath.Join(cfg, "flashport", "profiles.json"); st.path != want {
		t.Fatalf("path = %q, want %q", st.path, want)
	}
	got, err := os.ReadFile(st.path)
	if err != nil {
		t.Fatalf("new profiles file not created: %v", err)
	}
	if string(got) != legacy {
		t.Errorf("migrated content = %q, want %q", got, legacy)
	}
	list, err := st.List()
	if err != nil || len(list) != 1 || list[0].Name != "hook" {
		t.Fatalf("list after migration = %+v, %v", list, err)
	}
}

func TestNewStoreDoesNotOverwriteExistingProfiles(t *testing.T) {
	cfg := testConfigDir(t)
	if err := os.MkdirAll(filepath.Join(cfg, "flashport-mcp"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(cfg, "flashport-mcp", "profiles.json"), []byte(`{"profiles":[{"name":"old","port":1,"mode":"public","ttl_minutes":15}]}`), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(cfg, "flashport"), 0o755); err != nil {
		t.Fatal(err)
	}
	existing := `{"profiles":[{"name":"new","port":2,"mode":"public","ttl_minutes":15}]}`
	newPath := filepath.Join(cfg, "flashport", "profiles.json")
	if err := os.WriteFile(newPath, []byte(existing), 0o600); err != nil {
		t.Fatal(err)
	}
	st, err := NewStore()
	if err != nil {
		t.Fatal(err)
	}
	got, err := os.ReadFile(st.path)
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != existing {
		t.Errorf("existing new file was overwritten: %q", got)
	}
}

func TestNewStoreSurvivesMigrationFailure(t *testing.T) {
	cfg := testConfigDir(t)
	if err := os.MkdirAll(filepath.Join(cfg, "flashport-mcp"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(cfg, "flashport-mcp", "profiles.json"), []byte(`{"profiles":[]}`), 0o600); err != nil {
		t.Fatal(err)
	}
	// A file where the new config directory should be makes MkdirAll fail.
	if err := os.WriteFile(filepath.Join(cfg, "flashport"), []byte("not a directory"), 0o600); err != nil {
		t.Fatal(err)
	}
	st, err := NewStore()
	if err != nil {
		t.Fatalf("NewStore returned error after migration failure: %v", err)
	}
	if want := filepath.Join(cfg, "flashport", "profiles.json"); st.path != want {
		t.Errorf("path = %q, want %q", st.path, want)
	}
}
