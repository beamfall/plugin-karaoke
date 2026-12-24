package karaoke

import (
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

const (
	// maxSidecarBytes bounds every sidecar read: a real LRC or UltraStar file
	// is a few KiB, so anything past 1 MiB is not one.
	maxSidecarBytes = 1 << 20
	// maxFolderTxtBytes bounds each .txt the folder scan reads, and
	// maxFolderScanBytes the scan's total: an UltraStar file is tens of KiB,
	// and the scan runs for every file of a folder on every hook call.
	maxFolderTxtBytes  = 256 << 10
	maxFolderScanBytes = 2 << 20
	// maxFolderTxtFiles bounds how many .txt files the UltraStar folder scan
	// reads per hook call, keeping large flat folders bounded without
	// aborting discovery when a folder holds many non-.txt media files.
	maxFolderTxtFiles = 64
	// maxFolderEntries bounds how many directory entries ultraStarNaming
	// enumerates per hook call so huge flat folders stay O(1).
	maxFolderEntries = 256
	// cdgPacketBytes is the CD+G subcode packet size: a .cdg is a whole
	// number of 24-byte packets.
	cdgPacketBytes = 24
)

// Sidecar extensions, lowercase without the dot. These are the values the
// bundle declares as InteractiveSidecars.
const (
	extCDG = "cdg"
	extLRC = "lrc"
	extTXT = "txt"
	extASS = "ass"
	extSSA = "ssa"
)

// sidecars is what sits beside one media file.
type sidecars struct {
	cdg bool
	// cdgPath is the .cdg sidecar's path when cdg is true.
	cdgPath   string
	lrc       *LRC
	ass       *Lyrics
	ultraStar *UltraStar
	// ultraStarVideo reports that the file is the #VIDEO of an UltraStar
	// song whose #AUDIO is another file: a part of that song, not a song.
	ultraStarVideo bool
}

// findSidecars looks beside path for the karaoke companions of the same stem:
// a .cdg (MP3+G), a .lrc, and an UltraStar .txt. An UltraStar .txt is also
// recognized under another name in a small song folder when its #AUDIO/#MP3
// header names this file. Unreadable or invalid sidecars are absent, never an
// error: a parse hook must not fail a scan.
func findSidecars(path string) sidecars {
	var found sidecars
	folder, err := openFolder(filepath.Dir(path))
	if err != nil {
		return found
	}
	defer func() { _ = folder.Close() }()
	base := filepath.Base(path)
	stem := strings.TrimSuffix(base, filepath.Ext(base))
	if file := sibling(folder, stem, extCDG); file != nil {
		if file.size > 0 && file.size%cdgPacketBytes == 0 {
			found.cdg, found.cdgPath = true, filepath.Join(folder.Name(), file.Name())
		}
		_ = file.Close()
	}
	if file := sibling(folder, stem, extLRC); file != nil {
		if data, ok := file.readBounded(maxSidecarBytes); ok {
			if lrc, err := ParseLRC(data); err == nil {
				found.lrc = &lrc
			}
		}
	}
	for _, ext := range []string{extASS, extSSA} {
		if file := sibling(folder, stem, ext); file != nil {
			if data, ok := file.readBounded(maxSidecarBytes); ok {
				if ass, err := ParseASS(data); err == nil {
					found.ass = &ass
					break
				}
			}
		}
	}
	if file := sibling(folder, stem, extTXT); file != nil {
		if data, ok := file.readBounded(maxSidecarBytes); ok {
			if song, err := ParseUltraStar(data); err == nil {
				found.claim(&song, base, true)
			}
		}
	}
	if found.ultraStar == nil && !found.ultraStarVideo {
		ultraStarNaming(folder, base, &found)
	}
	return found
}

// claim records song against the file named base: as its UltraStar song when
// the song's audio is this file (or, for a same-stem .txt, when the song names
// no audio), or as the song's video when #VIDEO names this file and #AUDIO
// another. It reports whether the song named the file at all.
func (found *sidecars) claim(song *UltraStar, base string, sameStem bool) bool {
	switch {
	case sameName(song.Audio, base), sameStem && song.Audio == "":
		found.ultraStar = song
		return true
	case song.Video != "" && sameName(song.Video, base):
		found.ultraStarVideo = true
		return true
	}
	return false
}

func sameName(header, base string) bool {
	return strings.EqualFold(filepath.Base(filepath.FromSlash(header)), base)
}

// ultraStarNaming scans a bounded prefix of a folder for an UltraStar .txt
// whose #AUDIO or #VIDEO names base, and claims the first one found.
func ultraStarNaming(folder *os.File, base string, found *sidecars) {
	entries, _ := folder.ReadDir(maxFolderEntries)
	if len(entries) == 0 {
		return
	}
	sort.Slice(entries, func(i, j int) bool { return entries[i].Name() < entries[j].Name() })
	budget := maxFolderScanBytes
	txtRead := 0
	for _, entry := range entries {
		if !entry.Type().IsRegular() || !strings.EqualFold(strings.TrimPrefix(filepath.Ext(entry.Name()), "."), extTXT) {
			continue
		}
		if txtRead >= maxFolderTxtFiles || budget <= 0 {
			return
		}
		txtRead++
		file := openRegular(folder, entry.Name())
		if file == nil {
			continue
		}
		data, ok := file.readBounded(min(maxFolderTxtBytes, budget))
		budget -= len(data)
		if !ok {
			continue
		}
		if song, err := ParseUltraStar(data); err == nil && found.claim(&song, base, false) {
			return
		}
	}
}

// sibling opens the first regular file matching stem+"."+ext in any case.
func sibling(folder *os.File, stem, ext string) *sidecarFile {
	// All extensions are three ASCII letters. Probe the eight spellings
	// in constant space, without listing a large library for each track.
	upper := strings.ToUpper(ext)
	for _, mask := range [...]int{0, 7, 1, 2, 3, 4, 5, 6} {
		suffix := []byte(ext)
		for i := range suffix {
			if mask&(1<<i) != 0 {
				suffix[i] = upper[i]
			}
		}
		if file := openRegular(folder, stem+"."+string(suffix)); file != nil {
			return file
		}
	}
	return nil
}

type sidecarFile struct {
	*os.File
	size int64
}

// Only single components may be opened relative to the pinned media directory.
// The entry can change after enumeration, so validate the actual descriptor.
func openRegular(folder *os.File, name string) *sidecarFile {
	if !filepath.IsLocal(name) || filepath.Base(name) != name || name == "." {
		return nil
	}
	f, err := openChild(folder, name)
	if err != nil {
		return nil
	}
	return regularFile(f)
}

func regularFile(f *os.File) *sidecarFile {
	info, err := f.Stat()
	if err != nil || !info.Mode().IsRegular() {
		_ = f.Close()
		return nil
	}
	return &sidecarFile{File: f, size: info.Size()}
}

// readBounded consumes and closes the file. Limit the read even if it grows.
func (f *sidecarFile) readBounded(limit int) ([]byte, bool) {
	defer func() { _ = f.Close() }()
	if f.size > int64(limit) {
		return nil, false
	}
	data, err := io.ReadAll(io.LimitReader(f, int64(limit)+1))
	if err != nil || len(data) > limit {
		return nil, false
	}
	return data, true
}
