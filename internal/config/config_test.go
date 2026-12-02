package config

import (
	"path/filepath"
	"testing"
)

func TestConfigDir(t *testing.T) {
	override := t.TempDir()
	t.Setenv("INLET_CONFIG_DIR", override)
	p, err := Path("config.json")
	if err != nil {
		t.Fatal(err)
	}
	if filepath.Dir(p) != override {
		t.Fatalf("override ignored: got %q", p)
	}

	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("INLET_CONFIG_DIR", "")
	p, err = Path("config.json")
	if err != nil {
		t.Fatal(err)
	}
	want := filepath.Join(home, ".config", "inlet", "config.json")
	if p != want {
		t.Fatalf("default path = %q, want %q", p, want)
	}
}
