//go:build !unix && !windows

package karaoke

import "os"

// Skip sidecars where safe directory-relative opens are unavailable.
func openFolder(string) (*os.File, error)          { return nil, os.ErrInvalid }
func openChild(*os.File, string) (*os.File, error) { return nil, os.ErrInvalid }
