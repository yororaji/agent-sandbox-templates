package pisbx

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
)

// MigrateConfigs moves only the two host configuration files.
func MigrateConfigs() error {
	home, err := os.UserHomeDir()
	if err != nil {
		return err
	}
	for _, t := range []agentTemplate{piTemplate, openCodeTemplate} {
		state, err := t.stateHome()
		if err != nil {
			return err
		}
		src := filepath.Join(state, "config.env")
		dst := t.configPath(home)
		info, err := os.Lstat(src)
		if errors.Is(err, fs.ErrNotExist) || src == dst {
			continue
		}
		if err != nil {
			return err
		}
		if !info.Mode().IsRegular() {
			return fmt.Errorf("%s: expected a regular file", src)
		}
		if err := os.MkdirAll(filepath.Dir(dst), 0700); err != nil {
			return err
		}
		// A hard link preserves permissions and cannot replace an existing destination.
		if err := os.Link(src, dst); err != nil {
			return fmt.Errorf("%s: config migration stopped, source kept: %w", t.cli(), err)
		}
		if err := os.Remove(src); err != nil {
			return err
		}
		fmt.Printf("%s: migrated config.env\n", t.cli())
	}
	return nil
}
