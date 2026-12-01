package sound

import "golang.org/x/sys/windows"

func openLibrary(name string) (uintptr, error) {
	version := "-2.0-0.dll"
	if name == "gstreamer" {
		version = "-1.0-0.dll"
	}
	handle, err := windows.LoadLibrary(name + version)
	if err != nil {
		handle, err = windows.LoadLibrary("lib" + name + version)
	}
	return uintptr(handle), err
}

func librarySymbol(handle uintptr, name string) (uintptr, error) {
	return windows.GetProcAddress(windows.Handle(handle), name)
}
