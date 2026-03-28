package api

import (
	"embed"
	"io/fs"
	"net/http"

	"github.com/go-chi/chi/v5"
)

//go:embed all:swagger_static
var swaggerFiles embed.FS

func registerSwagger(r chi.Router) {
	subFS, err := fs.Sub(swaggerFiles, "swagger_static")
	if err != nil {
		panic("swagger: " + err.Error())
	}
	h := http.StripPrefix("/swagger/", http.FileServer(http.FS(subFS)))
	r.Get("/swagger", func(w http.ResponseWriter, req *http.Request) {
		http.Redirect(w, req, "/swagger/", http.StatusMovedPermanently)
	})
	r.Handle("/swagger/*", h)
}
