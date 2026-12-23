package karaoke

import sdk "github.com/beamfall/plugin-sdk"

// fileManagementSpec declares the Karaoke library naming presets, companion
// sidecars, tag writeback mappings, and disk hygiene rules.
func fileManagementSpec() *sdk.FileManagementSpec {
	return &sdk.FileManagementSpec{
		StorageBacked:  true,
		FolderUnitMode: "dedicated-media-dir",
		Presets: []sdk.NamingPresetSpec{
			{
				ID:          "artist-folders",
				DisplayName: sdk.LocaleString{"en": "Artist Folders", "fr": "Dossiers par artiste"},
				Template:    "{media.artist}/{media.artist} - {title}[ (Disc={media.disc-id})][ (Track={media.track|pad:2})][ (Brand={media.brand})].{ext}",
				Default:     true,
			},
			{
				ID:          "kj-standard-sat",
				DisplayName: sdk.LocaleString{"en": "KJ Standard (SAT)", "fr": "Standard KJ (SAT)"},
				Template:    "[Disc={media.disc-id} - ][Track={media.track|pad:2} - ]{media.artist} - {title}[ (Brand={media.brand})].{ext}",
			},
			{
				ID:          "brand-disc-tree",
				DisplayName: sdk.LocaleString{"en": "Brand & Disc Tree", "fr": "Arborescence label et disque"},
				Template:    "[Brand={media.brand}/][Disc={media.disc-id}/][Track={media.track|pad:2} - ]{media.artist} - {title}.{ext}",
			},
			{
				ID:          "ultrastar-folder",
				DisplayName: sdk.LocaleString{"en": "UltraStar Folder", "fr": "Dossier UltraStar"},
				Template:    "{media.artist} - {title}/{media.artist} - {title}[ (Disc={media.disc-id})][ (Track={media.track|pad:2})][ (Brand={media.brand})].{ext}",
			},
		},
		CompanionSidecars: []sdk.CompanionSidecarSpec{
			{
				Kind:            "interactive",
				MatchMode:       "stem-exact",
				Extensions:      []string{extCDG},
				RenameWithMedia: true,
			},
			{
				Kind:            "lyrics",
				MatchMode:       "stem-exact",
				Extensions:      []string{extLRC, extASS, extSSA},
				RenameWithMedia: true,
			},
			{
				Kind:            "interactive",
				MatchMode:       "header-referenced",
				Extensions:      []string{extTXT},
				RenameWithMedia: true,
				RewritePaths:    true,
			},
			{
				Kind:            "interactive",
				MatchMode:       "archive-internal",
				Extensions:      []string{"zip"},
				RenameWithMedia: true,
			},
		},
		TagWriteback: &sdk.TagWritebackSpec{
			Formats: []string{"id3v2", "vorbis", "mp4", "lrc-sidecar"},
			FieldMappings: []sdk.TagFieldMappingSpec{
				{
					Source:     "title",
					FormatKeys: map[string]string{"id3v2": "TIT2", "vorbis": "TITLE", "mp4": "©nam", "lrc-sidecar": "ti"},
					MultiValue: "first",
					Writable:   true,
				},
				{
					Source:     "media.artist",
					FormatKeys: map[string]string{"id3v2": "TPE1", "vorbis": "ARTIST", "mp4": "©ART", "lrc-sidecar": "ar"},
					MultiValue: "first",
					Writable:   true,
				},
				{
					Source:     "media.disc-id",
					FormatKeys: map[string]string{"id3v2": "TALB", "vorbis": "ALBUM", "mp4": "©alb", "lrc-sidecar": "al"},
					MultiValue: "first",
					Writable:   true,
				},
				{
					Source:     "media.track",
					FormatKeys: map[string]string{"id3v2": "TRCK", "vorbis": "TRACKNUMBER", "mp4": "trkn"},
					MultiValue: "first",
					Writable:   true,
				},
				{
					Source:     "media.brand",
					FormatKeys: map[string]string{"id3v2": "TPUB", "vorbis": "ORGANIZATION", "mp4": "----:com.apple.iTunes:LABEL"},
					MultiValue: "first",
					Writable:   true,
				},
				{
					Source:     "media.genre",
					FormatKeys: map[string]string{"id3v2": "TCON", "vorbis": "GENRE", "mp4": "©gen"},
					MultiValue: "join-semicolon",
					Writable:   true,
				},
				{
					Source:     "media.language",
					FormatKeys: map[string]string{"id3v2": "TLAN", "vorbis": "LANGUAGE", "mp4": "----:com.apple.iTunes:LANGUAGE"},
					MultiValue: "first",
					Writable:   true,
				},
			},
		},
		HygieneRules: &sdk.DiskHygieneSpec{
			FlagUnmatchedSidecars: true,
		},
	}
}
