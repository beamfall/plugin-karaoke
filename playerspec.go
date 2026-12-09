package karaoke

import sdk "github.com/beamfall/plugin-sdk"

// keyTempoCapability is the rendering capability a client needs to play a
// karaoke song: the key and tempo option. A client without it refuses
// karaoke plays and still lists the songbook (ADR-0246 §3.2).
const keyTempoCapability = "playerspec-option-key-tempo"

// playerSpecs declares how the player presents a song (ADR-0246), one spec
// per media class. An audio song (MP3+G, UltraStar, LRC or backing) uses the
// audio-track host preset; a karaoke video uses the video preset. Both add
// the key and tempo control, which they require, and the lyrics control and
// tab; the video spec keeps the video preset's tabs and puts lyrics after
// info, where the audio-track preset has it.
func playerSpecs() []sdk.PlayerSpec {
	return []sdk.PlayerSpec{
		{
			SchemaVersion:        sdk.PlayerSpecSchemaVersion,
			ID:                   "song-audio",
			AppliesTo:            &sdk.PlayerSpecAppliesTo{MediaClasses: []string{"audio"}},
			Extends:              "audio-track",
			RequiredCapabilities: []string{keyTempoCapability},
			Transport: &sdk.PlayerSpecTransport{
				Secondary: []string{"favorite", "lyrics", "key-tempo", "up-next", "visualizer", "more"},
			},
			PlaybackOptions: keyTempoOffered(),
		},
		{
			SchemaVersion:        sdk.PlayerSpecSchemaVersion,
			ID:                   "song-video",
			AppliesTo:            &sdk.PlayerSpecAppliesTo{MediaClasses: []string{"video"}},
			Extends:              "video",
			RequiredCapabilities: []string{keyTempoCapability},
			Transport:            &sdk.PlayerSpecTransport{Secondary: []string{"lyrics", "key-tempo"}},
			Sheet: &sdk.PlayerSpecSheet{Tabs: []sdk.PlayerSpecSheetTab{
				{Tab: "info"},
				{Tab: "lyrics", When: "has-lyrics"},
				{Tab: "tech"},
				{Tab: "chapters", When: "has-chapters"},
				{Tab: "items", When: "has-items"},
				{Tab: "audio"},
				{Tab: "subtitles"},
				{Tab: "playback"},
			}},
			PlaybackOptions: keyTempoOffered(),
		},
	}
}

// keyTempoOffered returns playback options that offer key and tempo.
func keyTempoOffered() *sdk.PlayerSpecPlaybackOptions {
	offered := true
	return &sdk.PlayerSpecPlaybackOptions{KeyTempo: &sdk.PlayerSpecOption{Offered: &offered}}
}
