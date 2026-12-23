package karaoke_test

import (
	"math"
	"strconv"
	"testing"

	sdk "github.com/beamfall/plugin-sdk"
	"github.com/beamfall/plugin-sdk/filetemplate"
	"github.com/beamfall/plugin-sdk/sdktest"

	karaoke "github.com/beamfall/plugin-karaoke"
)

func TestFileManagementConformance(t *testing.T) {
	bundle := karaoke.Bundle()
	if err := sdk.ValidateBundle(bundle); err != nil {
		t.Fatalf("sdk.ValidateBundle: %v", err)
	}

	sdktest.RunFileManagementConformance(t, bundle, []sdktest.FileManagementFixture{
		{
			Name:     "artist-folders with disc, track, and brand",
			PresetID: "artist-folders",
			Context: filetemplate.Context{
				Title: "Africa",
				Ext:   "mp3",
				MediaFields: map[string]string{
					"artist":  "Toto",
					"disc-id": "SC8125",
					"track":   "3",
					"brand":   "Sound Choice",
				},
			},
			WantPath: "Toto/Toto - Africa (Disc=SC8125) (Track=03) (Brand=Sound Choice).mp3",
		},
		{
			Name:     "artist-folders disc without track",
			PresetID: "artist-folders",
			Context: filetemplate.Context{
				Title: "Africa",
				Ext:   "mp3",
				MediaFields: map[string]string{
					"artist":  "Toto",
					"disc-id": "SC8125",
				},
			},
			WantPath: "Toto/Toto - Africa (Disc=SC8125).mp3",
		},
		{
			Name:     "artist-folders optional blocks collapse",
			PresetID: "artist-folders",
			Context: filetemplate.Context{
				Title: "Hello",
				Ext:   "mp3",
				MediaFields: map[string]string{
					"artist": "Adele",
				},
			},
			WantPath: "Adele/Adele - Hello.mp3",
		},
		{
			Name:     "artist-folders missing required artist",
			PresetID: "artist-folders",
			Context: filetemplate.Context{
				Title: "Mystery",
				Ext:   "mp3",
			},
			WantPath:            "- Mystery.mp3",
			WantMissingRequired: true,
		},
		{
			Name:     "kj-standard-sat with disc, track, and brand",
			PresetID: "kj-standard-sat",
			Context: filetemplate.Context{
				Title: "Africa",
				Ext:   "mp3",
				MediaFields: map[string]string{
					"artist":  "Toto",
					"disc-id": "SC8125",
					"track":   "3",
					"brand":   "Sound Choice",
				},
			},
			WantPath: "Disc=SC8125 - Track=03 - Toto - Africa (Brand=Sound Choice).mp3",
		},
		{
			Name:     "kj-standard-sat disc without track",
			PresetID: "kj-standard-sat",
			Context: filetemplate.Context{
				Title: "Africa",
				Ext:   "mp3",
				MediaFields: map[string]string{
					"artist":  "Toto",
					"disc-id": "SC8125",
				},
			},
			WantPath: "Disc=SC8125 - Toto - Africa.mp3",
		},
		{
			Name:     "kj-standard-sat without disc or brand",
			PresetID: "kj-standard-sat",
			Context: filetemplate.Context{
				Title: "Waterloo",
				Ext:   "mp3",
				MediaFields: map[string]string{
					"artist": "ABBA",
				},
			},
			WantPath: "ABBA - Waterloo.mp3",
		},
		{
			Name:     "brand-disc-tree full hierarchy",
			PresetID: "brand-disc-tree",
			Context: filetemplate.Context{
				Title: "Wonderwall",
				Ext:   "mp3",
				MediaFields: map[string]string{
					"brand":   "Sunfly",
					"disc-id": "SF001",
					"track":   "7",
					"artist":  "Oasis",
				},
			},
			WantPath: "Brand=Sunfly/Disc=SF001/Track=07 - Oasis - Wonderwall.mp3",
		},
		{
			Name:     "brand-disc-tree without brand",
			PresetID: "brand-disc-tree",
			Context: filetemplate.Context{
				Title: "Don't Go Breaking My Heart",
				Ext:   "mp3",
				MediaFields: map[string]string{
					"disc-id": "ZZK123",
					"track":   "1",
					"artist":  "Elton John & Kiki Dee",
				},
			},
			WantPath: "Disc=ZZK123/Track=01 - Elton John & Kiki Dee - Don't Go Breaking My Heart.mp3",
		},
		{
			Name:     "ultrastar-folder with disc, track, and brand",
			PresetID: "ultrastar-folder",
			Context: filetemplate.Context{
				Title: "Bohemian Rhapsody",
				Ext:   "mp3",
				MediaFields: map[string]string{
					"artist":  "Queen",
					"disc-id": "KV104",
					"track":   "2",
					"brand":   "Karaoke Version",
				},
			},
			WantPath: "Queen - Bohemian Rhapsody/Queen - Bohemian Rhapsody (Disc=KV104) (Track=02) (Brand=Karaoke Version).mp3",
		},
		{
			Name:     "ultrastar-folder dedicated song directory",
			PresetID: "ultrastar-folder",
			Context: filetemplate.Context{
				Title: "Bohemian Rhapsody",
				Ext:   "mp3",
				MediaFields: map[string]string{
					"artist": "Queen",
				},
			},
			WantPath: "Queen - Bohemian Rhapsody/Queen - Bohemian Rhapsody.mp3",
		},
	})
}

func TestFileManagementPresetRoundTripParse(t *testing.T) {
	bundle := karaoke.Bundle()
	presets := make(map[string]sdk.NamingPresetSpec, len(bundle.FileManagement.Presets))
	for _, p := range bundle.FileManagement.Presets {
		presets[p.ID] = p
	}

	ctx := filetemplate.Context{
		Title: "Africa",
		Ext:   "mp3",
		MediaFields: map[string]string{
			"artist":  "Toto",
			"disc-id": "SC8125",
			"track":   "3",
			"brand":   "Sound Choice",
		},
	}

	p := karaoke.New()
	for _, presetID := range []string{"artist-folders", "kj-standard-sat", "brand-disc-tree", "ultrastar-folder"} {
		t.Run(presetID, func(t *testing.T) {
			tmpl, err := filetemplate.Parse(presets[presetID].Template)
			if err != nil {
				t.Fatalf("Parse(%q): %v", presetID, err)
			}
			rendered := tmpl.Render(ctx)
			if rendered.MissingRequired {
				t.Fatalf("unexpected MissingRequired: %v", rendered.MissingTokens)
			}
			fullPath := "/lib/" + rendered.Path
			parsed, ok := p.Parse(fullPath, sdk.ParseProbe{})
			if !ok {
				t.Fatalf("Parse(%q) returned ok=false", fullPath)
			}
			if parsed.Title != "Africa" {
				t.Errorf("Title = %q, want Africa", parsed.Title)
			}
			if parsed.Index != 3 {
				t.Errorf("Index = %d, want 3", parsed.Index)
			}
			fields := fieldMap(p.ParseMediaFields(fullPath, sdk.ParseProbe{}))
			if fields["artist"] != "Toto" {
				t.Errorf("artist = %q, want Toto", fields["artist"])
			}
			if fields["disc-id"] != "SC8125" {
				t.Errorf("disc-id = %q, want SC8125", fields["disc-id"])
			}
			if fields["track"] != "03" {
				t.Errorf("track = %q, want 03", fields["track"])
			}
			if fields["brand"] != "Sound Choice" {
				t.Errorf("brand = %q, want Sound Choice", fields["brand"])
			}
		})
	}

	for _, tc := range []struct {
		disc, track, brand string
		index              int
	}{
		{"ZZK123", "03", "Indie Karaoke Co", 3},
		{"UB40", "1000", "", 1000},
		{"ZZK123", strconv.Itoa(math.MaxInt), "", math.MaxInt},
		{"ZZK123", "", "Indie", 0},
		{"ZZK123", "", "", 0},
		{"SC8125", "03", "Custom Karaoke", 3},
		{"", "", "Indie_Karaoke Co", 0},
		{"", "", "", 0},
	} {
		for _, preset := range bundle.FileManagement.Presets {
			t.Run(preset.ID+"/"+tc.disc+"-"+tc.track+"-"+tc.brand, func(t *testing.T) {
				tmpl, err := filetemplate.Parse(preset.Template)
				if err != nil {
					t.Fatalf("Parse: %v", err)
				}
				rendered := tmpl.Render(filetemplate.Context{
					Title: "123 - Live (UB40)",
					Ext:   "mp3",
					MediaFields: map[string]string{
						"artist":  "UB40",
						"disc-id": tc.disc,
						"track":   tc.track,
						"brand":   tc.brand,
					},
				})
				fullPath := "/lib/" + rendered.Path
				parsed, ok := p.Parse(fullPath, sdk.ParseProbe{})
				if !ok || parsed.Index != tc.index || parsed.Title != "123 - Live (UB40)" {
					t.Fatalf("Parse(%q) = %+v ok=%v", fullPath, parsed, ok)
				}
				fields := fieldMap(p.ParseMediaFields(fullPath, sdk.ParseProbe{}))
				if fields["artist"] != "UB40" || fields["disc-id"] != tc.disc || fields["track"] != tc.track || fields["brand"] != tc.brand {
					t.Fatalf("%q fields = %v, want UB40 and %+v", fullPath, fields, tc)
				}
			})
		}
	}
}
