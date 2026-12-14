package config

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"runtime"
)

// checkConfigFilePermissions rejects config files that are accessible to users
// other than the owner. It checks the mode bits, macOS ACLs, and, on Unix, the
// file owner. POSIX ACLs on other systems are reflected in the group mode bits,
// so the mode check covers them. Windows synthesizes file modes, so the check
// is skipped there. A missing file is left for the config reader to report.
func checkConfigFilePermissions(path string) error {
	if runtime.GOOS == "windows" {
		return nil
	}
	info, err := os.Stat(path) //nolint:gosec // the caller chose the config path to check
	if err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			return nil
		}
		return fmt.Errorf("stat config file %q: %w", displayPath(path), redactPathError(err, path))
	}
	if info.IsDir() {
		// Let the config reader report the directory error.
		return nil
	}
	if mode := info.Mode().Perm(); mode&0o077 != 0 {
		return fmt.Errorf("config file %q has mode %#o; group and other permissions must be unset", displayPath(path), mode)
	}
	if err := checkConfigFileACL(path, info); err != nil {
		return err
	}
	if err := checkConfigFileOwner(path, info); err != nil {
		return err
	}
	return nil
}
