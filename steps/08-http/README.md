# Step 08 — From stdout to HTTP

**Goal:** put the components from Part I behind `net/http` without changing
them.

## New concepts

- A gomponents page is just a `Node`. A handler builds the node and writes it
  to the response:

  ```go
  mux.HandleFunc("GET /{$}", func(w http.ResponseWriter, r *http.Request) {
      render(w, r, page(…))
  })
  ```

- **Set `Content-Type` before writing anything.** Once the first byte is on the
  wire, headers are gone. `text/html; charset=utf-8` is what you want.
- `Node.Render(w)` streams straight to the `http.ResponseWriter`. There is no
  intermediate string and no template execution step.
- A render error is awkward by nature: the response may be half-written, so
  you cannot switch to a clean 500 page. Log it. If you need to guarantee a
  clean error page, render to a buffer first and only then copy to the
  response (at the cost of buffering).
- Routing uses Go's standard patterns. `GET /{$}` is the exact root; without
  `{$}` it matches every path, which is rarely what you want.
- This step still uses the standard 404: a request for an unknown path gets
  `404 page not found` in plain text. Step 09 gives it a proper page.

## Build

`steps/08-http/` keeps `components.go` and `styles.go` as they were, and
replaces `main.go` with a server, a `render` helper, and two routes.

## Run

```sh
go run ./steps/08-http
```

Then, in another terminal:

```sh
curl -i http://localhost:8080/
curl -i http://localhost:8080/hats/new
curl -i http://localhost:8080/nope
```

Expected: `200 OK` and `Content-Type: text/html; charset=utf-8` for the first
two, the full page as the body, and a plain-text `404` for the third. Open
`http://localhost:8080/` in a browser to see the styling.

## Exercises

1. **Mirror.** Add `GET /about` returning a page with a heading and a
   paragraph, reusing `page`.
2. **Compose.** Add a `GET /hats/{id}` handler that finds a hat in the slice
   and renders a page with its name. Ignore missing hats for now; step 09
   handles them.
3. **Break & fix.** Move the `Content-Type` line to *after* `n.Render(w)` and
   inspect `curl -i`. The header is missing (or guessed), because the response
   was already committed. Move it back.

## Pitfalls

- `http.ListenAndServe` blocks. `log.Fatal` on its error is fine for a
  tutorial; a real app uses `http.Server` with timeouts and graceful shutdown.
- Do not call `w.WriteHeader` after rendering; it is too late.
- Binding to `:8080` listens on all interfaces. Use `localhost:8080` if you
  want it local-only.
- The handler closure captures the `hats` slice. That is fine for read-only
  data; step 10 introduces a store with proper concurrency handling.

## Next

[Step 09 — Routing, status codes, error pages](../09-routing/)
