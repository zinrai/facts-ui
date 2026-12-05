package main

import (
	"io/fs"
	"net/http"
)

// newHandler serves the pages. They show records from the shape of their
// data, whatever their kind: what a kind's data means is for the reader.
func newHandler(inv inventory) http.Handler {
	mux := http.NewServeMux()
	static, _ := fs.Sub(web, "web/static")
	mux.Handle("GET /static/", http.StripPrefix("/static/", http.FileServerFS(static)))
	mux.HandleFunc("GET /{$}", func(w http.ResponseWriter, r *http.Request) {
		searchPageHandler(w, r, inv)
	})
	mux.HandleFunc("GET /stale", func(w http.ResponseWriter, r *http.Request) {
		stalePageHandler(w, r, inv)
	})
	mux.HandleFunc("GET /hosts/{machine_id}", func(w http.ResponseWriter, r *http.Request) {
		hostPage(w, r, inv)
	})
	mux.HandleFunc("GET /found", func(w http.ResponseWriter, r *http.Request) {
		foundHosts(w, r, inv)
	})
	mux.HandleFunc("GET /named", func(w http.ResponseWriter, r *http.Request) {
		namedHosts(w, r, inv)
	})
	return mux
}
