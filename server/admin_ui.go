package main

import (
	"embed"
	"io/fs"
	"net/http"
)

//go:embed admin_ui/*
var adminUIFS embed.FS

func adminUIHandler() http.Handler {
	sub, err := fs.Sub(adminUIFS, "admin_ui")
	if err != nil {
		panic(err)
	}
	return http.StripPrefix("/admin/", http.FileServer(http.FS(sub)))
}
