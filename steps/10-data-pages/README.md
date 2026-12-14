# Step 10 — Pages that take data

**Goal:** serve real pages from a data source, and turn "not found" into the
404 page from step 09.

## New concepts

- **A store interface** keeps data access out of the components:

  ```go
  type Store interface {
      List(ctx context.Context) ([]Hat, error)
      Get(ctx context.Context, id string) (Hat, error)
      Create(ctx context.Context, h Hat) (Hat, error)
  }
  ```

  The in-memory implementation takes a mutex and returns copies, so it is safe
  to use from concurrent requests. Swapping it for SQLite later changes
  `store.go`, not a single component.
- `r.PathValue("id")` reads the wildcard from the pattern `GET /hats/{id}`.
- **Map errors to statuses** in the handler, not in the component:

  ```go
  h, err := a.store.Get(r.Context(), id)
  if errors.Is(err, ErrNotFound) {
      return notFoundPage(), notFoundError{}
  }
  ```

  `errors.Is` means wrapped errors still work. Any other error becomes a 500
  via `Adapt`.
- **Every page gets its own title and description**, passed into `page`. That
  is what `<title>` and `<meta name="description">` are for, and it is easy to
  forget once pages multiply.
- `hatPage` is a different composition from `hatCard`: a detail view, not a
  grid item. Same blocks (`badge`, price formatting), different layout.
- IDs are slugs (`party`, `wizard`) for the seed data, and `hat-1`, `hat-2`, …
  for hats created at runtime.

## Build

`steps/10-data-pages/` adds `store.go`, moves `Hat` there, and rewrites
`showHat` and `home` around the store. The form page is still a placeholder.

## Run

```sh
go run ./steps/10-data-pages
```

```sh
curl -s http://localhost:8080/hats/party | grep -o '<title>[^<]*'
curl -i http://localhost:8080/hats/does-not-exist | head -1
```

Expected: `<title>Party Hat · Hat Shop</title>`, and `404` for the unknown
hat, with the styled error page as the body. The home page lists all three
hats, and each card links to its detail page.

## Exercises

1. **Mirror.** Add `Count(ctx) (int, error)` to the interface and the memory
   store, then show “3 hats” in the home page heading.
2. **Compose.** Add a `summary(h Hat) string` helper that trims the
   description to 60 characters with an ellipsis, and use it in `hatCard`.
   Keep the full text in `hatPage`.
3. **Break & fix.** Change `Get` to return `Hat{}, nil` when the ID is
   missing. Request `/hats/nope`: you get a 200 page for an empty hat. Restore
   `ErrNotFound` and explain why the zero value is not an error signal.

## Pitfalls

- Do not render the store error. It can leak internals. Log it, show a generic
  page.
- `List` returns a copy; returning the internal slice would let handlers (and
  tests) mutate the store by accident.
- `context.Context` is unused by the memory store, but keeping it in the
  interface means the SQL version can honour cancellation without a refactor.
- Sorting is a store or handler concern. Pick one and be consistent; this
  tutorial keeps seed order.

## Next

[Step 11 — Forms and validation](../11-forms/)
