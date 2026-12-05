package config

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func TestParseEnv(t *testing.T) {
	values, err := parseEnv("\ufeff# comment\r\n\n export DB_HOST = 127.0.0.1\r\nDB_PORT=5433 # local\nDB_PASSWORD='p@ss #=:/?'\nDOUBLE=\" literal $VALUE \" # comment\nEMPTY=\nHASH=abc#def\nDB_PORT=5434\n")
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]string{
		"DB_HOST": "127.0.0.1", "DB_PORT": "5434", "DB_PASSWORD": "p@ss #=:/?",
		"DOUBLE": " literal $VALUE ", "EMPTY": "", "HASH": "abc#def",
	}
	if !reflect.DeepEqual(values, want) {
		t.Fatalf("got %#v, want %#v", values, want)
	}
}

func TestParseEnvInvalid(t *testing.T) {
	for _, text := range []string{"MISSING", "=secret", "1KEY=secret", "BAD-KEY=secret", "KEY='secret", "KEY=\"secret\" trailing", "KEY=" + strings.Repeat("x", 70000)} {
		t.Run(text[:min(len(text), 24)], func(t *testing.T) {
			_, err := parseEnv(text)
			if err == nil {
				t.Fatal("expected format error")
			}
			if strings.Contains(err.Error(), "secret") {
				t.Fatal("error exposes value")
			}
		})
	}
}

// Ensure environment changes made by the loader are undone even on failure.
func unsetForTest(t *testing.T, key string) {
	t.Helper()
	value, exists := os.LookupEnv(key)
	if err := os.Unsetenv(key); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if exists {
			os.Setenv(key, value)
		} else {
			os.Unsetenv(key)
		}
	})
}

func writeEnv(t *testing.T, dir, text string) string {
	t.Helper()
	path := filepath.Join(dir, ".env")
	if err := os.WriteFile(path, []byte(text), 0600); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestLoadEnvPaths(t *testing.T) {
	const key = "FIXFLOW_TEST_DOTENV"
	t.Run("fallback", func(t *testing.T) {
		unsetForTest(t, key)
		path := writeEnv(t, t.TempDir(), key+"=fallback")
		if err := loadEnvPaths(filepath.Join(t.TempDir(), ".env"), path); err != nil {
			t.Fatal(err)
		}
		if os.Getenv(key) != "fallback" {
			t.Fatal("fallback file not loaded")
		}
	})
	t.Run("first file wins", func(t *testing.T) {
		unsetForTest(t, key)
		first := writeEnv(t, t.TempDir(), key+"=first")
		second := writeEnv(t, t.TempDir(), key+"=second")
		if err := loadEnvPaths(first, second); err != nil {
			t.Fatal(err)
		}
		if os.Getenv(key) != "first" {
			t.Fatal("wrong file priority")
		}
	})
	for _, existing := range []string{"environment", ""} {
		t.Run("preserve environment "+existing, func(t *testing.T) {
			t.Setenv(key, existing)
			path := writeEnv(t, t.TempDir(), key+"=file")
			if err := loadEnvPaths(path); err != nil {
				t.Fatal(err)
			}
			if os.Getenv(key) != existing {
				t.Fatal("environment overwritten")
			}
		})
	}
	t.Run("missing is optional", func(t *testing.T) {
		if err := loadEnvPaths(filepath.Join(t.TempDir(), ".env")); err != nil {
			t.Fatal(err)
		}
	})
	t.Run("invalid file is not partially applied", func(t *testing.T) {
		unsetForTest(t, key)
		path := writeEnv(t, t.TempDir(), key+"=value\nINVALID")
		if err := loadEnvPaths(path); err == nil {
			t.Fatal("expected error")
		}
		if _, exists := os.LookupEnv(key); exists {
			t.Fatal("invalid file partially applied")
		}
	})
	t.Run("read error", func(t *testing.T) {
		if err := loadEnvPaths(t.TempDir()); err == nil {
			t.Fatal("expected directory read error")
		}
	})
}

func TestLoadEnvWorkingDirectory(t *testing.T) {
	unsetForTest(t, "DB_HOST")
	unsetForTest(t, "DB_PORT")
	dir := t.TempDir()
	writeEnv(t, dir, "DB_HOST=127.0.0.1\nDB_PORT=5433")
	t.Chdir(dir)
	if err := LoadEnv(); err != nil {
		t.Fatal(err)
	}
	cfg := LoadConfig()
	if cfg.DBHost != "127.0.0.1" || cfg.DBPort != "5433" {
		t.Fatal("config does not use .env settings")
	}
}
