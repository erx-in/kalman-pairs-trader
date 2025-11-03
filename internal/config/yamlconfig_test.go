package config

import (
	"os"
	"testing"
)

func TestLoad_Success(t *testing.T) {
	tmpfile, err := os.CreateTemp("", "testconfig-*.yaml")
	if err != nil {
		t.Fatalf("failed to create temp file: %v", err)
	}
	defer os.Remove(tmpfile.Name())

	yamlContent := `
    host: "localhost"
    auth:
      key_name: "test-key"
      key_secret: "test-secret"
    `
	if _, err := tmpfile.Write([]byte(yamlContent)); err != nil {
		t.Fatalf("failed to write to temp file: %v", err)
	}
	tmpfile.Close()

	cfg, err := Load(tmpfile.Name())
	if err != nil {
		t.Fatalf("Load() unexpected error: %v", err)
	}
	if cfg.Host != "localhost" {
		t.Errorf("Load() Host = %q, want 'localhost'", cfg.Host)
	}
	if cfg.Auth.KeyName != "test-key" || cfg.Auth.KeySecret != "test-secret" {
		t.Errorf("Load() Auth = %+v, want key_name 'test-key', key_secret 'test-secret'", cfg.Auth)
	}
}

func TestLoad_FileNotFound(t *testing.T) {
	_, err := Load("nonexistent.yaml")
	if err == nil {
		t.Error("Load() expected error for missing file, got nil")
	}
}

func TestLoad_InvalidYAML(t *testing.T) {
	tmpfile, err := os.CreateTemp("", "badconfig-*.yaml")
	if err != nil {
		t.Fatalf("failed to create temp file: %v", err)
	}
	defer os.Remove(tmpfile.Name())

	if _, err := tmpfile.Write([]byte("not: [valid: yaml")); err != nil {
		t.Fatalf("failed to write to temp file: %v", err)
	}
	tmpfile.Close()

	_, err = Load(tmpfile.Name())
	if err == nil {
		t.Error("Load() expected error for invalid YAML, got nil")
	}
}
