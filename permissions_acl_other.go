//go:build !darwin

package config

import "os"

// checkConfigFileACL is a no-op where the platform's ACLs are reflected in the
// mode bits or no ACL mechanism is available to inspect. macOS stores ACLs
// separately from the mode bits and is checked in permissions_acl_darwin.go.
func checkConfigFileACL(string, os.FileInfo) error { return nil }
