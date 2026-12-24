package karaoke

import (
	"errors"
	"slices"
	"sort"
	"strings"
	"time"
)

// Lyric highlight shapes a client renders. They are the values of the
// "lyrics-sync" Media field and Lyrics.Sync.
const (
	// SyncLine lights one whole line at a time (plain LRC).
	SyncLine = "line"
	// SyncWord wipes each word or syllable as it is sung (enhanced LRC).
	SyncWord = "word"
	// SyncNote wipes each syllable and also carries the sung pitch, so a
	// client can draw a pitch guide and score the singer (UltraStar).
	SyncNote = "note"
	// SyncGraphics means the words are CD+G graphics the client draws from
	// the .cdg sidecar; there is no text timeline.
	SyncGraphics = "graphics"
	// SyncVideo means the words are burned into the picture.
	SyncVideo = "video"
)

// Lyrics sources: where a Lyrics timeline was read from.
const (
	LyricsSourceUltraStar   = "ultrastar"
	LyricsSourceLRC         = "lrc"
	LyricsSourceEmbeddedLRC = "embedded-lrc"
	LyricsSourceASS         = "ass"
)

// NoteKind is an UltraStar note type. LRC syllables carry NoteNone.
type NoteKind string

const (
	NoteNone      NoteKind = ""
	NoteNormal    NoteKind = "normal"
	NoteGolden    NoteKind = "golden"
	NoteFreestyle NoteKind = "freestyle"
	NoteRap       NoteKind = "rap"
	NoteGoldenRap NoteKind = "golden-rap"
)

// Singer values for LyricLine.Singer. A solo song is all SingerOne.
const (
	SingerOne  = 1
	SingerTwo  = 2
	SingerBoth = 3
)

// lastLineHold is how long the last line of a line-timed file stays lit when
// nothing bounds it: an LRC line says when it starts, never when it stops.
const lastLineHold = 3 * time.Second

// lastSyllableHold bounds the final word of a word-timed file the same way.
const lastSyllableHold = time.Second

// ErrNoLyrics reports a file that parsed but carries no sung words.
var ErrNoLyrics = errors.New("karaoke: no timed lyrics")

// Lyrics is one song's timed words, reduced to the neutral shape a client
// needs to highlight them: lines in display order, each with its syllables.
// Times are offsets from the start of the audio, with any file-level offset
// already applied.
type Lyrics struct {
	// Source is one of the LyricsSource* constants.
	Source string
	// Sync is SyncLine, SyncWord, or SyncNote.
	Sync     string
	Title    string
	Artist   string
	Language string
	Lines    []LyricLine
}

// LyricLine is one displayed line. End is when it stops being sung; a client
// clears or advances the line then.
type LyricLine struct {
	Start  time.Duration
	End    time.Duration
	Singer int
	// Text is the line's words joined, trimmed.
	Text      string
	Syllables []Syllable
	// WholeLine lights this line at once even when other lines use word timing.
	WholeLine bool
}

// Syllable is one highlight step. A leading space in Text marks a word
// boundary, so concatenating a line's syllables yields its words. Pitch is the
// UltraStar note (semitones relative to C4) and is meaningful only when Kind
// is not NoteNone.
type Syllable struct {
	Start time.Duration
	End   time.Duration
	Text  string
	Pitch int
	Kind  NoteKind
}

// rawSyllable is the pre-timeline shape both readers produce. end < 0 means
// "unknown — bound it by what follows".
type rawSyllable struct {
	start     time.Duration
	end       time.Duration
	text      string
	pitch     int
	kind      NoteKind
	lineBreak bool
	singer    int
	// lead is how far a line's first syllable starts after the line's own
	// timestamp, where the format has one (LRC).
	lead time.Duration
}

// buildLines groups raw syllables into lines (a lineBreak syllable opens a
// new line, as does a singer change) and fills unknown end times: a syllable
// ends where the next one in its line starts, and a line's last syllable ends
// at the line's end. A line ends at its last explicit end, else where the
// next later line starts, so lines that start together stay lit together,
// else after hold. A break, given in time order, ends whatever is lit then, and
// holds an otherwise open last line until it.
func buildLines(raws []rawSyllable, hold time.Duration, breaks ...time.Duration) []LyricLine {
	var lines []LyricLine
	var cues []time.Duration
	for _, raw := range raws {
		if len(lines) == 0 || raw.lineBreak || lines[len(lines)-1].Singer != raw.singer {
			lines = append(lines, LyricLine{Start: raw.start, End: -1, Singer: raw.singer})
			cues = append(cues, raw.start-raw.lead)
		}
		line := &lines[len(lines)-1]
		line.Syllables = append(line.Syllables, Syllable{
			Start: raw.start, End: raw.end, Text: raw.text, Pitch: raw.pitch, Kind: raw.kind,
		})
	}
	next := nextStarts(lines, cues)
	for i := range lines {
		line := &lines[i]
		var builder strings.Builder
		for k := range line.Syllables {
			syllable := &line.Syllables[k]
			builder.WriteString(syllable.Text)
			b, _ := slices.BinarySearch(breaks, syllable.Start+1)
			stopped := b < len(breaks)
			if syllable.End < 0 {
				switch {
				case k+1 < len(line.Syllables):
					syllable.End = line.Syllables[k+1].Start
				case next[i] >= 0:
					syllable.End = next[i]
				case stopped:
					syllable.End = breaks[b]
				default:
					syllable.End = syllable.Start + hold
				}
				if syllable.End < syllable.Start {
					syllable.End = syllable.Start
				}
			}
			if stopped && syllable.End > breaks[b] {
				syllable.End = breaks[b]
			}
		}
		line.Text = strings.Join(strings.Fields(builder.String()), " ")
		line.End = line.Syllables[len(line.Syllables)-1].End
		for _, syllable := range line.Syllables {
			line.End = max(line.End, syllable.End)
		}
	}
	return lines
}

// nextStarts gives, for each line whose last syllable has no end, the start of
// the first line cued later that begins after that syllable, else -1. Only LRC
// leaves ends open, and its cues are in order. Walking backwards keeps the
// later lines that can still be an answer on a stack, so a hostile file cannot
// make this quadratic.
func nextStarts(lines []LyricLine, cues []time.Duration) []time.Duration {
	next := make([]time.Duration, len(lines))
	var stack []time.Duration // starts, latest first and nearest last
	later := len(lines)
	for i := len(lines) - 1; i >= 0; i-- {
		for later > 0 && cues[later-1] > cues[i] {
			later--
			start := lines[later].Start
			for len(stack) > 0 && stack[len(stack)-1] <= start {
				stack = stack[:len(stack)-1]
			}
			stack = append(stack, start)
		}
		next[i] = -1
		last := lines[i].Syllables[len(lines[i].Syllables)-1]
		if last.End >= 0 {
			continue
		}
		if n := sort.Search(len(stack), func(k int) bool { return stack[k] <= last.Start }); n > 0 {
			next[i] = stack[n-1]
		}
	}
	return next
}
