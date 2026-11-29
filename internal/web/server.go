// Package web serves the local QRIS-GO-DINAMIS web UI on localhost.
// Everything runs on the user's own machine; nothing is sent anywhere.
package web

import (
	"context"
	"embed"
	"fmt"
	"io/fs"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"
)

//go:embed static
var staticFS embed.FS

// Handler returns the full HTTP handler (static UI + JSON API).
func Handler() http.Handler {
	mux := http.NewServeMux()
	sub, _ := fs.Sub(staticFS, "static")
	mux.Handle("/", http.FileServer(http.FS(sub)))
	mux.HandleFunc("/api/parse", handleParse)
	mux.HandleFunc("/api/mcc", handleMCC)
	mux.HandleFunc("/api/convert", handleConvert)
	mux.HandleFunc("/api/decode", handleDecode)
	mux.HandleFunc("/api/saved", handleSaved)
	mux.HandleFunc("/api/qr", handleQR)
	mux.HandleFunc("/api/qr-svg", handleQRSVG)
	mux.HandleFunc("/api/saved/export", handleExport)
	mux.HandleFunc("/api/saved/import", handleImport)
	return mux
}

// Serve runs the web server on port until Ctrl+C, then returns nil.
func Serve(port int) error {
	addr := fmt.Sprintf("127.0.0.1:%d", port)
	srv := &http.Server{Addr: addr, Handler: Handler(), ReadHeaderTimeout: 10 * time.Second}
	done := make(chan os.Signal, 1)
	signal.Notify(done, os.Interrupt, syscall.SIGTERM)
	go func() {
		<-done
		ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
		defer cancel()
		_ = srv.Shutdown(ctx)
	}()
	fmt.Printf("Web jalan di http://localhost:%d\n", port)
	err := srv.ListenAndServe()
	if err == http.ErrServerClosed {
		return nil
	}
	return err
}
