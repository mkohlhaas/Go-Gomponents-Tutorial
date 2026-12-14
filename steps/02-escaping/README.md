# Step 02 — Escaping and trust boundaries

**Goal:** know exactly what is escaped and what is not, so you never ship an
injection hole.

## New concepts

| Helper | Escapes? | Use for |
| --- | --- | --- |
| `Text(s)` | yes | all text content, especially user data |
| `Textf(format, …)` | yes | formatted text content |
| `Raw(s)` | no | markup you wrote: SVG, `<script>`, `<style>` |
| `Rawf(format, …)` | no | the same, formatted |

- **Attribute values are escaped.** Quotes and ampersands in `Href`, `Title`,
  `Value`, and friends cannot break out of the attribute.
- **Element and attribute names are verbatim.** `El(name)` and `Attr(name, …)`
  do not escape the name, because names are supposed to be compile-time
  constants. Never build one from user input:

  ```go
  El(r.URL.Query().Get("tag"))   // XSS if tag is user-controlled
  Data(userKey, value)           // same problem
  ```

- `Data("hat-id", "party")` renders `data-hat-id="party"`, and
  `Aria("label", …)` renders `aria-label="…"`. Prefer them over string
  concatenation.
- `<script>` and `<style>` bodies must use `Raw`: `Text` would turn `&&` into
  `&amp;&amp;` and break the code. Keep user data out of those bodies; pass it
  through data attributes instead.

## Build

`steps/02-escaping/main.go` renders the same hostile description twice, once
with `Text` and once with `Raw`, then demonstrates attribute escaping and the
`Data`/`Aria` helpers.

## Run

```sh
go run ./steps/02-escaping
```

Expected output, wrapped for readability:

```
Text (escaped):    <p>A hat with a &lt;script&gt;alert(&#34;party!&#34;)&lt;/script&gt; surprise.</p>
Raw (unescaped):   <p>A hat with a <script>alert("party!")</script> surprise.</p>
Attribute values:  <a href="/search?q=party &#34;hats&#34; &amp; more" title="Party &#34;hats&#34; &amp; more">Search</a>
Data and ARIA:     <article data-hat-id="party" aria-label="Party hat">Party Hat</article>
Formatted:         <p>3 hats, in stock: true</p>
```

The exact quote entity may differ (`&#34;` or `&quot;`); both are correct.

## Exercises

1. **Mirror.** Render `Textf("%q", `He said "hi" & left`)` and then the same
   string with `Rawf`. Compare what a browser would execute.
2. **Compose.** Add a `Title` attribute containing `<b>` and an ampersand to
   the search link. Confirm it stays inside the attribute.
3. **Break & fix.** Write `P(Raw(description))` into a page that shows
   comments from users. Explain in one sentence why `Text` is the fix, and
   where `Raw` is still legitimate.

## Pitfalls

- `Raw` is not "raw text", it is "trusted markup". If the input is not yours,
  it is a bug.
- `StyleEl(Text(css))` breaks as soon as the CSS contains `&` or `<`.
  Use `StyleEl(Raw(css))`.
- Escaping values does not make dynamic *names* safe. That is a separate rule.

## Next

[Step 03 — Conditionals](../03-conditionals/)
