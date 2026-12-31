package main

import (
	_ "embed"
	"net/http"
)

//go:embed templates/index.html
var indexHTML []byte

func newHandler() http.Handler {
	mux := http.NewServeMux()
	// {$} limits the match to "/" itself, so unknown paths return 404.
	mux.HandleFunc("GET /{$}", handleIndex)
	return mux
}

func handleIndex(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Write(indexHTML)
}
