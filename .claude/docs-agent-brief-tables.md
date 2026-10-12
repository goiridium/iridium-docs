# Shared brief: Iridium tables docs pass

You are updating part of the Iridium documentation site (VitePress) at /Users/asosick/dev/business/iridium-specs.
Iridium is a Go admin-panel framework (HTMX + Alpine, server-rendered). Several agents work in parallel on
different pages, so stay strictly inside the files you own (listed in your task).

## Goal for each page you own
1. Verify every claim, method name, signature, default and code snippet against the real Iridium source.
   Source of truth (read-only module cache), call it $I:
   /Users/asosick/go/pkg/mod/github.com/iridiumgo/iridium@v0.1.0-alpha.3.0.20261003122558-a227f6a3185e
   Do NOT use /Users/asosick/dev/business/iridium (older). Fix anything stale or wrong, fix typos and broken links,
   and add important methods/options the page is missing. Keep the author's voice and structure (casual, "we", short
   sections); don't pad, don't rewrite correct prose for style.
2. Every Go snippet shown must come from compiled code in the sandbox, included with VitePress region imports, so the
   docs show exactly the code that runs and an API rename breaks the build:
   - In Go: wrap the shown code in `// #region <name>` ... `// #endregion <name>`.
   - In markdown: `<<< @/sandbox/<pkg>/<file>.go#<name>{go}` (inside `::: code-group` use `... {go} [label]`).
3. Put a live example `<IridiumDemo id="<slug>" />` under the sections where seeing/using it helps
   (anything visual or interactive: column types, sorting, searching, filters, row/bulk/header actions, pagination,
   live polling, toolbar options). Not every snippet needs one. Add `:min-height="300"` (or similar) when a dropdown/date picker
   needs room before it opens. Slugs must be globally unique: prefix them with the page name, e.g. `badge-colors`.
4. Snippets that can't run in the browser (GORM/database, real filesystem, network, auth, main.go setup) still get
   compiled: put them in your package as ordinary functions/vars that are never registered as demos, inside regions.
   If something can only be shown as non-Go (shell, templ markup), keep it as a normal fenced block but make sure it
   is correct (templ files in the sandbox must be generated with `go tool templ generate` if you add any; the sandbox
   go.mod requires github.com/a-h/templ v0.3.1020).

## How the sandbox works
- /Users/asosick/dev/business/iridium-specs/sandbox is a real Iridium app (module github.com/goiridium/iridium-specs/sandbox,
  imports Iridium as github.com/iridiumgo/iridium). It is compiled to WebAssembly and runs in a service worker in the
  reader's browser; there is no server. So examples must not need disk, network or a database to render/submit.
- Every example is a page of one panel at /sandbox/<slug>. Copy the established pattern from the finished forms pages.
- Your package already exists with a model (with `//go:generate go run github.com/iridiumgo/iridium/cmd/alias -type=<Model>`),
  the generated `<model>_iridium.go` aliases (Table, TextColumn, BadgeColumn, RowAction, BulkAction, HeaderAction,
  filters, Form*, ...), 12 seed rows in an in-memory slice (`rows`, guarded by `rowsMu`), `getDriver()` returning a
  slice driver over them, and `demo(slug, table)` which registers a table page via `examples.Table`. Add model fields
  (and seed values for them in demo.go's `seed()`) as you need them and rerun `go generate ./...` inside your package
  directory. Never hand-edit *_iridium.go. The data lives in the reader's browser: actions that edit/delete rows really
  change `rows` until the page reloads, which makes for good demos.
- To demo something that isn't a plain table page (e.g. a form), use `examples.Form` / `examples.Add` from
  sandbox/examples/examples.go. The render test requires each example page to contain a `<form` or a `<table`.
- Table pages load their rows in the first render; check them with curl or the browser against your native server.
- The forms section was already done this way: look at v1/docs/forms/components/fields/select.md + sandbox/fields/select.go
  and v1/docs/forms/components/layouts/tabs.md + sandbox/layouts/tabs.go for finished examples of the house style.
- Commands (run from the sandbox dir, always with these env vars):
  `export GOFLAGS=-mod=mod GOPRIVATE='github.com/iridiumgo/*,github.com/goiridium/*'`
  - `go vet ./<yourpkg>/` — fast check of your package.
  - `go test .` — renders every example of every package as a full page. Other agents are editing their packages at
    the same time; if the failure is in someone else's package, wait a minute and retry, don't touch their code.
  - `go run . -addr 127.0.0.1:<your port>` serves the examples natively at http://127.0.0.1:<port>/sandbox/<slug>
    for checking markup with curl (run it in the background and kill it when done). You may also look at pages
    in the built-in browser if you have those tools. Use only your assigned port.
- Do NOT run `npm run sandbox` or `npm run docs:build`, do NOT edit sandbox/main.go, sandbox/examples/, the VitePress
  config, or files owned by others, and do NOT commit. The coordinator rebuilds the WASM and the site at the end.
- Docs prose/import paths use `github.com/goiridium/iridium/...` (the sandbox code uses iridiumgo; region snippets
  normally contain no imports, so this rarely matters).

## When you find Iridium behaving wrongly
If an API is broken, panics, or behaves differently from what the docs claim and the source intends, don't paper
over it: leave the docs accurate to the current behaviour (or omit the demo) and report it.

## Final report (your last message, concise)
- Per page: what changed (bullets), and the demo slugs you added.
- Anything you couldn't verify or demo and why.
- Iridium bugs/oddities found (file:line in $I).
- Open questions for the docs author.
Confirm `go vet ./<yourpkg>/` and `go test .` passed at the end (or say exactly what failed).
