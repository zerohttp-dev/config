package config

import (
	"fmt"
	"os"
	"runtime"
)

// checkConfigFilePermissions rejects config files that are accessible to users
// other than the owner. Windows synthesizes file modes, so the check is
// skipped there.
func checkConfigFilePermissions(path string) error {
	if runtime.GOOS == "windows" {
		return nil
	}
	info, err := os.Stat(path) //nolint:gosec // the caller chose the config path to check
	if err != nil {
		return fmt.Errorf("stat config file %q: %w", path, err)
	}
	if mode := info.Mode().Perm(); mode&0o077 != 0 {
		return fmt.Errorf("config file %q has mode %#o; group and other permissions must be unset", path, mode)
	}
	return nil
}
