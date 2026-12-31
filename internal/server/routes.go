package server

import (
	"net/http"

	"github.com/ss49919201/slash-pages/internal/home"
)

// Routes lists every URL of the site.
func Routes() http.Handler {
	mux := http.NewServeMux()
	// {$} limits the match to "/" itself, so unknown paths return 404.
	mux.HandleFunc("GET /{$}", home.Handle)
	return mux
}
