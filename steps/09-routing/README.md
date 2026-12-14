# Step 09 — Routing, status codes, error pages

**Goal:** replace the hand-rolled render helper with `http.Adapt`, give
handlers real routes, and make errors look like the rest of the site.

## New concepts

- `http.Adapt` turns a small handler type into a normal `http.HandlerFunc`:

  ```go
  type Handler = func(http.ResponseWriter, *http.Request) (Node, error)
  ```

  The node is rendered **in both cases**, success and error. That is what lets
  an error response still be a styled page.
- If the error has a `StatusCode() int` method, that code is sent. Any other
  error is a 500. This is the whole error contract:

  ```go
  type notFoundError struct{}
  func (notFoundError) Error() string   { return "not found" }
  func (notFoundError) StatusCode() int { return http.StatusNotFound }
  ```

- A `nil` node writes nothing. Use it with an error to send only a status, or
  after `http.Redirect`, which writes the response itself.
- Route patterns (Go 1.22+):
  - `GET /{$}` — exactly `/`
  - `GET /hats/{id}` — wildcard, read with `r.PathValue("id")`
  - `GET /` — catch-all for unmatched paths
  - Literal patterns win over wildcards, so `/hats/new` beats `/hats/{id}`.
- `Adapt` does **not** set `Content-Type`. This step adds a tiny `withHTML`
  middleware so every response, including errors and redirects, is HTML.
- `errorPage`, `notFoundPage`, and `serverErrorPage` reuse `page`, so a 404
  gets the nav, footer, and stylesheet for free.

## Build

`steps/09-routing/` adds `newServer`, the `app` struct, `withHTML`, the three
error pages, a basic `hatPage`, and the `notFoundError` type. It also shows a
permanent redirect from `/hats` to `/`.

## Run

```sh
go run ./steps/09-routing
```

```sh
curl -i http://localhost:8080/hats/party
curl -i http://localhost:8080/hats/nope
curl -i http://localhost:8080/nope
curl -i http://localhost:8080/hats
```

Expected: the party hat page (200), the styled 404 page (404), the same 404
for unknown paths, and a `301` from `/hats` to `/`. All with
`Content-Type: text/html; charset=utf-8`.

## Exercises

1. **Mirror.** Add a `GET /about` route using `ghttp.Adapt`, with a page that
   has a title and a back link.
2. **Compose.** Add a `serverErrorPage` route for `/boom` that returns it with
   `errors.New("boom")`. Check that the status is 500 and the page still
   renders.
3. **Break & fix.** Return `nil, notFoundError{}` from `showHat` and inspect
   the response. You get a 404 with an empty body. That is the intended way to
   send a status-only response, and a reminder that the node is optional.

## Pitfalls

- A handler that writes to `w` and *also* returns a node will corrupt the
  response. Return `nil, nil` after writing yourself.
- Status codes must be sent before the body; `Adapt` handles this, manual code
  often does not.
- `r.PathValue` exists only for patterns with wildcards, and only in Go 1.22+.
- A `GET` pattern also matches `HEAD` requests; `net/http` drops the body.
  Other methods get a 405 from the mux unless you add a pattern for them.

## Next

[Step 10 — Pages that take data](../10-data-pages/)
