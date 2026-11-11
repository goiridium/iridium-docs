# Docs audit: Iridium alpha.19 (+3c1c980cd) → alpha.25 (2026-11-11)

105 commits checked (`git log 3c1c980cd..main` in Iridium). Paths are relative to `v1/docs/`.
Tags: alpha.20 to a615fac3f, alpha.21 7c13bae0e, alpha.22 6ce48b6f3, alpha.23 e7cb5cc73 (Go 1.27.2),
alpha.24 659c5f463, alpha.25 0cbbb885a (module path move).

## Live examples
487 embedded demos across the docs. Every field, layout, display, column, filter and widget has a page with demos.
Pages with no demos: drivers/data/gorm.md, global_config.md, logger, security, testing, troubleshooting (expected),
and the thinnest pages are widgets/custom (1), widgets/stats (2), tables/live (1), forms/sse (1).

## Docs now wrong
- **Module path (alpha.25).** versions.md:21 `go get ...@v0.1.0-alpha.19` fails (alpha.19–24 declare the old path).
  iridium-icons is still `github.com/iridiumgo/iridium-icons`, but 8 places say `goiridium/iridium-icons`:
  tables/columns/icon.md:20, tables/columns/badge.md:25, forms/components/layouts/wizard.md:43, layouts/tabs.md:65,
  customization/icons.md:2,26, resources/index.md:86, customization/using_our_components.md:34.
  Sandbox: go.mod, ~185 imports/go:generate lines, scripts/sandbox.mjs:45 still use iridiumgo/iridium.
- **Go 1.27.2** required: getting-started/install.md:4 says 1.27.
- **Default AppIcon** is `config.IridiumMark`: global_config.md:98 and customization/icons.md:63 say `icons.Anvil`.
- **Chart colours fixed** (alpha.24): drop the workaround warning in widgets/charts.md:41-53.
- **Multiple upload is `[]string`** (breaking, alpha.24): forms/field_types.md:29, :72, :101; file_upload.md:65.
- **TablePage.CanAccess** gets `*ctxPanel.PanelPage` (breaking): pages/index.md:86.
- **Panel at site root panics**: panels/index.md:37.
- **Dev warning for unbound field names**: forms/index.md:60, :103; troubleshooting.md:148.
- **Duplicate sibling field names panic**: troubleshooting.md:153.
- **View forms refuse submit/live with 400** (breaking): forms/index.md:260, :295; testing.md:79.
- **Repeater duplicate copies only editable fields**: layouts/repeater.md:57.
- **Repeater/key-value max 0 = no rows, `repeater.NoMaxCount` = no limit**: layouts/repeater.md:71, fields/key_value.md:61.
- **Sign-out replaces anonymous ID**: security.md:89.
- **Upload FileRules/limits re-run on save**; StorageMaxDirSize re-checked: file_upload.md:173, :256, :270.
- **Uploads capped by MaxMultiPartFormSizeBytes** (413) regardless of middleware: security.md:38, file_upload.md:135.
- **Assets get `?v=<hash>` URLs**, immutable caching: customization/assets.md:85 (+:47, :161).
- **Select/tab filters drop values they don't offer** (breaking): tables/filters/index.md:133-136.
- **Badge variants: +Success, Warning, Info**; Default = Primary: tables/columns/badge.md:40-45, display/badge.md:12.
- **Scoped GORM driver skips associations** on Create/Upsert unless `WithAssociations()`: drivers/data/gorm.md:154,170;
  forms/relationships.md:82.
- **Sub-pages get their own auth tier** (breaking, PG39): pages/index.md:91.
- **Sign-in also clears saved table state**: tables/index.md:312.

## Missing docs worth adding
- SSE caps: `sse.MaxStreams`, `sse.MaxStreamsPerClient` (32), `sse.AnonymousStreamLifetime`; streams re-authorized every
  `sse.RecheckInterval` (forms/sse.md, notifications, user_auth.md).
- Per-user toast position: `user.NotificationPositionProvider`, `notification.SyncDefaultPosition` (notifications:82).
- Error pages link home: `middleware.ErrorPagesWithHome`, `ErrorPageData.HomeURL`, `page.ErrorHomeURL` (static_views.md).
- Upload `Deletable(false)` (file_upload.md:120-125).
- Halt: `X-Iridium-Halt` header and toast titles (forms/index.md:449-461, testing.md:68).
- What a stale form checkpoint re-checks vs. trusts (forms/index.md or security.md).
- `files.ErrAlreadyStored` for custom file drivers (drivers/files/local.md:73-93).
- Gate/policy panics are logged (gates.md:23, policies.md:33).
- Unsafe ClickURL schemes leave the row unclickable (tables/index.md:231).
- Install: GOPRIVATE for github.com/goiridium/iridium while private (install.md:13-15).

## Changelog
versions.md stops at alpha.19 + Unreleased (Unreleased shipped in alpha.20). Needs alpha.20–25 entries, the
"docs match" tip bumped, and an alpha.25 migration (rewrite imports except iridium-icons, go get @latest,
go generate, templ generate, go mod tidy). Breaking: Broker.Send removed, view forms, filters, sub-page tiers,
max 0, []string uploads, TablePage.CanAccess, root panel, duplicate names, module path.
Also: remote-search select now POSTs to `<form>/form/search?field=` (custom select views), row-action route
replacement, stored files `no-store`, chart text escaped, upload filename sanitising, GORM scope parenthesising.
