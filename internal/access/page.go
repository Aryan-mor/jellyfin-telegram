package access

import (
	_ "embed"
	"html/template"
	"net/http"

	"github.com/Aryan-mor/jellyfin-telegram/internal/version"
)

const releases = "https://github.com/" + version.Repo + "/releases"

//go:embed page.html
var pageText string

var page = template.Must(template.New("page").Parse(pageText))

type pageData struct {
	Releases string
	// Release holds the files of this service's own version. It is empty for a build from source.
	Release string
}

// Page is what a browser gets at the old panel address. The settings are in the desktop app.
func Page(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	data := pageData{Releases: releases}
	if version.Version != "dev" {
		data.Release = releases + "/download/v" + version.Version
	}
	_ = page.Execute(w, data)
}
