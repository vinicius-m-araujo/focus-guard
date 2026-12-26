//go:build windows

package main

import (
	"os/exec"
)

// openBrowser abre a URL no navegador padrão do sistema.
func openBrowser(url string) {
	cmd := exec.Command("rundll32", "url.dll,FileProtocolHandler", url)
	_ = cmd.Start()
}
