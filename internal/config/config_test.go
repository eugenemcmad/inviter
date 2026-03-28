// Package config tests Load: CONFIG_FILE JSON plus env overrides (t.Setenv; tests are not parallel).
package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLoad_JSONThenEnvOverride(t *testing.T) {
	t.Setenv("HTTP_ADDR", "")
	t.Setenv("HTTP_PORT", "")
	t.Setenv("MONGO_URI", "")
	t.Setenv("MONGO_DB", "")
	t.Setenv("CONFIG_FILE", "")

	dir := t.TempDir()
	path := filepath.Join(dir, "config.json")
	if err := os.WriteFile(path, []byte(`{"http_addr":":4000","mongo_uri":"mongodb://a","mongo_db":"db1"}`), 0o600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("CONFIG_FILE", path)

	cfg, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	if cfg.HTTPAddr != ":4000" || cfg.MongoURI != "mongodb://a" || cfg.MongoDB != "db1" {
		t.Fatalf("got %+v", cfg)
	}

	t.Setenv("MONGO_URI", "mongodb://override")
	cfg2, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	if cfg2.MongoURI != "mongodb://override" {
		t.Fatalf("env override: got %q", cfg2.MongoURI)
	}
}

func TestLoad_HTTP_PORT_alias(t *testing.T) {
	t.Setenv("HTTP_ADDR", "")
	t.Setenv("HTTP_PORT", "3000")
	t.Setenv("MONGO_URI", "mongodb://x")
	t.Setenv("MONGO_DB", "")
	t.Setenv("CONFIG_FILE", filepath.Join(t.TempDir(), "absent.json"))

	cfg, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	if cfg.HTTPAddr != ":3000" {
		t.Fatalf("got %q", cfg.HTTPAddr)
	}
}

func TestLoad_HTTP_ADDR_over_HTTP_PORT(t *testing.T) {
	t.Setenv("HTTP_ADDR", ":5000")
	t.Setenv("HTTP_PORT", "3000")
	t.Setenv("MONGO_URI", "mongodb://x")
	t.Setenv("MONGO_DB", "")
	t.Setenv("CONFIG_FILE", filepath.Join(t.TempDir(), "absent.json"))

	cfg, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	if cfg.HTTPAddr != ":5000" {
		t.Fatalf("got %q", cfg.HTTPAddr)
	}
}

func TestLoad_MissingMongo(t *testing.T) {
	t.Setenv("CONFIG_FILE", filepath.Join(t.TempDir(), "nope.json"))
	t.Setenv("MONGO_URI", "")
	t.Setenv("HTTP_ADDR", "")
	t.Setenv("HTTP_PORT", "")
	t.Setenv("MONGO_DB", "")
	_, err := Load()
	if err == nil {
		t.Fatal("expected error")
	}
}
