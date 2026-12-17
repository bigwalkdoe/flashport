package config

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sync"
)

// Profile captures reusable tunnel settings.
type Profile struct {
	Name        string `json:"name"`
	Port        int    `json:"port"`
	Mode        string `json:"mode"`
	TTLMins     int    `json:"ttl_minutes"`
	MaxRequests int    `json:"max_requests,omitempty"`
	AuthToken   string `json:"auth_token,omitempty"`
}

type storeFile struct {
	Profiles []Profile `json:"profiles"`
}

// Store manages named profiles on disk.
type Store struct {
	path string
	mu   sync.Mutex
}

func NewStore() (*Store, error) {
	dir, err := os.UserConfigDir()
	if err != nil {
		return nil, err
	}
	p := filepath.Join(dir, "flashport", "profiles.json")
	_ = migrateLegacyProfiles(dir, p)
	return &Store{path: p}, nil
}

// migrateLegacyProfiles copies profiles from the pre-rename config directory
// when the new file does not exist yet. Best effort: failures leave the new
// path in use without touching the legacy file.
func migrateLegacyProfiles(configDir, newPath string) error {
	if _, err := os.Stat(newPath); err == nil {
		return nil
	}
	legacyPath := filepath.Join(configDir, "flashport-mcp", "profiles.json")
	data, err := os.ReadFile(legacyPath)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(newPath), 0o755); err != nil {
		return err
	}
	return os.WriteFile(newPath, data, 0o600)
}

// NewStoreAt creates a store backed by the given file path (for tests).
func NewStoreAt(path string) *Store {
	return &Store{path: path}
}

func (s *Store) load() (storeFile, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	data, err := os.ReadFile(s.path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return storeFile{}, nil
		}
		return storeFile{}, err
	}
	var f storeFile
	if err := json.Unmarshal(data, &f); err != nil {
		return storeFile{}, err
	}
	return f, nil
}

func (s *Store) save(f storeFile) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if err := os.MkdirAll(filepath.Dir(s.path), 0o755); err != nil {
		return err
	}
	data, err := json.MarshalIndent(f, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(s.path, data, 0o600)
}

func (s *Store) List() ([]Profile, error) {
	f, err := s.load()
	if err != nil {
		return nil, err
	}
	return f.Profiles, nil
}

func (s *Store) Get(name string) (Profile, bool, error) {
	f, err := s.load()
	if err != nil {
		return Profile{}, false, err
	}
	for _, p := range f.Profiles {
		if p.Name == name {
			return p, true, nil
		}
	}
	return Profile{}, false, nil
}

func (s *Store) Save(p Profile) error {
	if p.Name == "" {
		return errors.New("profile name required")
	}
	f, err := s.load()
	if err != nil {
		return err
	}
	updated := false
	for i, existing := range f.Profiles {
		if existing.Name == p.Name {
			f.Profiles[i] = p
			updated = true
			break
		}
	}
	if !updated {
		f.Profiles = append(f.Profiles, p)
	}
	return s.save(f)
}

func (s *Store) Delete(name string) error {
	f, err := s.load()
	if err != nil {
		return err
	}
	out := f.Profiles[:0]
	found := false
	for _, p := range f.Profiles {
		if p.Name == name {
			found = true
			continue
		}
		out = append(out, p)
	}
	if !found {
		return fmt.Errorf("profile not found: %s", name)
	}
	f.Profiles = out
	return s.save(f)
}
