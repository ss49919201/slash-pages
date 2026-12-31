package view

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestRender(t *testing.T) {
	page := MustParse(`{{define "title"}}About{{end}}{{define "content"}}<p>{{.}}</p>{{end}}`)
	rec := httptest.NewRecorder()
	page.Render(rec, "<b>")

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d", rec.Code)
	}
	for _, want := range []string{"<!DOCTYPE html>", "<title>About</title>", "<p>&lt;b&gt;</p>"} {
		if !strings.Contains(rec.Body.String(), want) {
			t.Errorf("body does not contain %q", want)
		}
	}
}

func TestRenderError(t *testing.T) {
	page := MustParse(`{{define "content"}}partial {{.Missing}}{{end}}`)
	rec := httptest.NewRecorder()
	page.Render(rec, struct{}{})

	if rec.Code != http.StatusInternalServerError {
		t.Errorf("status = %d, want 500", rec.Code)
	}
	if strings.Contains(rec.Body.String(), "partial") {
		t.Error("body contains the half-rendered page")
	}
}
