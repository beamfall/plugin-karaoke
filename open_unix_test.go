//go:build unix

package karaoke

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"golang.org/x/sys/unix"
)

func TestSidecarReplacementAtOpen(t *testing.T) {
	dir := t.TempDir()
	folder, err := openFolder(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = folder.Close() }()
	// Exercise the final open directly, as if the entry changed just after
	// the regular-file prefilter. No writer will connect to the FIFO.
	if err := unix.Mkfifo(filepath.Join(dir, "pipe"), 0o600); err != nil {
		t.Fatal(err)
	}
	done := make(chan *sidecarFile, 1)
	go func() {
		f, err := openAt(int(folder.Fd()), "pipe")
		if err != nil {
			done <- nil
			return
		}
		done <- regularFile(f)
	}()
	select {
	case file := <-done:
		if file != nil {
			_ = file.Close()
			t.Fatal("accepted a FIFO descriptor")
		}
	case <-time.After(5 * time.Second):
		t.Fatal("open blocked on a replacement FIFO")
	}
	if err := os.Symlink("target", filepath.Join(dir, "link")); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "target"), []byte("lyrics"), 0o600); err != nil {
		t.Fatal(err)
	}
	if f, err := openAt(int(folder.Fd()), "link"); err == nil {
		_ = f.Close()
		t.Fatal("followed a replacement symlink")
	}
}

func TestSidecarDirectoryIsPinned(t *testing.T) {
	parent := t.TempDir()
	dir := filepath.Join(parent, "library")
	if err := os.Mkdir(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	folder, err := openFolder(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = folder.Close() }()
	if err := os.Rename(dir, dir+".old"); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(parent, dir); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(parent, "song.lrc"), []byte("outside"), 0o600); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"song.lrc", "../song.lrc", filepath.Join(parent, "song.lrc")} {
		if file := openRegular(folder, name); file != nil {
			_ = file.Close()
			t.Errorf("opened outside file via %q", name)
		}
	}
	if f, err := openFolder(dir); err == nil {
		_ = f.Close()
		t.Fatal("followed a replacement directory symlink")
	}
}
