# Hat Shop — a gomponents tutorial

A step-by-step, hands-on introduction to [gomponents](https://www.gomponents.com):
HTML components in pure Go. No template language, no code generation, no
JavaScript.

We build one small server-rendered app, the **Hat Shop**, across 14
self-contained steps. Each step is a complete, runnable program, and each one
adds exactly one idea.

```
Part I  — rendering: steps 00–07, print HTML to stdout
Part II — serving:   steps 08–13, the same components over HTTP
```

## Prerequisites

- Go 1.24 or newer (Go 1.22+ features are used, 1.24 is the tested baseline).
- A terminal and an editor. That's it.

## Setup

```sh
git clone https://github.com/mkohlhaas/Go-Gomponents-Tutorial.git
cd Go-Gomponents-Tutorial
go run ./steps/00-hello
```

The only dependency is `maragu.dev/gomponents` v1.4.0. Everything else is the
standard library.

## The steps

| Step | You build | You learn |
| --- | --- | --- |
| [00](steps/00-hello/) | `Hello, hats` | `Node`, `Render`, dot imports |
| [01](steps/01-elements/) | a hat card | elements, attributes, void elements, nesting |
| [02](steps/02-escaping/) | a safe description | `Text` vs `Raw`, attribute escaping, trust boundaries |
| [03](steps/03-conditionals/) | stock states | `If` vs `Iff`, boolean attributes, no `IfElse` |
| [04](steps/04-lists/) | a list of hats | `Map`, `Group`, empty states |
| [05](steps/05-composition/) | reusable blocks | props, `children ...Node`, `Group(children)` |
| [06](steps/06-classes-layout/) | the page shell | `Classes`, `JoinAttrs`, `HTML5` |
| [07](steps/07-gaps/) | icons and data attributes | `El`/`Attr`, naming, debugging |
| [08](steps/08-http/) | a running server | handlers that return `Node` |
| [09](steps/09-routing/) | real routes | `http.Adapt`, status codes, error pages |
| [10](steps/10-data-pages/) | a detail page | `PathValue`, a store, per-page titles |
| [11](steps/11-forms/) | an add-hat form | forms, validation, PRG |
| [12](steps/12-testing/) | green tests | testing components and handlers |
| [13](steps/13-fragments/) | a fragment endpoint | the seam for Datastar |

Every step has its own `README.md` with the goal, the new concepts, what to
build, how to run it, the expected output, three exercises, and the pitfalls
worth knowing.

## How the steps work

Each directory under `steps/` is a standalone `package main`. Nothing is shared
between steps and nothing is imported across steps, so you can read any step on
its own, break it, or copy it into your own project. The duplication is
intentional: there is never a question of which version of a file is live.

Run a step:

```sh
make run STEP=04-lists
# or
go run ./steps/04-lists
```

See what one step adds:

```sh
make diff FROM=04-lists TO=05-composition
# or, with the step tags:
git diff step-04 step-05
```

Check everything:

```sh
make check   # gofmt, go vet, go build, go test
```

## Conventions

- Dot imports for gomponents, so components read like HTML:

  ```go
  import (
      . "maragu.dev/gomponents"
      . "maragu.dev/gomponents/components"
      . "maragu.dev/gomponents/html"
  )
  ```

- Components are ordinary functions that return `Node`.
- Attributes go first, children after, by convention.
- CSS lives in a small Go string constant from step 06 on, rendered with
  `StyleEl(Raw(css))`. The tutorial is about components, not asset pipelines.
- The store is in-memory. There is no database and no migration.

## Credit

gomponents is made by [Markus Wüstenberg](https://www.maragu.dev). The tutorial
code is MIT licensed, like gomponents itself.
