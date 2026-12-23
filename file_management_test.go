package karaoke_test

import (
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
			Name:     "artist-folders with disc and track",
			PresetID: "artist-folders",
			Context: filetemplate.Context{
				Title: "Africa",
				Ext:   "mp3",
				MediaFields: map[string]string{
					"artist":  "Toto",
					"disc-id": "SC8125",
					"track":   "3",
				},
			},
			WantPath: "Toto/Toto - Africa (SC8125-03).mp3",
		},
		{
			Name:     "artist-folders optional disc collapses",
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
			Name:     "kj-standard-sat with disc and track",
			PresetID: "kj-standard-sat",
			Context: filetemplate.Context{
				Title: "Africa",
				Ext:   "mp3",
				MediaFields: map[string]string{
					"artist":  "Toto",
					"disc-id": "SC8125",
					"track":   "3",
				},
			},
			WantPath: "SC8125-03 - Toto - Africa.mp3",
		},
		{
			Name:     "kj-standard-sat without disc",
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
			WantPath: "Sunfly/SF001/07 - Oasis - Wonderwall.mp3",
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
			WantPath: "ZZK123/01 - Elton John & Kiki Dee - Don't Go Breaking My Heart.mp3",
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
