// focusguard-web serve a interface web do FocusGuard (React + TypeScript) e
// faz proxy das ações IPC para o daemon, permitindo controlar o FocusGuard
// pelo navegador sem acesso direto ao socket/TCP.
//
// O processo roda em user-space (sem manifest de administrador) e por demanda
// — tanto pelo atalho do Desktop quanto pelo comando "focusguard web". A UI
// compilada é embutida no binário via go:embed (execute "make ui" antes de
// compilar para incluir a última versão do frontend).
package main

import (
	"embed"
	"errors"
	"flag"
	"io/fs"
	"log"
	"net"
	"net/http"
	"os"
	"strings"
	"syscall"
	"time"

	"focusguard/internal/transport/httpapi"
	"focusguard/internal/transport/ipc"
)

//go:embed all:assets
var embeddedAssets embed.FS

// openBrowserFn e checkHealthFn são injetáveis nos testes unitários.
var (
	openBrowserFn = openBrowser
	checkHealthFn = webHealthOK
)

func main() {
	stopLog := setupLogging()
	defer stopLog()

	addr := flag.String("addr", httpapi.DefaultAddr, "endereço de escuta (somente localhost)")
	assetsDir := flag.String("assets", "", "diretório alternativo com a UI compilada (dev; vazio = embutida)")
	headless := flag.Bool("headless", false, "executa apenas o servidor HTTP sem abrir o navegador automaticamente")
	flag.Parse()

	assets, err := fs.Sub(embeddedAssets, "assets")
	if err != nil {
		log.Fatalf("focusguard-web: assets embutidos indisponíveis: %v", err)
	}
	if *assetsDir != "" {
		if fi, err := os.Stat(*assetsDir); err != nil || !fi.IsDir() {
			log.Fatalf("focusguard-web: diretório de assets inválido: %q", *assetsDir)
		}
		assets = os.DirFS(*assetsDir)
	}

	handler := httpapi.New(ipc.NewClient(), assets).Handler()
	server := &http.Server{
		Addr:              *addr,
		Handler:           handler,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       15 * time.Second,
		WriteTimeout:      30 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	ln, err := net.Listen("tcp", *addr)
	if err != nil {
		if isAddrInUse(err) {
			url := "http://" + *addr
			if handleAddrInUse(url, *headless) {
				log.Printf("[focusguard-web] Instância existente saudável em %s — navegador reaberto.", url)
				return
			}
			// O "loop" da edição Server: uma instância antiga segurando a
			// porta faz cada spawn novo morrer aqui em silêncio. Deixa a
			// causa explícita no log de auditoria para quem investigar.
			log.Fatalf("focusguard-web: a porta %s já está em uso por outra instância (%v). Encerre o processo antigo (taskkill /f /im focusguard-web.exe) e tente de novo — ou abra http://%s no navegador se a interface já estiver no ar.", *addr, err, *addr)
		}
		log.Fatalf("focusguard-web: %v", err)
	}

	if err := serveAndOpen(ln, server, *headless); err != nil {
		log.Fatalf("focusguard-web: %v", err)
	}
}

// serveAndOpen inicia o servidor HTTP no listener informado, abre o navegador
// padrão (a menos que headless=true) e bloqueia até o servidor encerrar.
func serveAndOpen(ln net.Listener, server *http.Server, headless bool) error {
	url := "http://" + ln.Addr().String()
	log.Printf("[focusguard-web] Interface web: %s (headless=%v)", url, headless)

	if !headless {
		openBrowserFn(url)
	}

	if err := server.Serve(ln); err != nil && !errors.Is(err, http.ErrServerClosed) {
		return err
	}
	return nil
}

// handleAddrInUse reabre o navegador e retorna true quando outra instância já
// responde com sucesso em /api/health e o modo não é headless.
func handleAddrInUse(url string, headless bool) bool {
	if headless {
		return false
	}
	if !checkHealthFn(url) {
		return false
	}
	openBrowserFn(url)
	return true
}

// webHealthOK sonda /api/health da URL informada com timeout curto.
func webHealthOK(url string) bool {
	client := &http.Client{Timeout: 500 * time.Millisecond}
	resp, err := client.Get(url + "/api/health")
	if err != nil {
		return false
	}
	defer resp.Body.Close()
	return resp.StatusCode == http.StatusOK
}

// isAddrInUse reports whether err is a TCP bind "address already in use"
// (EADDRINUSE / WSAEADDRINUSE=10048 / mensagens localizadas do Windows).
func isAddrInUse(err error) bool {
	if err == nil {
		return false
	}
	if errors.Is(err, syscall.EADDRINUSE) {
		return true
	}
	var errno syscall.Errno
	if errors.As(err, &errno) && errno == 10048 {
		return true
	}
	msg := strings.ToLower(err.Error())
	return strings.Contains(msg, "in use") || strings.Contains(msg, "em uso") ||
		strings.Contains(msg, "already in use") || strings.Contains(msg, "uma utilização")
}
