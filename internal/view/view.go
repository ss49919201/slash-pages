// Package view renders pages inside the layout shared by the whole site.
package view

import (
	"bytes"
	_ "embed"
	"html/template"
	"log"
	"net/http"
)

//go:embed layout.html
var layoutHTML string

var layout = template.Must(template.New("layout").Parse(layoutHTML))

// Page is a page template combined with the shared layout.
type Page struct {
	tmpl *template.Template
}

// MustParse builds a Page from HTML that defines "content" and, optionally,
// "title". It panics on invalid templates, so call it from package variables.
func MustParse(pageHTML string) *Page {
	tmpl := template.Must(template.Must(layout.Clone()).Parse(pageHTML))
	if tmpl.Lookup("content") == nil {
		panic(`view: page does not define "content"`)
	}
	return &Page{tmpl: tmpl}
}

// Render writes the page. It renders to a buffer first, so a template error
// results in a 500 instead of a half-written page.
func (p *Page) Render(w http.ResponseWriter, data any) {
	var buf bytes.Buffer
	if err := p.tmpl.Execute(&buf, data); err != nil {
		log.Printf("render page: %v", err)
		http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	buf.WriteTo(w)
}
