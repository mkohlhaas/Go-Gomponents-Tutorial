# Step 07 — Filling gaps, names, debugging

**Goal:** handle everything the `html` package does not cover, without
guessing — and finish Part I with a complete page.

## New concepts

- `El(name, children...)` and `Attr(name, value...)` render any element or
  attribute. Use them for custom elements, SVG children, and attributes the
  package lacks:

  ```go
  El("path", Attr("d", "M12 3…"), Attr("fill", "currentColor"))
  El("hat-badge", Attr("tone", "party"), Text("New"))
  ```

- **Names are verbatim and must be trusted.** `El` and `Attr` do not escape
  the name. Never build one from a request or database value; the value is
  escaped, the name is not.
- **Name clashes.** A few HTML names are both an element and an attribute, so
  one side is suffixed:

  | HTML | Element | Attribute |
  | --- | --- | --- |
  | `cite` | `Cite` | `CiteAttr` |
  | `data` | `DataEl` | `Data(name, value)` |
  | `form` | `Form` | `FormAttr` |
  | `label` | `Label` | `LabelAttr` |
  | `slot` | `SlotEl` | `SlotAttr` |
  | `style` | `StyleEl` | `Style` |
  | `title` | `TitleEl` | `Title` |

  The deprecated aliases (`CiteEl`, `DataAttr`, `FormEl`, `LabelEl`,
  `StyleAttr`, `TitleAttr`) still compile but should not be used in new code.
- **Look names up instead of guessing:**

  ```sh
  go doc maragu.dev/gomponents/html | grep -i colspan
  go doc maragu.dev/gomponents/html.ColSpan
  ```

- **Debug by printing.** Every built-in node is a `fmt.Stringer`, so
  `fmt.Println(node)` shows the HTML. It is the fastest way to answer “why is
  this attribute here?”.
- **Void elements drop children silently.** `Img(Src("/x.svg"), Text("nope"))`
  renders `<img src="/x.svg">` and no error. No validation is the design: it
  behaves like writing HTML by hand.

## Build

`steps/07-gaps/` adds `hatIcon` (SVG via `El`/`Attr`, `TitleEl` for the
accessible title), a `data-hat-id` attribute on every card, and prints a
custom element plus the `DataEl`/`Data` pair to show the clash.

## Run

```sh
go run ./steps/07-gaps
```

The page output is step 06's, plus the SVG icon and `data-hat-id` on each
card. The trailing lines:

```html
<hat-badge tone="party">New</hat-badge>
<data value="42">42</data>
<div data-answer="42">The answer</div>
```

## Exercises

1. **Mirror.** Add a `<mark>` with `Role("note")` around the featured hat's
   name, using `El` for the element and `Attr("data-note", "featured")` for
   one attribute.
2. **Compose.** Give `hatIcon` a `Class("icon")` and size it from CSS. Then
   use the same icon before the “Add hat” nav link.
3. **Break & fix.** Try `Img(Src("/x.svg"), Text("caption"))` and confirm the
   text disappears without an error. Then try `A(Href("/x"), TitleEl(Text("t")))`
   and explain why a `<title>` element inside an `<a>` is legal but not what
   you wanted on hover.

## Pitfalls

- `El("svg")` works, but `SVG(...)` is the helper and keeps casing consistent.
- `Attr` takes zero or one value. Two values panic at build time.
- Do not use `Raw` to work around a missing helper. Use `El`/`Attr`.
- Dynamic attribute **names** are the one place where gomponents cannot
  protect you. Keep them constant.

## End of Part I

You can now render any HTML you can write by hand, with Go types and
autocompletion. Part II puts it on the network:

[Step 08 — From stdout to HTTP](../08-http/)
