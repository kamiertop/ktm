//go:build darwin || freebsd || linux || netbsd

package sound

import (
	"runtime"

	"github.com/ebitengine/purego"
)

func openLibrary(name string) (uintptr, error) {
	filename := "lib" + name + "-2.0.so.0"
	if name == "gstreamer" {
		filename = "libgstreamer-1.0.so.0"
	}
	if runtime.GOOS == "darwin" {
		filename = "lib" + name + "-2.0.0.dylib"
		if name == "gstreamer" {
			filename = "libgstreamer-1.0.0.dylib"
		}
	}
	return purego.Dlopen(filename, purego.RTLD_NOW|purego.RTLD_GLOBAL)
}

func librarySymbol(handle uintptr, name string) (uintptr, error) {
	return purego.Dlsym(handle, name)
}
