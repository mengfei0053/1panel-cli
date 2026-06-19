package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestDefaultDirUsesDotConfigUnderHome(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)

	dir, err := DefaultDir()
	if err != nil {
		t.Fatalf("DefaultDir() error = %v", err)
	}
	want := filepath.Join(home, ".config", "1panel-cli")
	if dir != want {
		t.Fatalf("DefaultDir() = %q, want %q", dir, want)
	}
}

func TestSaveAndLoadConfigStoresServerAddressAndToken(t *testing.T) {
	dir := t.TempDir()
	cfg := Config{Address: "https://panel.example.com", Token: "secret-token"}

	if err := Save(dir, cfg); err != nil {
		t.Fatalf("Save() error = %v", err)
	}

	loaded, err := Load(dir)
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}
	if loaded.Address != cfg.Address {
		t.Fatalf("Address = %q, want %q", loaded.Address, cfg.Address)
	}
	if loaded.Token != cfg.Token {
		t.Fatalf("Token = %q, want %q", loaded.Token, cfg.Token)
	}

	info, err := os.Stat(filepath.Join(dir, "config.json"))
	if err != nil {
		t.Fatalf("config file stat error = %v", err)
	}
	if got := info.Mode().Perm(); got != 0o600 {
		t.Fatalf("config file mode = %v, want 0600", got)
	}
}

func TestLoadMissingConfigReturnsNotAuthenticated(t *testing.T) {
	_, err := Load(t.TempDir())
	if err == nil {
		t.Fatal("Load() error = nil, want error")
	}
	if !IsNotConfigured(err) {
		t.Fatalf("IsNotConfigured(%v) = false, want true", err)
	}
}
