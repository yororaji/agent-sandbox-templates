package pisbx

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"
)

func TestMigrateConfigs(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("XDG_CONFIG_HOME", "")
	t.Setenv("PI_SBX_HOME", "")
	t.Setenv("OPENCODE_SBX_HOME", "")
	for _, cli := range []string{"pi-sbx", "opencode-sbx"} {
		state := filepath.Join(home, ".config", cli)
		putFile(t, filepath.Join(state, "config.env"), cli)
		putFile(t, filepath.Join(state, "setup.stamp"), "keep")
	}
	for _, want := range []string{
		"pi-sbx: migrated config.env\nopencode-sbx: migrated config.env\n",
		"SKIP: no legacy configuration to migrate\n",
	} {
		var out bytes.Buffer
		if err := MigrateConfigs(&out); err != nil {
			t.Fatal(err)
		}
		if out.String() != want {
			t.Fatalf("got %q, want %q", out.String(), want)
		}
	}
	for _, cli := range []string{"pi-sbx", "opencode-sbx"} {
		state := filepath.Join(home, ".config", cli)
		if !missingFile(filepath.Join(state, "config.env")) || missingFile(filepath.Join(state, "setup.stamp")) {
			t.Fatal("unexpected state after migration", cli)
		}
		path := filepath.Join(home, ".config", "yororaji", cli, "config.env")
		info, err := os.Stat(path)
		if err != nil || info.Mode().Perm() != 0600 {
			t.Fatal("unexpected config permissions", err)
		}
		data, err := os.ReadFile(path)
		if err != nil || string(data) != cli {
			t.Fatal("config changed", err)
		}
	}
}

func TestMigrationWithStateOverrides(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("PI_SBX_HOME", filepath.Join(home, "pi"))
	t.Setenv("OPENCODE_SBX_HOME", "")
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(home, "xdg"))
	var out bytes.Buffer
	if err := MigrateConfigs(&out); err != nil || out.String() != "SKIP: no legacy configuration to migrate\n" {
		t.Fatalf("empty: %q, %v", out.String(), err)
	}
	putFile(t, filepath.Join(home, "xdg", "opencode-sbx", "config.env"), "private")
	out.Reset()
	if err := MigrateConfigs(&out); err != nil || out.String() != "opencode-sbx: migrated config.env\n" {
		t.Fatalf("mixed: %q, %v", out.String(), err)
	}
	putFile(t, filepath.Join(home, "pi", "config.env"), "private")
	putFile(t, filepath.Join(home, "xdg", "opencode-sbx", "config.env", "child"), "private")
	out.Reset()
	requireError(t, MigrateConfigs(&out), "regular file and retry")
	if out.String() != "pi-sbx: migrated config.env\n" {
		t.Fatalf("partial: %q", out.String())
	}
}

func TestMigrationAtDestination(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	dst := piTemplate.configPath(home)
	t.Setenv("PI_SBX_HOME", filepath.Dir(dst))
	t.Setenv("OPENCODE_SBX_HOME", filepath.Join(home, "empty"))
	var out bytes.Buffer
	if err := os.MkdirAll(dst, 0700); err != nil {
		t.Fatal(err)
	}
	requireError(t, MigrateConfigs(&out), "regular file")
	if err := os.Remove(dst); err != nil {
		t.Fatal(err)
	}
	putFile(t, dst, "current")
	if err := MigrateConfigs(&out); err != nil || out.String() != "SKIP: no legacy configuration to migrate\n" {
		t.Fatalf("already migrated: %q, %v", out.String(), err)
	}
}

func TestMigrationConflict(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("PI_SBX_HOME", filepath.Join(home, "custom"))
	src := filepath.Join(home, "custom", "config.env")
	dst := piTemplate.configPath(home)
	putFile(t, src, "old")
	putFile(t, dst, "new")
	var out bytes.Buffer
	requireError(t, MigrateConfigs(&out), "move the unwanted copy aside")
	if out.Len() != 0 {
		t.Fatal(out.String())
	}
	for path, want := range map[string]string{src: "old", dst: "new"} {
		data, err := os.ReadFile(path)
		if err != nil || string(data) != want {
			t.Fatal("conflict changed a file", err)
		}
	}
}

func TestConfigIgnoresStateOverrides(t *testing.T) {
	for _, template := range []agentTemplate{piTemplate, openCodeTemplate} {
		t.Run(template.cli(), func(t *testing.T) {
			a, _, _ := newTestApp(t)
			a.template = template
			t.Setenv("HOME", a.userHome)
			t.Setenv("XDG_CONFIG_HOME", t.TempDir())
			t.Setenv(template.homeEnv(), a.home)
			putFile(t, filepath.Join(a.home, "config.env"), "model_id=old")
			putFile(t, filepath.Join(a.home, "setup.stamp"), "ready")
			a.home, a.userHome = "", ""
			path := filepath.Join(os.Getenv("HOME"), ".config", "yororaji", template.cli(), "config.env")
			requireError(t, a.execute([]string{"build"}), "no config at "+path)
			putFile(t, path, "model_id=current")
			if err := a.execute([]string{"setup"}); err != nil {
				t.Fatal(err)
			}
			cfg, err := a.loadConfig()
			if err != nil || cfg.model != "current" {
				t.Fatal("wrong config", err)
			}
		})
	}
}
