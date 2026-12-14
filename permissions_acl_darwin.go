//go:build darwin

package config

import (
	"fmt"
	"os"
	"os/exec"
	"os/user"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
)

// checkConfigFileACL rejects a config file whose macOS ACL grants access to a
// principal other than the file owner. Mode bits do not include ACLs, so a
// 0600 file can still be readable by everyone. The check fails closed when the
// ACLs cannot be inspected.
func checkConfigFileACL(path string, info os.FileInfo) error {
	resolved, err := filepath.EvalSymlinks(path)
	if err != nil {
		return fmt.Errorf("resolve config file %q for ACL check: %w", displayPath(path), err)
	}
	command := exec.Command("/bin/ls", "-led", "--", resolved) //nolint:gosec // fixed binary; the config path is passed as an argument, not through a shell
	command.Env = []string{"LC_ALL=C"}
	output, err := command.Output()
	if err != nil {
		return fmt.Errorf("inspect ACLs of config file %q: %w", displayPath(path), err)
	}

	lines := strings.Split(string(output), "\n")
	if len(lines) == 0 || strings.TrimSpace(lines[0]) == "" {
		return fmt.Errorf("inspect ACLs of config file %q: empty output", displayPath(path))
	}
	owner := configFileOwnerName(info)
	for _, line := range lines[1:] {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		index, entry, ok := strings.Cut(line, ": ")
		if !ok || !allDigits(index) {
			continue
		}
		if subject, _, ok := strings.Cut(entry, " deny "); ok && subject != "" {
			continue
		}
		subject, permissions, ok := strings.Cut(entry, " allow ")
		if !ok || strings.TrimSpace(permissions) == "" {
			return fmt.Errorf("inspect ACLs of config file %q: unrecognized ACL entry", displayPath(path))
		}
		if owner != "" && subject == "user:"+owner {
			continue
		}
		return fmt.Errorf("config file %q has an ACL entry that grants access to a group or another user", displayPath(path))
	}
	return nil
}

// configFileOwnerName returns the owner name that ls prints in ACL entries. An
// empty name makes the ACL check reject every allow entry.
func configFileOwnerName(info os.FileInfo) string {
	stat, ok := info.Sys().(*syscall.Stat_t)
	if !ok {
		return ""
	}
	owner, err := user.LookupId(strconv.FormatUint(uint64(stat.Uid), 10))
	if err != nil {
		return ""
	}
	return owner.Username
}

func allDigits(value string) bool {
	if value == "" {
		return false
	}
	for i := 0; i < len(value); i++ {
		if value[i] < '0' || value[i] > '9' {
			return false
		}
	}
	return true
}
