//go:build !windows

package library

import "strings"

func isHidden(_ string, name string) (bool, error) {
	return strings.HasPrefix(name, "."), nil
}
