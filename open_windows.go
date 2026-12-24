package karaoke

import (
	"os"
	"path/filepath"
	"reflect"
	"runtime"

	"golang.org/x/sys/windows"
)

const shareMode = windows.FILE_SHARE_READ | windows.FILE_SHARE_WRITE | windows.FILE_SHARE_DELETE

// openFolder follows a linked media folder, as the host's scan does. Links are
// refused only for the sidecars inside it.
func openFolder(path string) (*os.File, error) {
	// CreateFile, unlike os.Open, does not lift the MAX_PATH limit itself.
	abs, err := filepath.Abs(path)
	if err != nil {
		return nil, err
	}
	p, err := windows.UTF16PtrFromString(extendedPath(abs))
	if err != nil {
		return nil, err
	}
	h, err := windows.CreateFile(p, windows.GENERIC_READ, shareMode, nil, windows.OPEN_EXISTING,
		windows.FILE_FLAG_BACKUP_SEMANTICS, 0)
	if err != nil {
		return nil, err
	}
	return diskFile(h, path, true)
}

// A single component relative to a disk directory cannot enter the named
// pipe namespace. Open the reparse point itself so it can be rejected.
func openChild(folder *os.File, name string) (*os.File, error) {
	defer runtime.KeepAlive(folder)
	n, err := windows.NewNTUnicodeString(name)
	if err != nil {
		return nil, err
	}
	attrs := windows.OBJECT_ATTRIBUTES{
		RootDirectory: windows.Handle(folder.Fd()),
		ObjectName:    n,
		Attributes:    windows.OBJ_CASE_INSENSITIVE,
	}
	attrs.Length = uint32(reflect.TypeFor[windows.OBJECT_ATTRIBUTES]().Size())
	var h windows.Handle
	var status windows.IO_STATUS_BLOCK
	err = windows.NtCreateFile(&h, windows.FILE_GENERIC_READ, &attrs, &status, nil, 0, shareMode,
		windows.FILE_OPEN, windows.FILE_OPEN_REPARSE_POINT|windows.FILE_NON_DIRECTORY_FILE|windows.FILE_SYNCHRONOUS_IO_NONALERT, 0, 0)
	if err != nil {
		return nil, err
	}
	return diskFile(h, name, false)
}

func diskFile(h windows.Handle, name string, directory bool) (*os.File, error) {
	var info windows.ByHandleFileInformation
	if windows.GetFileInformationByHandle(h, &info) != nil ||
		info.FileAttributes&windows.FILE_ATTRIBUTE_REPARSE_POINT != 0 ||
		(info.FileAttributes&windows.FILE_ATTRIBUTE_DIRECTORY != 0) != directory {
		_ = windows.CloseHandle(h)
		return nil, os.ErrInvalid
	}
	return os.NewFile(uintptr(h), name), nil
}
