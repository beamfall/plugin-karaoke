//go:build unix

package karaoke

import (
	"os"
	"runtime"

	"golang.org/x/sys/unix"
)

const readFlags = unix.O_RDONLY | unix.O_CLOEXEC | unix.O_NOFOLLOW | unix.O_NONBLOCK | unix.O_NOCTTY

// openFolder follows a symlinked media folder, as the host's scan does. Links
// are refused only for the sidecars inside it.
func openFolder(path string) (*os.File, error) {
	fd, err := unix.Open(path, readFlags&^unix.O_NOFOLLOW|unix.O_DIRECTORY, 0)
	if err != nil {
		return nil, err
	}
	return os.NewFile(uintptr(fd), path), nil
}

func openChild(folder *os.File, name string) (*os.File, error) {
	defer runtime.KeepAlive(folder)
	dir := int(folder.Fd())
	// Avoid opening known devices. This is only a filter: a replacement
	// FIFO or link must still be harmless at openat time.
	var st unix.Stat_t
	if err := unix.Fstatat(dir, name, &st, unix.AT_SYMLINK_NOFOLLOW); err != nil {
		return nil, err
	}
	if st.Mode&unix.S_IFMT != unix.S_IFREG {
		return nil, os.ErrInvalid
	}
	return openAt(dir, name)
}

func openAt(dir int, name string) (*os.File, error) {
	fd, err := unix.Openat(dir, name, readFlags, 0)
	if err != nil {
		return nil, err
	}
	return os.NewFile(uintptr(fd), name), nil
}
