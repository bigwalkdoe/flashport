package config

import (
	"os"
	"path/filepath"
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
