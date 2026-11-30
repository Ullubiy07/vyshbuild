package web

import (
	"embed"
	"net/http"
)

//go:embed index.html styles.css app.mjs
var assets embed.FS

func Handler() http.Handler {
	return http.FileServerFS(assets)
}
