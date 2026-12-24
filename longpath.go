package karaoke

import "strings"

// extendedPath gives a long, absolute, cleaned Windows path the prefix that
// lifts the MAX_PATH limit. Short paths are left alone.
func extendedPath(abs string) string {
	switch {
	case len(abs) < 248 || strings.HasPrefix(abs, `\\?\`):
		return abs
	case strings.HasPrefix(abs, `\\`):
		return `\\?\UNC\` + abs[2:]
	default:
		return `\\?\` + abs
	}
}
