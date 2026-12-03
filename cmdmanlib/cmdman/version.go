package cmdman

import "github.com/ngicks/cmdman/cmdmanlib/internal/libver"

// Version returns the release-controlled version of the cmdmanlib module.
//
// The constant itself lives in an internal package at a fixed path so the
// release tool can rewrite it; this accessor exposes it to other modules.
func Version() string {
	return libver.Version
}
