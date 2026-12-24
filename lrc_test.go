package karaoke

import (
	"errors"
	"reflect"
	"strings"
	"testing"
	"time"
)

func ms(n int) time.Duration { return time.Duration(n) * time.Millisecond }

func lineSummary(lines []LyricLine) []string {
	out := make([]string, len(lines))
	for i, line := range lines {
		out[i] = line.Start.String() + "-" + line.End.String() + " " + line.Text
	}
	return out
}

func TestParseLRCLineTimed(t *testing.T) {
	lrc, err := ParseLRC([]byte("\xEF\xBB\xBF[ar: Adele ]\r\n[ti:Hello]\r\n[offset:+500]\r\n" +
		"[00:05.00]Hello, it's me\r\n" +
		"[00:05.00]Bonjour, c'est moi\r\n" + // translation at the same time: dropped
		"[00:09.5]I was wondering\r\n" +
		"[00:20.00]\r\n" + // blank: ends the previous line (instrumental break)
		"[00:30.000][01:00.00]M: Chorus line\r\n"))
	if err != nil {
		t.Fatal(err)
	}
	if lrc.Artist != "Adele" || lrc.Title != "Hello" || lrc.Offset != ms(500) || lrc.WordTimed {
		t.Fatalf("tags = %+v", lrc)
	}
	if lrc.Lyrics.Sync != SyncLine || lrc.Lyrics.Source != LyricsSourceLRC {
		t.Fatalf("sync/source = %q/%q", lrc.Lyrics.Sync, lrc.Lyrics.Source)
	}
	want := []string{
		"4.5s-9s Hello, it's me",
		"9s-19.5s I was wondering",
		"29.5s-59.5s Chorus line",
		"59.5s-1m2.5s Chorus line",
	}
	if got := lineSummary(lrc.Lyrics.Lines); !reflect.DeepEqual(got, want) {
		t.Fatalf("lines =\n%q\nwant\n%q", got, want)
	}
}

func TestParseLRCWordTimed(t *testing.T) {
	lrc, err := ParseLRC([]byte("[00:01.00]<00:01.00>Twin<00:01.50>kle <00:02.00>twin<00:02.50>kle<00:03.20>\n" +
		"[00:04.00]<00:04.00>lit<00:04.40>tle <00:05.00>star\n"))
	if err != nil {
		t.Fatal(err)
	}
	if !lrc.WordTimed || lrc.Lyrics.Sync != SyncWord {
		t.Fatalf("WordTimed = %v sync %q", lrc.WordTimed, lrc.Lyrics.Sync)
	}
	first := lrc.Lyrics.Lines[0]
	if first.Text != "Twinkle twinkle" {
		t.Fatalf("text = %q", first.Text)
	}
	gotTexts := []string{}
	for _, s := range first.Syllables {
		gotTexts = append(gotTexts, s.Text)
	}
	if !reflect.DeepEqual(gotTexts, []string{"Twin", "kle", " twin", "kle"}) {
		t.Fatalf("syllables = %q", gotTexts)
	}
	// A trailing empty word tag ends the last word.
	if last := first.Syllables[3]; last.Start != ms(2500) || last.End != ms(3200) || first.End != ms(3200) {
		t.Fatalf("last syllable = %+v line end %v", last, first.End)
	}
	if mid := first.Syllables[1]; mid.End != ms(2000) {
		t.Fatalf("syllable end = %v, want next start", mid.End)
	}
	// The final word of the file is held lastSyllableHold.
	second := lrc.Lyrics.Lines[1]
	if end := second.Syllables[2].End; end != ms(5000)+lastSyllableHold {
		t.Fatalf("final hold = %v", end)
	}
}

func TestParseLRCRepeatMovesWordTags(t *testing.T) {
	lrc, err := ParseLRC([]byte("[00:10.00][00:40.00]<00:10.00>Na <00:10.50>na\n"))
	if err != nil {
		t.Fatal(err)
	}
	if got := lrc.Lyrics.Lines[1].Syllables[1].Start; got != ms(40500) {
		t.Fatalf("repeated word tag = %v, want 40.5s", got)
	}
}

func TestParseLRCRejects(t *testing.T) {
	for name, input := range map[string]string{
		"empty":            "",
		"tags only":        "[ar:Adele]\n[ti:Hello]\n",
		"plain lyrics":     "Hello, it's me\nI was wondering\n",
		"seconds over 59":  "[00:61.00]nope\n",
		"blank lines only": "[00:01.00]\n[00:02.00]  \n",
	} {
		if _, err := ParseLRC([]byte(input)); !errors.Is(err, ErrNoLyrics) {
			t.Errorf("%s: err = %v, want ErrNoLyrics", name, err)
		}
	}
}

func TestParseLRCNegativeOffsetAndLegacyEncoding(t *testing.T) {
	// "Café" in Windows-1252, and an offset that pushes the start below zero.
	lrc, err := ParseLRC([]byte("[offset:-250]\n[00:00.00]Caf\xe9\n"))
	if err != nil {
		t.Fatal(err)
	}
	line := lrc.Lyrics.Lines[0]
	if line.Text != "Café" || line.Start != ms(250) {
		t.Fatalf("line = %+v", line)
	}
	lrc, err = ParseLRC([]byte("[offset:5000]\n[00:01.00]early\n"))
	if err != nil || lrc.Lyrics.Lines[0].Start != 0 {
		t.Fatalf("clamped start = %v err %v", lrc.Lyrics.Lines[0].Start, err)
	}
}

func TestParseLRCAmbiguousLegacyText(t *testing.T) {
	for raw, want := range map[string]string{
		"tr\xe8s tr\xe8s":                  "très très",
		"\xe7a va, \xe7a va":               "ça va, ça va",
		"Fr\xe8re, tr\xe8s, \xe7a va":      "Frère, très, ça va",
		"It\x92s John\x92s":                "It’s John’s",
		"don\x92t stop believin\x92":       "don’t stop believin’",
		"gro\xdfe gro\xdfe":                "große große",
		"A\xc0B A\xc0B":                    "AÀB AÀB",
		"d\xe9j\xe0 vu, d\xe9j\xe0 vu":     "déjà vu, déjà vu",
		"\xa4\xa4\xa4\xe5":                 "中文",    // Big5; GBK would yield いゅ.
		"\xa4\xa4\xa4\xe5\xb0\xea\xbb\x79": "中文國語",  // Big5 with two more pairs also valid as GBK Han.
		"\xd6\xd0\xce\xc4":                 "中文",    // GBK
		"\xb1\xb1\xbe\xa9":                 "北京",    // GBK
		"\x89\xb9\x8a\x79ABC":              "音楽ABC", // Shift-JIS
		"\x8a\x79\x92\x73":                 "楽痴",    // 79 is a trail, not an ASCII word before 92.
		"\x93\x8c\x8b\x9eA\xc0B":           "東京AﾀB",
		"A\xdfBC\x93\x8c\x8b\x9e":          "AﾟBC東京",
		"\x93\x8c\x8b\x9eA\x92s":           "東京A痴",
		"A\x92s\x93\x8c\x8b\x9e":           "A痴東京",
		"\x93\x8cA\x92s\x8b\x9e":           "東A痴京",
		"\x93\x8c\x8b\x9eA\x92nB":          "東京A地B",
		"A\x92nB\x93\x8c\x8b\x9e":          "A地B東京",
		"A\xe8sB\x93\x8c\x8b\x9e":          "A鑚B東京",
		"A\x92s\x93\x8c\x8b\x9eA\x92nB":    "A痴東京A地B",
	} {
		lrc, err := ParseLRC([]byte("[00:01.00]" + raw + "\n"))
		if err != nil || len(lrc.Lyrics.Lines) != 1 || lrc.Lyrics.Lines[0].Text != want {
			t.Errorf("%x: got %+v, %v; want %q", raw, lrc.Lyrics.Lines, err, want)
		}
	}
}

func TestParseLRCUTF16(t *testing.T) {
	// "[00:01.00]Hi" as UTF-16LE with BOM.
	data := []byte{0xFF, 0xFE}
	for _, r := range "[00:01.00]Hi\n" {
		data = append(data, byte(r), 0)
	}
	lrc, err := ParseLRC(data)
	if err != nil || lrc.Lyrics.Lines[0].Text != "Hi" {
		t.Fatalf("lrc = %+v err %v", lrc, err)
	}
}

func TestLRCTimestamp(t *testing.T) {
	for input, want := range map[string]time.Duration{
		"01:02":     ms(62000),
		"01:02.5":   ms(62500),
		"01:02.05":  ms(62050),
		"01:02.005": ms(62005),
		"01:02:50":  ms(62500),
		" 00:00.00": 0,
	} {
		if got, ok := lrcTimestamp(input); !ok || got != want {
			t.Errorf("lrcTimestamp(%q) = %v, %v; want %v", input, got, ok, want)
		}
	}
	for _, input := range []string{"", "ar", "1:x", "00:60", "a:00", "00:00.x", "1234567890:00"} {
		if _, ok := lrcTimestamp(input); ok {
			t.Errorf("lrcTimestamp(%q) accepted", input)
		}
	}
}

func TestParseLRCOffsetClampKeepsLines(t *testing.T) {
	lrc, err := ParseLRC([]byte("[offset:+5000]\n[00:01.00]one\n[00:02.00]two\n[00:03.00]three\n[00:10.00]four\n"))
	if err != nil {
		t.Fatal(err)
	}
	got := []string{}
	for _, line := range lrc.Lyrics.Lines {
		got = append(got, line.Text)
	}
	if !reflect.DeepEqual(got, []string{"one", "two", "three", "four"}) {
		t.Fatalf("lines = %q: clamped lines must not read as translations", got)
	}
}

// A line of "<" characters closed by one ">" used to be rescanned for each "<",
// so a 1 MiB sidecar took tens of seconds to parse. The scan must stay linear,
// and a timestamp after stray "<" characters must still be found.
func TestParseLRCStrayAngleBracketsAreLinear(t *testing.T) {
	input := "[00:01.00]" + strings.Repeat("<", 400_000) + ">word\n"
	started := time.Now()
	lrc, err := ParseLRC([]byte(input))
	if elapsed := time.Since(started); elapsed > time.Second {
		t.Fatalf("ParseLRC took %v on a line of stray \"<\"", elapsed)
	}
	if err != nil || len(lrc.Lyrics.Lines) != 1 {
		t.Fatalf("ParseLRC = %v, %v; want one line", lrc.Lyrics.Lines, err)
	}

	lrc, err = ParseLRC([]byte("[00:01.00]<a <b<00:02.00>c\n"))
	if err != nil || !lrc.WordTimed {
		t.Fatalf("a timestamp after stray \"<\" must still be a word tag: %+v, %v", lrc, err)
	}
	if got := lrc.Lyrics.Lines[0].Syllables[1].Start; got != ms(2000) {
		t.Fatalf("word tag start = %v, want 2s", got)
	}
}

// Every stamp repeats every word tag, so a small file could expand into
// stamps*tags syllables (gigabytes) and take the server down.
func TestParseLRCRepeatExpansionIsBounded(t *testing.T) {
	const n = 20_000 // about 400 KB of input, 400 million syllables unbounded
	input := strings.Repeat("[00:01.00]", n) + strings.Repeat("<00:01.00>a", n)
	if _, err := ParseLRC([]byte(input)); err == nil {
		t.Fatal("ParseLRC accepted a file that expands past the syllable limit")
	}
	// A normal chorus repeat is unaffected.
	if _, err := ParseLRC([]byte("[00:10.00][00:40.00]<00:10.00>Na <00:10.50>na\n")); err != nil {
		t.Fatal(err)
	}
}

// An [offset:] too large for a Duration used to overflow and wrap into an
// unrelated shift; a huge positive offset must clamp every line to zero like
// any other offset past the line's start.
func TestParseLRCHugeOffsetDoesNotOverflow(t *testing.T) {
	for _, offset := range []string{"+10000000000000", "+9223372036854775807", "-10000000000000"} {
		lrc, err := ParseLRC([]byte("[offset:" + offset + "]\n[00:01.00]one\n[00:02.00]two\n"))
		if err != nil {
			t.Fatalf("offset %s: %v", offset, err)
		}
		first := lrc.Lyrics.Lines[0].Start
		if strings.HasPrefix(offset, "-") {
			if first < time.Hour {
				t.Errorf("offset %s: first line starts at %v, want a large positive delay", offset, first)
			}
			continue
		}
		if first != 0 || lrc.Lyrics.Lines[1].Start != 0 {
			t.Errorf("offset %s: lines start at %v and %v, want both clamped to 0", offset, first, lrc.Lyrics.Lines[1].Start)
		}
	}
}

func TestParseLRCBreakEndsEachSinger(t *testing.T) {
	for _, tc := range []struct {
		name, voices string
		ends         []time.Duration
	}{
		{"simultaneous", "[00:05]M: Lead\n[00:05]F: Harmony\n", []time.Duration{6 * time.Second, 6 * time.Second}},
		{"staggered", "[00:04]F: Harmony\n[00:05]M: Lead\n", []time.Duration{5 * time.Second, 6 * time.Second}},
		{"explicit ends", "[00:04]D: Together<00:05>\n[00:05]F: Harmony<00:08>\n", []time.Duration{5 * time.Second, 6 * time.Second}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			lrc, err := ParseLRC([]byte(tc.voices + "[00:06]\n[00:09]\n[00:20]M: Return\n"))
			if err != nil {
				t.Fatal(err)
			}
			lines := lrc.Lyrics.Lines
			if len(lines) != len(tc.ends)+1 {
				t.Fatalf("unexpected lines: %+v", lines)
			}
			for i, want := range tc.ends {
				if got := lines[i].End; got != want {
					t.Errorf("%q ends at %v, want %v", lines[i].Text, got, want)
				}
			}
		})
	}
}

func TestParseLRCPreservesSimultaneousDuetLines(t *testing.T) {
	lrc, err := ParseLRC([]byte(
		"[00:05.00]M: Lead part\n" +
			"[00:05.00]F: Harmony part\n" +
			"[00:05.00]F: Translation dropped\n" +
			"[00:10.00]D: Together\n",
	))
	if err != nil {
		t.Fatal(err)
	}
	if len(lrc.Lyrics.Lines) != 3 {
		t.Fatalf("line count = %d, want 3: %+v", len(lrc.Lyrics.Lines), lrc.Lyrics.Lines)
	}
	if got := lrc.Lyrics.Lines[0]; got.Singer != SingerOne || got.Text != "Lead part" {
		t.Errorf("line 0 = %+v", got)
	}
	if got := lrc.Lyrics.Lines[1]; got.Singer != SingerTwo || got.Text != "Harmony part" {
		t.Errorf("line 1 = %+v", got)
	}
	if got := lrc.Lyrics.Lines[2]; got.Singer != SingerBoth || got.Text != "Together" {
		t.Errorf("line 2 = %+v", got)
	}
}

func TestParseLRCAlternatingSingers(t *testing.T) {
	for _, input := range []string{
		"[00:05]M: One\n[00:10]F: Two\n[00:30]M: Three\n",
		"[00:05]M: <00:05>One\n[00:10]F: <00:10>Two\n[00:30]M: <00:30>Three\n",
	} {
		lrc, err := ParseLRC([]byte(input))
		if err != nil {
			t.Fatal(err)
		}
		if got := lrc.Lyrics.Lines[0].End; got != 10*time.Second {
			t.Errorf("%q: first line ends at %v, want 10s", input, got)
		}
	}
}

func TestParseLRCDropsUnprefixedTranslation(t *testing.T) {
	lrc, err := ParseLRC([]byte("[00:05]F: Bonjour\n[00:05]Hello\n"))
	if err != nil {
		t.Fatal(err)
	}
	if len(lrc.Lyrics.Lines) != 1 || lrc.Lyrics.Lines[0].Singer != SingerTwo {
		t.Fatalf("lines = %+v", lrc.Lyrics.Lines)
	}
}

func TestParseLRCWordTimedDuetKeepsEveryWordLit(t *testing.T) {
	for _, tc := range []struct {
		input string
		end   time.Duration
	}{
		{"[00:10]M: <00:10.00>hello <00:10.50>world\n[00:10]F: <00:10.20>oh <00:10.60>yeah\n", 11500 * time.Millisecond},
		{"[00:10]M: <00:10>hello <00:13>world\n[00:12]F: <00:12>oh\n", 14 * time.Second},
	} {
		lrc, err := ParseLRC([]byte(tc.input))
		if err != nil {
			t.Fatal(err)
		}
		if got := lrc.Lyrics.Lines[0].End; got != tc.end {
			t.Errorf("%q: first line ends at %v, want %v", tc.input, got, tc.end)
		}
	}
}

func TestParseLRCBreakEndsOlderLitLine(t *testing.T) {
	for _, input := range []string{
		"[00:00]M: <00:00>a <00:10>b\n[00:05]F: c\n[00:12]\n[00:40]M: d\n",
		"[00:00]<00:00>a <00:10>b\n[00:05]c\n[00:12]\n[00:40]d\n",
	} {
		lrc, err := ParseLRC([]byte(input))
		if err != nil {
			t.Fatal(err)
		}
		if got := lrc.Lyrics.Lines[0].End; got != 12*time.Second {
			t.Errorf("%q: first line ends at %v, want 12s", input, got)
		}
	}
}

// Many lines with no later line that qualifies must not scan the whole file
// for each one.
func TestParseLRCManyOpenLinesStaysFast(t *testing.T) {
	for name, input := range map[string]string{
		"far word tag": strings.Repeat("[00:01]<00:00>a<99000:00>b\n[00:02]c\n", 30_000),
		"huge offset":  "[offset:999999999]\n" + strings.Repeat("[00:01]a\n[00:02]b\n", 30_000),
	} {
		started := time.Now()
		if _, err := ParseLRC([]byte(input)); err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		if took := time.Since(started); took > 5*time.Second {
			t.Errorf("%s took %v", name, took)
		}
	}
}

func TestParseLRCOffsetClampKeepsCueOrder(t *testing.T) {
	lrc, err := ParseLRC([]byte("[offset:5000]\n[00:01]<00:06>a\n[00:02]<00:07>b\n[00:10]<00:10>c\n"))
	if err != nil {
		t.Fatal(err)
	}
	if got := lrc.Lyrics.Lines[0].End; got != ms(2000) {
		t.Fatalf("first line ends at %v, lines %v", got, lineSummary(lrc.Lyrics.Lines))
	}
}
