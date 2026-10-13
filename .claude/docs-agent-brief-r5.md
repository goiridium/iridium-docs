# Shared brief: update the docs to Iridium v0.1.0-alpha.7

You are updating part of the Iridium documentation site (VitePress) at /Users/asosick/dev/business/iridium-specs.
Iridium is a Go admin-panel framework (HTMX + Alpine, server-rendered). Several agents work in parallel on different
pages, so stay strictly inside the files you own (listed in your task).

## This round's job (read first)
The sandbox (sandbox/go.mod) now builds against alpha.7. The owner fixed nearly every issue the docs rewrite reported
(DOCS_ISSUES.md ids D1–D38, P1–P24, Q1–Q44). The pages still carry warnings, workarounds and "doesn't work yet" notes for
those bugs, and some examples were left compile-only because of them. Your job, for the pages you own:
1. Find every caveat: grep your pages and their sandbox code for issue ids (`\b[DPQ][0-9]+\b`), "bug", "workaround",
   "doesn't", "does nothing", "isn't", "yet", "currently", "known issue", ":::warning", "compile-only", "not served".
2. For each, check alpha.7: the fix list (what was fixed, by which commit, and what the owner left as INPUT) is in
   /private/tmp/claude-501/-Users-asosick-dev-business-iridium-specs/02d4e572-4dc1-4b34-8224-c0ce66009d96/scratchpad/a7-docs-fixes.txt
   (lines from AUDIT.md; full file a7-AUDIT.md in the same dir). Read the fixing commit:
   `git -C /Users/asosick/dev/iridium/iridium_forge/iridium-core show <hash>` (READ-ONLY repo: never checkout/commit/edit).
   Upstream history: `git -C ... log --no-merges v0.1.0-alpha.6..v0.1.0-alpha.7`.
3. Update the docs to alpha.7 behaviour: remove warnings for fixed bugs, rewrite workarounds into the normal way, restore
   live examples that were held back (register them, add <IridiumDemo>), and document NEW APIs the fixes added for your
   pages (e.g. setters that now exist). Breaking changes in alpha.7 must be reflected in the snippets (the sandbox must
   compile). Where something was left as INPUT/unfixed, keep an accurate short note.
4. Verify behaviour against alpha.7 by running it (native server, curl), not just by reading the commit.
5. Keep the owner's voice: change only what's now wrong; don't restyle correct prose.
Report: per page what changed; caveats that remain and why; examples restored/added; any NEW bugs (file:line, repro).

## Goal for each page you own (original pass, still applies)
1. Verify every claim, method name, signature, default and code snippet against the real Iridium source. Most of these
   pages are stale or stubs: expect to rewrite them from the source. Source of truth (read-only module cache), $I:
   /Users/asosick/go/pkg/mod/github.com/iridiumgo/iridium@v0.1.0-alpha.7
   The previous docs version was alpha.6: /Users/asosick/go/pkg/mod/github.com/iridiumgo/iridium@v0.1.0-alpha.6 (for diffs).
   (git history, read-only, never edit/checkout/commit there: /Users/asosick/dev/iridium/iridium_forge/iridium-core;
   its upstream docs in $I/docs/*.md and $I/AGENTS.md are useful context but verify against code).
   Fix anything stale or wrong, fix typos and broken links, and add important methods/options the page is missing.
   Keep the author's voice (casual, "we", short sections); don't pad, don't rewrite correct prose for style.
2. Every Go snippet shown must come from compiled code in the sandbox, included with VitePress region imports:
   - In Go: wrap the shown code in `// #region <name>` ... `// #endregion <name>`.
   - In markdown: `<<< @/sandbox/<pkg>/<file>.go#<name>{go}` (inside `::: code-group` use `... {go} [label]`).
3. Put a live example `<IridiumDemo id="<id>" />` under sections where seeing/using it helps. Add `:min-height="..."`
   when content needs room (whole panels: ~520). Ids must be globally unique: prefix with the page name.
4. Snippets that can't run in the browser (GORM/database, real filesystem, network, auth with real users, main.go)
   still get compiled: put them in your package as ordinary functions never called from init, inside regions.
   The sandbox go.mod has NO gorm: don't add dependencies to go.mod. For GORM-only APIs, write a plain fenced block,
   checked by hand against $I, and say so in your report.

## How the sandbox works
- /Users/asosick/dev/business/iridium-specs/sandbox is a real Iridium app (module github.com/goiridium/iridium-specs/sandbox,
  imports Iridium as github.com/iridiumgo/iridium), compiled to WebAssembly and run in a service worker in the reader's
  browser. No server: examples must not need disk, network or a database.
- Your package exists but is empty (just doc.go) and is already imported by main.go.
- **Reuse an existing model type — do not declare new models unless the page truly needs fields none of these have.**
  Each new model type adds 3–6 MB raw to the WASM (generics are compiled per type); a reused type costs almost nothing.
  Put this at the top of a file in your package and run `go generate ./...` in your package dir:
  `//go:generate go run github.com/iridiumgo/iridium/cmd/alias -type=Book -source=pages/book.go`
  (-source is relative to the sandbox module root; the generated aliases import that package). Candidates:
  `pages/book.go` (Book: Title, Author, Genre, Year, InStock), `tableactions/invoice.go` (Invoice), `tables/employee.go`
  (Employee), `columns/product.go` (Product), `fields/account.go` (Account: many string/int fields for forms),
  `drivers/planet.go` (Planet), `panels/customer.go` (Customer). Read the model file first. You may keep your OWN
  in-memory rows/driver for that type in your package (`slicedriver.NewSliceDriver(&rows, &rowsMu)`). The aliases allow
  ONE model per package; use a subpackage (blank-imported from yours) if you need a second. Never hand-edit *_iridium.go.
- Register examples via sandbox/examples/examples.go:
  - `examples.Form(slug, form)` / `examples.Table(slug, table)` / `examples.Add(slug, panelPage)`: a page inside the
    shared docs panel at /sandbox/<slug>; embed with `<IridiumDemo id="<slug>" />`.
  - `examples.Panel(slug, start, func(mux *http.ServeMux, path string) *panel.Panel { return panel.NewPanel(mux).ID(<unique>).Path(path)... })`:
    a WHOLE panel at /sandbox/p/<slug> (pass `path` to `.Path`). The embed id is `p/<slug>/<start>` (or `p/<slug>` when
    start is ""), e.g. `<IridiumDemo id="p/panels-nav-top" :min-height="520" />`. Use this for anything about panels,
    navigation, resources, user menus, dashboards, page layout. Keep panel ids unique (prefix with your slug).
- Finished examples of the house style: v1/docs/tables/actions/row_actions.md + sandbox/tableactions/row_actions.go,
  v1/docs/forms/components/layouts/tabs.md + sandbox/layouts/tabs.go, v1/docs/panels/index.md + sandbox/panels/.
- Commands (from the sandbox dir; always `export GOFLAGS=-mod=mod GOPRIVATE='github.com/iridiumgo/*,github.com/goiridium/*'`):
  - `go vet ./<yourpkg>/...` — fast check of your package.
  - `go test -count=1 .` — renders every example of every package. Other agents edit their packages at the same time;
    if the failure is in someone else's package, wait and retry; don't touch their code.
  - `go run . -addr 127.0.0.1:<your port>` serves everything natively at http://127.0.0.1:<port>/sandbox/... (run in the
    background, kill when done). Use only your port. The built-in browser may be hidden/shared: prefer curl, use your own tab.
- **WASM size budget.** D1 (policy dispatch via reflect.MethodByName) is reported fixed in alpha.7, so policy/gate code and
  SelectColumn may now be safe to run live: VERIFY by measuring before and after you add such an example.
  (Old note follows for context.) The gzipped module must stay well under Cloudflare's 25 MiB cap (it's ~10.6 MB now).
  NEVER let code that runs from init reach `policy.CallPolicyMethod` ($I/bootstrap/auth/policy/policies.go — it uses
  reflect.MethodByName, which disables the linker's dead-method elimination and adds ~60 MB raw). Known paths into it:
  SelectColumn's default authorization, gate/policy checks (`Can`, policies, `RequireUserAccount` + user policies, auth
  pages may too). Put such snippets in uncalled functions instead. Before finishing, measure:
  `GOOS=js GOARCH=wasm go build -trimpath -ldflags='-s -w' -o /tmp/<yourpkg>.wasm . && ls -l /tmp/<yourpkg>.wasm`
  and report the size (it was ~79 MB raw before this round; flag anything that adds more than ~5 MB and find why).
- Do NOT run `npm run sandbox` or `npm run docs:build`, do NOT edit sandbox/main.go, sandbox/examples/, sandbox/main_test.go,
  sandbox/serve.go, the VitePress config, other agents' sandbox packages (you may READ and import their models), or docs
  pages you don't own, and do NOT commit. All other sections are finished; link to them freely.
- Whole-panel examples need `.PanelMiddleware(middleware.Spa)`, or the panel renders as an unstyled fragment.
- The built-in browser pane is usually hidden: SSE toasts and IntersectionObserver don't fire there. Verify toasts by
  reading `<panel path>/ir/sse` with curl (or fetch from inside an example page), not visually.
- Notifications: since alpha.6 toasts are delivered over the panel's SSE stream (hidden tabs close it).
- Docs prose/import paths use `github.com/goiridium/iridium/...`.

## Iridium bugs and questions (the owner wants a running list)
If an API is broken, panics, or behaves differently from what its comments/docs claim, don't paper over it: keep the
docs accurate to current behaviour (or omit the demo) and report it with file:line in $I and a minimal repro.
Also report product questions/requests for the owner (missing APIs, confusing naming, decisions needed).

## Final report (your last message, concise)
- Per page: what changed (bullets) and the example ids added.
- Anything you couldn't verify or demo and why; the measured WASM size.
- Iridium bugs/oddities (file:line in $I, repro).
- Questions/requests for the owner.
- Sidebar changes you recommend (pages to add/remove/rename) — the coordinator edits the VitePress config.
Confirm `go vet ./<yourpkg>/...` and `go test -count=1 .` passed at the end (or say exactly what failed).
- Note: `Pair` is a generated alias for collections.Pair[string, string]; explain it where options are introduced (link code_gen.md#pair).

COMPILE RULES (from the owner, mandatory from now on): the owner's Mac is overloaded. Six agents compiling at once
pushed the load average to ~150 on 8 cores. Compile only when you need to, and ALWAYS through the shared queue:

  /private/tmp/claude-501/-Users-asosick-dev-business-iridium-specs/02d4e572-4dc1-4b34-8224-c0ce66009d96/scratchpad/gobuild.sh <go command>

e.g. (from the sandbox dir; G=that path)
  $G go vet ./mypkg/
  $G go test -count=1 .
  $G go generate ./...

It runs one Go command at a time across all agents (the others wait), with nice 15, GOMAXPROCS=2 and -p=2, and it sets
GOFLAGS/GOPRIVATE for you.

- Prefer `go vet ./yourpkg/` while iterating. Run the full `go test -count=1 .` once near the end, not after every edit.
- Don't run `-race` or GOOS=js wasm builds unless the task needs it, and then only once (one before/after pair for a
  size check).
- Don't hold the queue with a server: build the binary through it
  (`$G go build -o <scratchpad>/<yourname>-sbx .`), then run that binary directly in the background
  (`<scratchpad>/<yourname>-sbx -addr 127.0.0.1:<port> &`), and kill it when done.
- Batch your edits, then compile. Don't compile in a loop.
- Stop any servers or builds you don't need right now.
