package karaoke

import (
	"strings"
	"testing"
)

func TestExtendedPath(t *testing.T) {
	long := strings.Repeat("a", 250)
	for in, want := range map[string]string{
		`C:\music`:            `C:\music`,
		`C:\` + long:          `\\?\C:\` + long,
		`\\nas\share\` + long: `\\?\UNC\nas\share\` + long,
		`\\?\C:\` + long:      `\\?\C:\` + long,
	} {
		if got := extendedPath(in); got != want {
			t.Errorf("extendedPath(%q) = %q, want %q", in, got, want)
		}
	}
}
