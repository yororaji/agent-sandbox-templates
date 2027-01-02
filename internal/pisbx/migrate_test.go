package pisbx

import (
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
	for range 2 {
		if err := MigrateConfigs(); err != nil {
			t.Fatal(err)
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

func TestMigrationConflict(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("PI_SBX_HOME", filepath.Join(home, "custom"))
	src := filepath.Join(home, "custom", "config.env")
	dst := piTemplate.configPath(home)
	putFile(t, src, "old")
	putFile(t, dst, "new")
	if MigrateConfigs() == nil {
		t.Fatal("accepted conflicting config")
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
