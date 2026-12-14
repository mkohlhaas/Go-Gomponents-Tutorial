package main

import (
	"errors"
	"log"
	"net/http"

	. "maragu.dev/gomponents"
	ghttp "maragu.dev/gomponents/http"
)

type app struct {
	store Store
}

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

// wantsFragment returns true when the client only wants the page fragment,
// not the full layout. This is the seam for Datastar (and htmx, etc.).
func wantsFragment(r *http.Request) bool {
	// Datastar sends this header on every fragment request
	if r.Header.Get("Datastar-Request") != "" {
		return true
	}
	// Manual override for testing: ?fragment=1
	if r.URL.Query().Get("fragment") == "1" {
		return true
	}
	// Legacy htmx-style header
	if r.Header.Get("HX-Request") == "true" {
		return true
	}
	return false
}

func (a *app) home(w http.ResponseWriter, r *http.Request) (Node, error) {
	hats, err := a.store.List(r.Context())
	if err != nil {
		return serverErrorPage(), err
	}

	body := Group{ hatList(hats) }
	if !wantsFragment(r) {
		body = Group{ header(), hatList(hats) }
	}
	if wantsFragment(r) {
		return body, nil
	}
	return page("Hats", "Hats for every occasion.", "/", body), nil
}

func (a *app) newHat(w http.ResponseWriter, r *http.Request) (Node, error) {
	body := Group{ newHatPage(hatForm{}, nil) }
	if !wantsFragment(r) {
		body = Group{ header(), newHatPage(hatForm{}, nil) }
	}
	if wantsFragment(r) {
		return body, nil
	}
	return page("Add a hat", "Add a hat to the shop.", "/hats/new", body), nil
}

func (a *app) createHat(w http.ResponseWriter, r *http.Request) (Node, error) {
	if err := r.ParseForm(); err != nil {
		return serverErrorPage(), err
	}

	form := hatForm{
		Name:        r.PostFormValue("name"),
		Description: r.PostFormValue("description"),
		Price:       r.PostFormValue("price"),
		InStock:     r.PostFormValue("in_stock") != "",
	}

	hat, errs := form.validate()
	if len(errs) > 0 {
		body := Group{ newHatPage(form, errs) }
		if !wantsFragment(r) {
			body = Group{ header(), newHatPage(form, errs) }
		}
		if wantsFragment(r) {
			return body, validationError{}
		}
		return page("Add a hat", "Add a hat to the shop.", "/hats/new", body), validationError{}
	}

	hat, err := a.store.Create(r.Context(), hat)
	if err != nil {
		return serverErrorPage(), err
	}

	// For fragment requests, return the new hat's detail fragment
	if wantsFragment(r) {
		return hatPage(hat), nil
	}

	http.Redirect(w, r, "/hats/"+hat.ID, http.StatusSeeOther)
	return nil, nil
}

func (a *app) showHat(w http.ResponseWriter, r *http.Request) (Node, error) {
	h, err := a.store.Get(r.Context(), r.PathValue("id"))
	if errors.Is(err, ErrNotFound) {
		return notFoundPage(), notFoundError{}
	}
	if err != nil {
		return serverErrorPage(), err
	}

	body := Group{ hatPage(h) }
	if !wantsFragment(r) {
		body = Group{ header(), hatPage(h) }
	}
	if wantsFragment(r) {
		return body, nil
	}
	return page(h.Name, h.Description, "/hats/"+h.ID, body), nil
}

func (a *app) notFound(w http.ResponseWriter, r *http.Request) (Node, error) {
	body := Group{ notFoundPage() }
	if !wantsFragment(r) {
		body = Group{ header(), notFoundPage() }
	}
	if wantsFragment(r) {
		return body, notFoundError{}
	}
	return page("Not found", "We could not find that hat.", "", body), notFoundError{}
}

type notFoundError struct{}

func (notFoundError) Error() string   { return "not found" }
func (notFoundError) StatusCode() int { return http.StatusNotFound }

type validationError struct{}

func (validationError) Error() string   { return "validation failed" }
func (validationError) StatusCode() int { return http.StatusUnprocessableEntity }
