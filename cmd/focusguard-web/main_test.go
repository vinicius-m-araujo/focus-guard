package main

import (
	"net"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestRun_OpensBrowserWhenNotHeadless(t *testing.T) {
	origOpen := openBrowserFn
	origHealth := checkHealthFn
	t.Cleanup(func() {
		openBrowserFn = origOpen
		checkHealthFn = origHealth
	})

	opened := ""
	openBrowserFn = func(url string) { opened = url }
	checkHealthFn = func(string) bool { return false }

	srv := &http.Server{Handler: http.NewServeMux()}
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listen: %v", err)
	}
	wantURL := "http://" + ln.Addr().String()
	go func() {
		time.Sleep(50 * time.Millisecond)
		_ = srv.Close()
	}()

	if err := serveAndOpen(ln, srv, false); err != nil {
		t.Fatalf("serveAndOpen returned error: %v", err)
	}
	if opened != wantURL {
		t.Errorf("openBrowserFn called with %q, want %q", opened, wantURL)
	}
}

func TestRun_SkipsBrowserWhenHeadless(t *testing.T) {
	origOpen := openBrowserFn
	t.Cleanup(func() { openBrowserFn = origOpen })

	opened := false
	openBrowserFn = func(string) { opened = true }

	srv := &http.Server{Handler: http.NewServeMux()}
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listen: %v", err)
	}
	go func() {
		time.Sleep(50 * time.Millisecond)
		_ = srv.Close()
	}()

	if err := serveAndOpen(ln, srv, true); err != nil {
		t.Fatalf("serveAndOpen returned error: %v", err)
	}
	if opened {
		t.Error("openBrowserFn should not be called when headless=true")
	}
}

func TestHandleAddrInUse_ReopensBrowserWhenHealthy(t *testing.T) {
	origOpen := openBrowserFn
	origHealth := checkHealthFn
	t.Cleanup(func() {
		openBrowserFn = origOpen
		checkHealthFn = origHealth
	})

	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/api/health" {
			w.WriteHeader(http.StatusOK)
			return
		}
		w.WriteHeader(http.StatusNotFound)
	}))
	defer ts.Close()

	opened := ""
	openBrowserFn = func(url string) { opened = url }
	checkHealthFn = webHealthOK

	if !handleAddrInUse(ts.URL, false) {
		t.Fatal("handleAddrInUse should return true when existing server is healthy")
	}
	if opened != ts.URL {
		t.Errorf("openBrowserFn called with %q, want %q", opened, ts.URL)
	}
}

func TestHandleAddrInUse_ReturnsFalseWhenHeadless(t *testing.T) {
	origOpen := openBrowserFn
	origHealth := checkHealthFn
	t.Cleanup(func() {
		openBrowserFn = origOpen
		checkHealthFn = origHealth
	})

	opened := false
	openBrowserFn = func(string) { opened = true }
	checkHealthFn = func(string) bool { return true }

	if handleAddrInUse("http://127.0.0.1:48902", true) {
		t.Fatal("handleAddrInUse should return false when headless=true")
	}
	if opened {
		t.Error("openBrowserFn should not be called when headless=true")
	}
}

func TestHandleAddrInUse_ReturnsFalseWhenUnhealthy(t *testing.T) {
	origOpen := openBrowserFn
	origHealth := checkHealthFn
	t.Cleanup(func() {
		openBrowserFn = origOpen
		checkHealthFn = origHealth
	})

	opened := false
	openBrowserFn = func(string) { opened = true }
	checkHealthFn = func(string) bool { return false }

	if handleAddrInUse("http://127.0.0.1:48902", false) {
		t.Fatal("handleAddrInUse should return false when existing server is unhealthy")
	}
	if opened {
		t.Error("openBrowserFn should not be called when existing server is unhealthy")
	}
}
