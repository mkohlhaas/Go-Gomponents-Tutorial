package main

import (
	. "maragu.dev/gomponents"
	. "maragu.dev/gomponents/html"
)
import (
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// renderToString renders a node to a string for assertions.
func renderToString(t *testing.T, n Node) string {
	t.Helper()
	var b strings.Builder
	if err := n.Render(&b); err != nil {
		t.Fatal(err)
	}
	return b.String()
}

// --- Component tests ---

func TestPage(t *testing.T) {
	t.Run("renders doctype and title", func(t *testing.T) {
		got := renderToString(t, page("Test", "Desc", "/", H1(Text("Hello"))))
		if !strings.Contains(got, "<!doctype html>") {
			t.Error("missing doctype")
		}
		if !strings.Contains(got, "<title>Test · Hat Shop</title>") {
			t.Errorf("title not found: %s", got)
		}
		if !strings.Contains(got, `<meta name="description" content="Desc">`) {
			t.Error("missing description meta")
		}
	})

	t.Run("renders CSS in style tag", func(t *testing.T) {
		got := renderToString(t, page("T", "D", "/", Text("x")))
		if !strings.Contains(got, "<style>") {
			t.Error("missing style tag")
		}
		if !strings.Contains(got, "--accent") {
			t.Error("CSS variables not present")
		}
	})

	t.Run("omits description when empty", func(t *testing.T) {
		got := renderToString(t, page("Test", "", "/", Text("x")))
		if strings.Contains(got, `name="description"`) {
			t.Error("empty description should be omitted")
		}
	})
}

func TestHeader(t *testing.T) {
	got := renderToString(t, header())
	if !strings.Contains(got, "Hat Shop") {
		t.Error("brand missing")
	}
	if !strings.Contains(got, `class="tagline"`) {
		t.Error("tagline class missing")
	}
	if !strings.Contains(got, "Hats for every occasion") {
		t.Error("tagline text missing")
	}
}

func TestNav(t *testing.T) {
	got := renderToString(t, nav("/"))
	if !strings.Contains(got, `class="brand"`) {
		t.Error("brand class missing")
	}
	if !strings.Contains(got, `🎩 Hat Shop`) {
		t.Error("nav brand text missing")
	}
	if !strings.Contains(got, `is-active nav-link`) {
		t.Error("active class missing")
	}
	if !strings.Contains(got, `Hats</a>`) {
		t.Error("nav Hats link missing")
	}
	if !strings.Contains(got, `Add hat</a>`) {
		t.Error("add hat link missing")
	}
}

func TestHatCard(t *testing.T) {
	t.Run("in stock shows badge and button", func(t *testing.T) {
		h := Hat{ID: "x", Name: "Test Hat", PriceCents: 1900, InStock: true}
		got := renderToString(t, hatCard(h))
		if !strings.Contains(got, "In stock") {
			t.Error("missing in-stock badge")
		}
		if !strings.Contains(got, `type="button"`) {
			t.Error("missing add-to-cart button")
		}
		if !strings.Contains(got, `data-hat-id="x"`) {
			t.Error("missing data-hat-id")
		}
	})

	t.Run("sold out shows muted badge, no button", func(t *testing.T) {
		h := Hat{ID: "y", Name: "Sold Hat", PriceCents: 1900, InStock: false}
		got := renderToString(t, hatCard(h))
		if !strings.Contains(got, "Sold out") {
			t.Error("missing sold-out badge")
		}
		if strings.Contains(got, `type="button"`) {
			t.Error("button should not render when sold out")
		}
	})

	t.Run("price is formatted", func(t *testing.T) {
		h := Hat{ID: "p", Name: "Price Hat", PriceCents: 2500, InStock: true}
		got := renderToString(t, hatCard(h))
		if !strings.Contains(got, "€25.00") {
			t.Errorf("price not formatted: %s", got)
		}
	})
}

func TestHatList(t *testing.T) {
	t.Run("empty list shows empty state", func(t *testing.T) {
		got := renderToString(t, hatList([]Hat{}))
		if !strings.Contains(got, "No hats yet") {
			t.Error("empty state missing")
		}
	})

	t.Run("non-empty list renders all hats", func(t *testing.T) {
		hats := []Hat{
			{ID: "a", Name: "A", PriceCents: 1000, InStock: true},
			{ID: "b", Name: "B", PriceCents: 2000, InStock: false},
		}
		got := renderToString(t, hatList(hats))
		if !strings.Contains(got, "A") || !strings.Contains(got, "B") {
			t.Error("not all hats rendered")
		}
	})
}

func TestHatPage(t *testing.T) {
	h := Hat{ID: "party", Name: "Party Hat", Description: "A party hat.", PriceCents: 1900, InStock: true}
	got := renderToString(t, hatPage(h))
	if !strings.Contains(got, `← All hats`) {
		t.Errorf("back link missing, got: %s", got)
	}
	if !strings.Contains(got, "A party hat.") {
		t.Error("description missing")
	}
	if !strings.Contains(got, `class="card card-detail"`) {
		t.Error("detail card class missing")
	}
}

func TestErrorPages(t *testing.T) {
	t.Run("404 page has back link", func(t *testing.T) {
		got := renderToString(t, notFoundPage())
		if !strings.Contains(got, "Not found") {
			t.Error("title missing")
		}
		if !strings.Contains(got, `href="/"`) {
			t.Error("back link missing")
		}
	})

	t.Run("500 page renders", func(t *testing.T) {
		got := renderToString(t, serverErrorPage())
		if !strings.Contains(got, "Something went wrong") {
			t.Error("500 message missing")
		}
	})
}

func TestWantsFragment(t *testing.T) {
	req1 := httptest.NewRequest(http.MethodGet, "/?fragment=1", nil)
	if !wantsFragment(req1) {
		t.Error("fragment=1 should return true")
	}

	req2 := httptest.NewRequest(http.MethodGet, "/", nil)
	req2.Header.Set("Datastar-Request", "true")
	if !wantsFragment(req2) {
		t.Error("Datastar-Request should return true")
	}

	req3 := httptest.NewRequest(http.MethodGet, "/", nil)
	if wantsFragment(req3) {
		t.Error("plain request should return false")
	}
}

// --- Handler tests ---

func TestHomeHandler(t *testing.T) {
	a := &app{store: NewMemoryStore()}
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/", nil)

	n, err := a.home(rec, req)
	if err != nil {
		t.Fatal(err)
	}
	if n == nil {
		t.Fatal("nil node")
	}
	got := renderToString(t, n)
	if !strings.Contains(got, "Party Hat") {
		t.Error("home page missing seeded hats")
	}
}

func TestShowHatHandler(t *testing.T) {
	a := &app{store: NewMemoryStore()}
	srv := newServer(a)

	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/hats/party", nil)
	srv.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Errorf("expected 200, got %d", rec.Code)
	}
	body := rec.Body.String()
	if !strings.Contains(body, "Party Hat") {
		t.Error("detail page missing hat name")
	}
}

func TestShowHatNotFound(t *testing.T) {
	a := &app{store: NewMemoryStore()}
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/hats/nope", nil)

	_, err := a.showHat(rec, req)
	var nfe notFoundError
	if !errors.As(err, &nfe) {
		t.Errorf("expected notFoundError, got %T: %v", err, err)
	}
}

func TestNewHatForm(t *testing.T) {
	a := &app{store: NewMemoryStore()}
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/hats/new", nil)

	n, err := a.newHat(rec, req)
	if err != nil {
		t.Fatal(err)
	}
	got := renderToString(t, n)
	if !strings.Contains(got, `name="name"`) {
		t.Error("name field missing")
	}
	if !strings.Contains(got, `name="price"`) {
		t.Error("price field missing")
	}
	if !strings.Contains(got, `name="description"`) {
		t.Error("description field missing")
	}
}

func TestCreateHatValid(t *testing.T) {
	a := &app{store: NewMemoryStore()}
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/hats", strings.NewReader("name=New+Hat&price=15.00&description=Desc&in_stock=on"))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	n, err := a.createHat(rec, req)
	if err != nil {
		t.Fatal(err)
	}
	if n != nil {
		t.Error("expected nil node on redirect")
	}
	if rec.Code != http.StatusSeeOther {
		t.Errorf("expected 303, got %d", rec.Code)
	}
	loc := rec.Header().Get("Location")
	if !strings.HasPrefix(loc, "/hats/hat-") {
		t.Errorf("bad redirect location: %s", loc)
	}
}

func TestCreateHatInvalid(t *testing.T) {
	a := &app{store: NewMemoryStore()}
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/hats", strings.NewReader("name=&price=abc"))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	n, err := a.createHat(rec, req)
	if err == nil {
		t.Fatal("expected validation error")
	}
	var ve validationError
	if !errors.As(err, &ve) {
		t.Errorf("expected validationError, got %T: %v", err, err)
	}
	got := renderToString(t, n)
	if !strings.Contains(got, "Name is required.") {
		t.Error("name error not rendered")
	}
	if !strings.Contains(got, "Enter a price like 19.00.") {
		t.Error("price error not rendered")
	}
	// Status code is set by Adapt middleware, not the handler itself
}

func TestFullServer(t *testing.T) {
	a := &app{store: NewMemoryStore()}
	srv := newServer(a)

	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/hats/party", nil)
	srv.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Errorf("expected 200, got %d", rec.Code)
	}
	if !strings.Contains(rec.Header().Get("Content-Type"), "text/html") {
		t.Error("wrong content type")
	}
	body := rec.Body.String()
	if !strings.Contains(body, "Party Hat") {
		t.Error("detail page not rendered")
	}
}

func TestServerNotFound(t *testing.T) {
	a := &app{store: NewMemoryStore()}
	srv := newServer(a)

	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/nope", nil)
	srv.ServeHTTP(rec, req)

	if rec.Code != http.StatusNotFound {
		t.Errorf("expected 404, got %d", rec.Code)
	}
	body := rec.Body.String()
	if !strings.Contains(body, "Not found") {
		t.Error("404 page not rendered")
	}
}

func TestServerRedirect(t *testing.T) {
	a := &app{store: NewMemoryStore()}
	srv := newServer(a)

	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/hats", nil)
	srv.ServeHTTP(rec, req)

	if rec.Code != http.StatusMovedPermanently {
		t.Errorf("expected 301, got %d", rec.Code)
	}
}

func TestServerFragment(t *testing.T) {
	a := &app{store: NewMemoryStore()}
	srv := newServer(a)

	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/?fragment=1", nil)
	srv.ServeHTTP(rec, req)

	body := rec.Body.String()
	if strings.Contains(body, "<html") {
		t.Errorf("fragment request should not contain <html>, got: %s", body[:300])
	}
	if !strings.Contains(body, "class=\"hats\"") {
		t.Errorf("fragment should contain hats section: %s", body[:300])
	}
}

func TestServerFragmentDatastar(t *testing.T) {
	a := &app{store: NewMemoryStore()}
	srv := newServer(a)

	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req.Header.Set("Datastar-Request", "true")
	srv.ServeHTTP(rec, req)

	body := rec.Body.String()
	if strings.Contains(body, "<html") {
		t.Errorf("Datastar fragment request should not contain <html>, got: %s", body[:300])
	}
	if !strings.Contains(body, "class=\"hats\"") {
		t.Errorf("Datastar fragment should contain hats section: %s", body[:300])
	}
}
