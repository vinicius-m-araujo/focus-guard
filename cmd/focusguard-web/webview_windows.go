//go:build windows

package main

import (
	"errors"

	"github.com/jchv/go-webview2"
)

const (
	defaultWindowTitle  = "FocusGuard"
	defaultWindowWidth  = 1200
	defaultWindowHeight = 800
)

// openWebView abre a interface do FocusGuard em uma janela desktop nativa
// usando Microsoft Edge WebView2 e bloqueia até o usuário fechar a janela.
func openWebView(url string) error {
	w := webview2.NewWithOptions(webview2.WebViewOptions{
		Debug:     false,
		AutoFocus: true,
		WindowOptions: webview2.WindowOptions{
			Title:  defaultWindowTitle,
			Width:  defaultWindowWidth,
			Height: defaultWindowHeight,
			Center: true,
		},
	})
	if w == nil {
		return errors.New("falha ao inicializar WebView2 (verifique se o Microsoft Edge WebView2 Runtime está instalado)")
	}
	defer w.Destroy()

	w.SetSize(defaultWindowWidth, defaultWindowHeight, webview2.HintNone)
	w.Navigate(url)
	w.Run()
	return nil
}
