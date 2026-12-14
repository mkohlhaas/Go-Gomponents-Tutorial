# Step 12 — Tests that don't restate the HTML

**Goal:** write fast, durable tests for components and handlers without
brittle golden files.

## New concepts

- **A tiny render helper** is all you need:

  ```go
  func renderToString(t *testing.T, n Node) string {
      t.Helper()
      var b strings.Builder
      if err := n.Render(&b); err != nil {
          t.Fatal(err)
      }
      return b.String()
  }
  ```

- **Assert on meaningful markers**, not the whole page. Check that the
  in-stock badge appears, the price is formatted, the back link is there.
  Full-page golden strings break on every unrelated change.
- **Components are pure functions.** Test them directly — no server, no
  middleware. `hatCard`, `hatList`, `hatPage`, `nav`, `header`, error pages.
- **Handlers return `(Node, error)`.** Test the node and the error
  separately:

  ```go
  n, err := a.showHat(rec, req)
  if err != nil { ... }
  got := renderToString(t, n)
  ```

- **Validation errors are returned, not written.** The handler returns the
  error; `Adapt` translates it to 422. Test the error type with
  `errors.As`, then render the node to check the error messages.
- **Integration tests go through the full server.** `newServer(a)` +
  `httptest` catches routing, middleware, status codes, and the
  `Content-Type` header all at once.
- **Build-time panics are caught by rendering.** `If` with two values,
  missing `Group(children)`, double `Class` — they panic when the component
  is built, so rendering each component in a test catches them.
- **Table tests** keep the test file short and the coverage clear.

## Build

`steps/12-testing/` adds `main_test.go` with ~180 lines covering components,
handlers, and the full server. Run:

```sh
go test ./steps/12-testing/... -v
```

All tests should pass.

## Exercises

1. **Mirror.** Add a test for `badge(kind, label)` that checks both the
   plain and the muted variant.
2. **Compose.** Add a test that submits a malicious description
   (`<script>alert(1)</script>`) through the form and asserts it is escaped
   in the re-rendered form.
3. **Break & fix.** Remove the `Required()` from the name input in
   `form.go`, then run the tests. The server-side validation still catches
   it, but the browser no longer prevents empty submission. Explain why
   server validation is the real gate.

## Pitfalls

- Do not test the exact HTML string. It couples the test to formatting
  choices (attribute order, whitespace) that do not matter to the browser.
- `errors.As` works on the error *returned by the handler*, not on the
  status code. The status code is set by `Adapt`; the handler just returns
  the error.
- When testing a handler directly, `r.PathValue` is empty because the mux
  has not run. Test through `newServer` for integration tests, or set the
  path value manually if you must test the handler in isolation.
- Do not assert on `rec.Code` after calling a handler directly — it is only
  set by `Adapt`. The handler tests check the error; the server tests check
  the status.

## Next

[Step 13 — The interactivity seam](../13-fragments/)
