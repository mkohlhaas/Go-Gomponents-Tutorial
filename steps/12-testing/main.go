package main

import (
	"log"
	"net/http"

	ghttp "maragu.dev/gomponents/http"
)

func main() {
	a := &app{store: NewMemoryStore()}

	addr := ":8080"
	log.Printf("Hat Shop listening on http://localhost%s", addr)
	if err := http.ListenAndServe(addr, newServer(a)); err != nil {
		log.Fatal(err)
	}
}

func newServer(a *app) http.Handler {
	mux := http.NewServeMux()
	mux.Handle("GET /{$}", ghttp.Adapt(a.home))
	mux.Handle("GET /hats", http.RedirectHandler("/", http.StatusMovedPermanently))
	mux.Handle("GET /hats/new", ghttp.Adapt(a.newHat))
	mux.Handle("POST /hats", ghttp.Adapt(a.createHat))
	mux.Handle("GET /hats/{id}", ghttp.Adapt(a.showHat))
	mux.Handle("GET /", ghttp.Adapt(a.notFound))
	return withHTML(mux)
}

func withHTML(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		next.ServeHTTP(w, r)
	})
}
