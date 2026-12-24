package karaoke_test

import (
	"slices"
	"sort"
	"testing"

	sdk "github.com/beamfall/plugin-sdk"

	karaoke "github.com/beamfall/plugin-karaoke"
)

// An operator's fix to a song's disc, track or brand is locked, so a rescan
// that reads the file name again never undoes it.
func TestBundleLocksDiscTrackAndBrand(t *testing.T) {
	lockable := karaoke.Bundle().LockableMediaFields
	for _, key := range []string{
		"title", "media.artist", "media.disc-id", "media.track",
		"media.brand", "media.language", "media.genre", "media.vocals", "media.singers",
	} {
		if !slices.Contains(lockable, key) {
			t.Errorf("LockableMediaFields = %v, want it to contain %q", lockable, key)
		}
	}
}

// Brand, disc and track are the songbook's disc-order keys: each is a
// sortable text field labeled in English and French.
func TestBundleDiscOrderFieldsSort(t *testing.T) {
	fields := map[string]sdk.FieldSpec{}
	for _, field := range karaoke.Bundle().MediaFields {
		fields[field.Name] = field
	}
	for _, name := range []string{"brand", "disc-id", "track"} {
		field, ok := fields[name]
		if !ok {
			t.Errorf("media field %q is not declared", name)
			continue
		}
		if field.Type != "text" || !field.Sortable {
			t.Errorf("media field %q: type %q sortable %v, want sortable text", name, field.Type, field.Sortable)
		}
		for _, tag := range []string{"en", "fr"} {
			if field.Label[tag] == "" {
				t.Errorf("media field %q has no %s label", name, tag)
			}
		}
	}
	if got := fields["track"].Label["en"]; got != "Track" {
		t.Errorf("track label = %q, want Track", got)
	}
}

// The bundle validates and declares the multi-field Disc order sort over the
// brand, disc and track fields, in that key order.
func TestBundleDeclaresDiscOrderSort(t *testing.T) {
	bundle := karaoke.Bundle()
	if err := sdk.ValidateBundle(bundle); err != nil {
		t.Fatalf("ValidateBundle: %v", err)
	}
	if len(bundle.MediaSorts) != 1 {
		t.Fatalf("MediaSorts = %v, want exactly disc-order", bundle.MediaSorts)
	}
	got := bundle.MediaSorts[0]
	if got.Name != "disc-order" || got.Label["en"] != "Disc order" ||
		got.Label["fr"] != "Ordre des disques" ||
		!slices.Equal(got.Fields, []string{"brand", "disc-id", "track"}) {
		t.Errorf("media sort = %+v, want disc-order / Disc order / brand, disc-id, track", got)
	}
}

// The track field mirrors the parsed Index ordinal, wherever the disc ID came
// from, and is absent when no disc names it.
func TestTrackMirrorsDiscOrdinal(t *testing.T) {
	cases := []struct {
		name, path string
		tags       map[string]string
		index      int
		track      string
	}{
		{name: "disc and track in the file name", path: "/lib/SC8125-07 - Toto - Africa.mp3", index: 7, track: "07"},
		{name: "track inside a disc folder", path: "/lib/SC8125/12 - Toto - Rosanna.mp3", index: 12, track: "12"},
		{name: "album and track tags", path: "/lib/Toto - Hold the Line.mp3",
			tags: map[string]string{"album": "SF 001", "track": "5/12"}, index: 5, track: "05"},
		{name: "a track number without a disc", path: "/lib/03 - Toto - Africa.mp3"},
	}
	parser := karaoke.New()
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			probe := sdk.ParseProbe{Tags: c.tags}
			media, ok := parser.Parse(c.path, probe)
			if !ok {
				t.Fatal("Parse ok = false")
			}
			track := fieldMap(parser.ParseMediaFields(c.path, probe))["track"]
			if media.Index != c.index || track != c.track {
				t.Fatalf("Index %d track %q, want %d %q", media.Index, track, c.index, c.track)
			}
		})
	}
}

// The two-digit track text sorts in disc order: track 2 before track 10.
func TestTrackTextSortsInDiscOrder(t *testing.T) {
	parser := karaoke.New()
	var tracks []string
	for _, name := range []string{"SC8125-10 - A - Ten.mp3", "SC8125-02 - B - Two.mp3", "SC8125-1 - C - One.mp3"} {
		tracks = append(tracks, fieldMap(parser.ParseMediaFields("/lib/"+name, sdk.ParseProbe{}))["track"])
	}
	sort.Strings(tracks)
	if want := []string{"01", "02", "10"}; !slices.Equal(tracks, want) {
		t.Fatalf("sorted tracks = %v, want %v", tracks, want)
	}
}

func TestBundleHomeRows(t *testing.T) {
	bundle := karaoke.Bundle()
	if err := sdk.ValidateBundle(bundle); err != nil {
		t.Fatalf("ValidateBundle: %v", err)
	}
	if len(bundle.HomeRows) == 0 || len(bundle.HomeRows) > sdk.MaxHomeRows {
		t.Fatalf("HomeRows len = %d, want 1..%d", len(bundle.HomeRows), sdk.MaxHomeRows)
	}
	suggested := 0
	for _, row := range bundle.HomeRows {
		if row.Suggested {
			suggested++
		}
		if row.Title["en"] == "" || row.Title["fr"] == "" {
			t.Errorf("home row %q missing en/fr title: %v", row.ID, row.Title)
		}
	}
	if suggested == 0 || suggested > sdk.MaxSuggestedHomeRows {
		t.Errorf("Suggested home rows = %d, want 1..%d", suggested, sdk.MaxSuggestedHomeRows)
	}
}

func TestBundleSongDetailLayout(t *testing.T) {
	bundle := karaoke.Bundle()
	if err := sdk.ValidateBundle(bundle); err != nil {
		t.Fatalf("ValidateBundle: %v", err)
	}
	var detail *sdk.LayoutSpec
	for i := range bundle.Layouts {
		if bundle.Layouts[i].Role == "detail" {
			detail = &bundle.Layouts[i]
			break
		}
	}
	if detail == nil {
		t.Fatal("missing detail layout in Bundle.Layouts")
	}
	if detail.ID != "song-detail" || detail.Archetype != "item" {
		t.Errorf("detail layout = {ID:%q Archetype:%q}, want song-detail / item", detail.ID, detail.Archetype)
	}
	if len(detail.Sections) == 0 {
		t.Fatal("detail layout has no sections")
	}
	info := detail.Sections[0]
	if info.Kind != "info" || info.Source.Kind != "entity-media" {
		t.Errorf("detail info section = %+v, want kind=info source=entity-media", info)
	}
	if info.Title["en"] == "" || info.Title["fr"] == "" {
		t.Errorf("detail info section missing en/fr title: %v", info.Title)
	}
}
