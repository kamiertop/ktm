package library

import (
	"os"
	"strings"

	"golang.org/x/sys/windows"
)

func isHidden(path, name string) (bool, error) {
	if strings.HasPrefix(name, ".") {
		return true, nil
	}
	namePtr, err := windows.UTF16PtrFromString(path)
	if err != nil {
		return false, err
	}
	attr, err := windows.GetFileAttributes(namePtr)
	if err != nil {
		return false, &os.PathError{Op: "GetFileAttributes", Path: path, Err: err}
	}
	return attr&windows.FILE_ATTRIBUTE_HIDDEN != 0, nil
}
