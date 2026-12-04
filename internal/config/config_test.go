package config

import (
	"net/url"
	"testing"
)

func TestConfigCredentials(t *testing.T) {
	t.Setenv("DB_USER", "postgres")
	t.Setenv("DB_PASSWORD", "p@ss:/?#%")
	t.Setenv("DB_HOST", "localhost")
	t.Setenv("DB_PORT", "5432")
	cfg := LoadConfig()
	u, err := url.Parse(cfg.DSN())
	if err != nil {
		t.Fatal(err)
	}
	password, _ := u.User.Password()
	if u.User.Username() != "postgres" || password != "p@ss:/?#%" {
		t.Fatal("credentials not preserved")
	}
	if u.Query().Get("connect_timeout") != "5" {
		t.Fatal("missing connection timeout")
	}
}
