//go:build !windows

package history

import (
	"errors"
	"os"
)

func publishDatabase(snapshot, path string) error {
	err := os.Link(snapshot, path)
	if errors.Is(err, os.ErrExist) {
		return nil
	}
	return err
}
