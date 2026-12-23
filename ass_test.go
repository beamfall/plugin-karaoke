package karaoke

import (
	"strings"
	"testing"
	"time"
)

func dialogues(doc string) []string {
	var out []string
	for _, line := range strings.Split(doc, "\n") {
		if strings.HasPrefix(line, "Dialogue: ") {
			out = append(out, line)
		}
	}
	return out
}

func TestRenderASSWordTimed(t *testing.T) {
	lyrics := Lyrics{
		Sync: SyncWord, Title: "Twinkle", Artist: "Trad.",
		Lines: []LyricLine{
			{Start: ms(3000), End: ms(4000), Singer: SingerOne, Text: "Twinkle", Syllables: []Syllable{
				{Start: ms(3000), End: ms(3500), Text: "Twin"},
				{Start: ms(3600), End: ms(4000), Text: "kle"},
			}},
			{Start: ms(4200), End: ms(5000), Singer: SingerTwo, Text: "lit{tle}", Syllables: []Syllable{
				{Start: ms(4200), End: ms(5000), Text: `lit{tle}\N`},
			}},
		},
	}
	doc := RenderASS(lyrics)
	got := dialogues(doc)
	want := []string{
		// Title card over the intro, ending half a lead before the first line.
		`Dialogue: 0,0:00:00.00,0:00:02.25,Title,,0,0,0,,Twinkle\N{\fs40}Trad.`,
		// Shown 1.5s early on the upper row: 1.5s unsung, then fill-wipes with
		// the 0.1s gap between syllables kept.
		`Dialogue: 0,0:00:01.50,0:00:04.00,One,,0,0,330,,{\k150}{\kf50}Twin{\k10}{\kf40}kle`,
		// Second voice on the lower row; markup in the words is neutralized.
		"Dialogue: 0,0:00:02.70,0:00:05.00,Two,,0,0,210,,{\\k150}{\\kf80}lit｛tle｝＼N",
	}
	if strings.Join(got, "\n") != strings.Join(want, "\n") {
		t.Fatalf("dialogues =\n%s\nwant\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
	if !strings.Contains(doc, "PlayResX: 1280\nPlayResY: 720") || RenderASS(lyrics) != doc {
		t.Fatal("canvas missing or output not deterministic")
	}
}

func TestRenderASSMixedTiming(t *testing.T) {
	lyrics, err := ParseASS([]byte(`[Events]
Dialogue: 0,0:00:00.00,0:00:02.00,One,,0,0,0,,{\i1}Plain line
Dialogue: 0,0:00:02.00,0:00:04.00,Two,,0,0,0,,{\kf200}Sung
Dialogue: 0,0:00:04.00,0:00:06.00,One,,0,0,0,,Plain again`))
	if err != nil || lyrics.Sync != SyncWord {
		t.Fatalf("sync=%q err=%v", lyrics.Sync, err)
	}
	got := dialogues(RenderASS(lyrics))
	want := []string{`{\k0}{\k200}Plain line`, `{\k150}{\kf200}Sung`, `{\k150}{\k200}Plain again`}
	if len(got) != len(want) {
		t.Fatalf("dialogues = %v", got)
	}
	for i, suffix := range want {
		if !strings.HasSuffix(got[i], suffix) {
			t.Errorf("dialogue %q should end with %q", got[i], suffix)
		}
	}
}

func TestRenderASSLineTimedAndRows(t *testing.T) {
	lines := []LyricLine{}
	for i := range 3 {
		start := time.Duration(i) * time.Second
		lines = append(lines, LyricLine{Start: start, End: start + 4*time.Second, Singer: SingerBoth, Text: "la",
			Syllables: []Syllable{{Start: start, End: start + 4*time.Second, Text: "la"}}})
	}
	got := dialogues(RenderASS(Lyrics{Sync: SyncLine, Title: "No intro", Lines: lines}))
	want := []string{
		// No title card: the song starts at once. Line-timed lines light whole.
		`Dialogue: 0,0:00:00.00,0:00:04.00,Both,,0,0,330,,{\k0}{\k400}la`,
		`Dialogue: 0,0:00:00.00,0:00:05.00,Both,,0,0,210,,{\k100}{\k400}la`,
		// The third line waits for its row to clear rather than overlap.
		`Dialogue: 0,0:00:04.00,0:00:06.00,Both,,0,0,330,,{\k0}{\k200}la`,
	}
	if strings.Join(got, "\n") != strings.Join(want, "\n") {
		t.Fatalf("dialogues =\n%s\nwant\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
}

func TestRenderASSKeepsOccupiedRowsUntilTheirCurrentLineEnds(t *testing.T) {
	lyrics := Lyrics{Sync: SyncLine, Lines: []LyricLine{
		{Start: ms(2000), End: ms(12000), Text: "First"},
		{Start: ms(3000), End: ms(5000), Text: "Second"},
		{Start: ms(4000), End: ms(6000), Text: "Fully overlapped"},
		{Start: ms(5000), End: ms(8000), Text: "Fourth"},
		{Start: ms(7000), End: ms(13000), Text: "Fifth"},
	}}
	got := dialogues(RenderASS(lyrics))
	if len(got) != 4 {
		t.Fatalf("dialogues = %v, want four visible lines", got)
	}
	if want := `Dialogue: 0,0:00:12.00,0:00:13.00,One,,0,0,330,,{\k0}{\k100}Fifth`; got[3] != want {
		t.Errorf("last line = %q, want %q", got[3], want)
	}
}

func TestAssTime(t *testing.T) {
	for d, want := range map[time.Duration]string{
		0:                                    "0:00:00.00",
		ms(1234):                             "0:00:01.23",
		ms(1235):                             "0:00:01.24",
		time.Hour + 2*time.Minute + ms(3040): "1:02:03.04",
		-time.Second:                         "0:00:00.00",
		time.Duration(1<<63 - 1):             "2562047:47:16.85",
	} {
		if got := assTime(d); got != want {
			t.Errorf("assTime(%v) = %s, want %s", d, got, want)
		}
	}
}

func TestParseASSWordTimedAndDuet(t *testing.T) {
	doc := `[Script Info]
Title: Twinkle Star
; a comment
!: another comment

[V4+ Styles]
Format: Name, Fontname, Fontsize
Style: One,Sans,64

[Events]
Format: Layer, Start, End, Style, Name, MarginL, MarginR, MarginV, Effect, Text
Dialogue: 0,0:00:05.00,0:00:07.00,Both,,0,0,0,,{\k20\kf50}All {\ko30}here, {\K40}now
Dialogue: 0,0:00:01.50,0:00:04.00,One,,0,0,330,,{\k150}{\kf50}Twin{\k10}{\kf40}kle\Nstar
Dialogue: 0,0:00:04.00,0:00:05.00,Default,Two,0,0,210,,{\fs40\kf50}Your\hturn
Dialogue: 0,0:00:04.50,0:00:04.80,One,,0,0,0,,{\k30}
`
	lyrics, err := ParseASS([]byte(doc))
	if err != nil {
		t.Fatalf("ParseASS: %v", err)
	}
	if lyrics.Source != LyricsSourceASS || lyrics.Sync != SyncWord || lyrics.Title != "Twinkle Star" {
		t.Fatalf("meta = %+v", lyrics)
	}
	if len(lyrics.Lines) != 3 {
		t.Fatalf("len(Lines) = %d, want 3: %+v", len(lyrics.Lines), lyrics.Lines)
	}

	l0 := lyrics.Lines[0]
	if l0.Start != ms(3000) || l0.End != ms(4000) || l0.Singer != SingerOne || l0.Text != "Twinkle star" {
		t.Errorf("line 0 = %+v", l0)
	}
	if len(l0.Syllables) != 2 || l0.Syllables[0].Start != ms(3000) || l0.Syllables[0].End != ms(3500) || l0.Syllables[1].Text != "kle star" {
		t.Errorf("line 0 syllables = %+v", l0.Syllables)
	}

	l1 := lyrics.Lines[1]
	if l1.Singer != SingerTwo || l1.Text != "Your turn" || l1.Start != ms(4000) || l1.End != ms(5000) {
		t.Errorf("line 1 = %+v", l1)
	}

	l2 := lyrics.Lines[2]
	if l2.Singer != SingerBoth || l2.Start != ms(5200) || l2.Text != "All here, now" || len(l2.Syllables) != 3 {
		t.Errorf("line 2 = %+v", l2)
	}
}

func TestParseASSBoundsKaraokeToEvent(t *testing.T) {
	const prefix = "Dialogue: 0,0:00:00.00,0:00:02.00,One,,0,0,0,,"
	for _, raw := range []string{`{\k1000}Hello`, `{\kf200}Hello{\ko20}late`, `{\K250}Hello{\k10}late`} {
		lyrics, err := ParseASS([]byte(prefix + raw))
		if err != nil || len(lyrics.Lines) != 1 {
			t.Fatalf("%s: %+v, %v", raw, lyrics, err)
		}
		line := lyrics.Lines[0]
		if line.Text != "Hello" || line.End != 2*time.Second || len(line.Syllables) != 1 || line.Syllables[0].End != line.End {
			t.Errorf("%s: %+v", raw, line)
		}
	}
	if _, err := ParseASS([]byte(prefix + `{\k300}{\k50}late`)); err != ErrNoLyrics {
		t.Errorf("expired event: %v", err)
	}
}

func TestParseASSCumulativeDurationOverflow(t *testing.T) {
	raw := `Dialogue: 0,2000000:00:00.00,2000000:00:02.00,One,,0,0,0,,{\k100}ok` +
		strings.Repeat(`{\k10000000}`, 21000) + "late"
	lyrics, err := ParseASS([]byte(raw))
	if err != nil || len(lyrics.Lines) != 1 {
		t.Fatalf("lines=%d err=%v", len(lyrics.Lines), err)
	}
	line := lyrics.Lines[0]
	if line.Start != 2000000*time.Hour || line.End != line.Start+2*time.Second || line.Text != "ok" || len(line.Syllables) != 1 {
		t.Fatalf("unexpected timeline: %+v", line)
	}
}

func TestParseASSLineTimedAndSSA(t *testing.T) {
	ssa := `[Script Info]
ScriptType: v4.00

[V4 Styles]
Format: Name, Fontname

[Events]
Format: Marked, Start, End, Style, Name, MarginL, MarginR, MarginV, Effect, Text
Dialogue: Marked=0,0:00:01.5,0:00:03.250,Default,,0,0,0,,Plain line, with comma
Dialogue: Marked=0,0:00:04.00,0:00:03.00,Default,,0,0,0,,Clamped end
`
	lyrics, err := ParseASS([]byte(ssa))
	if err != nil {
		t.Fatalf("ParseASS: %v", err)
	}
	if lyrics.Sync != SyncLine || lyrics.Source != LyricsSourceASS {
		t.Fatalf("sync/source = %q/%q", lyrics.Sync, lyrics.Source)
	}
	if len(lyrics.Lines) != 2 {
		t.Fatalf("len(Lines) = %d", len(lyrics.Lines))
	}
	if lyrics.Lines[0].Start != ms(1500) || lyrics.Lines[0].End != ms(3250) || lyrics.Lines[0].Text != "Plain line, with comma" {
		t.Errorf("line 0 = %+v", lyrics.Lines[0])
	}
	if lyrics.Lines[1].End != lyrics.Lines[1].Start {
		t.Errorf("line 1 end not clamped: %+v", lyrics.Lines[1])
	}
}

func TestParseASSErrorsAndEdgeCases(t *testing.T) {
	for _, bad := range []string{
		"",
		"[Script Info]\nTitle: Empty\n",
		"[Events]\nDialogue: 0,bad,0:00:01.00,One,,0,0,0,,hi\n",
		"[Events]\nDialogue: 0,0:00:01.00,0:00:02.00,One,,0,0,0,,   \n",
		"[Events]\nDialogue: 0,0:00:01.00\n",
		"[Events]\nFormat: Layer, Text\nDialogue: 0,no times\n",
	} {
		if _, err := ParseASS([]byte(bad)); err != ErrNoLyrics {
			t.Errorf("ParseASS(%q) err = %v, want ErrNoLyrics", bad, err)
		}
	}

	// Text before \k, unclosed {, negative/huge \k, default format without Format: line.
	edge := "Dialogue: 0,0:00:01.00,0:00:03.00,One,,0,0,0,,Pre {unclosed {\\k-5}a{\\k99999999999999999999}b"
	lyrics, err := ParseASS([]byte(edge))
	if err != nil {
		t.Fatalf("ParseASS edge: %v", err)
	}
	if len(lyrics.Lines) != 1 || len(lyrics.Lines[0].Syllables) != 3 {
		t.Fatalf("edge lines = %+v", lyrics.Lines)
	}
}

func TestParseASSDrawingModeAndUnmatchedBraces(t *testing.T) {
	doc := `[Events]
Format: Layer, Start, End, Style, Name, MarginL, MarginR, MarginV, Effect, Text
Dialogue: 0,0:00:01.00,0:00:02.00,One,,0,0,0,,{\p1}m 0 0 l 100 0 100 100 0 100{\p0}
Dialogue: 0,0:00:02.00,0:00:03.00,One,,0,0,0,,{\pos(10,20)}Hello{\p2}m 0 0 l 10 10{\p0} world
Dialogue: 0,0:00:03.00,0:00:04.00,One,,0,0,0,,{\p1}m 0 0
`
	lyrics, err := ParseASS([]byte(doc))
	if err != nil {
		t.Fatalf("ParseASS: %v", err)
	}
	if len(lyrics.Lines) != 1 || lyrics.Lines[0].Text != "Hello world" {
		t.Fatalf("lines = %+v, want single line %q", lyrics.Lines, "Hello world")
	}

	// Many unmatched '{' characters must stay linear and not stall parsing.
	braces := strings.Repeat("{", 10000) + "hi"
	start := time.Now()
	syllables, hasKaraoke := parseASSText(braces, 0, time.Second)
	if elapsed := time.Since(start); elapsed > 100*time.Millisecond {
		t.Fatalf("parseASSText with 10k unmatched braces took %v", elapsed)
	}
	if hasKaraoke || len(syllables) != 1 || syllables[0].Text != braces {
		t.Fatalf("parseASSText unmatched braces = %+v, %v", syllables, hasKaraoke)
	}
}
