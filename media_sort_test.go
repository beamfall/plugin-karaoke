package karaoke_test

import (
	"slices"
	"strings"
	"testing"

	sdk "github.com/beamfall/plugin-sdk"

	karaoke "github.com/beamfall/plugin-karaoke"
)

// The bundle declares Disc order over brand, disc and track, and the SDK
// accepts the declaration.
func TestBundleDeclaresDiscOrder(t *testing.T) {
	bundle := karaoke.Bundle()
	if err := sdk.ValidateBundle(bundle); err != nil {
		t.Fatalf("ValidateBundle: %v", err)
	}
	if len(bundle.MediaSorts) != 1 {
		t.Fatalf("MediaSorts = %+v, want one Disc order sort", bundle.MediaSorts)
	}
	got := bundle.MediaSorts[0]
	if got.Name != "disc" || !slices.Equal(got.Fields, []string{"brand", "disc-id", "track"}) {
		t.Errorf("MediaSorts[0] = %+v, want disc over brand, disc-id, track", got)
	}
	for _, locale := range []string{"en", "fr"} {
		if strings.TrimSpace(got.Label[locale]) == "" {
			t.Errorf("Disc order has no %q label", locale)
		}
	}
}

// A library sorted by Disc order with the host's rules (each key in turn,
// ignoring case, a blank key trailing, then the name) lists a label's
// discs, then each disc's tracks.
func TestDiscOrderListsBrandThenDiscThenTrack(t *testing.T) {
	keys := karaoke.Bundle().MediaSorts[0].Fields
	names := []string{
		"Queen - Bohemian Rhapsody.mp3",
		"SF001-01 - Oasis - Wonderwall.mp3",
		"SC9001-01 - Abba - Waterloo.mp3",
		"SC8125-03 - Toto - Africa.mp3",
		"CB10045-02 - Adele - Hello.mp3",
		"SC8125-01 - Journey - Faithfully.mp3",
	}
	parser := karaoke.New()
	rows := map[string][]string{}
	for _, name := range names {
		fields := fieldMap(parser.ParseMediaFields("/lib/"+name, sdk.ParseProbe{}))
		for _, key := range keys {
			rows[name] = append(rows[name], strings.ToLower(strings.TrimSpace(fields[key])))
		}
	}
	slices.SortFunc(names, func(a, b string) int {
		for i := range keys {
			x, y := rows[a][i], rows[b][i]
			switch {
			case x == y:
				continue
			case x == "":
				return 1
			case y == "":
				return -1
			}
			return strings.Compare(x, y)
		}
		return strings.Compare(a, b)
	})
	want := []string{
		"CB10045-02 - Adele - Hello.mp3",       // Chartbuster
		"SC8125-01 - Journey - Faithfully.mp3", // Sound Choice, SC8125
		"SC8125-03 - Toto - Africa.mp3",
		"SC9001-01 - Abba - Waterloo.mp3",   // Sound Choice, SC9001
		"SF001-01 - Oasis - Wonderwall.mp3", // Sunfly
		"Queen - Bohemian Rhapsody.mp3",     // no disc: trails
	}
	if !slices.Equal(names, want) {
		t.Errorf("Disc order =\n%v\nwant\n%v\nkeys %v", names, want, rows)
	}
}
