# Address me: getting the docs production ready

Working list from the 2026-12-04 pre-public pass, on branch `docs/pre-public-pass`. Delete this file before
launch (it's excluded from the VitePress build in `.vitepress/config.mts`).

Every page was read in full by a reviewer agent and checked against the Iridium source at v0.2.0-alpha.9.

## Done on this branch

- Wrong claims fixed (CSRF methods, SkipAuth, repeater saving, hidden columns, select `Options`, asset caching,
  compression, `prune`, generated file names, display `...Fn` methods, broken anchors).
- Changelog entries for v0.2.0-alpha.2–.4; `SidebarStyle` documented; the top-bar demo fixed (traditional style).
- Jokes, emoji and unbacked claims removed or reworded: the SSN joke, the slice-driver story, the 💡, the 95%/5%
  line, the 143s→55s benchmark, the maintenance promise, "lovely/awesome/excellent", casual exclamations.
- "Hidden, massive dependencies" claim checked (`go list -deps ./core/panel` has no GORM or database drivers)
  and reworded to what's true.
- AI section tidied: you led with AI support in 2025; from 2026 AI led the implementation and you directed it.
- Bitcoin address removed from support.md.
- Prose says "colour" everywhere (page titles and sidebar too). API names, CSS, demo ids and file paths keep `color`.
- "Basecoat" spelled as upstream does (from Iridium's THIRD_PARTY_LICENSES).
- Claims verified in source and reworded: display-field submissions (rejected with a 400), select search delay
  (300ms), port fallback (development and test, up to 10 ports), the `make:resource` path caveat.
- Nav "Plugins" link and in-page plugin links point at `/v1/docs/plugins/` (goiridium.dev/plugins is a 404).
- New home page; unused `public/svg/` icons deleted.

## 1. Launch blockers (outside these docs)

- [ ] **Make `goiridium/iridium` public.** Links to it currently 404.
- [ ] **Make `goiridium/iridium-docs` public**, or drop its links (the edit-this-page link in `config.mts`,
      testing.md, deployment/webassembly.md, getting-started/best_practices.md, contributing.md).
- [ ] **Make `goiridium/iridium-demo` public**: linked from install.md, manual.md, agents.md.
- [ ] **pkg.go.dev**: request the module once it's public
      (`GOPROXY=https://proxy.golang.org go list -m github.com/goiridium/iridium@v0.2.0-alpha.9`).
- [ ] **Turn on GitHub Discussions** on the iridium repo (9 links point to `/discussions`).
- [ ] **Turn on private vulnerability reporting** on the iridium repo (security.md tells people to use it).
- [ ] **goiridium.dev/plugins**: deploy it and switch the links back, or keep them internal.
- [ ] **`scripts/sandbox.mjs`** sets `GOPRIVATE` with "Iridium is a private module for now". Remove once public.
- [ ] Optional: archive `iridium-gorm-driver` (private, old `iridiumgo` module path, not linked).

## 2. Iridium bugs found while checking (fix in Iridium, not the docs)

- [ ] `RemoteSearchDebounce` / `RemoteSearchDebounceFn` on `FormSelect` do nothing: the value is stored but never
      read (`select_concrete.go`, `select_resolvers.go`), and the search delay is a hard-coded 300ms in
      `static/js/components/select.js`. The docs don't mention them; wire them up or remove them.
- [ ] `make:resource` always writes to `./iridium/resources`, even after `init <path>`. Documented as a caveat in
      cli.md; consider a `--dir` flag or reading the init path.
- [ ] Doc comments on `Attributes` in `core/field/layout/grid_resolvable.go` and `fieldset_resolvable.go` say grid
      and fieldset drop `x-data`; their templates keep it.
- [ ] Card/tabs/wizard/repeater drop an `x-data` you pass (or panic with `EnableInternalAsserts`). Documented as is in
      forms/components/layouts/index.md; decide if that's the behaviour you want long term.

## 3. Your call (left as is)

- [ ] tables/actions/bulk_actions.md "Large Selections": fairly internal, but explains `BulkActionMaxSelection`.
- [ ] getting-started/index.md: "Iridium runs in production in industrial broadcast software" is your statement;
      confirm you're happy saying it publicly.
- [ ] Gates/policies, the desktop guide and tutorials stay hidden for launch?

## 4. Worth a skim before merging

- Home page (`index.md`, `.vitepress/theme/components/DocsHome.vue`, `Sponsors.vue`).
- panels/index.md (Sidebar Style, Top Bar), getting-started/versions.md (alpha.2–4), getting-started/index.md
  (AI section, maintenance, alternatives), security.md, login_page.md, repeater.md.
