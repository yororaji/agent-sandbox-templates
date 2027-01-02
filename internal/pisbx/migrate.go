package pisbx

import (
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
)

// MigrateConfigs moves only the two host configuration files.
func MigrateConfigs(out io.Writer) error {
	home, err := os.UserHomeDir()
	if err != nil {
		return fmt.Errorf("set HOME to your home directory and retry: %w", err)
	}
	moved := false
	for _, t := range []agentTemplate{piTemplate, openCodeTemplate} {
		state, err := t.stateHome()
		if err != nil {
			return fmt.Errorf("%s: check the state directory override and retry: %w", t.cli(), err)
		}
		src := filepath.Join(state, "config.env")
		dst := t.configPath(home)
		info, err := os.Lstat(src)
		if errors.Is(err, fs.ErrNotExist) {
			continue
		}
		if err != nil {
			return fmt.Errorf("check the source path and permissions, then retry: %w", err)
		}
		if !info.Mode().IsRegular() {
			return fmt.Errorf("%s: restore config.env as a regular file and retry", src)
		}
		if src == dst {
			continue
		}
		if err := os.MkdirAll(filepath.Dir(dst), 0700); err != nil {
			return fmt.Errorf("check the destination directory and permissions, then retry: %w", err)
		}
		// A hard link preserves permissions and cannot replace an existing destination.
		if err := os.Link(src, dst); err != nil {
			if errors.Is(err, fs.ErrExist) {
				return fmt.Errorf("destination exists. Compare the files privately, move the unwanted copy aside and retry: %w", err)
			}
			return fmt.Errorf("source kept, check permissions and hard link support on the same filesystem, then retry: %w", err)
		}
		if err := os.Remove(src); err != nil {
			return fmt.Errorf("linked config to %s but could not remove the source. Verify the destination, move %s aside and retry: %w", dst, src, err)
		}
		moved = true
		fmt.Fprintf(out, "%s: migrated config.env\n", t.cli())
	}
	if !moved {
		fmt.Fprintln(out, "SKIP: no legacy configuration to migrate")
	}
	return nil
}
