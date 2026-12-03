package history

import (
	"errors"

	"golang.org/x/sys/windows"
)

// MoveFile publishes the snapshot without replacing a database opened by another process.
func publishDatabase(snapshot, path string) error {
	source, err := windows.UTF16PtrFromString(snapshot)
	if err != nil {
		return err
	}
	destination, err := windows.UTF16PtrFromString(path)
	if err != nil {
		return err
	}
	err = windows.MoveFile(source, destination)
	if errors.Is(err, windows.ERROR_ALREADY_EXISTS) || errors.Is(err, windows.ERROR_FILE_EXISTS) {
		return nil
	}
	return err
}
