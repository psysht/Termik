//go:build !windows

package app

import "errors"

func installedScope(dir string) (string, error) {
	return "", errors.New("обновление доступно только в Windows")
}

func launchUpdateAfterExit(exe, staged, dir string, portable bool, scope string) error {
	return errors.New("обновление доступно только в Windows")
}
