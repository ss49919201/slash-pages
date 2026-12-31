// Package home implements the root page.
package home

import (
	_ "embed"
	"net/http"

	"github.com/ss49919201/slash-pages/internal/view"
)

//go:embed home.html
var pageHTML string

var page = view.MustParse(pageHTML)

func Handle(w http.ResponseWriter, _ *http.Request) {
	page.Render(w, nil)
}
