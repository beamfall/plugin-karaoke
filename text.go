package karaoke

import (
	"bytes"
	"strings"
	stdunicode "unicode"
	"unicode/utf8"

	"golang.org/x/text/encoding"
	"golang.org/x/text/encoding/charmap"
	"golang.org/x/text/encoding/japanese"
	"golang.org/x/text/encoding/simplifiedchinese"
	"golang.org/x/text/encoding/traditionalchinese"
	"golang.org/x/text/encoding/unicode"
)

// decodeText turns a sidecar's bytes into UTF-8 text. Karaoke sidecars are
// often old and not Unicode, so it honors a byte-order mark (UTF-8 or
// UTF-16), keeps valid UTF-8 as is, and otherwise reads the bytes in the
// declared legacy code page. When no legacy encoding is declared, it tries
// Shift-JIS, Big5, and GBK before falling back to Windows-1252.
func decodeText(data []byte, declared string) string {
	switch {
	case bytes.HasPrefix(data, []byte{0xEF, 0xBB, 0xBF}):
		return strings.ToValidUTF8(string(data[3:]), "")
	case bytes.HasPrefix(data, []byte{0xFF, 0xFE}), bytes.HasPrefix(data, []byte{0xFE, 0xFF}):
		decoded, err := unicode.UTF16(unicode.BigEndian, unicode.UseBOM).NewDecoder().Bytes(data)
		if err == nil {
			return string(decoded)
		}
	}
	if utf8.Valid(data) {
		return string(data)
	}
	if enc := legacyEncoding(declared); enc != nil {
		if decoded, err := enc.NewDecoder().Bytes(data); err == nil {
			return string(decoded)
		}
	} else if s, ok := detectCJK(data); ok {
		return s
	}
	decoded, err := charmap.Windows1252.NewDecoder().Bytes(data)
	if err != nil {
		return strings.ToValidUTF8(string(data), "")
	}
	return string(decoded)
}

// legacyEncoding maps an UltraStar #ENCODING value to a decoder, or nil when
// absent or unrecognized.
func legacyEncoding(declared string) encoding.Encoding {
	switch strings.ToUpper(strings.NewReplacer("-", "", " ", "", "_", "").Replace(declared)) {
	case "CP1250", "WINDOWS1250":
		return charmap.Windows1250
	case "CP1251", "WINDOWS1251":
		return charmap.Windows1251
	case "CP1252", "WINDOWS1252":
		return charmap.Windows1252
	case "LATIN1", "ISO88591":
		return charmap.ISO8859_1
	case "SHIFTJIS", "SJIS", "CP932", "WINDOWS932", "WINDOWS31J", "MSKANJI":
		return japanese.ShiftJIS
	case "GBK", "CP936", "WINDOWS936", "GB2312":
		return simplifiedchinese.GBK
	case "GB18030":
		return simplifiedchinese.GB18030
	case "BIG5", "CP950", "WINDOWS950":
		return traditionalchinese.Big5
	default:
		return nil
	}
}

// detectCJK attempts Shift-JIS, GBK, and Big5 decoding for undeclared legacy
// files, accepting a candidate only when it decodes cleanly with at least two
// CJK characters and no accented-word pattern typical of Windows-1252.
func detectCJK(data []byte) (string, bool) {
	var best string
	bestCount := 1 // Require at least two characters; prefer GBK on a Chinese tie.
	for _, enc := range []encoding.Encoding{
		japanese.ShiftJIS,
		simplifiedchinese.GBK,
		traditionalchinese.Big5,
	} {
		if hasLatinWordAfterHighByte(data, enc == japanese.ShiftJIS) {
			continue
		}
		decoded, err := enc.NewDecoder().Bytes(data)
		if err != nil {
			continue
		}
		s := string(decoded)
		if strings.ContainsRune(s, utf8.RuneError) {
			continue
		}
		cjk := 0
		for _, r := range s {
			// Kana are evidence for Japanese only. GBK maps common Big5
			// pairs to kana (e.g. 中文 becomes いゅ).
			if stdunicode.Is(stdunicode.Han, r) || (enc == japanese.ShiftJIS && r < 0xFF00 &&
				stdunicode.In(r, stdunicode.Hiragana, stdunicode.Katakana)) {
				cjk++
			}
		}
		if cjk > bestCount {
			if enc == japanese.ShiftJIS {
				return s, true
			}
			best, bestCount = s, cjk
		}
	}
	return best, best != ""
}

func hasLatinWordAfterHighByte(data []byte, shiftJIS bool) bool {
	previousLetter := false
	for i := 0; i < len(data); {
		b := data[i]
		// Halfwidth kana are single bytes even between ASCII letters.
		// They don't count toward detectCJK's two-character threshold.
		if b < 0x80 || (shiftJIS && b >= 0xA1 && b <= 0xDF) {
			previousLetter = isASCIILetter(b)
			i++
			continue
		}
		// An accent or smart apostrophe may precede just one letter
		// (très, it's). A previous pair's trail is not a standalone letter.
		if previousLetter && (b >= 0xC0 || b == 0x92) && i+1 < len(data) && isASCIILetter(data[i+1]) {
			return true
		}
		previousLetter = false
		// ASCII letters are valid Shift-JIS trails (e.g. 8A 79 in 音楽ABC).
		// Only exempt the lower lead range: E0-EF also encode accented
		// Windows-1252 letters, so keep checking those for words like Frère.
		if shiftJIS && b >= 0x81 && b <= 0x9F {
			i += 2
			continue
		}
		if i+2 < len(data) && isASCIILetter(data[i+1]) && isASCIILetter(data[i+2]) {
			return true
		}
		i += 2
	}
	return false
}

func isASCIILetter(b byte) bool {
	return (b >= 'a' && b <= 'z') || (b >= 'A' && b <= 'Z')
}
