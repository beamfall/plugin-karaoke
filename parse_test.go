package karaoke_test

import (
	"math"
	"os"
	"path/filepath"
	"reflect"
	"strconv"
	"strings"
	"testing"

	sdk "github.com/beamfall/plugin-sdk"

	karaoke "github.com/beamfall/plugin-karaoke"
)

func fieldMap(fields []sdk.ParsedTextField) map[string]string {
	out := map[string]string{}
	for _, f := range fields {
		out[f.Name] = f.Text
	}
	return out
}

func TestTempoTextSort(t *testing.T) {
	var previous string
	for _, bpm := range []string{"0.5", "8", "80", "90", "99.9", "100", "100.05", "120", "999", "1000", "9999.99"} {
		probe := sdk.ParseProbe{Tags: map[string]string{"bpm": bpm}}
		value := fieldMap(karaoke.New().ParseMediaFields("/lib/song.mp3", probe))["bpm"]
		got, err := strconv.ParseFloat(value, 64)
		want, _ := strconv.ParseFloat(bpm, 64)
		if err != nil || got != want || value <= previous {
			t.Errorf("BPM %s encoded as %q after %q", bpm, value, previous)
		}
		previous = value
	}
	for _, bpm := range []string{"0", "NaN", "10000", "1e100"} {
		probe := sdk.ParseProbe{Tags: map[string]string{"bpm": bpm}}
		if fields := fieldMap(karaoke.New().ParseMediaFields("/lib/song.mp3", probe)); fields["bpm"] != "" {
			t.Errorf("unexpected sortable BPM for %s: %q", bpm, fields["bpm"])
		}
	}
}

func TestSelectedASSDuet(t *testing.T) {
	const one = "Dialogue: 0,0:00:00.00,0:00:01.00,One,,0,0,0,,hello\n"
	const two = "Dialogue: 0,0:00:01.00,0:00:02.00,Default,Two,0,0,0,,hi\n"
	dir := writeFiles(t, map[string]string{
		"voices.mp3": "", "voices.ass": one + two,
		"chorus.mp3": "", "chorus.ssa": strings.Replace(one, "One", "Both", 1),
		"solo.mp3": "", "solo.ass": one,
		"graphics.mp3": "", "graphics.ass": two, "graphics.cdg": cdgBytes,
	})
	for name, want := range map[string]string{"voices": karaoke.SingersDuet, "chorus": karaoke.SingersDuet, "solo": "", "graphics": ""} {
		fields := karaoke.New().ParseMediaFields(filepath.Join(dir, name+".mp3"), sdk.ParseProbe{})
		if got := fieldMap(fields)["singers"]; got != want {
			t.Errorf("%s: singers=%q, want %q", name, got, want)
		}
	}
}

func TestParseMediaFields(t *testing.T) {
	dir := writeFiles(t, map[string]string{
		"SC8125-03 - Toto - Africa.mp3": "",
		"SC8125-03 - Toto - Africa.CDG": cdgBytes,
		"duet/song.mp3":                 "",
		"duet/song.txt":                 "#TITLE:Islands\n#ARTIST:Kenny & Dolly\n#LANGUAGE:English\n#GENRE:Country\n#KEY:C\n#BPM:100\nP1\n: 0 1 0 a\nP2\n: 2 1 0 b\nE\n",

		"Wonderwall [Vocal Guide] (In the Style of Oasis).mp4": "",
	})
	cases := []struct {
		name  string
		path  string
		probe sdk.ParseProbe
		want  map[string]string
	}{
		{
			name: "MP3+G with upper-case .CDG and a known label",
			path: filepath.Join(dir, "SC8125-03 - Toto - Africa.mp3"),
			want: map[string]string{"artist": "Toto", "disc-id": "SC8125", "track": "03", "brand": "Sound Choice", "lyrics-sync": karaoke.SyncGraphics},
		},
		{
			name: "UltraStar duet: header metadata and singers",
			path: filepath.Join(dir, "duet/song.mp3"),
			want: map[string]string{"artist": "Kenny & Dolly", "language": "English", "genre": "Country",
				"key": "C", "singers": karaoke.SingersDuet, "lyrics-sync": karaoke.SyncNote, "bpm": "0100"},
		},
		{
			name: "bpm, year, and key from tags",
			path: "/lib/ABBA - Dancing Queen.mp3",
			probe: sdk.ParseProbe{Tags: map[string]string{
				"bpm": "100", "date": "1976-08-16", "initialkey": "Am",
			}},
			want: map[string]string{"artist": "ABBA", "bpm": "0100", "year": "1976", "key": "Am"},
		},
		{
			name: "invalid bpm and year tags are omitted",
			path: "/lib/ABBA - Waterloo.mp3",
			probe: sdk.ParseProbe{Tags: map[string]string{
				"bpm": "-5", "date": "not-a-year",
			}},
			want: map[string]string{"artist": "ABBA"},
		},
		{
			name:  "video with markers: style-of artist and guide vocals",
			path:  filepath.Join(dir, "Wonderwall [Vocal Guide] (In the Style of Oasis).mp4"),
			probe: sdk.ParseProbe{HasVideo: true},
			want:  map[string]string{"artist": "Oasis", "vocals": karaoke.VocalsGuide, "lyrics-sync": karaoke.SyncVideo},
		},
		{
			name: "duet marker and unknown label prefix",
			path: "/lib/ZZK123-01 - Elton John & Kiki Dee - Don't Go Breaking My Heart (Duet).mp3",
			probe: sdk.ParseProbe{Tags: map[string]string{
				"language": "en", "genre": "Pop",
				"lyrics-eng": "[00:01.00]Don't go breaking my heart",
			}},
			want: map[string]string{"artist": "Elton John & Kiki Dee", "disc-id": "ZZK123", "track": "01", "language": "en",
				"genre": "Pop", "singers": karaoke.SingersDuet, "lyrics-sync": karaoke.SyncLine},
		},
		{
			name: "label tag names the label",
			path: "/lib/U/Velvet Static - Glass Harbor [KRG Karaoke].mp3",
			want: map[string]string{"artist": "Velvet Static", "brand": "KRG"},
		},
		{
			name: "label tag with a known abbreviation",
			path: "/lib/Nova Rook - Paper Lanterns (SF Karaoke).mp3",
			want: map[string]string{"artist": "Nova Rook", "brand": "Sunfly"},
		},
		{
			name: "language tag names the language",
			path: "/lib/Die Kleinen - Sommerlicht [German Karaoke].mp3",
			want: map[string]string{"artist": "Die Kleinen", "language": "German"},
		},
		{
			name: "sidecar file yields nothing",
			path: filepath.Join(dir, "SC8125-03 - Toto - Africa.CDG"),
			want: map[string]string{},
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got := fieldMap(karaoke.New().ParseMediaFields(c.path, c.probe))
			if !reflect.DeepEqual(got, c.want) {
				t.Fatalf("fields = %v, want %v", got, c.want)
			}
		})
	}
}

func TestParseStripsLabelTagFromTitle(t *testing.T) {
	for path, want := range map[string]string{
		"/lib/U/Velvet Static - Glass Harbor [KRG Karaoke].mp3":            "Glass Harbor",
		"/lib/Nova Rook - Paper Lanterns (Radio Version) [MF Karaoke].mp3": "Paper Lanterns (Radio Version)",
		"/lib/Die Kleinen - Sommerlicht [German Karaoke].mp3":              "Sommerlicht",
	} {
		parsed, ok := karaoke.New().Parse(path, sdk.ParseProbe{})
		if !ok || parsed.Title != want {
			t.Errorf("Parse(%q).Title = %q, want %q", path, parsed.Title, want)
		}
	}
}

func TestParseClassFromEmbeddedLRC(t *testing.T) {
	parsed, ok := karaoke.New().Parse("/lib/Adele - Hello.m4a", sdk.ParseProbe{Tags: map[string]string{
		"lyrics": "[00:01.00]<00:01.00>Hel<00:01.50>lo",
	}})
	if !ok || parsed.Class != karaoke.ClassLRC {
		t.Fatalf("parsed = %+v ok %v", parsed, ok)
	}
	fields := fieldMap(karaoke.New().ParseMediaFields("/lib/Adele - Hello.m4a", sdk.ParseProbe{Tags: map[string]string{
		"lyrics": "[00:01.00]<00:01.00>Hel<00:01.50>lo",
	}}))
	if fields["lyrics-sync"] != karaoke.SyncWord {
		t.Fatalf("sync = %q", fields["lyrics-sync"])
	}
	// Plain, unsynchronized lyrics do not make a karaoke track.
	parsed, _ = karaoke.New().Parse("/lib/Adele - Hello.m4a", sdk.ParseProbe{Tags: map[string]string{
		"lyrics": "Hello, it's me",
	}})
	if parsed.Class != karaoke.ClassBacking {
		t.Fatalf("plain lyrics class = %q", parsed.Class)
	}
}

func TestTimedLyrics(t *testing.T) {
	dir := writeFiles(t, map[string]string{
		"us/a.mp3":     "",
		"us/a.txt":     strings.Replace(ultraStarSong, "queen.mp3", "a.mp3", 1),
		"us/a.lrc":     "[00:01.00]loses to UltraStar\n",
		"lrc/b.mp3":    "",
		"lrc/b.lrc":    "[00:01.00]from the sidecar\n",
		"ass/g.mp3":    "",
		"ass/g.ass":    "[Events]\nDialogue: 0,0:00:01.00,0:00:03.00,One,,0,0,0,,{\\kf50}From ASS\n",
		"ssa/h.mp3":    "",
		"ssa/h.ssa":    "[Events]\nDialogue: 0,0:00:02.00,0:00:04.00,One,,0,0,0,,From SSA\n",
		"cdg/c.mp3":    "",
		"cdg/c.cdg":    cdgBytes,
		"broken/d.mp3": "",
		"broken/d.lrc": "not lyrics",
		"cdglrc/f.mp3": "",
		"cdglrc/f.cdg": cdgBytes,
		"cdglrc/f.lrc": "[00:01.00]the graphics are the words\n",
		"badcdg/e.mp3": "",
		"badcdg/e.cdg": "not packets",
	})
	p := karaoke.New()
	cases := []struct {
		path   string
		probe  sdk.ParseProbe
		source string
		first  string
		ok     bool
	}{
		{path: "us/a.mp3", source: karaoke.LyricsSourceUltraStar, first: "Is this", ok: true},
		{path: "lrc/b.mp3", source: karaoke.LyricsSourceLRC, first: "from the sidecar", ok: true},
		{path: "ass/g.mp3", source: karaoke.LyricsSourceASS, first: "From ASS", ok: true},
		{path: "ssa/h.mp3", source: karaoke.LyricsSourceASS, first: "From SSA", ok: true},
		{path: "ass/g.ass"},
		{path: "ssa/h.ssa"},
		{path: "broken/d.mp3", probe: sdk.ParseProbe{Tags: map[string]string{"lyrics": "[00:02.00]embedded"}},
			source: karaoke.LyricsSourceEmbeddedLRC, first: "embedded", ok: true},
		{path: "cdg/c.mp3"},
		{path: "cdglrc/f.mp3"},
		{path: "cdglrc/f.mp4", probe: sdk.ParseProbe{HasVideo: true, Tags: map[string]string{"lyrics": "[00:01.00]burned in"}}},
		{path: "us/a.txt"},
	}
	for _, c := range cases {
		lyrics, ok := p.TimedLyrics(filepath.Join(dir, c.path), c.probe)
		if ok != c.ok || lyrics.Source != c.source || (ok && lyrics.Lines[0].Text != c.first) {
			t.Errorf("%s: lyrics = %+v ok %v", c.path, lyrics, ok)
		}
	}
	// A .cdg that is not whole 24-byte packets is not MP3+G.
	if parsed, _ := p.Parse(filepath.Join(dir, "badcdg/e.mp3"), sdk.ParseProbe{}); parsed.Class != karaoke.ClassBacking {
		t.Errorf("bad cdg class = %q", parsed.Class)
	}
}

func TestSidecarSymlinksAreIgnored(t *testing.T) {
	for name, data := range map[string]string{
		"song.Lrc":  "[00:01]outside\n",
		"song.Ass":  "[Events]\nDialogue: 0,0:00:01.00,0:00:03.00,One,,0,0,0,,outside\n",
		"song.Ssa":  "[Events]\nDialogue: 0,0:00:01.00,0:00:03.00,One,,0,0,0,,outside\n",
		"song.Cdg":  cdgBytes,
		"song.Txt":  strings.Replace(ultraStarSong, "queen.mp3", "song.mp3", 1),
		"other.txt": strings.Replace(ultraStarSong, "queen.mp3", "song.mp3", 1),
	} {
		t.Run(name, func(t *testing.T) {
			dir := writeFiles(t, map[string]string{"library/song.mp3": "", "outside": data})
			library := filepath.Join(dir, "library")
			if err := os.Symlink(filepath.Join("..", "outside"), filepath.Join(library, name)); err != nil {
				t.Skipf("symlink: %v", err)
			}
			path := filepath.Join(library, "song.mp3")
			parsed, ok := karaoke.New().Parse(path, sdk.ParseProbe{})
			if !ok || parsed.Class != karaoke.ClassBacking {
				t.Fatalf("symlink %q: class = %q, ok = %v", name, parsed.Class, ok)
			}
			if _, ok := karaoke.New().TimedLyrics(path, sdk.ParseProbe{}); ok {
				t.Fatalf("read lyrics through %q", name)
			}
		})
	}
}

func TestUltraStarFolderScanIsBounded(t *testing.T) {
	// A folder with >64 non-.txt files still discovers its UltraStar .txt.
	files := map[string]string{
		"big/song.mp3":  "",
		"big/other.txt": strings.Replace(ultraStarSong, "queen.mp3", "song.mp3", 1),
	}
	for i := range 70 {
		files["big/filler"+string(rune('a'+i%26))+string(rune('a'+i/26))+".ogg"] = ""
	}
	dir := writeFiles(t, files)
	parsed, _ := karaoke.New().Parse(filepath.Join(dir, "big/song.mp3"), sdk.ParseProbe{})
	if parsed.Class != karaoke.ClassUltraStar {
		t.Fatalf("folder with >64 non-txt entries: class = %q, want %q", parsed.Class, karaoke.ClassUltraStar)
	}

	// A folder with >64 .txt files stops scanning after 64 .txt files.
	txtFiles := map[string]string{
		"manytxt/song.mp3": "",
		"manytxt/zzz.txt":  strings.Replace(ultraStarSong, "queen.mp3", "song.mp3", 1),
	}
	for i := range 65 {
		txtFiles["manytxt/other"+string(rune('a'+i%26))+string(rune('a'+i/26))+".txt"] = "not an ultrastar file\n"
	}
	txtDir := writeFiles(t, txtFiles)
	parsed, _ = karaoke.New().Parse(filepath.Join(txtDir, "manytxt/song.mp3"), sdk.ParseProbe{})
	if parsed.Class != karaoke.ClassBacking {
		t.Fatalf("folder with >64 txt entries: class = %q, want %q", parsed.Class, karaoke.ClassBacking)
	}
}

func TestUltraStarVideoIsPartOfTheSong(t *testing.T) {
	txt := strings.Replace(ultraStarSong, "#MP3:queen.mp3", "#MP3:Queen - X.mp3\n#VIDEO:Queen - X.mp4", 1)
	for name, files := range map[string]map[string]string{
		"same stem": {"Queen - X.mp3": "", "Queen - X.mp4": "", "Queen - X.txt": txt},
		"folder":    {"Queen - X.mp3": "", "Queen - X.mp4": "", "notes.txt": txt},
	} {
		dir := writeFiles(t, files)
		if parsed, ok := karaoke.New().Parse(filepath.Join(dir, "Queen - X.mp3"), sdk.ParseProbe{}); !ok || parsed.Class != karaoke.ClassUltraStar {
			t.Errorf("%s: audio = %+v ok %v", name, parsed, ok)
		}
		if parsed, ok := karaoke.New().Parse(filepath.Join(dir, "Queen - X.mp4"), sdk.ParseProbe{HasVideo: true}); ok {
			t.Errorf("%s: the song's video parsed as its own song: %+v", name, parsed)
		}
	}
}

func TestUltraStarFolderScanIsOrderIndependent(t *testing.T) {
	for _, order := range [][]string{{"a", "b"}, {"b", "a"}} {
		dir := t.TempDir()
		for _, name := range order {
			content := strings.Replace(strings.Replace(ultraStarSong, "queen.mp3", "song.mp3", 1), "Bohemian Rhapsody", "Song "+name, 1)
			if err := os.WriteFile(filepath.Join(dir, name+".txt"), []byte(content), 0o644); err != nil {
				t.Fatal(err)
			}
		}
		if err := os.WriteFile(filepath.Join(dir, "song.mp3"), nil, 0o644); err != nil {
			t.Fatal(err)
		}
		if parsed, _ := karaoke.New().Parse(filepath.Join(dir, "song.mp3"), sdk.ParseProbe{}); parsed.Title != "Song a" {
			t.Errorf("created %v: title = %q, want the first .txt by name", order, parsed.Title)
		}
	}
}

func TestComposedPicture(t *testing.T) {
	dir := writeFiles(t, map[string]string{
		"cdg/a.mp3":   "",
		"cdg/a.cdg":   cdgBytes,
		"us/b.mp3":    "",
		"us/b.txt":    strings.Replace(ultraStarSong, "queen.mp3", "b.mp3", 1),
		"lrc/c.ogg":   "",
		"lrc/c.lrc":   "[00:01.00]sidecar words\n",
		"plain/d.mp3": "",
		"video/e.mp4": "",
	})
	p := karaoke.New()
	graphics, text, ok := p.ComposedPicture(filepath.Join(dir, "cdg/a.mp3"))
	if !ok || graphics != filepath.Join(dir, "cdg/a.cdg") || text != "" {
		t.Errorf("cdg = %q %q %v", graphics, text, ok)
	}
	graphics, text, ok = p.ComposedPicture(filepath.Join(dir, "us/b.mp3"))
	if !ok || graphics != "" || !strings.Contains(text, `{\kf`) || !strings.Contains(text, "this") {
		t.Errorf("ultrastar = %q %v", graphics, ok)
	}
	if _, text, ok = p.ComposedPicture(filepath.Join(dir, "lrc/c.ogg")); !ok || !strings.Contains(text, "sidecar words") {
		t.Errorf("lrc = %v", ok)
	}
	for _, path := range []string{"plain/d.mp3", "video/e.mp4", "cdg/a.cdg", "us/b.txt"} {
		if g, x, ok := p.ComposedPicture(filepath.Join(dir, path)); ok {
			t.Errorf("%s composed: %q %q", path, g, x)
		}
	}
}

func TestCaseFoldedDiscIDsAndMixedCaseSidecars(t *testing.T) {
	dir := writeFiles(t, map[string]string{
		"sc8125/03 - Toto - Africa.mp3": "",
		"sc8125/03 - Toto - Africa.Cdg": cdgBytes,
		"lrc/song.ogg":                  "",
		"lrc/song.Lrc":                  "[00:01.00]mixed case lrc\n",
		"txt/us.mp3":                    "",
		"txt/us.Txt":                    strings.Replace(ultraStarSong, "queen.mp3", "us.mp3", 1),
	})
	p := karaoke.New()

	parsed, ok := p.Parse(filepath.Join(dir, "sc8125/03 - Toto - Africa.mp3"), sdk.ParseProbe{})
	if !ok || parsed.Class != karaoke.ClassCDG || parsed.Index != 3 {
		t.Fatalf("mixed-case cdg/disc = %+v ok=%v", parsed, ok)
	}
	fields := fieldMap(p.ParseMediaFields(filepath.Join(dir, "sc8125/03 - Toto - Africa.mp3"), sdk.ParseProbe{}))
	if fields["disc-id"] != "SC8125" || fields["brand"] != "Sound Choice" {
		t.Fatalf("fields = %+v, want SC8125 / Sound Choice", fields)
	}

	parsed, ok = p.Parse(filepath.Join(dir, "lrc/song.ogg"), sdk.ParseProbe{})
	if !ok || parsed.Class != karaoke.ClassLRC {
		t.Fatalf("mixed-case lrc = %+v ok=%v", parsed, ok)
	}

	parsed, ok = p.Parse(filepath.Join(dir, "txt/us.mp3"), sdk.ParseProbe{})
	if !ok || parsed.Class != karaoke.ClassUltraStar {
		t.Fatalf("mixed-case txt = %+v ok=%v", parsed, ok)
	}

	// Lowercase disc-track prefix in filename.
	parsed, ok = p.Parse("/lib/sf001-04 - Artist - Song.mp3", sdk.ParseProbe{})
	if !ok || parsed.Index != 4 {
		t.Fatalf("lowercase prefix = %+v ok=%v", parsed, ok)
	}
	fields = fieldMap(p.ParseMediaFields("/lib/sf001-04 - Artist - Song.mp3", sdk.ParseProbe{}))
	if fields["disc-id"] != "SF001" || fields["brand"] != "Sunfly" {
		t.Fatalf("lowercase prefix fields = %+v, want SF001 / Sunfly", fields)
	}
}

func TestOrdinaryNamesAreNotDiscIDsAndLRCDuetIsMarked(t *testing.T) {
	dir := writeFiles(t, map[string]string{
		"Vol 12/03 - Toto - Africa.mp3": "",
		"duet.mp3":                      "",
		"duet.lrc":                      "[00:01]M: One\n[00:02]F: Two\n",
	})
	p := karaoke.New()
	fields := fieldMap(p.ParseMediaFields(filepath.Join(dir, "Vol 12/03 - Toto - Africa.mp3"), sdk.ParseProbe{}))
	if got := fields["disc-id"]; got != "" {
		t.Errorf("disc-id = %q, want none", got)
	}
	fields = fieldMap(p.ParseMediaFields(filepath.Join(dir, "duet.mp3"), sdk.ParseProbe{}))
	if got := fields["singers"]; got != karaoke.SingersDuet {
		t.Errorf("singers = %q, want duet", got)
	}
}

func TestExpandedKnownBrandCodes(t *testing.T) {
	cases := []struct {
		code string
		want string
	}{
		{"DK", "DK Karaoke"},
		{"KV", "Karaoke Version"},
		{"ZM", "Zoom Karaoke"},
		{"LG", "Legend Karaoke"},
		{"MM", "Music Maestro"},
		{"SG", "Sweet Georgia Brown"},
		{"PR", "Priddis"},
		{"EK", "Easy Karaoke"},
		{"MRH", "Mr. Entertainer"},
	}
	p := karaoke.New()
	for _, tc := range cases {
		t.Run(tc.code, func(t *testing.T) {
			path := "/lib/" + tc.code + "101-02 - Artist - Song.mp3"
			got := fieldMap(p.ParseMediaFields(path, sdk.ParseProbe{}))
			if got["brand"] != tc.want {
				t.Errorf("disc prefix %q: brand = %q, want %q", tc.code, got["brand"], tc.want)
			}
			if got["disc-id"] != tc.code+"101" {
				t.Errorf("disc prefix %q: disc-id = %q, want %q", tc.code, got["disc-id"], tc.code+"101")
			}
			tagPath := "/lib/Artist - Song (" + tc.code + " Karaoke).mp3"
			tagGot := fieldMap(p.ParseMediaFields(tagPath, sdk.ParseProbe{}))
			if tagGot["brand"] != tc.want {
				t.Errorf("label tag %q: brand = %q, want %q", tc.code, tagGot["brand"], tc.want)
			}
		})
	}
}

func TestParseTrailingMetaAndBrandTags(t *testing.T) {
	p := karaoke.New()
	t.Run("numeric title groups stay in place", func(t *testing.T) {
		for _, title := range []string{"Song (Live) (1)", "Song (0)", "Song (1) (Live) (2)", "Song (UB40)", "Song (ZZK123)"} {
			for _, suffix := range []string{"", " (SC8125) (03)"} {
				parsed, ok := p.Parse("/lib/Artist - "+title+suffix+".mp3", sdk.ParseProbe{})
				if !ok || parsed.Title != title {
					t.Errorf("Parse(%q) = %+v ok=%v", title+suffix, parsed, ok)
				}
				fields := fieldMap(p.ParseMediaFields("/lib/Artist - "+title+suffix+".mp3", sdk.ParseProbe{}))
				if suffix == "" && fields["disc-id"] != "" || suffix != "" && (fields["disc-id"] != "SC8125" || parsed.Index != 3) {
					t.Errorf("Parse(%q) fields = %v", title+suffix, fields)
				}
			}
		}
	})
	t.Run("filename tracks match tag range", func(t *testing.T) {
		maxTrack := strconv.Itoa(math.MaxInt)
		for number, want := range map[string]int{"1000": 1000, maxTrack: math.MaxInt, maxTrack + "0": 0} {
			probe := sdk.ParseProbe{Tags: map[string]string{"album": "SC8125", "track": number}}
			if parsed, ok := p.Parse("/lib/Toto - Africa.mp3", probe); !ok || parsed.Index != want {
				t.Fatalf("tag track %s: %+v ok=%v", number, parsed, ok)
			}
			for _, path := range []string{
				"SC8125-" + number + " - Toto - Africa.mp3",
				"SC8125/" + number + " - Toto - Africa.mp3",
				"Toto - Africa (SC8125-" + number + ").mp3",
				"Toto - Africa (SC8125) (" + number + ").mp3",
				"(SC8125) - Track=" + number + " - Toto - Africa.mp3",
				"Toto - Africa (Disc=SC8125) (Track=" + number + ").mp3",
				"Disc=SC8125/Track=" + number + " - Toto - Africa.mp3",
				"Disc=SC8125 - Track=" + number + " - Toto - Africa.mp3",
			} {
				parsed, ok := p.Parse("/lib/"+path, sdk.ParseProbe{})
				if !ok || parsed.Index != want || (want > 0 && parsed.Title != "Africa") {
					t.Errorf("Parse(%q) = %+v ok=%v", path, parsed, ok)
				}
			}
		}
	})
	t.Run("numeric title with a hyphen stays with the artist", func(t *testing.T) {
		path := "/lib/UB40 - 123 - Live.mp3"
		parsed, ok := p.Parse(path, sdk.ParseProbe{})
		fields := fieldMap(p.ParseMediaFields(path, sdk.ParseProbe{}))
		if !ok || parsed.Title != "123 - Live" || fields["artist"] != "UB40" || fields["disc-id"] != "" {
			t.Fatalf("Parse = %+v ok=%v fields=%v", parsed, ok, fields)
		}
	})
	t.Run("SAT disc without track keeps numeric artist", func(t *testing.T) {
		got := fieldMap(p.ParseMediaFields("/lib/(ZZK123) - 311 - Amber - Live.mp3", sdk.ParseProbe{}))
		if got["artist"] != "311" || got["track"] != "" || got["disc-id"] != "ZZK123" {
			t.Fatalf("fields = %v", got)
		}
	})
	t.Run("LRC album supplies missing disc", func(t *testing.T) {
		dir := writeFiles(t, map[string]string{
			"Toto - Africa.mp3": "",
			"Toto - Africa.lrc": "[al:SC8125]\n[00:01.00]lyrics\n",
		})
		for album, want := range map[string]string{"": "SC8125", "Other album": "SC8125", "SF001": "SF001"} {
			probe := sdk.ParseProbe{Tags: map[string]string{"album": album, "track": "3"}}
			got := fieldMap(p.ParseMediaFields(filepath.Join(dir, "Toto - Africa.mp3"), probe))
			if got["disc-id"] != want || got["track"] != "03" {
				t.Errorf("album %q: fields = %v, want disc %s track 03", album, got, want)
			}
		}
	})
	t.Run("trailing parenthesized disc-track", func(t *testing.T) {
		path := "/lib/Toto/Toto - Africa (SC8125-03).mp3"
		parsed, ok := p.Parse(path, sdk.ParseProbe{})
		if !ok || parsed.Title != "Africa" || parsed.Index != 3 {
			t.Fatalf("Parse = %+v ok=%v", parsed, ok)
		}
		got := fieldMap(p.ParseMediaFields(path, sdk.ParseProbe{}))
		if got["artist"] != "Toto" || got["disc-id"] != "SC8125" || got["track"] != "03" || got["brand"] != "Sound Choice" {
			t.Fatalf("fields = %v", got)
		}
	})
	t.Run("trailing parenthesized disc only", func(t *testing.T) {
		path := "/lib/Toto/Toto - Africa (SC8125).mp3"
		parsed, ok := p.Parse(path, sdk.ParseProbe{})
		if !ok || parsed.Title != "Africa" || parsed.Index != 0 {
			t.Fatalf("Parse = %+v ok=%v", parsed, ok)
		}
		got := fieldMap(p.ParseMediaFields(path, sdk.ParseProbe{}))
		if got["disc-id"] != "SC8125" || got["brand"] != "Sound Choice" {
			t.Fatalf("fields = %v", got)
		}
	})
	t.Run("trailing parenthesized brand without disc", func(t *testing.T) {
		path := "/lib/Toto/Toto - Africa (Sound Choice).mp3"
		parsed, ok := p.Parse(path, sdk.ParseProbe{})
		if !ok || parsed.Title != "Africa" {
			t.Fatalf("Parse = %+v ok=%v", parsed, ok)
		}
		got := fieldMap(p.ParseMediaFields(path, sdk.ParseProbe{}))
		if got["brand"] != "Sound Choice" {
			t.Fatalf("brand = %q, want Sound Choice", got["brand"])
		}
	})
	t.Run("artist with digits and hyphenated title is not a disc ID", func(t *testing.T) {
		path := "/lib/UB40 - Red Red Wine - Live.mp3"
		parsed, ok := p.Parse(path, sdk.ParseProbe{})
		if !ok || parsed.Title != "Red Red Wine - Live" {
			t.Fatalf("Parse = %+v ok=%v", parsed, ok)
		}
		got := fieldMap(p.ParseMediaFields(path, sdk.ParseProbe{}))
		if got["artist"] != "UB40" || got["disc-id"] != "" {
			t.Fatalf("fields = %v, want artist=UB40 and no disc-id", got)
		}
	})
	t.Run("unknown trailing brand does not block disc and track extraction", func(t *testing.T) {
		path := "/lib/Toto/Toto - Africa (SC8125) (03) (Custom Brand).mp3"
		parsed, ok := p.Parse(path, sdk.ParseProbe{})
		if !ok || parsed.Index != 3 {
			t.Fatalf("Parse = %+v ok=%v", parsed, ok)
		}
		got := fieldMap(p.ParseMediaFields(path, sdk.ParseProbe{}))
		if got["artist"] != "Toto" || got["disc-id"] != "SC8125" || got["track"] != "03" || got["brand"] != "Sound Choice" {
			t.Fatalf("fields = %v", got)
		}
	})
	t.Run("tag writeback brand keys read back", func(t *testing.T) {
		for _, tc := range []struct {
			name string
			tags map[string]string
		}{
			{"id3v2 TPUB", map[string]string{"TPUB": "Karaoke Version"}},
			{"vorbis ORGANIZATION", map[string]string{"ORGANIZATION": "Karaoke Version"}},
			{"mp4 LABEL", map[string]string{"----:com.apple.iTunes:LABEL": "Karaoke Version"}},
		} {
			t.Run(tc.name, func(t *testing.T) {
				got := fieldMap(p.ParseMediaFields("/lib/Adele - Hello.mp3", sdk.ParseProbe{Tags: tc.tags}))
				if got["brand"] != "Karaoke Version" {
					t.Errorf("brand = %q, want Karaoke Version", got["brand"])
				}
			})
		}
	})
}

func TestCaseFoldingKeepsDelimitedDiscRules(t *testing.T) {
	p := karaoke.New()
	for path, want := range map[string]string{
		"/lib/ub40 - 123 - Live.mp3":           "",
		"/lib/NOW 90s/03 - Toto - Africa.mp3":  "",
		"/lib/Toto - Africa (MTV 90s-2).mp3":   "",
		"/lib/SC8125a-03 - Toto - Africa.mp3":  "SC8125A",
		"/lib/ub40 - Red Red Wine.mp3":         "",
		"/lib/Artist - Song (ub40).mp3":        "",
		"/lib/Artist - Song (vol12-03).mp3":    "",
		"/lib/Artist - Song (sc8125-03).mp3":   "SC8125",
		"/lib/(sc8125) - 311 - Amber.mp3":      "SC8125",
		"/lib/sc8125-1000 - Toto - Africa.mp3": "SC8125",
		"/lib/Disc=sc8125/Toto - Africa.mp3":   "SC8125",
		"/lib/Toto - Africa (Disc=sc8125).mp3": "SC8125",
	} {
		if got := fieldMap(p.ParseMediaFields(path, sdk.ParseProbe{}))["disc-id"]; got != want {
			t.Errorf("%s: disc-id = %q, want %q", path, got, want)
		}
	}
}

func TestStyleOfArtistIsNotAVocalGuide(t *testing.T) {
	p := karaoke.New()
	for name, want := range map[string]struct{ artist, vocals string }{
		"Sing (In the Style of Vocal Point).mp3":              {"Vocal Point", ""},
		"Song (Originally Performed by Vocal Adrenaline).mp3": {"Vocal Adrenaline", ""},
		"Song (As Made Famous by Vocal Point) (Vocal).mp3":    {"Vocal Point", karaoke.VocalsGuide},
		"Song (Guide Vocals).mp3":                             {"", karaoke.VocalsGuide},
	} {
		got := fieldMap(p.ParseMediaFields("/lib/"+name, sdk.ParseProbe{}))
		if got["artist"] != want.artist || got["vocals"] != want.vocals {
			t.Errorf("%s: artist = %q, vocals = %q, want %+v", name, got["artist"], got["vocals"], want)
		}
	}
}
