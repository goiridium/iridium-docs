# Docs update progress

Working log for the section-by-section documentation pass. Each session picks up the next section,
verifies every snippet against the real Iridium source, and records what changed and what's still open.
(Kept in `.claude/` so VitePress doesn't publish it.)

## alpha.9 (2026-10-13): the open questions, decided

August answered every INPUT item. The outcomes are in `~/dev/iridium/iridium_forge/.worktrees/DOCS_ISSUES.md` (the marked
copy) and in AUDIT.md ("Docs rewrite fixes", "Decisions recorded 2026-10-12"). The sandbox builds against
**v0.1.0-alpha.9** (529ef3c5e). Done this session, by hand (no agents: the Mac was at load 150–375 after a reboot):
* The wizard helpers were deleted (the aliases are generated now) and the "No alias yet" warning removed. Steps lay out
  their own grid (the example uses step `SchemaColumnsFixed` instead of a FormGrid).
* Custom fields: an omitted control keeps the stored value, `ClearWhenOmitted()` empties it, and a hidden `false` input
  before a checkbox; bare rendering is by design.
* Colour fields can be empty, with a clear button (not on Required/Disabled/ReadOnly); an invalid default leaves it empty.
* New APIs: `LiveOnBlur` (reactivity section and the `reactivity-live-on-blur` example), `ColumnSpanFullFn`, `NotRegex`
  (strings example + section).
* Removed APIs are gone from the docs (`ColumnsFixed`, `NavSideFullyCollapsible`, deprecated view names).
* Decided behaviours documented: panel needs a path, Lang before Spa, toasts top right over header actions, a filter
  default returns after reload, tabs don't remember the active tab, Visibility-hidden files listed by name without a link,
  RequiredIf/Confirmed/UUID aren't coming (info box in validation.md).
* versions.md: alpha.9 entry; the docs match alpha.9.
* **D6 is held** (GORM Update saving related records, on a separate branch): drivers/gorm.md keeps describing the current
  root-only Update.
* **N1–N12 weren't in the marked copy**, so the fixer never saw them. N1 (chart colours: only `--color-chart-1` ships)
  is still broken in alpha.9; charts.md keeps the CSS workaround. Send the N items to the fixer.
* Scratchpad note: a reboot wipes `/private/tmp`, scratchpad included. Recreate `gobuild.sh` from memory
  `throttle-parallel-compiles` (the script is short).

## Reactivity rewrite + Field Types page (2026-10-12, August's request)

* forms/reactivity.md: 514 → 317 lines. Order is now Live (what a live request does: validate, AfterStateUpdated,
  re-render; debounce, LiveFn, custom triggers; the attributes in a details block) → AfterStateUpdated (validation,
  errors) → Reading & changing other fields (typed Get/GetRaw/Set, in other callbacks, then one table for the raw
  field-context methods, plus SetArr/FormValues/Record) → Pathing → Chains → Client side. August's prose is kept
  where it was right; the duplicate FieldContext Set/Get/GetArr examples were dropped (sandbox demos
  reactivity-ctx-set/-get/-get-arr removed). Anchors that other pages link to are kept (#live, #custom-live-triggers,
  #afterstateupdated, #set, #pathing, #chains).
* New forms/field_types.md (sidebar: Forms → Field Types, after Reactivity): []string storage, each field's type and
  how to change it (Float() is float32, NullableInteger/NullableFloat are pointers), where the type shows up, "call
  type methods first" (verified with a live request at alpha.8), blank values (nullable types or
  AfterStateUpdatedArr), multiple values (a file upload stays string: DOCS_ISSUES N12), typed Get/Set targets, and a
  raw-values table. New compiled snippets in sandbox/reactivity/types.go.
* Fixed while writing: the typed `Get` on an empty field returns the zero value with no error (only `ctx.Get` errors).

## alpha.7 / alpha.8 update (2026-10-12)

August fixed the DOCS_ISSUES list in v0.1.0-alpha.7 (119 commits; AUDIT.md records each fix as "Docs rewrite <id>").
The sandbox then built against **v0.1.0-alpha.8** (alpha.8 = one change: an action's Attributes win over the ones that
run it). Six agents (brief `.claude/docs-agent-brief-r5.md`) removed fixed-bug caveats, restored held-back examples, and
documented the new APIs:
* **Restored or now live:** the SelectColumn example (D1 fixed: +0.5 MB instead of +63 MB), a live gates/policies example
  (`p/auth-permissions/login`), and live Halt, repeater relationship, Set refusal, DefaultValueArr, tab filter
  label/disabled, Clearable(false), wizard label/attributes, color read-only, tabs label, and repeater collapsible examples.
* **New APIs documented:** action `URL`/`URLFn`/`OpenInNewTab` (the deferred "link method" now exists), column
  `Relationship(name)`, `FormRepeater.Relationship`, select `NoScroll`, `driver.Filter.Range()`, `IFilterChecker`,
  `bootstrap.OverrideView`/`OverrideStaticView`/`OverrideResolver` + `ViewFor`/`StaticViewFor`/`ResolverFor`,
  `policy.For[T]().Ability(...)`, `root.StandaloneShell()`, `ctx.RefreshTable()` on bulk actions, file upload
  `CaptureMode`, `Deletable`, `Visibility`.
* **versions.md:** alpha.7 and alpha.8 entries; the docs now match alpha.8.
* **Still open** (kept as accurate notes in the docs): see the "Status at v0.1.0-alpha.8" section at the top of
  DOCS_ISSUES.md. 18 open (several INPUT) and 11 new (N1–N11). The most visible is N1: chart colours collapse to one
  (the docs show a CSS workaround; the `widgets-charts-pie` example is registered but not embedded until it's fixed).
* **Compile throttling:** agents compile through `scratchpad/gobuild.sh` (one Go command at a time, nice, GOMAXPROCS=2,
  -p=2). See memory `throttle-parallel-compiles`; the rules are in the r5 brief.
* **Idea from the tables agent:** run the sandbox's render test with development settings (asserts panic), so a broken
  example fails `go test`. Do it in tests only: a development-mode panic in the WASM build would kill every example.

## Where things stand (2026-10-12)

Every page has had a full pass against `v0.1.0-alpha.6`: 403 live examples, 13.3 MB gzipped WASM. Nothing is committed.
The final pages (2026-10-12): home (Drivers card link fixed; the Deployment card no longer promises desktop apps), about
(credits add Floating UI and DOMPurify), and `forms/data_source.md` deleted (stale; covered by forms/index.md#driver and
the drivers pages). `deployment/desktop.md` stays an honest stub out of the sidebar until August decides. Checked under WASM in the final round:
framing CSS (shared vs whole-panel examples), page header actions visible, signing in to the auth example, charts.
Next: August's review, then the answers to the open questions, then re-checks as Iridium fixes land (bump `sandbox/go.mod`).

## Structure changes (2026-10-12, August: "do all suggestions")

* Sidebar order: Getting Started → Panels → Forms → Tables → Actions → Notifications → Widgets → Drivers → Auth & Security
  (Security moved in) → Customization → Advanced (+ Collections/Ordered Maps) → Going to Production (Testing, Logging,
  Deployment) → Troubleshooting → Community (Contributing, Plugins, Support). The "Other" group is gone. The sidebar says
  "Configuration", not "Global Config". The commented-out dead blocks were removed.
* New pages: getting-started/concepts.md, getting-started/versions.md (changelog alpha.1–6; most of the a227→alpha.6
  changes actually landed in alpha.4, which has ~12 breaking changes), testing.md (real passing tests in
  `sandbox/testguide`), troubleshooting.md (symptom-first).
* Top nav: Docs and Tutorials links. Home page: 12 cards (+ Notifications, Auth & Security, Advanced, Tutorials; Lucide
  icons in public/svg). Intro notice: "in alpha", linking to versions.md.
* The resolution pipeline page was merged into advanced/overriding/index.md. `deployment/desktop.md` is excluded from the
  build (`srcExclude` in the VitePress config) until there's a desktop guide.

## Docs conventions (from August)

* **`Pair` is a generated alias:** `type Pair = collections.Pair[string, string]` (`cmd/alias/templates/general.go`), meant to
  cut code bloat. Snippets use `[]Pair{...}`. Say so where options are first introduced (select, radio, select/tab
  filters, SelectColumn, ordered maps), linking to code_gen.md#pair, which lists it with a before/after.
* Keep August's voice: fix what's wrong, don't restyle correct prose (see memory `keep-author-voice`).

## Coverage check (added 2026-10-12, after the wizard was missed)

Agents were scoped from the existing docs pages, so features with no page never got assigned: the Wizard layout and the
Color picker field were found missing after the full pass (both written and in the sidebar since 2026-10-12). Each time the sandbox moves to a new Iridium version, compare
the source's building blocks against the docs:
`ls $I/core/field/components/*_resolvable.go`, `ls -d $I/core/field/layout/*/`, `ls $I/core/table/column/components`,
`ls $I/core/table/filter`, `ls $I/core/widget`, plus the generated alias names in `$I/cmd/alias/templates/*.go`.
Known non-gaps: `universal_filter` (internal base of every filter), SelectColumn (section in columns/index.md), form
widgets (section in widgets/index.md).

## Running lists for August (keep these current every session)

* **Iridium bugs** → `~/dev/iridium/iridium_forge/iridium-core/DOCS_ISSUES.md` (verified, with repros and fix
  directions, for another agent to fix). Append new ones as they're found; mark them fixed when a version bump
  shows they're gone.
* **Questions, requests and decisions for August** → "Open questions for August" at the bottom of this file. Move
  answered ones under "Decided/Deferred" with the date.

## How each section is verified

* **Source of truth:** the Iridium version the sandbox builds against (since 2026-10-13: `v0.1.0-alpha.9`), not the local `../iridium` checkout (which is older). Find it with:
  `cd sandbox && GOFLAGS=-mod=mod go list -m -f '{{.Dir}}' github.com/iridiumgo/iridium`
  (2026-10-11: `v0.1.0-alpha.3.0.20261003122558-a227f6a3185e`).
* **Compile the snippets.** Build a throwaway module in the scratchpad that uses the code exactly as the
  page shows it, run `go generate` + `go build`, and for anything that serves pages, run it and curl the
  routes. Build env: `GOFLAGS=-mod=mod GOPRIVATE='github.com/iridiumgo/*'`.
* **Docs use `github.com/goiridium/iridium`** for imports (see open question 1); swap to `iridiumgo`
  only inside the scratch module.
* **`npm run docs:build`** must pass (it fails on dead links). It doesn't check `#anchors`: grep the
  built HTML in `.vitepress/dist` for `id="..."` instead.

## Status

| Section | Status | Notes |
| --- | --- | --- |
| Getting Started | ✅ Done (2026-10-11), awaiting review | See below |
| Panels (`panels/`, `resources/`, `pages/`) | ✅ Done (2026-10-11), awaiting review | Rewritten from source. Whole-panel examples via `examples.Panel` (served at `/sandbox/p/<slug>`): ~17. Packages `panels`, `pages`. Stubs deleted, sidebar restructured. Was: `panels/index.md` uses `middleware.SetPanel` (gone) and `RootMiddleware` (now `Middleware`/`PanelMiddleware`/`AuthMiddleware`). `resources/index.md` uses `.Resources(` (now `PanelItems`) and `-group=resource ... -driver=` (no `-driver` flag). `pages/custom.md` is empty; a draft exists in `f5dfc58` |
| Forms | ✅ Done (2026-10-11), awaiting review | 202 live examples (was 38). See below. `layouts/repeater.md` still stale ("out of date" banner); `forms/data_source.md` untouched (not in sidebar) |
| Tables | ✅ Done (2026-10-11), awaiting review | 114 new live examples (316 total). Packages `tables`, `columns`, `filters`, `tableactions`. Grouped actions and context menu pages written and added to the sidebar. See below |
| Drivers | ✅ Done (2026-10-11), awaiting review | All 5 pages rewritten. `arrays.md` was renamed to `slice.md` (sidebar "Slice"). Custom `MapDriver` passes `drivertest` (88 subtests) and backs a whole-panel example; GORM blocks were run against SQLite in a scratch module (not compiled in the sandbox). Package `drivers`. Was: `drivers/data/custom.md` uses `NewArrayDriver` (now `slicedriver.NewSliceDriver(&data, &mu)`). Sidebar calls the slice driver "Arrays" |
| Actions | ✅ Done (2026-10-11), awaiting review | Rewritten from `core/action`. 13 examples (page header, panel top bar, record actions, modal forms, confirmation, shortcuts, styles). Package `actions` |
| Notifications | ✅ Done (2026-10-12), awaiting review | Rewritten: options, SSE delivery, action buttons, SendTo, client-side `notify` event, inbox (compile-only). 8 examples |
| Widgets | ✅ Done (2026-10-12), awaiting review | All 5 pages rewritten (charts = ApexCharts; table widget now in the sidebar); every widget type has a live example. Was: `charts.md`, `custom.md` are 1-line stubs; drafts for charts/stats/table exist in `f5dfc58` |
| Advanced | ✅ Done (2026-10-12), awaiting review | Attributes, overriding (static/component views, resolvers), resolution pipeline (now in the sidebar) |
| Customization | ✅ Done (2026-10-12), awaiting review | Assets, themes, icons, translations (live locale switch), components, logger, ordered maps (now in the sidebar). Was: Drafts for translations / using_our_components exist in `f5dfc58` |
| Auth + Security | ✅ Done (2026-10-12), awaiting review | Auth section now in the sidebar. Live login example `p/auth-login/login` (demo@example.com / password; +0.29 MB, doesn't reach CallPolicyMethod). Gates/policies are compile-only |
| Deployment / Contributing / Plugins / Support + repeater | ✅ Done (2026-10-12), awaiting review | Repeater rewritten and back in the sidebar (13 examples). Deployment rewritten; desktop.md is a stub out of the sidebar. AI policy text untouched |
| Tutorials | ✅ Done (2026-10-12), awaiting review | Modals tutorial: 4 steps, each a live example |

### Dropped drafts in `f5dfc58`
Commit `f5dfc58` ("Change iridiumgo to goiridium") committed unresolved `<<<<<<< Updated upstream` /
`>>>>>>> Stashed changes` conflicts. `3b38cc9` resolved them by keeping the upstream side, which
dropped the stashed drafts. Recover one with
`git show f5dfc58:<path> | awk '/^=======$/{s=1;next}/^>>>>>>>/{s=0}s'`. The drafts are unverified, so
check them against the source like anything else. Sizes: `pages/custom.md` 79 lines,
`customization/translations.md` 56, `widgets/charts.md` 44, `widgets/stats.md` 20, `widgets/table.md` 20,
`customization/using_our_components.md` 13 (plus small bits in other files).

## Live examples: how they're organised

* One sandbox package per page group, because the generated aliases (`Form`, `FormInput`, `FieldContext`, ...)
  allow only one model per package: `fields` (Account), `morefields` (Booking: time, upload, custom),
  `layouts` (Profile), `validation` (Signup), `reactivity` (Person), `forms` (Order) plus subpackages
  `forms/{naming,process,relations,report}` for examples needing their own model. New packages must be
  blank-imported in `sandbox/main.go` (or, for subpackages, in their parent's `demo.go`).
* Code that can't run in the browser (GORM, `main.go` setup, real filesystem, mobile-only options) still lives in
  the package as uncalled functions inside regions, so it compiles. `go.mod` has no GORM; GORM calls appear only in
  prose. Adding gorm to the sandbox would let those snippets compile too (open question).
* File upload examples use an in-memory `files.FilePondDriver` (`sandbox/morefields/memdriver.go`, not shown in the
  docs). The default local driver touches the disk, which doesn't exist in the browser.
* Parallel agents worked well (brief: `.claude/docs-agent-brief.md`; update the page/package names per section) (one per package, its own native port, `go vet ./<pkg>/`). Shared brief is worth
  re-creating for later sections: verify against the module cache, regions + `<IridiumDemo>`, don't touch
  `main.go`/`examples/`, report Iridium bugs instead of working around them.
* Check under WASM, not just natively: `npm run sandbox && npm run docs:build`, then `npm run docs:preview`
  (config in `.claude/launch.json`). Rebuilding the site kills a running preview; restart it. With the browser
  pane hidden, `IntersectionObserver` never starts the demos, so register `/sandbox/sw.js`, post it `'boot'`, and
  load `/sandbox/<slug>` in iframes directly. Cross-check every `<IridiumDemo id>` against
  `public/sandbox/rt/manifest.json` and every `<<< ...#region` against the source (a script did this; all 202 used once).
* Verified under WASM: validation errors + successful submit, upload (single and multiple) through to the action,
  SSE streaming updates, tab switching to the tab with an error, time/layout/custom/action examples render.
  Seen once: a submit after an upload came back empty, then 400 "can no longer be continued". Cause (confirmed by
  the issue agent): form drafts are encrypted checkpoints tied to the session cookie, and the bridge keeps cookies
  in an in-memory jar inside the WASM process. A service-worker restart loses the session. **Fixed 2026-10-12:**
  `bridge_js.go` saves the jar through `self.irSaveCookies` (sw.js keeps it in Cache Storage as
  `/sandbox/rt/cookie-jar.json`) and restores it from `self.irCookieState` on start. Verified: a form rendered before a
  worker restart now submits with 200 (400 without the saved jar). Still lost on restart: in-memory example data
  (uploads, edited rows), which reset to their seeds.

## Forms: what changed (2026-10-11)

* **forms/index.md:** all hooks now take only `ctx *ctxForm.FormSubmit[T]`. Renamed `Fill`→`FillState`,
  `MutateFormData*`→`MutateState*`, `FixedColumns/Columns`→`SchemaColumns*` (default 1 column),
  `HxRedirect`→`HXRedirect`; `DriverFn` returns `(driver, error)`. The lifecycle table was rebuilt from
  `lifecycle.go`. Added a FormSubmit context table, card/submit/confirmation/reload/success-notification
  options, Halt and FEID. 27 examples.
* **sse.md:** written from the stub. FEIDs, `sse.GlobalBroker.UpdateByFEID*`, record-change warnings, and what a
  refresh actually does. Live example of a background job streaming lines into a form.
* **relationships.md:** rewritten (has-one, belongs-to, has-many, many-to-many, how preloading picks names). Notes
  that the GORM driver's `Update` doesn't save changes to related records (checked against sqlite).
* **validation.md:** removed 13 rules that don't exist (RequiredIf, Confirmed, UUID, ...) and pointed readers to
  `*Fn` variants and `Same`. Added Single, Is, Lowercase, Regex/Pattern, IPAddressWithPort, StepFrom,
  TimeInDates, RulesFn. Fixed wrong claims (Decimals, NumberBetween, AlphaDash, HexColor). Date rules are
  `DateAfter`/`DateBefore`/..., not `TimeAfter`. Added a table of implicit rules (anchor
  `#which-methods-have-implicit-rules`). Custom rules were rewritten (`ValidateFn`, `rules.NewValidationError`,
  `ctx.Fail`), plus cross-field validation. 15 examples.
* **fields/** (index, text, select, text_area, switch, range, radio): labels aren't auto title-cased; removed
  `DefaultArrValue`, `ColumnSpanFullFn`, `OptionsRandom` (→`OptionsUnordered`) and `ResizeableFn`
  (→`ResizableFn`). Disabled/hidden/read-only fields are never written to the model (`Dehydrated` opts in).
  Text max length defaults to 100; `Number()` defaults to step 0.01. Added Tooltip, Description, Dehydrated,
  HideRequired, numeric types, Clearable, Pattern, DisabledOptions, select icons, radio Multiple, ... ~35 examples.
* **time.md / file_upload.md / custom.md:** `HasTime`→`ShowTime`, `DisableMobile`→`NativeMobile` (inverted),
  `Mode` removed, `Multiple()`/`Range()` → `[]time.Time`, timezones. Upload: `Capture()` takes no argument,
  `AllowedMIMETypes` and `FileRules` replace the old names, `Async` removed, drivers/defaults added. Custom: a
  real `.templ` field example, and notes that custom fields render no wrapper or errors. ~30 examples.
* **layouts/** (index, grid, card, fieldset, tabs): `Collapsable`→`Collapsible`, `FieldSet`→`FormFieldSet`;
  removed `FormTabs.Title` and `SchemaFn`; grid rewritten with a breakpoint table (1–12 columns, values carry
  up). Added Disabled, tab Hidden/Shortcut, and validation switching tabs. 42 examples.
* **reactivity.md:** a Set chain does NOT validate the values it sets. Chain validation covers only fields the
  user changed. Typed `AfterStateUpdated` gets the zero value on blank input. New Errors, Debounce and LiveFn
  sections, plus `FormValues()`. 10 new examples.
* repeater.md:82 wrongly says GORM preloads the repeater's relationship automatically (it doesn't, D7). Fix in the rewrite.
* Repeater: dropped from the components list and given an "out of date" banner. **TODO:** rewrite repeater.md and
  put it back in the list and sidebar. The issue agent showed repeater forms DO save; the empty form that came
  back was the normal success response. Real issues: `Collapsible()` shows no toggle (DOCS_ISSUES D13), and
  relationships aren't preloaded (D7). Current API: `FormRepeater` with Label, Reorderable, Deletable,
  Duplicable, Min/Max/FixedCount(+Fn), Collapsible, Schema; row paths use `[0]` segments (`Lines/[0]/Text`).

## WASM size budget (read before adding examples)

Cloudflare Pages caps a file at 25 MiB. Gzipped module size: 10.6 MB (61 MB raw) after Tables; ~14 MB (83+ MB raw) after
Panels/Drivers/Actions (the alpha.6 upgrade added 3.5 MB raw; each new package with its own model adds 3–6 MB raw).
**For the remaining sections, reuse an existing model type** instead of declaring a new one: generate aliases in the
new package with `-type=<Model> -source=<path/to/other/pkg/model.go>`. Generic code is compiled once per type, so a
reused type costs almost nothing. Each new model
type costs roughly 1–5 MB raw, because generics are instantiated per model. **Never let served example code reach
`policy.CallPolicyMethod`** (e.g. a `SelectColumn` with its default authorization, or policy checks): it uses
`reflect.MethodByName`, which disables the linker's dead-method elimination for the whole binary. One
`SelectColumn` took the module from 54 to 117 MB. Such snippets go in uncalled functions (see
`selectColumnExamples` in `sandbox/columns/index.go`), with no live example. `npm run sandbox` prints the size; to
find a regression, build with packages dropped via `go build -overlay` (one variant of `main.go` per experiment).
`go tool nm` can't read wasm, and darwin symbol sizes are unreliable.

## Tables: what changed (2026-10-11)

* **Whole-panel examples** (`examples.Panel`) need `.PanelMiddleware(middleware.Spa)`, or the panel renders as an
  unstyled fragment.
* **Infrastructure:** `examples.Table(slug, table)`; the render test accepts a `<table`. Each table package has 12
  seeded rows in a slice driver (`rows`/`rowsMu`/`getDriver()`); edits and deletes in examples persist until reload.
* **tables/index.md:** `Actions()`→`RowActions()`, `ClickUrl*`→`ClickURL*`, and the context types are fixed.
  `Poll()` is 4000ms, there's no hover pause, and infinite scroll keeps a window of 10 pages. Added title, search,
  sorting/MultiSort, column layout (toggle/resize/reorder; reorder is off by default), pagination styles, empty
  state, row clicks (URL, record page, modal form, select, double click, drag-select), keyboard, density, row
  styling, the 14 view-hook positions, and Persist/Load/SaveTableStateUsing. 16 examples.
* **data_source.md:** fleshed out. Removed the nonexistent "API driver". Covers Driver vs DriverFn,
  `WithGlobalQuery` scoping ("filters are not access control") and OnTableRequest.
* **live.md:** FEID + `Live()`, broadcasting from a goroutine, and authorization of broadcasts. The live example's
  goroutine (started in `init`) updates sales every 2s.
* **alpine.md:** state names verified, with the `set*` helpers.
* **columns/:** `SortQueryUsing`/`SearchQueryUsing` are gone; custom sort/search is now driver
  `WithSort`/`WithSearch`. Added tooltips, toggleable/hidden, resizable, MaxTextWidth, ClickToCopy,
  Include/Exclude, ComponentAttributes, and a SelectColumn section (no live example, see the size budget). The
  text/badge/icon/image/custom pages were fixed and filled out, including a templ custom-column example. ~32 examples.
* **filters/:** filters have no `Query` method. A filter matches the field of the same name exactly, typed;
  custom matching uses driver `WithFilter`, and time filters require it. `FilterSelect`→`SelectFilter`,
  `FilterTime`→`TimeFilter` with the same renames as the time field, `DefaultArrValue`→`DefaultValueArr`.
  tabs.md written from scratch (TabFilter). Positions, the active-filters bar, URL format/Persist. ~34 examples.
* **actions/:** row_actions.md written from scratch; bulk_actions.md and header_actions.md rewritten;
  grouped_row_actions.md and context_menu.md written and added to the sidebar. Notes that Hidden/Disabled now
  refuse the route with a 403. ~21 examples.
* Checked under WASM: search, row action + toast, bulk delete with confirmation (rows really removed), tab filter.
  The live/polling tables were checked natively.
* **Not mine, found stale:** `v1/docs/actions/index.md`. Its "route is still registered" warnings are outdated
  (it's a 403 now), its callbacks omit the `error` return, and it spells `context.PanelPage` and
  `RequireConfirmation` the old way. Fix it in the Actions section.

## Sandbox framing CSS (fixed 2026-10-12)

`public/sandbox/rt/theme.css` used to hide `#sidebar`, `.ir-nav-header` and `.ir-panel-page-header` for EVERY panel.
Whole-panel examples lost their navigation in the WASM build (the native server doesn't serve that file, so agents
never saw it), and page header actions were invisible in every example. The framing rules are now scoped to the shared
docs panel with `body:has([data-sse-route='"/sandbox/ir/sse"'])`, and hide only the auto-generated page title and
description, plus the header when it has no actions. If the docs panel's path or SSE route changes, update the selector.
The render test (`main_test.go`) now accepts any whole panel page (`id="content"`), not just pages with a form or table.

## Panels / Resources / Pages / Drivers / Actions: checks (2026-10-12)

* 355 examples, all embedded once and all regions resolve. WASM is 78.9 MB raw, 13.1 MB gzipped.
* Checked under WASM: the whole-panel example `p/resources-books` renders with navigation; Create → save → list
  shows the new record (9 rows).
* **Toasts and the hidden browser pane:** since alpha.6, success and action notifications arrive over the panel's SSE
  stream, and Iridium closes that stream while the tab is hidden. In a hidden browser pane, toasts never show. That is
  what the agents reported, and it's not a bug. Verify by reading `<panel>/ir/sse` with `fetch` from INSIDE an
  example iframe (the docs page itself isn't controlled by the service worker): the `notify` event arrives.
* Per-section changes are in the agents' reports, summarised in the status table; bugs are P1–P24 in DOCS_ISSUES.

## Iridium bugs found during the Forms pass (report upstream; docs describe current behaviour)

The full, verified list (Forms + Tables) is in `iridium-core/DOCS_ISSUES.md` (`~/dev/iridium/iridium_forge/iridium-core`).
The summary below is kept for context.

`$I` = module cache `iridium@v0.1.0-alpha.3.0.20261003122558-a227f6a3185e`.
1. ~~Repeater forms never reach Action~~: not a bug (misread success response). `Collapsible()` showing no toggle is real.
2. **`ctx.Halt` is broken in action hooks and live hooks:** it shows "Action failed" plus a generic 500 "Request
   error" toast. See `core/form/form_resolvers.go:~833` and `:630-635`, `lifecycle.go:1484,1500`.
3. **Self-Get recursion:** a field's callback calling `Get`/`GetRaw` on its own path overflows the stack and kills
   the process (`lifecycle.go:1645-1673`).
4. **FormCustom that posts no input** fails every submit with 400 "form can no longer be continued", unless it's
   `ReadOnly()`/`Disabled()`. Custom fields also can't show validation errors, and `Live()` adds nothing to them.
5. **`MinDate(time.Now())` vs the date picker:** the picker allows today, but the server rejects it because it
   compares instants (`core/rules/dates.go:142`).
6. **`NoImplicitRules` depends on call order:** `Email()`/`Number()`/`Pattern()` add their rule when they're
   called (`input_resolvable.go:65,100,...`).
7. **`Number()` on an int field** keeps step 0.01, so `1.5` passes the browser and fails on the server.
8. **`MultipleFn` keeps single-value typing** (select/radio), so typed callbacks drop the extra selections.
9. **`Attributes` on Grid/Card/FieldSet are ignored** (only `tab_container.templ` spreads them). `FormTabs.Label` is
   never rendered. Tab panel ids are JSON-quoted (`id="tabpanel-"profile""`).
10. **`DefaultTab("My Tab")` doesn't match:** it compares against the sanitised id.
11. **Tab shortcuts compare `event.key`,** so Alt-shortcuts never fire on macOS.
12. **`2xl` breakpoint** is accepted, but its CSS isn't shipped.
13. **`SpellCheckFn` returning false** omits the attribute instead of sending `spellcheck="false"`.
14. **`FileUpload.Deletable`/`Visibility`** are stored but never used. The capture constants are unused.
15. **`rules.Time()` requires seconds,** but `<input type=time>` posts `15:04`.
16. **AlphaDash's message** omits digits, though digits are allowed.
17. **Global `InputDebounceMs`** is read when a field is constructed, so forms built before `NewIridiumApp(cfg)`
    keep 500ms.
18. **`Set[T]` doesn't check the target field's type.** Set-chain targets run their hooks on unvalidated values.
19. **Generated `CreatePage`/`EditPage`'s `Action == nil` check never fires,** because a default Save is always set.
20. **Comments disagree with the code:** `SchemaColumns` mentions a `"default"` key (the code uses `xs`), and
    `Panel.SSE()` claims it "enables SSE" (SSE is always registered).

## When the sandbox moves to a newer Iridium (from DOCS_ISSUES "Already fixed")

Done 2026-10-11 (a227 → alpha.6). An agent re-checked the Getting Started, Forms and Tables pages against the upstream diff
and updated them. Highlights:
* Halt from action hooks now returns 422 and re-renders. New live example `forms-halt`; live-hook Halt is still broken (D8).
* Date-only fields hold midnight UTC; time-only values use year 0; `MinDate(time.Now())` allows today; date-only
  fields ignore the zone. The validation dates example now uses UTC bounds.
* No default max length on inputs; Same/Prohibits messages name the other field by its label.
* Can/CanFn hides row buttons and menu items. Bulk buttons aren't hidden by Can, but the route answers 403.
* Filter chips show labels, and the time filter picker shows its value (D20 fixed). New `DefaultValueFn`/`DefaultValueArrFn`
  and time-filter `MinDateFn`/`MaxDateFn`/`WhitelistDatesFn`. DriverFn now runs after filter defaults.
* Hidden tabs close their SSE stream and refresh when shown again; refresh bursts are coalesced.
* Config: NotificationPosition; the CSP mode entry was rewritten; nonces now also go on `<style>`; login throttle is off in development.
* A new issue (D38) was found and added to DOCS_ISSUES: explicit date rules on date-only fields compare against midnight UTC.

The list from before the upgrade, kept for reference:

Bump `sandbox/go.mod`, run `npm run sandbox`, and re-check these pages:
* Halt in action hooks: now a 422 that re-renders the form (forms/index.md).
* `MinDate`/`MaxDate` on date-only fields: today now passes (time.md, validation.md).
* The `MinLength` "between 3 and 100" wording: inputs no longer have a default max length of 100 (text.md,
  validation.md's implicit-rules table, reactivity.md).
* Time-only values now use year 0, not year 1 (time.md).
* `Can`/`CanFn` now hides the button (row_actions.md).
* Filter chips now show the Label (filters/index.md).

## Getting Started: what changed (2026-10-11)

* **index.md**: removed the paragraph saying the docs are hand-written and not AI-edited (requested).
  Fixed typos, the broken `/v1/contributing` tooltip link, and linked the demo repo. Gave the binary-size note
  a concrete `-ldflags="-s -w"`.
* **install.md**: added requirements (Go 1.27+, no Node/build step, templ only for custom components),
  fixed next-step links (live demo → `demo.goiridium.dev`, demo source → `goiridium/iridium-demo`).
* **first_steps/cli.md**: written from scratch from `cmd/iridium`: `init [path]`,
  `make:resource ModelName [ModelPath] [ResourceName]`, `--force`, the generated files, wiring the resource
  into `PanelItems`. Verified by running both commands and building the result.
* **first_steps/manual.md**: rewritten. The old guide didn't compile: it called the alias generator
  with a `-driver` flag that doesn't exist, used `arraydriver.NewArrayDriver`, `panel.Resources(...)`,
  `RootMiddleware`, `middleware.SetPanel`, mixed `models.Job`/`Appointment` and `user`/`appointments`,
  declared a package-level `:=`, and skipped the required `AppKey`/`AppEncryptionKey`. The new guide was
  built, run, and the dashboard, list, create, view, and edit pages all returned 200 with the seed data.
  Note: without a dashboard page `/admin` is a 404, so the guide adds `example.GetDefaultDashboard()`
  like the CLI does.
* **global_config.md**: `RegisterConfig` doesn't exist (config goes to `NewIridiumApp(cfg)`). `AppEnv` was
  documented inverted (unset is now *production*; only development/dev/local/test relax defaults).
  Added required keys + generation commands, defaults, and the missing fields (CSPMode, cookies, sessions,
  TrustedProxies, ReadTimeout, InputDebounceMs, AnimationMode, etc.), grouped by topic.
* **code_gen.md**: updated the example to current types (`ctxForm.Field`, `TextAreaResolvable[T, string]`,
  compile-checked), documented the `//go:generate` line, flags, template names, generated `<Model>Form` /
  `<Model>Table` / `<Model>Resource` aliases, and the one-model-per-package rule.
* **best_practices.md**: typos, the "contribute" link path (`v1/docs/...`), `RequriedFn` → `RequiredFn`.

## Open questions for August

### Decided 2026-10-12
* **Login-page notifications work.** `login.templ` wires its own SSE (`x-data="global_sse"`). DOCS_ISSUES P19 was corrected
  to cover only standalone pages without such a View.
* **File upload paths from user input (P15): won't fix.** Apps own their paths. The docs keep a short warning.
* **Sidebar order (P3): default to registration order**, with `NavigationOrder` still overriding. Today it's a stable
  name hash (1000–1999) with name tie-breaks, not alphabetical. When it lands, update the "Navigation order" warnings
  in resources/index.md and panels/index.md.
* **`Resource.Driver`/`DriverFn` (P2): remove them from Iridium.** The docs already stopped using them (manual.md,
  resources/index.md, drivers/data/index.md). The `make:resource` template still emits `.Driver(d)`; P2 asks for it
  to be updated with the removal. cli.md should then drop "The generated resource takes the driver".
* **Dashboards:** `pages/dashboard.md` was merged into `panels/dashboard.md` ("Your own content" section, example
  `p/pages-dashboard`) and deleted.
* **Client-side `notify` event:** document it. The notifications agent owns this (round 4).


### From the new pages (2026-10-12): Concepts, Testing, Troubleshooting, Versions
* **Module path (open question 1 again):** both the alpha.1 and alpha.6 tags declare `module github.com/iridiumgo/iridium`,
  but the docs (install.md, versions.md) tell people to `go get github.com/goiridium/iridium`. It won't resolve until the
  module is renamed. Also: while Iridium is private, `go get` needs `GOPRIVATE`.
* **Release notes:** versions.md's changelog is built from tags and commits (there's no CHANGELOG.md or GitHub release
  notes). Do you want GitHub releases to link from it?
* **Testing requests:** an `iridiumtest` helper package (a session-aware client that opens a page and submits/live-posts its
  form, carrying `_iridium_state`, CSRF and the HX headers; it would replace the regexp form reader on testing.md), an
  in-memory notification sink for tests, and a way to tell `Halt` from validation failures (Q44).
* **Troubleshooting:** should "This form can no longer be continued" say why (Q40)? Are the form-state rejection
  `reason=` names stable enough to document? troubleshooting.md lists them.
* `CanAccess` on `TablePage` takes `*context.Context` while other pages take panel contexts (Q38). Intended?

### From the Color Picker page (2026-10-12)
* Swatches/presets (e.g. `Swatches(...)` rendering a `<datalist>`), and `Nullable`/`Clearable` for colours (Q34)?
* First-class alpha-channel / colour-space options? These clash with the existing `Alpha()` letters-only rule (Q36).
* Naming: the alias is `FormColorPicker`, the view `FormColor`, and the comment says "colour". Is that intended? The
  page is titled "Color Picker".

### From the Wizard page (2026-10-12)
* When will the `FormWizard`/`WizardStep` aliases ship? Then remove the helper region in `sandbox/layouts/wizard.go` and
  the "No alias yet" warning on wizard.md.
* Is per-step validation on Next planned (the package doc says "a v2 feature")? A starting/default step like
  `DefaultTab`? Should non-skippable wizards let users click back to visited steps, as `wizard.js` intends (Q29)?
  Should steps render a grid like `FormTab` (Q31)?

### From the final pass (2026-10-12): Notifications, Widgets, Advanced, Customization, Auth, misc
Bugs are Q1–Q26 in DOCS_ISSUES. Questions:
* **Multiple instances:** toasts go through an in-process SSE broker (`network/sse/sse.go:99`), so behind a load
  balancer they only reach users on the same instance. deployment/index.md says "use sticky sessions or a single
  instance". Is that the stance, or is a shared broker planned?
* **Notifications:** a ctx-free way to toast an anonymous session (`SendToSession`), or keep `Send` usable after the
  request (Q2)? A server-side custom toast HTML / `.NoPadding()` option? A `Persist(...).Toast()` / `PersistAndSend`
  helper? Should clicking an action in the inbox mark the notification read?
* **Widgets:** add `Chart(slug)` and `FormWidget(slug, form)` aliases? Stat trend/sparkline/colour/URL, multi-colour
  or pie charts, or an ApexCharts options passthrough (`Options` already exists)? Rename the `Stat(name)` caption to
  `Caption`? Export `Label`/`Span` builders on the base `WidgetResolvable` for custom widgets? Should form widgets get
  their own page?
* **i18n:** should `Spa` run after `Lang`/auth, so a user's locale applies to the shell (Q9)? Should dark mode default
  to `prefers-color-scheme` (Q14)? Should `NewXConcrete(name)` set the data path (Q10)?
* **Auth:** the example login: drop `Live()` on Email, or keep password inputs across morphs (Q17)? Add a
  `LoginPath`/`LoginPage` option on panels instead of the hard-coded `/login`? Should `StandalonePages` imply
  `SkipAuth`/`SkipPanel` (P20)?
* **Advanced:** per-instance view overrides (e.g. `.View(name)` on fields/components, like `PanelFormPage.View`)?
  `bootstrap.LookupView`/`LookupContextResolver` or wrap helpers, plus an explicit "register overrides" step on the app
  (Q25)? Merge user `class` with Iridium's, or add `ExtraClass` (Q22)? Remove the dead view consts (Q24)?
* **Repeater:** implement `Collapsible` or remove it (D13)? Add `Relationship()` on the repeater itself (removes the
  D7 workaround)?
* **Plugins:** where do plugin authors submit plugins? plugins/index.md says "coming soon, reach out on Discord/GitHub".
* **Deployment:** desktop.md is now an honest stub (there's no Wails integration; `iridium-wails` is a 2025 prototype on
  the old API). It stays out of the sidebar. Keep it, or delete it?

### From the Resources/Pages pass (2026-10-11)
* Requests: a navigation badge API (e.g. a live count beside a resource), a resource-level `CanAccess`, and page tabs
  shared across a resource's `Pages`. Today `PageTabHidden` on the generated View/Edit only matters when they're
  used as SubPages.
* Should `ctx.Reload`/`HXRedirect` fall back to a full redirect when there's no `#content`, e.g. on standalone pages (P19)?
* Done on my own: deleted the empty stubs `resources/{create,edit,view}_page.md`, `pages/external.md` and
  `pages/resource.md` (content now in resources/index.md and pages/index.md). Sidebar for Panels is now Introduction,
  Dashboard, User Menu, Resources, Pages (Introduction, Custom).

### From the Drivers pass (2026-10-11)
* GORM `Update` (D6): should it save associations, or stay root-only with a hook? Either way, should it reload with
  preloads? The docs show a tested wrapper driver that saves has-many records.
* `drivertest` only works for drivers that are generic over any model. Would a model-agnostic subset help drivers
  written for one model?
* Should the default FileUpload resolve its storage paths per request instead of at build time (P14)?

### From the Actions pass (2026-10-11)
* Custom pages need `page.NewHeaderActionResolvable[any](name)`; the generated `Action` alias doesn't work there.
  Add an alias or helper?
* Should toasts default to a position that doesn't cover page-header actions (DOCS_ISSUES P11)?

### From the Panels pass (2026-10-11)
* `NavSideFullyCollapsible`: implement it, or remove it (P5)?
* Should panels built before `NewIridiumApp(cfg)` read branding from the config lazily (P4)? The docs warn about it for now.
* Should a panel at the site root (`Path("")`) be supported (P1)? The docs warn against it for now.
* Sidebar: rename Panels' "Getting started" entry to "Introduction", and move User Menu and Dashboard out of "Further
  Configuration" to sit directly under Panels? (Waiting on the pages agent's take on pages/dashboard.md.)

### From the Tables pass
* **DONE in alpha.7 (live example restored after the D1 fix). Was deferred: SelectColumn.** Revisit in the docs later. For now its section in
  columns/index.md has compiled code and no live example, because a served `SelectColumn` reaches
  `policy.CallPolicyMethod` (`reflect.MethodByName`) and more than doubles the WASM (see the size budget,
  DOCS_ISSUES D1). When D1 is fixed upstream: restore the live example (move `selectColumnExamples` back into
  `init`, re-add `<IridiumDemo id="columns-select" :min-height="300" />` plus a "Try changing a status" line),
  check the size, and decide whether it gets its own `columns/select.md` page.
* **DONE in alpha.7: action `URL`/`URLFn`/`OpenInNewTab` (was deferred: a chainable `URL`/`Link` method on actions).** `ButtonObj.HTMLLink()` exists
  but isn't exposed on `ActionResolvable`; the docs show links via `@click`/`HXRedirect`. Discuss later.
* **DONE in alpha.7 (header_actions.md has a Table State section). Decided: header actions on tables receive the table's search/filter state.** It's
  an Iridium change (DOCS_ISSUES D16, decision recorded there). header_actions.md describes the current
  behaviour (no state); update it once D16 lands.
* Filter type pages use `.AboveTable()` in examples so the filter is visible. Keep that, or use the default popover?

### From the Forms pass
* Add gorm to the sandbox `go.mod`, so GORM snippets (`gormdriver.Get[T]()`, associations) compile too?
* RequiredIf / AcceptedIf / DeclinedIf / Confirmed / UUID have i18n keys but no rules. Add them to Iridium, or keep
  documenting the `*Fn` workaround?
* Should display-only custom fields need `ReadOnly()` (the docs say so now), or will bug 4 be fixed?
* The repeater page is hidden but linked from relationships.md and reactivity.md (now with a banner). Keep it?
* tabs.md: keep a Label section with a "not displayed yet" warning, or drop it until it renders?
* validation.md still has a "Driver: coming soon..." stub. Keep it?

### From Getting Started

1. **Module path.** Docs import `github.com/goiridium/iridium` (per commit `f5dfc58`), but Iridium's
   `go.mod` on `main` still declares `module github.com/iridiumgo/iridium`. Until that changes, every
   copied import fails. Either rename the module before release, or switch the docs back.
2. **Status notice.** The intro still says "pre-alpha … we will be releasing an experimental alpha
   version soon", but `v0.1.0-alpha.*` versions exist. Update it?
3. **Private repos.** `goiridium/iridium` and `goiridium/iridium-demo` are private, so `go get` and the
   demo-source link 404 for the public until release. The old manual linked `goiridium/iridium-example`,
   which doesn't exist; the guide now links `iridium-demo` instead.
4. **`core/page/example`.** The guide and the CLI rely on `example.GetDefaultDashboard()` so `/admin` isn't
   a 404. Is that package meant to be public API, or should `/admin` redirect to the first resource?
5. **Root files are published.** `README.md`, `LICENSE.md` and `THIRD_PARTY_LICENCES.md` all become pages (`/README` etc.) because the VitePress config has no `srcExclude`. Intended?
