//go:build !unix

package config

import "os"

// checkConfigFileOwner is a no-op on platforms without Unix ownership. Windows
// skips the mode check entirely, and the remaining targets do not expose a
// portable owner ID.
func checkConfigFileOwner(string, os.FileInfo) error {
	return nil
}
