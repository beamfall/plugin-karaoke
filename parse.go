package karaoke

import (
	"fmt"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"

	sdk "github.com/beamfall/plugin-sdk"
)

// PluginID must match the bundle's ID — scan resolves the parser through the
// Library's plugin binding.
const PluginID = "karaoke"

// Media classes: the conventional "class" Media field values, one per kind of
// karaoke song. A song's class says where its words come from.
const (
	// ClassUltraStar is audio (or video) with an UltraStar .txt: timed,
	// pitched syllables.
	ClassUltraStar = "ultrastar"
	// ClassCDG is MP3+G: audio with a .cdg graphics sidecar.
	ClassCDG = "cdg"
	// ClassVideo is a karaoke video with the words in the picture.
	ClassVideo = "video"
	// ClassLRC is audio with LRC timed lyrics, as a sidecar or embedded in
	// the file's lyrics tag.
	ClassLRC = "lrc"
	// ClassBacking is an instrumental with no timed words found.
	ClassBacking = "backing"
)

// Media field values for "vocals" and "singers".
const (
	VocalsGuide = "guide"
	SingersDuet = "duet"
)

// Parser implements the scan seams for karaoke libraries.
type Parser struct{}

var (
	_ sdk.FilenameParser   = (*Parser)(nil)
	_ sdk.MediaFieldParser = (*Parser)(nil)
)

// New returns a ready Parser.
func New() *Parser { return &Parser{} }

// videoExtensions are containers whose video stream is a picture to show. An
// MP3 or M4A with cover art also probes HasVideo, so the stream alone does not
// make a song a karaoke video.
var videoExtensions = map[string]bool{
	"mp4": true, "m4v": true, "mkv": true, "webm": true, "avi": true, "mov": true,
	"mpg": true, "mpeg": true, "vob": true, "ts": true, "wmv": true, "flv": true,
}

// sidecarExtensions are never songs themselves.
var sidecarExtensions = map[string]bool{extCDG: true, extLRC: true, extTXT: true, extASS: true, extSSA: true}

// knownBrands maps the disc-ID prefixes of widely distributed karaoke labels
// to the label name. An unknown prefix still yields a disc-id, just no brand.
var knownBrands = map[string]string{
	"SC":  "Sound Choice",
	"SF":  "Sunfly",
	"CB":  "Chartbuster",
	"PHM": "Pop Hits Monthly",
	"THM": "Top Hits Monthly",
	"SBI": "SBI Karaoke",
	"DK":  "DK Karaoke",
	"KV":  "Karaoke Version",
	"ZM":  "Zoom Karaoke",
	"LG":  "Legend Karaoke",
	"MM":  "Music Maestro",
	"SG":  "Sweet Georgia Brown",
	"PR":  "Priddis",
	"EK":  "Easy Karaoke",
	"MRH": "Mr. Entertainer",
}

// knownBrandNames maps lowercased canonical brand names back to their canonical
// form so trailing parenthesized brand markers produced by naming presets
// round-trip cleanly without stripping unrelated title parentheticals.
var knownBrandNames = func() map[string]string {
	m := make(map[string]string, len(knownBrands))
	for _, name := range knownBrands {
		m[strings.ToLower(name)] = name
	}
	return m
}()

var (
	// Keep the separator compact: "SC8125-03 - Artist - Title" carries a
	// disc and track, but "UB40 - 123 - Live" starts with an artist.
	reDiscTrackPrefix = regexp.MustCompile(`(?i)^([A-Z]{2,6}) ?(\d{2,6}[A-Z]?)[-. ](\d+) *- +(.+)$`)
	// A bare disc ID: a folder name or an album tag ("SC8125", "SF 001").
	reDiscID = regexp.MustCompile(`(?i)^([A-Z]{2,6}) ?-?(\d{2,6}[A-Z]?)$`)
	// Trailing parenthesized "(SC8125-03)" produced by compact disc-track presets.
	reParenDiscTrack = regexp.MustCompile(`(?i)^([A-Z]{2,6}) ?-?(\d{2,6}[A-Z]?)-(\d+)$`)
	// "03 - Artist - Title" inside a disc folder.
	reLeadingTrack = regexp.MustCompile(`^(\d+) *[-.] +(.+)$`)
	// Bracketed karaoke markers in a title or file name.
	reMarker = regexp.MustCompile(`(?i)\s*[\(\[]\s*(karaoke(?: version)?|karaoke video|instrumental(?: version)?|with (?:lead |guide )?vocals?|vocal(?: guide)?|guide vocals?|duet(?: version)?|mp3\+?g|cdg|hd|in the style of ([^\)\]]+)|originally performed by ([^\)\]]+)|as made famous by ([^\)\]]+))\s*[\)\]]`)
	// A label's tag: "[KRG Karaoke]", "(Sunfly Karaoke)", "[German Karaoke]".
	reLabelTag = regexp.MustCompile(`(?i)\s*[\(\[]\s*([^\(\)\[\]]{1,24}?)\s+karaoke\s*[\)\]]`)
	// A trailing " - Karaoke" / " - Karaoke Version".
	reKaraokeSuffix = regexp.MustCompile(`(?i)\s+-\s+karaoke(?: version)?$`)
)

// song is everything one parse derives about a file, computed once per hook
// call and shared by Parse and ParseMediaFields.
type song struct {
	title, artist, discID, brand string
	class, sync, language, genre string
	vocals, singers, key         string
	track, year                  int
	bpm                          float64
	// lyrics is the text timeline for the ultrastar and lrc classes.
	lyrics *Lyrics
	// graphicsPath is the .cdg sidecar for the cdg class.
	graphicsPath string
}

// Parse derives the best-guess ParsedMedia for one karaoke file. Sources, most
// trusted first: an UltraStar .txt header, the file's own tags, LRC [ti]/[ar]
// tags, then the file name. ok is false for a sidecar file itself and for a
// file no title can be derived for.
//
// Mapping onto the domain-agnostic seam: Title is the song title, Class the
// song's karaoke class, Year the release year when known, Index the track on
// its karaoke disc when a disc ID was found. Each song is its own Media, so
// PartGroup is never set.
func (p *Parser) Parse(path string, probe sdk.ParseProbe) (sdk.ParsedMedia, bool) {
	s, ok := analyze(path, probe)
	if !ok {
		return sdk.ParsedMedia{}, false
	}
	return sdk.ParsedMedia{Title: s.title, Class: s.class, Year: s.year, Index: s.track}, true
}

// ParseMediaFields derives the karaoke text Media fields declared in the
// bundle: artist, disc-id, track, brand, language, genre, vocals, singers,
// lyrics-sync, bpm, year, and key.
func (p *Parser) ParseMediaFields(path string, probe sdk.ParseProbe) []sdk.ParsedTextField {
	s, ok := analyze(path, probe)
	if !ok {
		return nil
	}
	var fields []sdk.ParsedTextField
	add := func(name, value string) {
		if value = strings.TrimSpace(value); value != "" {
			fields = append(fields, sdk.ParsedTextField{Name: name, Text: value})
		}
	}
	add("artist", s.artist)
	add("disc-id", s.discID)
	if s.track > 0 {
		add("track", fmt.Sprintf("%02d", s.track))
	}
	add("brand", s.brand)
	add("language", s.language)
	add("genre", s.genre)
	add("vocals", s.vocals)
	add("singers", s.singers)
	add("lyrics-sync", s.sync)
	// The SDK stores parsed media fields as text. Pad only the integer
	// part so fractional tempos retain precision and sort numerically.
	if s.bpm > 0 && s.bpm < 10000 {
		value := strconv.FormatFloat(s.bpm, 'f', -1, 64)
		whole, _, _ := strings.Cut(value, ".")
		add("bpm", strings.Repeat("0", 4-len(whole))+value)
	}
	if s.year > 0 {
		add("year", strconv.Itoa(s.year))
	}
	add("key", s.key)
	return fields
}

// TimedLyrics returns the song's timed words for on-screen highlighting: the
// UltraStar notes, else the LRC sidecar, else LRC text embedded in the file's
// lyrics tag. ok is false for CD+G, video, and backing tracks, whose words
// are not text. It is an optional parser method a Core consumer discovers
// through its own interface, keeping lyric formats inside the plugin.
func (p *Parser) TimedLyrics(path string, probe sdk.ParseProbe) (Lyrics, bool) {
	s, ok := analyze(path, probe)
	if !ok || s.lyrics == nil {
		return Lyrics{}, false
	}
	return *s.lyrics, true
}

// ComposedPicture says how a server can compose a picture for a song that has
// none of its own, so every client plays it as an ordinary video with the
// words on screen:
//
//   - CD+G: graphicsPath is the .cdg sidecar, which the server decodes as the
//     picture.
//   - UltraStar or LRC: timedText is an ASS document (RenderASS) the server
//     burns over a plain background.
//
// ok is false for a song with no sidecar words (a backing track, or a
// karaoke video, which already has its picture) and for a sidecar file. It
// reads sidecars only: a server composes ahead of playback with no probe, so
// LRC embedded in tags is not composed. It is an optional parser method a Core
// consumer discovers through its own interface, so it uses only basic types.
func (p *Parser) ComposedPicture(path string) (graphicsPath, timedText string, ok bool) {
	s, ok := analyze(path, sdk.ParseProbe{})
	if !ok {
		return "", "", false
	}
	switch {
	case s.class == ClassCDG && s.graphicsPath != "":
		return s.graphicsPath, "", true
	case s.lyrics != nil:
		return "", RenderASS(*s.lyrics), true
	}
	return "", "", false
}

func analyze(path string, probe sdk.ParseProbe) (song, bool) {
	ext := extension(path)
	if sidecarExtensions[ext] {
		return song{}, false
	}
	found := findSidecars(path)
	if found.ultraStarVideo {
		// The #VIDEO of an UltraStar song is part of that song, which its
		// audio file already represents.
		return song{}, false
	}
	tags := probe.Tags
	var s song

	// Class and highlight shape, from where the words live.
	lrc := found.lrc
	if lrc == nil {
		if parsed, ok := embeddedLRC(tags); ok {
			lrc = &parsed
		}
	}
	switch {
	case found.ultraStar != nil:
		s.class, s.sync = ClassUltraStar, SyncNote
		s.lyrics = &found.ultraStar.Lyrics
	case found.cdg:
		s.class, s.sync = ClassCDG, SyncGraphics
		s.graphicsPath = found.cdgPath
	case probe.HasVideo && videoExtensions[ext]:
		s.class, s.sync = ClassVideo, SyncVideo
	case found.ass != nil:
		s.class, s.sync = ClassLRC, found.ass.Sync
		s.lyrics = found.ass
		if hasSecondSinger(s.lyrics.Lines) {
			s.singers = SingersDuet
		}
	case lrc != nil:
		s.class, s.sync = ClassLRC, lrc.Lyrics.Sync
		s.lyrics = &lrc.Lyrics
		if hasSecondSinger(s.lyrics.Lines) {
			s.singers = SingersDuet
		}
	default:
		s.class = ClassBacking
	}

	// The file name, read for disc, track, artist, and title.
	name := fromFileName(path)

	if us := found.ultraStar; us != nil {
		s.title, s.artist = us.Title, us.Artist
		s.language, s.genre, s.key, s.year, s.bpm = us.Language, us.Genre, us.Key, us.Year, us.BPM
		if us.Duet {
			s.singers = SingersDuet
		}
	}
	s.title = firstNonEmpty(s.title, tags["title"])
	s.artist = firstNonEmpty(s.artist, tags["artist"], tags["album_artist"])
	if found.ass != nil {
		s.title = firstNonEmpty(s.title, found.ass.Title)
		s.artist = firstNonEmpty(s.artist, found.ass.Artist)
	}
	if lrc != nil {
		s.title = firstNonEmpty(s.title, lrc.Title)
		s.artist = firstNonEmpty(s.artist, lrc.Artist)
	}
	s.title = firstNonEmpty(s.title, name.title)
	s.artist = firstNonEmpty(s.artist, name.artist)

	// Markers in the chosen title ("(In the Style of X)", "[Vocal Guide]")
	// clean it and carry facts of their own.
	title, marks := stripMarkers(s.title)
	s.title = title
	s.artist = firstNonEmpty(s.artist, marks.styleOf, name.marks.styleOf)
	if artist, artistMarks := stripMarkers(s.artist); artist != "" {
		s.artist = artist
		marks.merge(artistMarks)
	}
	marks.merge(name.marks)
	if marks.vocals {
		s.vocals = VocalsGuide
	}
	if marks.duet {
		s.singers = SingersDuet
	}

	// A track number means something only on a disc: the album tag names
	// the disc when the file name does not. LRC writeback uses [al:].
	s.discID, s.track = name.discID, name.track
	if s.discID == "" {
		s.discID = discID(tags["album"])
	}
	if s.discID == "" && lrc != nil {
		s.discID = discID(lrc.Album)
	}
	if n, ok := tagTrack(tags["track"]); ok && s.track == 0 {
		s.track = n
	}
	if s.discID == "" {
		s.track = 0
	}
	if prefix := discPrefix(s.discID); prefix != "" {
		s.brand = knownBrands[prefix]
	}
	tagBrand := firstNonEmpty(
		tags["TPUB"],
		tags["ORGANIZATION"],
		tags["----:com.apple.iTunes:LABEL"],
		tags["publisher"],
		tags["organization"],
		tags["label"],
	)
	s.brand = firstNonEmpty(tagBrand, name.presetBrand, s.brand, marks.brand)

	if s.year == 0 {
		s.year = tagYear(firstNonEmpty(tags["date"], tags["year"], tags["originaldate"]))
	}
	if s.bpm <= 0 {
		if bpm, ok := ultraStarNumber(tags["bpm"]); ok && bpm > 0 {
			s.bpm = bpm
		}
	}
	s.language = firstNonEmpty(s.language, tags["language"], marks.language)
	s.genre = firstNonEmpty(s.genre, tags["genre"])
	s.key = firstNonEmpty(s.key, tags["key"], tags["initialkey"], tags["tkey"])

	if s.title == "" {
		return song{}, false
	}
	return s, true
}

func hasSecondSinger(lines []LyricLine) bool {
	for _, line := range lines {
		if line.Singer == SingerTwo || line.Singer == SingerBoth {
			return true
		}
	}
	return false
}

// nameFacts is what a file name (and its disc folder) says.
type nameFacts struct {
	title, artist, discID string
	presetBrand           string
	track                 int
	marks                 markers
}

// fromFileName reads "SC8125-03 - Artist - Title", "03 - Artist - Title" in a
// disc folder ("SC8125/"), "Artist - Title", or a bare title. Underscores
// count as spaces. A name with no " - " is a title. Known limitation: a file
// named "Title - Artist" reads backwards — the order is not knowable from the
// name alone, and "Artist - Title" is the dominant convention. Tags and
// sidecars win when present.
func fromFileName(path string) nameFacts {
	var facts nameFacts
	stem := strings.TrimSuffix(filepath.Base(path), filepath.Ext(path))
	// Read explicit preset labels before generic markers such as "(X Karaoke)".
	if i := strings.LastIndex(stem, " (Brand="); i >= 0 && strings.HasSuffix(stem, ")") {
		facts.presetBrand = strings.TrimSpace(stem[i+len(" (Brand=") : len(stem)-1])
		stem = stem[:i]
	}
	stem = strings.Join(strings.Fields(strings.ReplaceAll(stem, "_", " ")), " ")
	stem = reKaraokeSuffix.ReplaceAllString(stem, "")

	// The SAT preset delimits the disc so even unknown codes are distinct
	// from artist names such as UB40 when no track number is available.
	prefix, rest, separated := strings.Cut(stem, " - ")
	if code, marked := strings.CutPrefix(prefix, "Disc="); separated && marked {
		facts.discID = discID(code)
	} else if separated && strings.HasPrefix(prefix, "(") && strings.HasSuffix(prefix, ")") && strings.Contains(rest, " - ") {
		facts.discID = discID(prefix[1 : len(prefix)-1])
	}
	if facts.discID != "" {
		stem = rest
	} else {
		// Only marked tree folders carry metadata without a track. An
		// unmarked parent can be an artist (UB40) or a library root.
		dir := filepath.Dir(path)
		if code, ok := strings.CutPrefix(filepath.Base(dir), "Disc="); ok {
			facts.discID = discID(code)
			dir = filepath.Dir(dir)
		}
		if label, ok := strings.CutPrefix(filepath.Base(dir), "Brand="); ok && facts.presetBrand == "" {
			facts.presetBrand = label
		}
	}
	if facts.discID != "" {
		// A numeric artist such as 311 can also precede a hyphenated title.
		if number, tail, ok := strings.Cut(stem, " - "); ok && strings.HasPrefix(number, "Track=") {
			if n, valid := tagTrack(strings.TrimPrefix(number, "Track=")); valid {
				facts.track = n
				stem = tail
			}
		}
	} else if m := discMatch(reDiscTrackPrefix, stem); m != nil {
		if n, valid := tagTrack(m[3]); valid {
			facts.discID = strings.ToUpper(m[1] + m[2])
			facts.track = n
			stem = m[4]
		}
	} else if folder := discID(filepath.Base(filepath.Dir(path))); folder != "" {
		if m := reLeadingTrack.FindStringSubmatch(stem); m != nil {
			if n, valid := tagTrack(m[1]); valid {
				facts.discID = folder
				facts.track = n
				stem = m[2]
			}
		}
	}

	stem, facts.marks = stripMarkers(stem)
	if facts.discID == "" {
		var brand string
		stem, facts.discID, facts.track, brand = stripTrailingMeta(stem)
		facts.marks.brand = firstNonEmpty(facts.marks.brand, brand)
	}
	if artist, title, ok := strings.Cut(stem, " - "); ok {
		facts.artist, facts.title = strings.TrimSpace(artist), strings.TrimSpace(title)
	} else {
		facts.title = strings.TrimSpace(stem)
	}
	return facts
}

// Read at most one disc group. Anything before it belongs to the title,
// even if it also looks like metadata (for example "Song (UB40)").
func stripTrailingMeta(stem string) (cleaned, parsedDisc string, track int, brand string) {
	if rest, inner, ok := trailingGroup(stem); ok {
		if brand = knownBrandNames[strings.ToLower(inner)]; brand != "" {
			stem = rest
		}
	}
	// Legacy names can have an unmarked label after the disc. Keep that
	// text in place while looking for a compact or paired disc and track.
	for end := len(stem); end > 0; {
		rest, inner, ok := trailingGroup(stem[:end])
		if !ok {
			break
		}
		if m := discMatch(reParenDiscTrack, inner); m != nil {
			if n, valid := tagTrack(m[3]); valid {
				return rest + stem[end:], strings.ToUpper(m[1] + m[2]), n, brand
			}
		}
		if n, valid := tagTrack(strings.TrimPrefix(inner, "Track=")); valid {
			if title, group, paired := trailingGroup(rest); paired {
				if id := discID(strings.TrimPrefix(group, "Disc=")); id != "" {
					return title + stem[end:], id, n, brand
				}
			}
		}
		if end == len(stem) {
			code, marked := strings.CutPrefix(inner, "Disc=")
			if id := discID(code); id != "" && (marked || knownBrands[discPrefix(id)] != "") {
				return rest, id, 0, brand
			}
		}
		end = len(rest)
	}
	return stem, "", 0, brand
}

func trailingGroup(s string) (rest, inner string, ok bool) {
	i := strings.LastIndex(s, " (")
	if i < 0 || !strings.HasSuffix(s, ")") {
		return "", "", false
	}
	return s[:i], strings.TrimSpace(s[i+2 : len(s)-1]), true
}

// tagLanguages are label-tag words that name the song's language rather
// than its label ("[German Karaoke]").
var tagLanguages = map[string]bool{
	"chinese": true, "dutch": true, "english": true, "filipino": true, "french": true,
	"german": true, "greek": true, "hindi": true, "italian": true, "japanese": true,
	"korean": true, "polish": true, "portuguese": true, "russian": true, "spanish": true,
	"swedish": true, "tagalog": true, "turkish": true,
}

// markers are the facts bracketed karaoke markers carry.
type markers struct {
	vocals, duet    bool
	styleOf         string
	brand, language string
}

func (m *markers) merge(other markers) {
	m.vocals = m.vocals || other.vocals
	m.duet = m.duet || other.duet
	if m.styleOf == "" {
		m.styleOf = other.styleOf
	}
	m.brand = firstNonEmpty(m.brand, other.brand)
	m.language = firstNonEmpty(m.language, other.language)
}

// stripMarkers removes bracketed karaoke markers from s and reports them.
func stripMarkers(s string) (string, markers) {
	var m markers
	cleaned := reMarker.ReplaceAllStringFunc(s, func(match string) string {
		sub := reMarker.FindStringSubmatch(match)
		label := strings.ToLower(sub[1])
		styleOf := strings.TrimSpace(firstNonEmpty(sub[2], sub[3], sub[4]))
		switch {
		case styleOf != "":
			// The rest of the label is an artist name, which can hold "vocal".
		case strings.Contains(label, "vocal"):
			m.vocals = true
		case strings.HasPrefix(label, "duet"):
			m.duet = true
		}
		if m.styleOf == "" {
			m.styleOf = styleOf
		}
		return ""
	})
	cleaned = reLabelTag.ReplaceAllStringFunc(cleaned, func(match string) string {
		label := strings.TrimSpace(reLabelTag.FindStringSubmatch(match)[1])
		switch {
		case tagLanguages[strings.ToLower(label)]:
			m.language = firstNonEmpty(m.language, label)
		case m.brand == "":
			m.brand = firstNonEmpty(knownBrands[strings.ToUpper(label)], label)
		}
		return ""
	})
	cleaned = reKaraokeSuffix.ReplaceAllString(cleaned, "")
	return strings.Join(strings.Fields(cleaned), " "), m
}

// discID normalizes a bare disc ID ("SC 8125", "SC-8125" → "SC8125"); "" when
// s is not one.
func discID(s string) string {
	m := discMatch(reDiscID, strings.TrimSpace(s))
	if m == nil {
		return ""
	}
	return strings.ToUpper(m[1] + m[2])
}

// discMatch matches a disc-ID pattern. An ID that is not all capitals must
// carry a known label's prefix, so "Vol 12", "Disc 01" or "NOW 90s" stays an
// ordinary name.
func discMatch(re *regexp.Regexp, s string) []string {
	m := re.FindStringSubmatch(s)
	if m == nil {
		return nil
	}
	if prefix := strings.ToUpper(m[1]); (m[1] != prefix || m[2] != strings.ToUpper(m[2])) && knownBrands[prefix] == "" {
		return nil
	}
	return m
}

// discPrefix is the leading capital letters of a normalized disc ID
// ("SC8125" → "SC").
func discPrefix(id string) string {
	for i := 0; i < len(id); i++ {
		if id[i] < 'A' || id[i] > 'Z' {
			return id[:i]
		}
	}
	return id
}

// embeddedLRC reads LRC text from a lyrics tag (FFmpeg exposes ID3 USLT as
// "lyrics" or "lyrics-<lang>"). Plain unsynchronized lyrics are not LRC. Keys
// are tried in sorted order so the choice is deterministic.
func embeddedLRC(tags map[string]string) (LRC, bool) {
	var keys []string
	for key := range tags {
		if key == "lyrics" || strings.HasPrefix(key, "lyrics-") {
			keys = append(keys, key)
		}
	}
	sort.Strings(keys)
	for _, key := range keys {
		if lrc, err := ParseLRC([]byte(tags[key])); err == nil {
			lrc.Lyrics.Source = LyricsSourceEmbeddedLRC
			return lrc, true
		}
	}
	return LRC{}, false
}

// tagTrack reads "5" or "5/12".
func tagTrack(raw string) (int, bool) {
	track, _, _ := strings.Cut(strings.TrimSpace(raw), "/")
	n, err := strconv.Atoi(strings.TrimSpace(track))
	return n, err == nil && n > 0
}

// tagYear reads the year from "1999", "1999-05-01", or "1999-05".
func tagYear(raw string) int {
	raw = strings.TrimSpace(raw)
	if len(raw) < 4 {
		return 0
	}
	year, err := strconv.Atoi(raw[:4])
	if err != nil || year < 1000 {
		return 0
	}
	return year
}

func extension(path string) string {
	return strings.ToLower(strings.TrimPrefix(filepath.Ext(path), "."))
}

func firstNonEmpty(values ...string) string {
	for _, v := range values {
		if v = strings.TrimSpace(v); v != "" {
			return v
		}
	}
	return ""
}
