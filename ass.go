package karaoke

import (
	"fmt"
	"sort"
	"strconv"
	"strings"
	"time"
)

// ASS layout constants. The canvas matches the 1280x720 picture a server
// composes the words onto.
const (
	assWidth  = 1280
	assHeight = 720
	// assLead is how long a line is on screen before it is sung, so the
	// singer can read ahead.
	assLead = 1500 * time.Millisecond
	// assTitleHold is the longest the title card stays up before the first
	// line; it only shows when the song opens with at least assTitleMin of
	// intro.
	assTitleHold = 5 * time.Second
	assTitleMin  = 2 * time.Second
	// Lines alternate between two rows, measured up from the bottom edge.
	assUpperRowMargin = 330
	assLowerRowMargin = 210
)

// assSingerStyles names the ASS style for each singer. The sung fill color
// differs per voice so duet singers can tell their parts apart.
var assSingerStyles = map[int]string{SingerOne: "One", SingerTwo: "Two", SingerBoth: "Both"}

// RenderASS writes the timed lyrics as an Advanced SubStation Alpha document
// for a 1280x720 picture, the shape a server burns onto a plain background to
// make a karaoke video:
//
//   - Each line appears assLead before it is sung, alternating between an
//     upper and a lower row, so the next line is always visible.
//   - Word- and note-timed syllables fill left to right as they are sung
//     ({\kf}); a line-timed line lights all at once when it starts ({\k}).
//   - Duet voices fill in different colors.
//   - A title card shows over a long enough intro.
//
// The output is deterministic for the same input.
func RenderASS(l Lyrics) string {
	var b strings.Builder
	fmt.Fprintf(&b, "[Script Info]\nScriptType: v4.00+\nPlayResX: %d\nPlayResY: %d\nWrapStyle: 0\nScaledBorderAndShadow: yes\n\n", assWidth, assHeight)
	b.WriteString("[V4+ Styles]\n")
	b.WriteString("Format: Name, Fontname, Fontsize, PrimaryColour, SecondaryColour, OutlineColour, BackColour, Bold, Italic, Underline, StrikeOut, ScaleX, ScaleY, Spacing, Angle, BorderStyle, Outline, Shadow, Alignment, MarginL, MarginR, MarginV, Encoding\n")
	// Colors are &HAABBGGRR. Primary is the sung fill, Secondary the unsung text.
	b.WriteString("Style: One,Sans,64,&H0000B4FF,&H00FFFFFF,&H00000000,&H80000000,-1,0,0,0,100,100,0,0,1,4,2,2,60,60,0,1\n")
	b.WriteString("Style: Two,Sans,64,&H00FFC83C,&H00FFFFFF,&H00000000,&H80000000,-1,0,0,0,100,100,0,0,1,4,2,2,60,60,0,1\n")
	b.WriteString("Style: Both,Sans,64,&H005AE65A,&H00FFFFFF,&H00000000,&H80000000,-1,0,0,0,100,100,0,0,1,4,2,2,60,60,0,1\n")
	b.WriteString("Style: Title,Sans,56,&H00FFFFFF,&H00FFFFFF,&H00000000,&H80000000,-1,0,0,0,100,100,0,0,1,3,2,5,60,60,0,1\n\n")
	b.WriteString("[Events]\nFormat: Layer, Start, End, Style, Name, MarginL, MarginR, MarginV, Effect, Text\n")

	if len(l.Lines) > 0 {
		first := l.Lines[0].Start
		if title := assTitleCard(l); title != "" && first >= assTitleMin {
			end := min(first-assLead/2, assTitleHold)
			fmt.Fprintf(&b, "Dialogue: 0,%s,%s,Title,,0,0,0,,%s\n", assTime(0), assTime(end), title)
		}
	}

	rowFree := [2]time.Duration{}
	for i, line := range l.Lines {
		row := i % 2
		show := max(line.Start-assLead, rowFree[row], 0)
		end := max(line.End, line.Start)
		if show >= end {
			// An earlier line still owns this row for the whole interval.
			continue
		}
		rowFree[row] = end
		margin := assUpperRowMargin
		if row == 1 {
			margin = assLowerRowMargin
		}
		style := assSingerStyles[line.Singer]
		if style == "" {
			style = assSingerStyles[SingerOne]
		}
		fmt.Fprintf(&b, "Dialogue: 0,%s,%s,%s,,0,0,%d,,%s\n",
			assTime(show), assTime(end), style, margin, assLineText(line, show, l.Sync == SyncLine))
	}
	return b.String()
}

// assLineText builds one line's karaoke-timed text. Every \k duration is in
// centiseconds from the moment the line is shown.
func assLineText(line LyricLine, show time.Duration, wholeLine bool) string {
	var b strings.Builder
	if wholeLine {
		fmt.Fprintf(&b, "{\\k%d}{\\k%d}%s", centis(line.Start-show), centis(line.End-max(line.Start, show)), assEscape(line.Text))
		return b.String()
	}
	cursor := show
	for _, syllable := range line.Syllables {
		if gap := syllable.Start - cursor; gap > 0 {
			fmt.Fprintf(&b, "{\\k%d}", centis(gap))
			cursor = syllable.Start
		}
		duration := max(syllable.End-cursor, 0)
		fmt.Fprintf(&b, "{\\kf%d}%s", centis(duration), assEscape(syllable.Text))
		cursor += time.Duration(centis(duration)) * 10 * time.Millisecond
	}
	return strings.TrimSpace(b.String())
}

func assTitleCard(l Lyrics) string {
	switch {
	case l.Title != "" && l.Artist != "":
		return assEscape(l.Title) + "\\N{\\fs40}" + assEscape(l.Artist)
	default:
		return assEscape(l.Title)
	}
}

// assEscape keeps lyric text from being read as ASS markup: override blocks
// open with "{", and "\" starts an escape such as \N.
var assEscaper = strings.NewReplacer("\\", "＼", "{", "｛", "}", "｝", "\n", " ", "\r", " ")

func assEscape(s string) string { return assEscaper.Replace(s) }

// assTime formats H:MM:SS.cc.
func assTime(d time.Duration) string {
	cs := centis(d)
	return fmt.Sprintf("%d:%02d:%02d.%02d", cs/360000, cs/6000%60, cs/100%60, cs%100)
}

// centis rounds a non-negative duration to whole centiseconds.
func centis(d time.Duration) int64 {
	if d <= 0 {
		return 0
	}
	const step = 10 * time.Millisecond
	return int64(d/step + (d%step+step/2)/step)
}

const (
	// maxASSHours bounds parsed H:MM:SS.cc timestamps so time.Duration never
	// overflows int64 (~2,562,047 hours).
	maxASSHours = 2_000_000
	// maxASSCentis bounds \k/\kf/\ko durations (~27 hours) for the same reason.
	maxASSCentis = 10_000_000
)

type assColumns struct {
	count int
	start int
	end   int
	style int
	name  int
	text  int
}

var defaultASSColumns = assColumns{count: 10, start: 1, end: 2, style: 3, name: 4, text: 9}

// ParseASS reads an Advanced SubStation Alpha (.ass) or SubStation Alpha (.ssa)
// script's Dialogue events into timed Lyrics. Lines with \k, \kf, \ko, or \K
// karaoke timing tags produce SyncWord syllables; plain Dialogue lines produce
// SyncLine lines. Returns ErrNoLyrics when no Dialogue line yields sung text.
func ParseASS(data []byte) (Lyrics, error) {
	text := decodeText(data, "")
	cols := defaultASSColumns
	var (
		section  string
		title    string
		lines    []LyricLine
		wordSync bool
	)

	for _, raw := range strings.Split(strings.ReplaceAll(text, "\r\n", "\n"), "\n") {
		line := strings.TrimSpace(raw)
		if line == "" || strings.HasPrefix(line, ";") || strings.HasPrefix(line, "!:") {
			continue
		}
		if strings.HasPrefix(line, "[") && strings.HasSuffix(line, "]") {
			section = strings.ToLower(strings.TrimSpace(line[1 : len(line)-1]))
			continue
		}
		if section == "script info" {
			if key, val, ok := strings.Cut(line, ":"); ok && strings.EqualFold(strings.TrimSpace(key), "Title") {
				if title == "" {
					title = strings.TrimSpace(val)
				}
			}
			continue
		}
		if section != "" && section != "events" {
			continue
		}
		if rest, ok := cutFoldPrefix(line, "Format:"); ok {
			cols = parseASSFormat(rest)
			continue
		}
		rest, ok := cutFoldPrefix(line, "Dialogue:")
		if !ok || cols.start < 0 || cols.end < 0 || cols.text != cols.count-1 {
			continue
		}
		fields := strings.SplitN(rest, ",", cols.count)
		if len(fields) < cols.count {
			continue
		}
		start, ok1 := parseASSTime(fields[cols.start])
		end, ok2 := parseASSTime(fields[cols.end])
		if !ok1 || !ok2 {
			continue
		}
		if end < start {
			end = start
		}
		singer := assSinger(assField(fields, cols.style), assField(fields, cols.name))
		syllables, hasKaraoke := parseASSText(fields[cols.text], start, end)
		if len(syllables) == 0 {
			continue
		}
		if hasKaraoke {
			wordSync = true
		}
		var joined strings.Builder
		lineEnd := end
		for _, s := range syllables {
			joined.WriteString(s.Text)
			lineEnd = max(lineEnd, s.End)
		}
		cleanText := strings.Join(strings.Fields(joined.String()), " ")
		if cleanText == "" {
			continue
		}
		lines = append(lines, LyricLine{
			Start:     syllables[0].Start,
			End:       lineEnd,
			Singer:    singer,
			Text:      cleanText,
			Syllables: syllables,
		})
	}

	if len(lines) == 0 {
		return Lyrics{}, ErrNoLyrics
	}
	sort.SliceStable(lines, func(i, j int) bool {
		return lines[i].Start < lines[j].Start
	})
	sync := SyncLine
	if wordSync {
		sync = SyncWord
	}
	return Lyrics{
		Source: LyricsSourceASS,
		Sync:   sync,
		Title:  title,
		Lines:  lines,
	}, nil
}

func cutFoldPrefix(s, prefix string) (string, bool) {
	if len(s) < len(prefix) || !strings.EqualFold(s[:len(prefix)], prefix) {
		return "", false
	}
	return strings.TrimSpace(s[len(prefix):]), true
}

func parseASSFormat(raw string) assColumns {
	parts := strings.Split(raw, ",")
	cols := assColumns{count: len(parts), start: -1, end: -1, style: -1, name: -1, text: -1}
	for i, part := range parts {
		switch strings.ToLower(strings.TrimSpace(part)) {
		case "start":
			cols.start = i
		case "end":
			cols.end = i
		case "style":
			cols.style = i
		case "name", "actor":
			cols.name = i
		case "text":
			cols.text = i
		}
	}
	return cols
}

func assField(fields []string, idx int) string {
	if idx < 0 || idx >= len(fields) {
		return ""
	}
	return strings.TrimSpace(fields[idx])
}

func assSinger(style, name string) int {
	for _, s := range []string{style, name} {
		switch strings.ToLower(strings.TrimSpace(s)) {
		case "two", "p2", "singer2", "singer two", "2":
			return SingerTwo
		case "both", "duet", "p3", "all":
			return SingerBoth
		}
	}
	return SingerOne
}

// parseASSTime parses H:MM:SS.cc (or H:MM:SS).
func parseASSTime(raw string) (time.Duration, bool) {
	raw = strings.TrimSpace(raw)
	parts := strings.Split(raw, ":")
	if len(parts) != 3 {
		return 0, false
	}
	h, err1 := strconv.Atoi(parts[0])
	m, err2 := strconv.Atoi(parts[1])
	if err1 != nil || err2 != nil || h < 0 || h > maxASSHours || m < 0 || m >= 60 {
		return 0, false
	}
	secStr, fracStr, hasFrac := strings.Cut(parts[2], ".")
	s, err3 := strconv.Atoi(secStr)
	if err3 != nil || s < 0 || s >= 60 {
		return 0, false
	}
	var frac time.Duration
	if hasFrac && fracStr != "" {
		if len(fracStr) > 3 {
			fracStr = fracStr[:3]
		}
		f, err := strconv.Atoi(fracStr)
		if err != nil || f < 0 {
			return 0, false
		}
		switch len(fracStr) {
		case 1:
			frac = time.Duration(f) * 100 * time.Millisecond
		case 2:
			frac = time.Duration(f) * 10 * time.Millisecond
		case 3:
			frac = time.Duration(f) * time.Millisecond
		}
	}
	return time.Duration(h)*time.Hour + time.Duration(m)*time.Minute + time.Duration(s)*time.Second + frac, true
}

// parseASSText splits one Dialogue Text field into syllables using \k/\kf/\ko/\K
// override tags. When no karaoke tags are present, it returns a single syllable
// spanning [lineStart, lineEnd] and hasKaraoke=false.
func parseASSText(raw string, lineStart, lineEnd time.Duration) ([]Syllable, bool) {
	var (
		syllables      []Syllable
		textBuf        strings.Builder
		cursor         = lineStart
		pendingDur     time.Duration
		pendingKaraoke bool
		hasKaraoke     bool
		drawing        bool
		noMoreBlocks   bool
	)

	flush := func(end time.Duration) {
		txt := textBuf.String()
		textBuf.Reset()
		if txt == "" {
			return
		}
		if len(syllables) == 0 && strings.TrimSpace(txt) == "" {
			return
		}
		if end < cursor {
			end = cursor
		}
		syllables = append(syllables, Syllable{
			Start: cursor,
			End:   end,
			Text:  txt,
			Kind:  NoteNone,
		})
	}

	for i := 0; i < len(raw); {
		if !noMoreBlocks && raw[i] == '{' {
			if closeRel := strings.IndexByte(raw[i+1:], '}'); closeRel >= 0 {
				block := raw[i+1 : i+1+closeRel]
				var durs []time.Duration
				durs, drawing = parseASSOverrideBlock(block, drawing)
				for _, dur := range durs {
					hasKaraoke = true
					if pendingKaraoke {
						if textBuf.Len() > 0 {
							flush(cursor + pendingDur)
						}
						cursor += pendingDur
					} else if textBuf.Len() > 0 {
						flush(cursor)
					}
					pendingDur = dur
					pendingKaraoke = true
				}
				i += 2 + closeRel
				continue
			}
			noMoreBlocks = true
		}
		if drawing {
			i++
			continue
		}
		if raw[i] == '\\' && i+1 < len(raw) {
			switch raw[i+1] {
			case 'N', 'n', 'h':
				textBuf.WriteByte(' ')
				i += 2
				continue
			}
		}
		textBuf.WriteByte(raw[i])
		i++
	}

	if pendingKaraoke {
		if textBuf.Len() > 0 {
			flush(cursor + pendingDur)
		}
	} else if textBuf.Len() > 0 {
		end := lineEnd
		if hasKaraoke {
			end = cursor
		}
		flush(end)
	}

	if len(syllables) == 0 {
		return nil, false
	}
	return syllables, hasKaraoke
}

// parseASSOverrideBlock extracts \k, \kf, \ko, and \K durations from one {...}
// override block in order, and tracks ASS drawing mode (\p<N> where N>0
// enables drawing mode and \p0 disables it).
func parseASSOverrideBlock(block string, drawing bool) ([]time.Duration, bool) {
	var durs []time.Duration
	for i := 0; i < len(block); i++ {
		if block[i] != '\\' || i+1 >= len(block) {
			continue
		}
		tagStart := i + 1
		if block[tagStart] == 'p' {
			if tagStart+1 == len(block) || block[tagStart+1] == '\\' {
				drawing = false
				continue
			}
			if block[tagStart+1] >= '0' && block[tagStart+1] <= '9' {
				end := tagStart + 1
				nonZero := false
				for end < len(block) && block[end] >= '0' && block[end] <= '9' {
					if block[end] != '0' {
						nonZero = true
					}
					end++
				}
				drawing = nonZero
				i = end - 1
				continue
			}
		}
		var numStart int
		switch {
		case strings.HasPrefix(block[tagStart:], "kf"), strings.HasPrefix(block[tagStart:], "ko"):
			numStart = tagStart + 2
		case block[tagStart] == 'k' || block[tagStart] == 'K':
			numStart = tagStart + 1
		default:
			continue
		}
		if numStart >= len(block) {
			continue
		}
		end := numStart
		if block[end] == '+' || block[end] == '-' {
			end++
		}
		digitsStart := end
		for end < len(block) && block[end] >= '0' && block[end] <= '9' {
			end++
		}
		if end == digitsStart {
			continue
		}
		cs, err := strconv.Atoi(block[numStart:end])
		if err != nil {
			cs = maxASSCentis
		}
		cs = max(0, min(cs, maxASSCentis))
		durs = append(durs, time.Duration(cs)*10*time.Millisecond)
		i = end - 1
	}
	return durs, drawing
}
