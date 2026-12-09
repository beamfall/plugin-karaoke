# player-spec Specification

## Purpose

The Player Specs this plugin declares, which tell core and the clients how the player presents its Media (ADR-0246).

## Requirements

### Requirement: The bundle declares its Player Spec

This plugin SHALL declare Player Specs (`song-audio` and `song-video`) with `schemaVersion` 1 and an explicit `requiredCapabilities`: one spec per media class. An audio song (MP3+G, UltraStar, LRC or backing) extends `audio-track`; a karaoke video extends `video`. Both add the key and tempo control, offer the key-tempo option and list `playerspec-option-key-tempo` in `requiredCapabilities`, and carry the lyrics control and tab. The specs SHALL pass the plugin-sdk validator with no diagnostics.

#### Scenario: Sing to an audio song

- **WHEN** a client resolves the Player Spec for an audio karaoke song
- **THEN** the player offers the key and tempo control, and the lyrics control and tab when the song has lyrics

#### Scenario: Sing to a karaoke video

- **WHEN** a client resolves the Player Spec for a karaoke video
- **THEN** the player uses the video stage and offers the key and tempo control, and the lyrics control and tab when the song has lyrics

#### Scenario: Client without key and tempo

- **WHEN** a client that does not render the key-tempo option opens a karaoke song
- **THEN** core refuses the play for that client and the songbook still lists the song
