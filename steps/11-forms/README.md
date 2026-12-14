# Step 11 — Forms and validation

**Goal:** accept input, validate it on the server, show errors without losing
what the user typed, and follow Post/Redirect/Get.

## New concepts

- **Form input is a separate type.** `hatForm` holds strings, because that is
  what the browser sends. `validate` converts it to the trusted `Hat`:

  ```go
  hat, errs := form.validate()
  if len(errs) > 0 {
      return newHatPage(form, errs), validationError{}
  }
  ```

- **Validate on the server.** `Required`, `Type("number")`, and `MaxLength`
  are conveniences. Anyone can bypass them with `curl`, so the Go checks are
  the real checks. Keep both.
- **Return every error**, not the first. A `map[string]string` keyed by field
  name keeps the view simple: `errs["name"]`, `errs["price"]`.
- **Re-render with the submitted values.** `Value(form.Name)`,
  `Text(form.Description)`, and `If(form.InStock, Checked())` mean the user
  does not retype everything after one typo. gomponents escapes attribute
  values, so a name containing quotes is safe.
- **422 for validation failures.** `validationError` implements `StatusCode`,
  so `Adapt` sends `422 Unprocessable Entity` while still rendering the form.
- **PRG: Post/Redirect/Get.** On success, `http.Redirect(w, r, "/hats/"+id,
  http.StatusSeeOther)` and return `nil, nil`. A refresh reloads the detail
  page instead of posting the form again.
- `ParseForm` reads both the URL query and an `application/x-www-form-urlencoded`
  body. `PostFormValue` reads **only the body**, which is what you want for
  writes.
- Checkboxes send a value only when checked. `r.PostFormValue("in_stock") != ""`
  is the usual test.

## Build

`steps/11-forms/` adds `form.go` (form type, validation, form view) and
`handlers.go` (the `app` methods, including `createHat`), leaving `main.go`
with only the server wiring. The route table gains `POST /hats`.

## Run

```sh
go run ./steps/11-forms
```

Open `http://localhost:8080/hats/new`, submit an empty form, then a valid one.
The first should show field errors and keep the values; the second should land
on the new hat's page.

The same with curl:

```sh
curl -i -X POST http://localhost:8080/hats \
  -d 'name=Test Hat&price=12.50&description=A test.&in_stock=on'

curl -i -X POST http://localhost:8080/hats \
  -d 'name=&price=abc'
```

Expected: `303 See Other` with `Location: /hats/hat-1`, then `422` with
“Name is required.” and “Enter a price like 19.00.” in the body.

## Exercises

1. **Mirror.** Add a required `Category` field with a `Select` and three
   `Option`s. Validate it against an allow-list on the server.
2. **Compose.** After a successful create, redirect to
   `/hats/{id}?created=1` and show a small “Hat added.” banner on the detail
   page. Keep the banner out of the normal page.
3. **Break & fix.** Remove `Required()` and `Min("0")` from the price input,
   then submit `-5`. The server still rejects it. Remove the server check too
   and watch a negative price reach the store. Explain why HTML attributes are
   not validation.

## Pitfalls

- Do not trust `Content-Type`. `ParseForm` handles the common cases; a
  multipart form needs `ParseMultipartForm`.
- `FormValue` falls back to the query string, so a crafted URL can inject a
  value into a POST handler. Use `PostFormValue` for writes.
- There is no CSRF protection here. A real app needs a token per form,
  checked on POST, or SameSite cookies plus an origin check.
- Rendering the error page with 422 is intentional; 400 is for malformed
  requests, not for a user forgetting a name.
- Do not log or render the raw form values into HTML without `Text`/`Value`.
  gomponents escapes, but the habit matters.

## Next

[Step 12 — Tests](../12-testing/)
