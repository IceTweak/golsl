package web

import (
	"embed"
	"net/http"
)

//go:embed static/*
var dashboard embed.FS

func (s *Server) addDashboard(mux *http.ServeMux) {
	for _, path := range []string{"index.html", "dashboard.js", "dashboard.css"} {
		route := "/" + path
		if path == "index.html" {
			route = "/{$}"
		}
		mux.HandleFunc("GET "+route, func(w http.ResponseWriter, r *http.Request) {
			http.ServeFileFS(w, r, dashboard, "static/"+path)
		})
	}
}
