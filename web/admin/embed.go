package adminui

import (
	"embed"
	"io/fs"
	"net/http"
)

//go:embed index.html styles js
var files embed.FS

// Handler returns an http.Handler serving the modular embedded Web Admin console under /admin/.
func Handler() http.Handler {
	sub, err := fs.Sub(files, ".")
	if err != nil {
		panic(err)
	}
	return http.StripPrefix("/admin/", http.FileServer(http.FS(sub)))
}
