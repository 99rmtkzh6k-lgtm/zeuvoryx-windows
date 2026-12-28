//go:build !windows

package main

import "errors"

func windowsStartupAction(mode string) (string, error) {
	return "", errors.New("inicialização opcional disponível somente no Windows")
}
