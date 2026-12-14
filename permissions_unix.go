//go:build unix

package config

import (
	"fmt"
	"os"
	"syscall"
)

// checkConfigFileOwner rejects a config file that the current non-root user
// does not own. A file owned by another user could be replaced without this
// process noticing, and secrets should be owned by the account that reads
// them. Root keeps access to configs owned by deployment accounts.
func checkConfigFileOwner(path string, info os.FileInfo) error {
	if os.Geteuid() == 0 {
		return nil
	}
	stat, ok := info.Sys().(*syscall.Stat_t)
	if !ok {
		return nil
	}
	if int(stat.Uid) != os.Geteuid() {
		return fmt.Errorf("config file %q is owned by uid %d; the file must be owned by the current user", displayPath(path), stat.Uid)
	}
	return nil
}
