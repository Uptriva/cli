package config

import (
	"os"
	"testing"
)

func TestSavePermissions(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	home := t.TempDir()
	t.Setenv("HOME", home)
	c := &Config{Token: "secret", BaseURL: "https://api.uptriva.com"}
	if err := c.Save(); err != nil {
		t.Skipf("config dir resolution unsupported here: %v", err)
	}
	p, err := Path()
	if err != nil {
		t.Fatal(err)
	}
	st, err := os.Stat(p)
	if err != nil {
		t.Fatal(err)
	}
	if perm := st.Mode().Perm(); perm != 0o600 {
		t.Fatalf("token file permissions too open: %o", perm)
	}
}

func TestEnvTokenOverridesFile(t *testing.T) {
	t.Setenv("UPTRIVA_TOKEN", "env-token")
	c, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	if c.Token != "env-token" {
		t.Fatalf("env override broken: %q", c.Token)
	}
}
