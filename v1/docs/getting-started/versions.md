# Versions & Upgrading

## Where Iridium is
Iridium is in **alpha**. Releases are tagged `v0.4.1-alpha.N` (earlier ones `v0.4.0-alpha.N`, `v0.3.0-alpha.N`, `v0.2.0-alpha.N`, `v0.1.0-alpha.N` and `v0.1.1-alpha.1`), and each one is a snapshot of the code at the time.

What that means for you:
* APIs can change between alphas. We rename and remove things when we find a better shape for them, and we'll call it out below when we do.
* There's no compatibility promise until v1. After that, we'll follow semantic versioning.
* Pin a version in your `go.mod` (`go get` does this for you) and upgrade on purpose, not by accident.

::: tip These docs match v0.4.1-alpha.1
Everything here is written and checked against **v0.4.1-alpha.1**, whose changes are [below](#v0-4-1-alpha-1). If you're on an earlier alpha, read the entries since yours before upgrading. The live examples aren't screenshots: they're a real Iridium app built
against that exact version, compiled to WebAssembly and running in your browser.
:::

## Upgrading
1. Pull in the new version:
   ```sh
   go get github.com/goiridium/iridium@v0.4.1-alpha.1
   ```
2. Regenerate your [type aliases](./code_gen.md). The generated `*_iridium.go` files have to match the Iridium version you build with:
   ```sh
   go generate ./...
   ```
3. Build and vet. Renamed or removed methods show up here as compile errors:
   ```sh
   go build ./... && go vet ./...
   ```
4. Re-run your tests.
5. If you [override views](../advanced/overriding/component_views.md) or write your own components, regenerate your templ files (`templ generate`)
   with the templ version Iridium's `go.mod` asks for, and check your overrides against the views they replace.
6. If you keep Iridium's [agent guide](./first_steps/agents.md) in your repository, refresh it with `go tool iridium make:agents`.
   This replaces the `AGENTS.md` it wrote, and leaves your `CLAUDE.md` as it is.
7. Read the [changelog](#changelog) for every version you're skipping over, especially anything marked <Badge type="danger" text="Breaking" />.
   Some changes are behaviour only and won't show up as compile errors.

## Changelog
Newest first. Each release lists what you'd notice as a user of Iridium; the many smaller fixes in between are summed up in a line.

<Badge type="danger" text="Breaking" /> means you may need to change your code or config when upgrading.

### v0.4.1-alpha.3 {#v0-4-1-alpha-3}
_December 31, 2026_

Live tables and forms stay true to your data, and a few small things sit still. Only a page shell of your own has something to change, at the end.

* **An infinite table's rows always join up.** When rows were added or removed above the reader, the next ones to load skipped or repeated some, until the next live update. Now the
  table notices, and loads its rows again. See [infinite scrolling](../tables/index.md#infinite-scrolling).
* **A live refresh that fails is tried again,** after a second and then after longer waits. The old rows stayed until the next update.
* **An update sent while a page is still opening,** or while your user goes back to it, reaches its [tables](../tables/live.md) and [forms](../forms/sse.md). It was lost.
* **A live infinite table that isn't on screen,** in a tab that isn't open say, asked for its rows over and over after an update. It waits until it's shown.
* **The bell counts** what arrived while the browser tab was hidden or the page was opening.
* **The page size select** sits in the centre of a table's footer at every width.
* **The buttons at the bottom of the modern sidebar** keep still while it opens.
* **Back, pressed while a page is still loading,** shows the page it goes back to. The page left stayed on screen, under the other's address.
* **A date with its time** shows whole in a box up to 16rem wide, where the end of "12:58 PM" could be cut off.
* If you render the element with `data-sse-route` yourself, give it `data-sse-since={ sse.PageRequested(ctx) }` too, so it hears of updates sent while the page opens.

### v0.4.1-alpha.2 {#v0-4-1-alpha-2}
_December 31, 2026_

* On an iPhone, the flat strip above Safari's floating toolbar goes away again once a modal or a toast at the bottom has closed.

### v0.4.1-alpha.1 {#v0-4-1-alpha-1}
_December 30, 2026_

[What to change](#v0-4-1-alpha-1-what-to-change) comes first. Most apps meet the few at its top; the others are sorted by where you'd meet them, so skip the parts you don't use. Iridium's [MIGRATING.md](https://github.com/goiridium/iridium/blob/main/MIGRATING.md) has the same changes as a checklist, in more detail. [New and fixed](#v0-4-1-alpha-1-new-and-fixed) lists the rest.

### What to change {#v0-4-1-alpha-1-what-to-change}

**In most apps**

* <Badge type="danger" text="Breaking" /> **Labels in words.** A field, column, filter or layout [without a label](../forms/components/fields/index.md#label) shows its name in words: `FirstName` is "First name" and `CategoryID` "Category ID". To keep the old one, set it: `Label("FirstName")`.
* <Badge type="danger" text="Breaking" /> **A page loads its widgets at the same time,** [up to eight at once](../widgets/index.md#loading-together), so the callbacks of two widgets can run at the same moment. Guard what they share (a map in a variable, a transaction in the request's context) with a lock, or call `WidgetsOneAtATime()` on the page.
* <Badge type="danger" text="Breaking" /> **A create form has no record,** even when its route names one (a row action, a page at `/{id}/...`): with [`Operation("create")`](../forms/index.md#operation), it starts empty, and saving creates. It used to load, and save over, the record with the route's ID, even another model's. `ctx.GetRecordID()` is empty in such a form: read the route's value with `ctx.Param("id")`. A "duplicate" form returns the copy from [`FillModel`](../forms/index.md#fillmodel), without its ID.
* <Badge type="danger" text="Breaking" /> **A default no longer replaces a value your record stores empty.** To fill a column you added to existing records, backfill it: a field's [`DefaultValue`](../forms/components/fields/index.md#defaultvalue) is for new ones. A required field that's stored empty now asks for a value on save.
* <Badge type="danger" text="Breaking" /> **A new record is stored as its form shows it,** whatever [default its column has](../drivers/data/gorm.md#column-defaults). With `gorm:"default:true"`, a switch left off was saved as on, and a `0` typed over `gorm:"default:5"` as 5. Where a new record should start with its column's default, give the field the same [`DefaultValue`](../forms/components/fields/index.md#defaultvalue). A switch or [slider](../forms/components/fields/range.md) nobody touched is stored as it shows too: a `*bool` as `false`, where it was `NULL`, and a slider from `Min(10)` as 10, where it was 0.
* <Badge type="danger" text="Breaking" /> **Text inputs drop the spaces around what's typed,** and their rules see the text without them. Call [`KeepSpaces()`](../forms/components/fields/text.md#spaces) on a field whose spaces matter, such as a separator or a prefix. Text areas and passwords keep theirs.
* <Badge type="danger" text="Breaking" /> **Time pickers show the clock they're set to:** 2:30 PM, where the box of a field or a filter showed 14:30. [`Time24Hr()`](../forms/components/fields/time.md#time24hr) gives the box and the clock 24 hours. What's posted and stored is the same.

**Code that no longer compiles**

* <Badge type="danger" text="Breaking" /> **`Autocomplete` takes the browser's tokens, not a bool:** `Autocomplete("username")` tells a password manager what the box is for. `Autocomplete(false)` becomes `Autocomplete("off")`, `Autocomplete(true)` becomes `Autocomplete()`, and an `AutocompleteFn` returns a string. This goes for [text inputs](../forms/components/fields/text.md#autocomplete) and [text filters](../tables/filters/text.md#autocomplete).
* <Badge type="danger" text="Breaking" /> **`rules.In` and `rules.NotIn` take labels after their values,** to name in [their message](../forms/validation.md#in). Calls stay as they are. Code that keeps one of the two functions in a variable, or passes it on, needs its new type.
* <Badge type="danger" text="Breaking" /> **A view's name [knows what the view renders](../advanced/overriding/component_views.md#the-type-has-to-match):** a `bootstrap.OverrideView`, `RegisterNamedView` or `ViewFor` for another type doesn't compile, and the error names the type to use. It compiled, and the override never ran. A name kept in a `string` variable needs its type (`views.Name[*fields.InputConcrete](name)`), and one passed to a function that takes a string needs `string(views.FormInput)`.

**An app that no longer starts**

* <Badge type="danger" text="Breaking" /> **A form for another model says what it does.** When an action on a record opens a [form for another model](../tables/actions/row_actions.md#a-form-for-another-model), set `Operation("create")` on it to add a new record, or `Operation("edit")` when both structs are the same record. Without one, your app doesn't start.
* <Badge type="danger" text="Breaking" /> **A [`MaxLength`](../forms/components/fields/text_area.md#max-length) over 64 KB** is more than a form takes of one value, so your app doesn't start. Lower it, or raise `FormStateLimits.MaxStringBytes`.

**Tests and selectors**

* <Badge type="danger" text="Breaking" /> **The ids of a table's controls [hold the table's own id](../tables/index.md#element-ids):** the search box of `ID("employees")` is `employees-search`, where it was `Search`. The filters and the page size select follow.
* <Badge type="danger" text="Breaking" /> **The ids of the fields in a modal or a form widget [start with the action's or the widget's name](../forms/components/fields/index.md#element-ids):** `edit-FirstName` in the modal of an `edit` action. A field's `name` is the same, and so are the ids in a page's own form. To find the `<form>` of a modal or widget, give its definition an `ID`.
* <Badge type="danger" text="Breaking" /> **The items of a menu have the role `menuitem`,** in the user menu and a row's, where it was `button`: `getByRole('menuitem', { name: 'Delete' })`. See [testing in a browser](../testing.md#in-a-browser).
* <Badge type="danger" text="Breaking" /> **Some text reads differently:** labels, as above, and what's under "The text your users read" below (confirmations, counts, dates, booleans, a few messages). A test that looks for the old text needs the new.
* <Badge type="danger" text="Breaking" /> **Each control of the top bar is in a box of its own,** `.ir-nav-header-item`. A stylesheet or script that finds one with `.ir-nav-header-right > button` looks inside the box, and a test on a phone-sized window opens the bar's [More menu](../panels/index.md#header-actions) first.
* <Badge type="danger" text="Breaking" /> **Each widget of a page is in an element of its own,** `<div class="contents" data-widget="...">`, which [`ctx.RefreshWidget`](../widgets/index.md#refreshing-a-widget) renders again. A stylesheet or script that finds a widget as the child of its cell goes through it: `.ir-panel-page-widgets-grid > * > [data-widget] > .ir-card`.

**Forms and fields**

* <Badge type="danger" text="Breaking" /> **A field on the record's key is [read-only on an edit form](../forms/index.md#operation).** A change to it was dropped without a word, or saved over the record that has the new key. If your app renames keys, write an [action](../actions/index.md) for it.
* <Badge type="danger" text="Breaking" /> **A date typed wrongly stays in its box,** [with a message](../forms/components/fields/time.md#allow-input), and the form isn't saved until it's corrected. It was read as another date, or the box and the field were emptied. Until then, a callback that reads the field with `GetRaw` gets an empty value.
* <Badge type="danger" text="Breaking" /> **A select says when its option is gone:** ["No longer available"](../forms/components/fields/select.md#when-an-option-is-gone), where it showed the stored key. Saving asks for another option.
* <Badge type="danger" text="Breaking" /> **A select with [`SearchResultsUsing`](../forms/components/fields/select.md#search-results-using) shows its search box** without `Searchable()`. It had none, and no way to search. `Searchable(false)` leaves it out.
* <Badge type="danger" text="Breaking" /> **A form isn't saved while an upload field lists a file that didn't upload,** or one it refused. The [field says so](../forms/components/fields/file_upload.md#getting-started), where the form was saved without the file. A browser test that saves past such a file removes it first.
* <Badge type="danger" text="Breaking" /> **An upload field with [`MaxSizeBytes(0)`](../forms/components/fields/file_upload.md#max-size-bytes) has no limit of its own.** The server refused every file. If your `MaxSizeBytesFn` returns 0 to take no files, hide the field instead.
* <Badge type="danger" text="Breaking" /> **An upload field takes files up to 1 MB short of [what a request may carry](./global_config.md#max-multipart-form-size),** 31 MB by default, whatever its own limit. A field with a limit of 100 MB promised that, and the server refused a file of 33 MB. To take files of 100 MB, set `MaxMultiPartFormSizeBytes` to `101 << 20`.
* <Badge type="danger" text="Breaking" /> **A wizard has the form's Submit [only when it's alone](../forms/components/layouts/wizard.md#submitting) and directly in the form's schema.** With one in a tab, a card or a repeater, or with two, the form keeps its own Submit below the fields, where any wizard hid it. Its words are the form's `SubmitLabel`, and a browser test clicks that one.
* <Badge type="danger" text="Breaking" /> **A fieldset with [`HideBorder()`](../forms/components/layouts/fieldset.md#hide-border)** has no padding and no legend, so its fields line up with the ones around it. It showed its name as a legend. To keep one, set it: `Label("Address")`.

**Tables**

* <Badge type="danger" text="Breaking" /> **A column shows every item of a [list](../tables/columns/index.md#lists),** such as a `[]string`, where it showed the first: a text column joins them with commas, and a badge column shows a badge for each. `Limit` or `MaxTextWidth` keeps a long list short.
* <Badge type="danger" text="Breaking" /> **A click-to-copy cell [copies the text it shows](../tables/columns/index.md#click-to-copy),** such as "$1,250.00". A date or an amount copied its stored value, which for a date could be the day before. To go on copying that, name it in the cell's `data-copy-value`.
* <Badge type="danger" text="Breaking" /> **A table shows only the [page sizes](../tables/index.md#pagination) it offers.** A link or a saved state could ask for any up to 500; another size gets the default now. Add a size your links use to `PerPage`.
* <Badge type="danger" text="Breaking" /> **An [infinite table](../tables/index.md#infinite-scrolling)'s scrollbar stands for every row,** not only the rows loaded so far, and the rows load where you stop. The back-to-top button is gone: Home goes to the top. `InfiniteRowAttributes` go on the two elements that stand in for the rows not loaded. No row carries `data-infinite-trigger` any more: a test that waited for it waits for a row of the next page (`tr[data-infinite-page="2"]`).
* <Badge type="danger" text="Breaking" /> **The number of selected rows, and the button that clears the selection, have a bar of their own** above the rows, beside the new [Select all](../tables/actions/bulk_actions.md#selecting-every-row). They were in the bulk actions' bar, and "Clear" is now "Remove selections".

**Pages, shortcuts and the top bar**

* <Badge type="danger" text="Breaking" /> **Plain HTML in a [custom page](../pages/custom.md#creating-a-custom-page) has a look:** headings in sizes, lists with bullets, underlined links, code. It looked like any other text. An element with a `class` or `style`, and what's inside it, is as it was; give one to what should stay plain.
* <Badge type="danger" text="Breaking" /> **The top bar keeps one line on a phone.** Header actions and other controls that don't fit go into a [More menu](../panels/index.md#header-actions) at its end, where they wrapped onto more lines. `Priority()` keeps an action in the bar longest.
* <Badge type="danger" text="Breaking" /> **One key press runs one button.** It clicked every button with that [shortcut](../actions/index.md#shortcut). Now it's the one where the focus is, else the first on the page. To run several things with one key, give one action the shortcut and have it do the work of all.
* <Badge type="danger" text="Breaking" /> **A menu item's shortcut works with its menu shut:** a [row menu's](../tables/actions/grouped_row_actions.md#menu-actions) on the row that has focus, and the [user menu's](../panels/menu.md#menu-actions) anywhere. If a key shouldn't answer outside its menu, such as a plain letter on an item that deletes, take the `Shortcut` off or add `RequiresConfirmation()`.

**The text your users read**

* <Badge type="danger" text="Breaking" /> **Confirmations name their action.** They ask "Delete?" over a "Delete" button, where they said "Please confirm" and "Continue", and a bulk action's says how many rows it's for. [`ConfirmationButtonLabel`](../actions/index.md#requires-confirmation) sets other words.
* <Badge type="danger" text="Breaking" /> **Counts are a label and a number, in the reader's language:** a table's total is "Records: 1,234" in English and "Datensätze: 1.234" in [German](../customization/translations.md#per-reader-language), where it said "Total: 1234 records". If your catalogue sets `ui.table.total_records` or `ui.notifications.count_many`, word it for any number, one included: `ui.table.total_records_one` and `ui.notifications.count_one` are gone.
* <Badge type="danger" text="Breaking" /> **Dates in the reader's language:** `Date()` and `DateTime()`, on a [text column](../tables/columns/text.md#formatting-values) or a [display field](../forms/components/display/text.md#dates), write "10 févr. 2024" for a French reader, where it was "10 Feb 2024" in every language. To keep the English form, pass it as the layout: `Date(columns.DateLayout)`, `DateTime(columns.DateTimeLayout)`.
* <Badge type="danger" text="Breaking" /> **Booleans in the reader's language.** `true` shows as "vrai" to a French reader. For other words, such as "Yes" and "No", change [`ui.display.true` and `ui.display.false`](../forms/components/display/index.md#true-and-false) in your catalogue. The check and cross of a display icon are read out with the same words.
* <Badge type="danger" text="Breaking" /> **Messages name options by their labels, and speak of one value:** "Must be one of: Founders, Research", where a select said "All values must be one of: 1, 2". If your catalogue has words of its own for [`validation.in`](../forms/validation.md#in) or `validation.not_in`, add the new `validation.in_one`, `validation.in_all`, `validation.not_in_one` and `validation.not_in_all`.
* <Badge type="danger" text="Breaking" /> **A length is told as a label and a number:** "Minimum number of characters: 8", where it was "Minimum length is 8 characters". That was wrong for 1, and in Arabic for most numbers.
* <Badge type="danger" text="Breaking" /> **A file refused for its content is told which [types the field takes](../forms/components/fields/file_upload.md#allowed-mime-types):** "The file's content isn't of the expected type: .jpg, .png", where it was told the type the server found. If your catalogue or a field words `validation.file_mime_not_allowed`, its `%s` is now what the field takes: "%s files can't be uploaded" becomes "Only %s files can be uploaded".
* <Badge type="danger" text="Breaking" /> **A whole number field says "Must be an integer", once,** of a value that isn't one, where it showed up to four messages. If a field [words](../forms/validation.md#custom-messages) `validation.numeric`, `validation.step_from` or `validation.decimal` itself for such a value, word `validation.integer` instead.

**Signing in and sessions**

* <Badge type="danger" text="Breaking" /> **A page that polls no longer [keeps its user signed in](../authentication/logins/user_auth.md#keeping-active-users-signed-in):** someone who has left is signed out within `SessionMaxAge`. A page left open on a polled table stayed signed in for a day. For a screen nobody touches, such as a wall display, raise [`SessionMaxAge`](./global_config.md#session-lifetime) and the guard's `MaxLifetime`. A `guard.Refresher` of your own isn't called for what a page asks by itself.
* <Badge type="danger" text="Breaking" /> **A script's request gets a [401](../authentication/logins/user_auth.md#securing-your-panel) once the session has ended,** with "Your session ended. Log in again to carry on." It was redirected, and got the login page with a 200. A script of yours that looks at `response.redirected` looks for the 401 instead.

**Drivers**

* <Badge type="danger" text="Breaking" /> **Only a record that doesn't exist answers with a 404.** A lookup that failed, such as a query your database refused, is a 500 and reaches your error reporter. It read as a missing record. If you [wrote a driver](../drivers/data/custom.md), return an error wrapping `driver.ErrNotFound` (or `nil, nil`) for a record it doesn't have.
* <Badge type="danger" text="Breaking" /> **A new record doesn't take another one's rows.** A product created with the code of another product's variant took that variant, and the price typed for it was dropped. The [GORM driver](../drivers/data/gorm.md#saving) refuses it, as it does on an edit.
* <Badge type="danger" text="Breaking" /> **The [GORM driver](../drivers/data/gorm.md#saving) refuses to create a record whose text key is empty,** or a related row with one, and says how to fill it in. It stored the first under the key `""`, and every one after it failed, or took the row from the first record. A key that a trigger in your database fills in needs `gorm:"default:(-)"`.
* <Badge type="danger" text="Breaking" /> **Your models' [GORM hooks](../drivers/data/gorm.md#hooks) get the record on an edit and a delete.** They got an empty one: a slug that `BeforeSave` makes stayed the old title's, and a `BeforeDelete` that protects a record let it go. Read the update and delete hooks of the models your panels edit, because what they do now happens there too. `tx.Statement.Changed` now always says no, as with `db.Save`.
* <Badge type="danger" text="Breaking" /> **The [slice driver](../drivers/data/slice.md#ids) refuses a new record without an ID when it can't number it,** such as one with a `uuid.UUID`. It stored the first under the UUID of zeros, and refused the next as a duplicate. Set the ID before you create the record.

**Callbacks and middleware**

* <Badge type="danger" text="Breaking" /> **A widget that fails no longer fails its page.** [Its place says so](../widgets/index.md#when-a-widget-fails), your error reporter gets the error, and the page answers 200. If a page should answer 403, 404 or 500 instead, check for that in its `Authorize`.
* <Badge type="danger" text="Breaking" /> **`ErrorPages` answers a panic** with the panel's error page, and sends it to your [`ErrorReporter`](./global_config.md#error-reporter). A middleware of your own that recovers panics to report them no longer sees these: set `ErrorReporter` instead, or [list it after `ErrorPages`](../panels/index.md#middleware).
* <Badge type="danger" text="Breaking" /> **A `StateFn` on a column that holds a [list](../tables/columns/index.md#lists) gets every item, as one text,** where it got the first alone. To go on with the first, read `ctx.Values[0]` once `len(ctx.Values) > 0`. A `StateFnAs` on such a column names a slice (`[]time.Time`).
* <Badge type="danger" text="Breaking" /> **A table's routes name the row `{iridiumRow}`,** and the column of an inline edit `{iridiumColumn}`, so that a page at `{id}` [can show a table](../widgets/table.md#on-a-record-s-page). `ctx.Param("id")` and `r.PathValue("id")` still read the row. Code that compares route patterns (`r.Pattern`, `ObserveRoutes`), or a test that sets a row's path value by hand, needs the new names.
* <Badge type="danger" text="Breaking" /> **A field's hooks are nil until you set them:** `AfterStateUpdatedFn`, `MutateStateBeforeFillFn` and `MutateStateBeforeValidateFn`. Code of yours that calls a field's hook itself checks for nil first.

**Scripts**

* <Badge type="danger" text="Breaking" /> **Alpine starts on `DOMContentLoaded`,** once your scripts have run, so a module can add [components](../customization/assets.md#alpine-components) too. A module or deferred script that measures or draws in the page waits for `DOMContentLoaded` as well.
* <Badge type="danger" text="Breaking" /> **Alpine's Persist and Resize plugins are no longer in the bundle.** If your views use `$persist` or `x-resize`, [register the plugin yourself](../customization/assets.md#alpine-components).
* <Badge type="danger" text="Breaking" /> **The sidebar and the notification bell listen on the document,** and so does a form that a live update refreshes, where they listened on the body. `ctx.Trigger`, an `HX-Trigger` header and `htmx.trigger` work as before. A script that dispatches `iridium-nav-refresh`, `persisted-notifications-changed` or `sync-<id>` on the body itself adds `bubbles: true`.
* <Badge type="danger" text="Breaking" /> **Each strip of tab buttons (`blocks.NewTabButtonsConcrete`) keeps its own `currentTab`.** Two strips on a page changed together. If markup of yours around a strip reads its tab, give the strip an `x-effect` that copies it: `tab = currentTab`.
* <Badge type="danger" text="Breaking" /> **An external script's URL tells one version of your app from the next.** A page that's open while you deploy [moves to the new version](../deployment/index.md#shipping-a-new-version) with its next link. If an `asset.JSURL` or `asset.CSSURL` changes at every start (`app.js?v=<start time>`), every start counts as a new version: put the file's own version in it.
* <Badge type="danger" text="Breaking" /> **The table states saved in the browser are named for your app:** `iridium:<cookie prefix>table-state:<table ID>`. Two apps on one origin, each with a [cookie prefix](./global_config.md#cookie-prefix) of its own, no longer read or clear each other's. The states saved before are dropped once. A script of yours that clears them, on a [signed-out page](../authentication/logins/user_auth.md#signing-out) for example, needs the new names.
* <Badge type="danger" text="Breaking" /> **A [`notify` event](../notifications/index.md#client-side) shows no HTML.** Its `html` is ignored, also when an `HX-Trigger` header sends the event. Send a toast with markup of its own from Go, or give the event a `message` and a `description`.
* <Badge type="danger" text="Breaking" /> **In [CSP mode](../security.md#csp-mode), htmx runs only the script your server wrote.** A `js:` value, an `hx-on` handler or a trigger filter that Alpine binds, such as `:hx-vals="'js:...'"`, is ignored: write it in the attribute itself. Bound URLs and JSON work as before. Each htmx element needs its own nonce, as `hx-nonce:inherited` is ignored, and an expression can't read `$event.detail.ctx`: a method of an `Alpine.data()` component can.

**Views you override** ([what each has to keep](../advanced/overriding/component_views.md#table-column-views))

* <Badge type="danger" text="Breaking" /> **Selects:** `FormSelectNative` and `SelectNativeBlock` render an option for a stored value that's [no longer offered](../forms/components/fields/select.md#when-an-option-is-gone). Without it, saving clears the field. In `FormSelect` and `SelectBlock`, Alpine's `fieldDisabled` says whether the field is disabled, where `disabled` did.
* <Badge type="danger" text="Breaking" /> **Text inputs** call `GetAutocomplete()`, where they called `IsAutocomplete()`.
* <Badge type="danger" text="Breaking" /> **Menus:** `MenuAction` gives its item `role="menuitem"`, and a button `type="button"`, so a menu inside a form doesn't send it. An item of yours that sends a form through a `form` attribute needs `"type": "submit"` beside it.
* <Badge type="danger" text="Breaking" /> **Wizards** show a Submit only where `blocks.FormSubmitOf(ctx).Shown` says so, and `data-form-hide-footer-when-wizard` hides nothing any more. A layout of your own that shows the form's Submit gives its resolved type the method `ShowsFormSubmit()`.
* <Badge type="danger" text="Breaking" /> **Badge columns** draw the badges in `BadgesArr` when the cell has any: one for each item of a [list](../tables/columns/index.md#lists).
* <Badge type="danger" text="Breaking" /> **Tables:** a view that renders `BulkActionSection` renders `SelectionBar` too, right above the rows. Styles for `.ir-table-selection-summary`, which is gone, go on `.ir-table-selection-bar`.
* <Badge type="danger" text="Breaking" /> **Table rows:** `TableRow` no longer gets `IsInfiniteTrigger`, `InfiniteTriggerURL`, `InfiniteTriggerNextPage` or `InfiniteRowAttributes`. Iridium's own view renders `data-infinite-page` and `aria-rowindex` instead, from `InfinitePage` and `RowNumber`.
* <Badge type="danger" text="Breaking" /> **Table footers:** `LeftText` is written for the reader's language ("1,234"), and the number is `Paginator.TotalRecords`. `NewTableFooterConcrete` takes the request's context first.
* <Badge type="danger" text="Breaking" /> **Toasts:** the HTML of your `Notification` view is shown as it is, so [escape what your users typed](../notifications/index.md#customizing-the-toast) in it. templ does in `{ }`, but not in `templ.Raw`. In CSP mode, its htmx elements need `csp.HTMXNonceAttrs(ctx)`. The `x-safe-html` directive is gone: a copy of Iridium's `NotificationCentre` writes `x-toast-html="toast.html"` instead.
* <Badge type="danger" text="Breaking" /> **Pages:** the widgets `PanelPage` gets are wrapped. Render them as they are, rather than asserting their types.

### New and fixed {#v0-4-1-alpha-1-new-and-fixed}

**New**

* [`ctx.RefreshWidget("books")`](../widgets/index.md#refreshing-a-widget) renders one widget of the page again and leaves the rest as it is. `ctx.Reload()`, the only way until now, starts every form on the page afresh: a date, a choice or a repeater row that isn't saved yet is gone.
* While rows are selected, ["Select all 35"](../tables/actions/bulk_actions.md#selecting-every-row) above a table selects every row that matches its search and filters, whichever page it's on.
* [`Unique()`](../forms/validation.md#unique) on a field refuses a value that another record has, with a message beside the field.
* [`Options`](../forms/components/display/index.md#options) on a text or badge column, or a display field, shows the label of the key it holds, as your select does.
* A date field that isn't required has a × that [clears it](../forms/components/fields/time.md#clearing-a-date).
* Forms and tables show and save [more types](../forms/field_types.md#your-model-s-types): `database/sql`'s null types, types that write themselves as text (a UUID, a decimal), and JSON documents, `datatypes.JSONMap` included.
* Models that [point back at each other](../forms/relationships.md#relationships-that-point-back) work, such as a category with its parent and its children. An app with one didn't start. If you tagged one side `form:"-"` for that, take the tag off to show both.
* A page at `{id}` [can show a table](../widgets/table.md#on-a-record-s-page) without a `RecordParam`, such as an order's page listing its lines. An app with one didn't start.
* A row that an update adds to a [live table](../tables/live.md#triggering-an-update-request) is tinted for a moment, so your users can see why the rows below it moved.
* [`AcceptLabels`](../forms/components/fields/file_upload.md#accept) names the types an upload field takes, for a user who picked a file of another.
* A [regional language](../customization/translations.md#regional-languages) only needs the words that differ from its language's.
* `Space` and `Plus` can be part of a [shortcut](../actions/index.md#shortcut), and so can a key's short name (`Esc`, `Up`, `Del`). Its hint shows keys the way a keyboard labels them (`Ctrl+↑`).

**The scaffold and the example pages**

* [`make:resource`](./first_steps/cli.md) writes one sidebar entry per resource, with an icon, buttons to add, view and edit a record, a toast for each save, and titles in words. With `--driver gorm`, it keeps the records in your database.
* [`make:agents`](./first_steps/agents.md) replaces the `AGENTS.md` it wrote, without `--force`, and leaves your `CLAUDE.md` as it is. If it left an `iridium_agents.md` or `iridium_claude.md` beside a guide it had written itself, delete them.
* `make:agents --force` keeps the guide when your `CLAUDE.md` is a link to `AGENTS.md`. It wrote one over the other.
* The [example login page](../authentication/logins/user_auth.md#a-login-page) lets a password manager fill it in and follows the user's language. A refused sign-in keeps the email and clears the password. A login page you copied from it does the same once you [change it the same way](../authentication/logins/login_page.md#signing-in).
* The example login page's title is "Log in | Your app", where it was your app's name alone. It says "Wrong email or password." after a refused sign-in, "Your session ended. Log in to carry on." to someone whose session ran out, and that it needs JavaScript to a browser without it. A login page of your own [can do the same](../authentication/logins/login_page.md#the-view).

**Signing in and sessions**

* Someone who [logs in again](../authentication/logins/user_auth.md#when-a-session-ends), after signing out or once their session has ended, can save the forms they left open in other tabs. The first save was refused, and the second said "This form can no longer be continued."
* A page with something typed on it that isn't saved [stays open](../authentication/logins/user_auth.md#when-a-session-ends) when its user has to log in again. It says "You are no longer logged in", with a link that opens the login page in a new tab, and saves once they're back. A save, a live field or a polled table took the page to the login page, and what was typed was lost.
* A form left open in a tab whose user signed out in another says nothing until they do something on it. It said "This page is out of date. Reload it to continue."
* Signing out ends the [event streams](../forms/sse.md) of the browser's other tabs. They went on showing the user's notifications, even once someone else had signed in there.
* Signing out clears the tables' saved searches, filters and sorts from the browser, also when the menu has closed before the answer is back. They stayed until the next page of the panel.

**Speed**

* A callback of a field that a request doesn't change usually runs once. The `OptionsFn` of such a select ran twice for an edit page, five times for a live update and six for a save.
* A search in a select that [searches your server](../forms/components/fields/select.md#search-results-using) runs your `SearchResultsUsing` once. It ran three times: twice for the first options, then for the search.
* A [live](../tables/live.md) table's refresh no longer runs its [`LoadTableStateUsing`](../tables/index.md#load-table-state-using-save-table-state-using) and `SaveTableStateUsing`. Each open table read your store on every refresh.
* An upload is done as soon as your server has the file. Each one was shown as under way for a second or so longer, and a save waited for it.

**Saving**

* A row action's edit form shows the zeros its record stores (`0`, `false`) instead of each field's default.
* A time that nobody touched is saved as it was, to the fraction of a second, also in the hour that repeats when the clocks go back.
* On a record page with its own `RecordParam`, the form of a header action loads the page's record. It opened empty and saved a new one.
* A create form that stays on its page after saving comes back as a [fresh create form](../forms/index.md#after-a-submit), with its [wizard](../forms/components/layouts/wizard.md#submitting) on the first step. It kept what had been typed, so a second submit created the record again.
* Your [`Action`](../forms/index.md#action) can read an [orphaned](../forms/index.md#orphaned-names) field, such as a select of related IDs, after `ctx.Save()`. `Save` used to reset it at once, so an `Action` that saved first and then stored the picks found none. It's still reset when the `Action` returns.
* A form that's submitted before Iridium's scripts have loaded is posted. The browser put its values in the address, a password included.
* When your user cancels a form's confirmation, puts a field back as it was and saves, the field stays as it was. The form saved the value it had asked about.
* A [number](../forms/components/fields/text.md#numbers) pasted as `−5`, `–5` or `(5)` is -5. The browser dropped the sign, and 5 was saved.
* A whole number field takes `1e3` and `12.0`, as browsers do, and saves 1000 and 12. It refused both.
* When two packages each have a model of the same name, a number field takes decimals if its own model's field does. The form opened first decided for both, so a field could refuse 2.5, or take it and fail to store it.
* Once a record is saved and its form closes or its page reloads, a callback that fails no longer makes the save look failed.
* A save whose record was deleted in the meantime answers 404, not 500.
* A record with a [stored text over 64 KB](../forms/components/fields/text_area.md#max-length) opens in a form, and a save leaves that text as it is until someone changes it. Its page showed an error, "Something went wrong", even where the form only displayed the text.
* A stored text with broken characters in it, as imported data can hold (bytes that aren't UTF-8), is kept until someone changes that text. A save of any other field wrote `�` over them, or was refused when the text was in a read-only field or was a select's option. A record with a NUL character in a text opens too; its form answered with an error.
* A JSON document in a [repeater's](../forms/components/layouts/repeater.md) row, such as a `datatypes.JSONMap`, is saved as it was when nobody changed it. Every save of the form read it back, which rounds a number of more than 15 digits.
* A form that stays after a submit shows what your `Action` set with `ctx.SetStateValue`, also when the `Action` read `ctx.FormModel()` after it. It showed the values from before. The same goes for `AfterAction` and `AfterFill`.
* A [key-value field](../forms/components/fields/key_value.md#keys-values) refuses two keys that look the same, such as *Café* typed in two ways, or one with a zero-width space in it. It saved both.
* The [slice driver](../drivers/data/slice.md#ids) numbers new records past the IDs of the records saved with them. One `Create` with a new record, and after it one that carried the next ID, stored both under that ID.
* When two people save the same record at the same moment, both get the form's [change warning](../forms/sse.md#record-change-warnings). Neither did.

**Errors**

* The errors of a refused save stay until they're fixed. The next live update of another field, or coming back to the tab, cleared them.
* A refused save opens the tab or wizard step with the first error, and shows the errors again each time.
* Your log names the route that failed: `form action failed: ... (POST /teams/create/form/action)`.
* A field or column whose [resolver](../advanced/overriding/resolvers.md) fails, an override's say, fails the request with that error instead of a panic.
* Your [error reporter](./global_config.md#error-reporter) is also told of an upload that couldn't be stored, a select's options or a table's saved state that couldn't be loaded, a notification's action that couldn't be built, and a gate or policy check that panicked. They were only logged.
* A change from a page that was opened before anyone signed in, or before someone else did, is refused with "[This page is out of date. Reload it to continue.](../troubleshooting.md#this-page-is-out-of-date-reload-it-to-continue)", where it said "Invalid CSRF token".
* A text [longer than a form holds](../forms/components/fields/text_area.md#max-length) (64 KB) is refused on its field, with its size, and the rest of the form is kept. It had every live update and save of the form refused, and your user told to reload.
* A form whose texts are too much together (768 KB) is refused before anything is stored, and says to shorten or remove some. The record was stored, and then the save refused, so another try made a second record. The message said to reload the page, which lost what your user had written.
* A number field with only a minimum says "Must be at least 1". It said "Must be between 1 and" a number of 309 digits.
* A route Iridium can't register [says what to change](../troubleshooting.md#the-route-names-id-twice).

**Live fields, repeaters and selects**

* A live change that makes a field read-only, disabled or hidden no longer ends with "This form can no longer be continued" when that field had just been edited, held a typed password or a new upload, or was changed and changed back. An edit made while the change was on its way is dropped, and the field shows the server's value.
* A hook that rewrites the field your user is typing in leaves the cursor where it was.
* A [repeater's](../forms/components/layouts/repeater.md) `DeletableFn`, `ReorderableFn`, `DuplicableFn`, `CollapsibleFn` and `DisabledFn`, and those of a key-value field, can read the fields beside it. Rows keep their own state when another row is removed, duplicated or dragged, and a native select works in a row.
* Cards your user adds or removes while the page waits for the server are kept as far as the repeater's [limits](../forms/components/layouts/repeater.md#min-max-count) allow, and a message explains the rest. One click too many undid them all, and skipped the hooks of the fields edited meanwhile. A card moved right after another was added, copied or removed takes its new place too.
* A copy of a [repeater](../forms/components/layouts/repeater.md), a [key-value field](../forms/components/fields/key_value.md) or a [displayed repeater](../forms/components/display/repeater.md) has row fields of its own. It shared them, so two forms made from one definition could show each other's settings, and a row's live update could go to the other form.
* A select that a live update disables keeps its label, and its list closes. A select in a modal searches through its own form, even when the page behind has a field with the same name.
* A select's list is no wider than 32rem, and a long option wraps in it. One long option made the list as wide as the window.
* A select whose [search](../forms/components/fields/select.md#search-results-using) fails logs the error once, where it was twice. A search that your user has typed past is no longer logged as an error.
* While a live update is on its way, the pointer over a switch, a select or another field that is locked until it's done shows that it waits.
* A radio group or checkbox list marked [`Broadcast`](../forms/components/fields/index.md#broadcast) sends the options that are checked. A date field sends its dates once, when they're all chosen.
* A field's wrapper carries `data-readonly` while the field is read-only, beside `data-disabled`.
* A [read-only](../forms/components/fields/index.md#readonly) text box, text area, select or date box is filled, so your users can tell it from one they can edit. They looked the same.
* A read-only [slider](../forms/components/fields/range.md) stays where it is. It moved with the mouse and the arrow keys, and the save was refused: "This form can no longer be continued".

**Date pickers**

* A date typed into a picker with [`AllowInput`](../forms/components/fields/time.md#allow-input) is sent when the user leaves the box. Text that isn't one of the field's dates stays in the box, with a message such as "Type a date like 15/12/2026": `06/15/2026`, typed into a picker that shows the day first, was saved as 6 March 2027.
* Clearing a range is sent too, so a cleared [range filter](../tables/filters/time.md#range) stops filtering.
* The [limits](../forms/components/fields/time.md#min-max-date) hold with every `DisplayFormat`. With `d/m/Y` they were misread, and a picker could offer no day at all.
* The clock of a time only picker stops at its limits. It went past them, and with a `MaxDate` the picker refused every time typed into it.
* A live update that changes a picker's limits or other settings applies them, and leaves an open calendar, an inline calendar, `altInput` and a phone's own input in place.
* A date box exactly 14rem wide, such as a third of a [repeater's](../forms/components/layouts/repeater.md) row, no longer prints the date over its icon.
* A stored date outside the limits is shown, and a cleared time stays cleared. In Arabic and Korean, opening a picker no longer turns an afternoon time into a morning one.
* A time of day from Postgres shows as it was stored when your server's zone isn't UTC.

**Uploads**

* A [file upload](../forms/components/fields/file_upload.md) keeps its files through live updates, a field hidden and shown again, a duplicated repeater row, and a modal over a page with the same field. Undoing or replacing an upload, even one still on its way, no longer stops the form from saving.
* A pasted file goes to one field: the one your user is in, or else the only one in view. It went to every upload field on the page.
* A file that's chosen, or finishes uploading, during a live update is kept. An upload made after the session ended says so, where it showed as done.
* While a save [waits for an upload](../forms/components/fields/file_upload.md#getting-started), the form says "Saving when the uploads finish". It looked as if nothing had happened.
* When your user replaces or removes a stored file, it leaves the list at once. If the connection dropped at that moment, the next save was refused, and they were told to reload the form.
* When a form stays after a save, the files it stored are listed as stored. Undoing one made the next save fail.
* A field with several files keeps them in the order stored, with new ones below them, where they went first. Removing the last one stores an empty list instead of `[""]`.
* [`MaxSizeBytes`](../forms/components/fields/file_upload.md#max-size-bytes) is checked in the browser to the byte, and sizes are written there as in the server's messages: a file of 4,000 bytes is 3.9 KB, where the field said 3 KB. Limits set with a callback follow live updates.
* More files than a field takes, or a file of a type it doesn't take, get a message that says what the field takes. It names the types [by their extensions](../forms/components/fields/file_upload.md#accept), ".pdf or .docx" for example.
* A file that the server refuses for its type or size no longer offers to try again. Your user can always remove a new file, also from a field whose stored files can't be deleted.
* Taking a file back once the session has ended no longer blocks the form. Every save after it was refused with "This page is out of date. Reload it to continue."
* The ring around a file that's uploading can be seen in the light theme. It was white on white.
* An upload field on a page in Portuguese speaks Brazilian Portuguese, as the rest of the page does. Its own texts were European.

**Tables**

* A search, a text filter and a select's search ignore the spaces around them, which pasted text often has.
* A link with a NUL or malformed UTF-8 in a table's search, filters or sorts no longer fails the table on Postgres: NULs are dropped, and malformed bytes read as "�".
* A select filter keeps the table's search, and asks for the rows once. A filter value the filter doesn't offer, in a link or a saved state, is ignored: it showed as an active filter over rows it didn't filter.
* Filters [above a table](../tables/filters/index.md#position) sit in equal columns, whatever they hold.
* [`Persist`](../tables/index.md#persist) keeps the columns your users showed or hid themselves. The others follow your table, so a column you add with `HiddenByDefault` starts out hidden for them too.
* A [select column](../tables/columns/index.md#select-column) goes back to the stored value when its update fails, and your error reporter gets the error. A reload that fails leaves the table and its address as they were.
* A select in a cell can be changed again after its first change. In a panel at a path, such as `/admin`, the second change failed and the old value came back, until the page was loaded again.
* When the session has ended, a table goes back to what it shows: its sort, its filters, a select's stored value and the selected rows. It said that it was sorted while its rows were as before, and a select kept a value nothing had stored.
* A live infinite table whose refresh fails goes on loading rows and refreshing. It used to stop until the page was reloaded.
* A live infinite table waits until you stop scrolling to refresh, so the rows you scroll into load first.
* In an infinite table, the active row stays below the column header when your user goes up with the arrow keys, and so does what Shift+Tab reaches. Both stopped behind the header.
* A click on a row that the edge of the page cuts off selects or opens it. The row moved under the pointer, so the click was lost.
* A row whose record has no key shows without a link. It failed the whole table.
* A record whose key is `.` or `..` can be opened and saved, and its row's actions work. Browsers take such a path for a folder, so its row had no link and its actions answered with a 404.
* Rows whose keys differ only in characters an HTML id can't hold, such as two names in Japanese, have ids of their own for their checkboxes and selects.
* A cell whose value is nothing but spaces or invisible characters, as imported data can hold, counts as empty: it shows its [`Placeholder`](../tables/columns/text.md#formatting-values), or no badge. So does a [display field](../forms/components/display/index.md#placeholder).
* A row's [right-click menu](../tables/actions/context_menu.md) stays open while the mouse goes to it. It closed as soon as the mouse passed over another row, so it could be gone before your user got there.
* On a Mac, a Ctrl+click opens a row's menu in Safari too. It closed as soon as the button was let go. In a table with [`DragSelectRows()`](../tables/index.md#clicktoselect-doubleclick), a Ctrl+click no longer selects the row as well.
* The click after a drag over the rows (holding shift, or with `DragSelectRows()`) works. If the drag ended on another row than it started on, that click did nothing.
* The [table's keys](../tables/index.md#keyboard-support) work after a row's box is ticked, and the arrows go on from that row. They did nothing until you clicked elsewhere, except in Safari.
* A row action can open a form [without a driver](../tables/actions/row_actions.md#a-form-without-a-driver), to ask for a reason for example.
* Acting on a record that someone else has deleted says "This record no longer exists. It may have been deleted.", and the table refreshes, so its row goes. It said "Page not found", and the row stayed.
* Selecting a row no longer pushes the rows down. The page scrolls by as much as the bars above them take, so the next row is where your user saw it.
* A sort, a search or a filter leaves a table that's scrolled sideways where it was. It went back to its first column, so the column your user had just sorted by could be out of sight.
* On a [coloured row](../tables/index.md#row-styling), links, buttons and badges stay readable. An [image column](../tables/columns/image.md#path) without an image is empty instead of showing a broken one.
* [`Limit`](../forms/components/display/text.md#limit) never cuts inside a character, such as an accented letter, a flag or an emoji with a skin tone.
* A right-to-left override in a value, such as a file's name, no longer reverses what follows it: a `Suffix`, the "…" of a `Limit`, or the next item of a list.
* A table inside a form doesn't submit it. The buttons of its pager, filters and columns did.

**The GORM driver**

* On MySQL, a record without an `UpdatedAt` can be saved with nothing changed, or with only its related rows changed. MySQL counts no rows for such an update, and the driver answered with a 404 and saved nothing.
* A row added on an edit is saved when it has a [key of its own](../drivers/data/gorm.md#saving-related-records), such as an order's line with its number or a tag with its code. It was refused, though a new order could have it. A row given another one's key is refused, where it was written over the first.
* A row taken out of a list and added again in one edit is saved, where a column holds a value only one row may have (a guest's email, once a party). The driver added the new row before it deleted the old one.
* A row added on an edit and left blank is saved, as it is with a new record.
* A row added to a many-to-many list, such as a [repeater](../drivers/data/gorm.md#saving-related-records) of a member's teams, is saved. An edit took rows off and never put one on, so swapping a team for another left the member with neither.
* A dotted name loads every [relationship](../drivers/data/gorm.md#relationships) it passes through (`Customer.Company.Name`), and a column can show a field of an embedded struct (`Address.City`).
* The records of a table named with one of SQL's own words (`group`, `order`), or on Postgres with a capital letter, can be opened and saved. Every lookup by ID failed.
* A key the column can't hold, such as `/orders/abc` with whole-number IDs, answers with a 404 without asking your database, which Postgres logged as an error.
* A search covers text kept in another type of column, such as a `uuid` on Postgres. It failed the table.
* A record's lists load in the order of their keys. On Postgres, a row that had just been saved moved to the end.
* Saving a record leaves the `UpdatedAt` of its related rows alone when nothing in them changed. A row that holds a time was saved again with every save.

**Widgets and charts**

* A [chart](../widgets/charts.md#chart-data) without values says "No data to show". A number that isn't finite (`NaN`) leaves a gap, where it blanked the whole chart.
* The shares on a pie with a negative value add up to 100%, and a slice too small for its label goes without one.
* Widgets side by side are as tall as each other, and a [form widget](../widgets/index.md#form-widgets) has room between its card and its fields.

**Pages, dialogs and toasts**

* A [toast](../notifications/index.md#how-notifications-reach-the-browser) comes with the response to the request that sent it, so it shows even while the page's stream is closed. A request that keeps failing shows one toast, not one each time.
* A toast sent with a redirect to another panel, or with `ctx.HardRedirect`, shows on the next page. It went with the old one after a blink.
* The `Tooltip` of a toast's [action button](../notifications/index.md#action-buttons) works, and so do Alpine and every htmx attribute in a toast. Alpine's attributes, and all but a few of htmx's, were taken out.
* A click on a toast over a modal leaves the modal open. It closed the modal, and what was typed in it was lost.
* Back closes an open modal or confirmation along with its page.
* The sidebar and the notification bell refresh after a save whose modal was closed before the answer came. They stayed as they were until the next page.
* A double-click on the arrow of a section, a repeater's row or a sidebar group leaves it as it was. On a slow device it could stay open with nothing in it. Shift+click on a section's arrow folds it, as it does on the rest of its header.
* A panel [without a page at its root](../panels/dashboard.md) opens the first page of its sidebar there. The logo, and an error page's "Back to home", led to a 404.
* After [`RecordDeleted`](../forms/sse.md#record-change-warnings) without a `Url`, a deleted record's page goes to your panel's root. It offered to reload the page, which answered with a 404.
* Leaving a form with [unsaved changes](./global_config.md#warn-on-unsaved-changes) asks once, where the browser could ask a second time. When your user presses Back and then Cancel, the address stays the form's.
* A page the server refuses leaves the address and the page on screen as they were. The address changed, and the page's charts, selects and tables stopped working.
* A resource with one entry in the [sidebar](../resources/index.md#navigation) stays marked there on its create, view and edit pages. An entry without an icon shows its name's first letter in the icon's place.
* The current [page tab](../pages/common_methods.md#page-tabs) is marked whatever the record's key is, such as `Zoë` or `50%`, and so is a sidebar entry whose address has letters such as `Ü`.
* A top bar that [waits for the pointer](../panels/index.md#top-bar-header) also comes out for Tab, and stays out on a touch screen. If `HideTopBar` takes your header actions or the notification bell with it, Iridium logs a warning when it starts.
* The title and description of a [form card](../forms/components/layouts/card.md) start where its fields do. They stood 8 px to the left of them.
* The collapsed sidebar has no line above its first group, and no empty row under the user's button. The initial in the user menu is a whole character, such as an "É" or an emoji with a skin tone.
* Staying on a page at the browser's "Leave site?" keeps its live updates.
* Iridium leaves `/favicon.ico` to your app when you register no [favicon](../customization/assets.md#favicon). An app with a route of its own there didn't start.
* Printing a page prints all of it, without the navigation. On paper, a table's footer comes after its last row, and every sheet names all of its columns. The footer was printed over the last rows, and a sortable column had its name on the first sheet only. Ticks, switches, sliders and colours show on paper: they printed blank. A page prints in [light mode](../customization/themes.md#dark-mode), also from the dark one, which printed as pale grey text without any lines. A page without the panel scrolls.

**Keyboard, screen readers and contrast**

* The user menu and a row's menu [work from the keyboard](../tables/actions/grouped_row_actions.md#keyboard): the arrows, Home and End move between the items, and Escape gives the focus back. In a submenu, Escape goes back one level, and a submenu's `Shortcut` opens it. The key was shown and did nothing. In Safari, a submenu opened by a key now has the focus on its first item.
* A menu, a select's list, a calendar or the Filters popup opened from the keyboard stays open when the mouse is nudged. It closed at the first move of a mouse that wasn't on it.
* In a table's Filters popup, a date can be picked from the keyboard, and Escape closes an open list or calendar first and the popup next. The focus went to the Filters button as a calendar opened, and Escape closed both at once.
* A calendar stays closed once a day is picked by keys. On a busy page it could open again.
* Escape in a modal closes what's open in it first, such as a select's list or a calendar. It closed the modal along with it.
* [Tabs](../forms/components/layouts/tabs.md#keyboard), a table's [tab filter](../tables/filters/tabs.md#keyboard) and a [page's tabs](../pages/common_methods.md#page-tabs) are one stop for Tab, and the arrow keys, Home and End move between them.
* The up and down arrow keys on the drag handle of a [repeater's card](../forms/components/layouts/repeater.md#reorderable-deletable-duplicable) or a [key-value row](../forms/components/fields/key_value.md#reorderable) move it, and a screen reader hears its new place. They could only be dragged. The handle's name mentions the keys: if your catalogue sets `ui.repeater.reorder_item` or `ui.key_value.reorder_row`, mention them there too.
* Columns sort from the keyboard and say how they're sorted, and the pager keeps the focus from one page to the next.
* A [paused live table](../tables/live.md#pausing) tells a screen reader when an update is waiting, as its dot's tooltip does.
* An open modal takes the focus and keeps it, and is named by its title. After a save that stays on the page, the focus returns to where it was.
* A shortcut like `Shift+A` works right after ticking a row's checkbox.
* On a phone, Tab passes over the closed sidebar, and Escape closes the open one.
* Selects in a table's cells and footer have names, and the Filters and Columns buttons say whether their panels are open. A menu is named after its button, and the icon of an [icon column](../tables/columns/icon.md#icon) after its tooltip.
* A field with [`Label("")`](../forms/components/fields/index.md#label) has a name for screen readers: its own, in words. When it's required, it no longer shows an asterisk with nothing beside it.
* "Browse" in an upload field is a button to a screen reader.
* A screen reader reads an error toast at once. It waited its turn.
* The ring around a focused control shows whole in a row of tabs, and when Tab scrolls the control into view. An upload field shows that it has the focus.
* In a high contrast mode such as Windows', buttons, links, selects and the buttons of an upload show that they have the focus, and the current tab of a strip can be told from the others.
* On a computer set to dark, the light theme has light tick boxes, lists and scroll bars. The browser drew them dark.
* All text grows with the browser's text size, and so do icons. What's typed on a phone, a toast's title, the bell's count and the number of a repeater's row stayed small. A calendar grows too; at 200% its weekdays ran into each other. A success badge can be read in the dark theme, and the numbers of a [repeater's](../forms/components/layouts/repeater.md) rows in both.

**Phones, small windows and right-to-left pages**

* On a phone, a dialog opened from the sidebar's user menu closes the sidebar, as a link does. It opened behind the sidebar. A swipe across an open dialog leaves the sidebar closed, too.
* Long labels, titles and words wrap inside cards, tables, tabs, buttons and modals instead of running out of them.
* In a short or narrow window, or at 400% zoom, confirmations, [right-click menus](../tables/actions/context_menu.md), row menus, tooltips, a select's options and a field's errors stay on screen, and scroll when they have to. A table's Filters popup opens clear of the top bar, which could cover its title and Reset.
* In a window too short for them, such as a phone on its side, a select's options and a table's filter and column panels show whole, over their button. They ran off the window's edge.
* [Aside tabs](../forms/components/layouts/tabs.md#aside) show every tab, and sit above their content on a phone.
* The steps of a long [wizard](../forms/components/layouts/wizard.md) go onto a second line on a phone. The markers of twelve lay over one another.
* In a narrow column, the headings and the add button of a [key-value field](../forms/components/fields/key_value.md) hyphenate a word that's too long, the fields in a [repeater](../forms/components/layouts/repeater.md) stay inside their row, and what an [upload field](../forms/components/fields/file_upload.md) says of a file wraps beside its name.
* On a touch screen, a checkbox, radio or switch takes a tap that lands just beside it.
* Pages in a right-to-left language line up with the start of the page, and values keep their own direction.

### v0.4.0-alpha.2 {#v0-4-0-alpha-2}
_December 15, 2026_

* `ctx.PathOf("Items[1].Name")` finds a field by where its value sits in your model and returns the path `Get`, `GetAs` and
  `Set` take, whatever grids, sections and tabs sit between; in a rule, use `ctxrules.PathOf(ctx, ...)`. When the form has no field
  there, the error wraps `ctxform.ErrNoField`, as does the error of a `Get` or `Set` whose path leads nowhere: test for it with
  `errors.Is`. See [by data path](../forms/reactivity.md#by-data-path).
* With [top navigation](../panels/index.md#navigation-style), the links fade out at each end of the bar that has more links beyond
  it. The modern sidebar's sheen is about half as strong, and a top bar gets a sheen of its own that runs left to right.
* In Safari, switching from the top bar back to the sidebar no longer slides the sidebar in twice. On a phone, a swipe from the
  screen's edge that goes back a page no longer opens the drawer on the page it goes back to.
* The bundled JavaScript moves to the newest release in each major version: Alpine 3.17.6 (from 3.15.10), DOMPurify 3.5.1, for an
  advisory about its `SAFE_FOR_TEMPLATES` option (Iridium doesn't set it), Floating UI 1.8.0, Chart.js 4.6.3 and FilePond 4.32.16.
* <Badge type="danger" text="Breaking" /> In [CSP mode](./global_config.md#csp-mode), Alpine 3.17's CSP build refuses DOM calls that write markup or attributes (`setAttribute`, `appendChild`, `insertBefore`, `createElement`, ...) and reaching a `document` from an expression. Nothing fails to compile: the expression fails in the browser, so search your views and `Attributes(...)` for them and move them into an `Alpine.data()` component. Two limits are gone: an expression can assign to your own data (`x-model="filters.name"`), and it reads `\u0026`-style escapes, so `json.Marshal` output works in one.

### v0.4.0-alpha.1 {#v0-4-0-alpha-1}
_December 15, 2026_

<Badge type="danger" text="Breaking" /> A large release: callbacks report errors, each app keeps its own state, and signing in goes through a guard. Most of it shows up as compile errors. Iridium's [MIGRATING.md](https://github.com/goiridium/iridium/blob/main/MIGRATING.md) lists every change with its migration, as a checklist; start with its "Do these first" section. The ones most apps meet:

* **Callbacks return errors.** Every `...Fn` callback returns its value and an `error` (`LabelFn(func(ctx) (string, error))`, `HiddenFn(func(ctx) (bool, error))`, ...). An error fails the request: a page or table answers with an error page, an action or form with an error toast, and the error is logged and given to your [error reporter](./global_config.md#error-reporter). See [`Label` vs `LabelFn`](./concepts.md#label-vs-labelfn).
* **`iridium.NewApp(cfg)` returns `(*IridiumApp, error)`**, and checks your config (keys, cookie prefix, ...) instead of panicking later. See [manual setup](./first_steps/manual.md).
* **One app, no globals.** The config, the SSE broker and the notification inbox belong to the app. `sse.GlobalBroker` is now `sse.From(ctx)` (or `app.Broker()`), `notification.SetPersistedCentre` is gone (`app.PersistedNotifications(centre)`), and `notification.Persist(ctx, ...)` and `SendTo(ctx, ...)` take a context: the request's, or `app.Context(ctx)` in a background job. A handler you serve without `app.Serve` needs `app.Middleware(mux)`. See [one app, no globals](./concepts.md#one-app-no-globals).
* **Guards.** `user.RegisterType` is gone: set `cfg.Guard = sessionguard.New(users)`, where `users` is a `user.Provider` that finds your users by ID and by email. User IDs are text (`GetID() string`; `user.FormatID(u.ID)` for a number). Sessions now refresh while they're used (`RefreshWindow`, `MaxLifetime`, `NoRefresh` on the guard), and `middleware.RefreshSession` is gone. See [user authentication](../authentication/logins/user_auth.md).
* **`Authorize` is the only access check.** `CanAccess` on pages, groups and resources and `Can` on actions are replaced by `Authorize(func(ctx) (auth.Response, error))`; `auth.AllowWhen(check)` wraps a plain `func(ctx) bool`. A denial can be a 403, a 404 or a status of your own. See [a page's access](../pages/common_methods.md#access) and [actions](../actions/index.md#authorization).
* **Drivers take a context.** Data drivers, upload drivers (`files.FilePondDriver`), rules (`ctxrules.Context(ctx)`) and the inbox's store run in the request's context. `gormdriver.SetGlobalDB`, `NewWithDB` and `Get` are gone: use [`gormdriver.New[T](db)`](../drivers/data/gorm.md). The upload driver lost its `...ForOwner` doubles; see [writing your own](../drivers/files/local.md#writing-your-own).
* **Validation** lives on the fields: rules can read other fields' typed values with `ctxrules.Value`, and `ValidationMessages` rewords a field's messages. See [validation](../forms/validation.md#custom-messages).

### v0.3.0-alpha.10
_December 11, 2026_

Phones get gestures and fit iOS Safari better:
* A sideways swipe opens the [sidebar](../panels/index.md#sidebar-style) drawer and a swipe back closes it; a swipe the other way opens the
  [notification inbox](../notifications/index.md#notification-inbox). A swipe that starts in a form control, editable text, something that
  scrolls sideways, a toast or an element marked `data-no-swipe` is left alone.
* In the inbox, swipe a notification right to mark it read or left to clear it. A cleared one slides out and folds away.
* On an iPhone the page scrolls under Safari's floating toolbar instead of stopping above it, and the page behind an open drawer
  no longer scrolls.
* Opening and closing the inbox no longer moves the page.

### v0.3.0-alpha.9
_December 11, 2026_

* Form and wizard submit buttons no longer show a spinner. It appeared before the request was sent and squeezed the button's label.

### v0.3.0-alpha.8
_December 10, 2026_

* [`LivePulse(false)`](../tables/live.md#pausing) on a live table stops its indicator flashing each time a refresh arrives. The dot
  and its pause button stay. Before, a table that refreshed every second or so flashed without stopping.

### v0.3.0-alpha.7
_December 10, 2026_

* [`HideLoadingBar`](./global_config.md#hide-loading-bar) in the config turns off the loading bar across the top of the page and
  leaves every other animation alone. Before, the only way to remove it was `AnimationModeNone`, which stops all motion.

### v0.3.0-alpha.6
_December 9, 2026_

* [`make:resource`](./first_steps/cli.md) writes a `driver.go` that keeps the records in memory behind one shared
  [slice driver](../drivers/data/slice.md), returned by `Driver()`. The table, forms and pages get their driver from it, so
  `New()` takes no driver: register the resource with `appointments_resource.New()`. To store the records elsewhere, return
  another driver from `Driver()`.
* The scaffold builds its resource with the [generated aliases](./code_gen.md) (`Table`, `Form`, `ListPage`, `ViewPage`,
  `CreatePage`, `EditPage`), all in `resource.go`; it no longer writes `view.go`, `create.go` and `edit.go`. Resources you
  scaffolded before keep working as they are.

### v0.3.0-alpha.5
_December 9, 2026_

* Menus float by their button again. Since alpha.2, a [user menu](../panels/menu.md) (or any menu built the same way) opened in the
  page's flow instead: the button jumped and the menu appeared under it. templ v0.3.1118 refused the attribute that anchors the menu
  to its button, and alpha.5 writes it in a form templ accepts.

### v0.3.0-alpha.4
_December 8, 2026_

* With [switchable themes](../customization/themes.md#switchable-themes), switching now updates whatever is bound to
  `$store.theme.current`, so a theme picker shows the palette that's selected. Before, the theme changed but a picker's pressed
  state stayed on the first palette.

### v0.3.0-alpha.3
_December 7, 2026_

Use this release, not alpha.2. It's alpha.2 without one fix: a [confirmation](../forms/index.md#requires-confirmation) whose `Fn` variant reads
the form's model could call itself and crash when the form rendered. The `Fn` variants resolve when the form is submitted, as they
did in alpha.1.

### v0.3.0-alpha.2
_December 7, 2026_

Superseded by alpha.3; skip it. Everything below is in alpha.3 too.

* <Badge type="danger" text="Breaking" /> Iridium and [iridium-icons](https://github.com/goiridium/iridium-icons) v1.2.0 are built with templ v0.3.1118, which needs Go 1.26. Code generated by an older templ no longer compiles against them (`undefined: templ.RenderAttributes`), so regenerate your own templ files with the version Iridium asks for:
  ```sh
  go get github.com/a-h/templ@v0.3.1118
  go tool templ generate && go build ./...
  ```
  The new templ also sanitizes spread attributes. An event handler (`onclick`, `hx-on:click`) passed to `Attributes(...)` as a
  plain string is dropped; Alpine's `@click`, `x-on:` and `:class` are unaffected, and `templ.JSUnsafeFuncCall(...)` passes trusted
  code. URL attributes (`href`, `src`) allow only relative, http(s), mailto, tel and ftp URLs. Iridium's own images still accept
  `data:image/` and `blob:` URLs; in your own templ files use `blocks.ImageSrc(src)` for an image source.
* <Badge type="danger" text="Breaking" /> Defining a [gate](../authentication/permissions/gates.md) name twice panics, wherever it happens. It used to panic only in development after `NewApp`, and otherwise silently replaced the first gate.
* A select's [`RemoteSearchDebounce`](../forms/components/fields/select.md) sets how long a remote search waits. It used to be
  ignored in favour of a fixed 300ms; the default is now your app's `InputDebounceMs`.
* `SearchResultsUsingUnordered` filters its options by the search text (case-insensitive), like `SearchResultsUsing`.
* Pressing Enter on a table row with a [`DoubleClick`](../tables/index.md#clicktoselect-doubleclick) operation runs that operation.
* A [persisted notification centre](../notifications/index.md) set before `NewApp` is kept; you no longer have to set it after.
* Tabs and wizard steps without their own `SchemaColumns` take their container's.
* A `class` passed to a textarea's or select's `Attributes` joins the field's own classes instead of replacing them.
* `make:resource --dir` writes under the directory you gave `init`, and `init` checks for an existing `admin_panel.go` before asking
  anything.
* Smaller ones: a card's `LeftHeader` and `RightHeader` apply to inline and aside cards only; doc comments corrected throughout.

### v0.3.0-alpha.1
_December 7, 2026_

The first public release. One change since v0.2.0-alpha.10:

* The link Iridium prints when it starts opens your first panel (such as `http://localhost:3333/admin`) instead of the site root,
  which usually shows nothing.

### v0.2.0-alpha.10
_December 7, 2026_

* `ListPage` is served at its resource's own path (`/admin/books`) instead of `/admin/books/list`, matching the pages `make:resource`
  writes. Update any links or bookmarks to the old path. See [Generated Pages](../resources/index.md#generated-pages).
* Tables take a [default sort](../tables/index.md#default-sort): `DefaultSort("CreatedAt", driver.Descending)` orders the rows until
  the user sorts by a column.
* A table's columns share its width, so a wide table no longer leaves an empty strip, and resizing a column keeps the table filled.
  Clicking anywhere along a sortable column's header sorts it. See [Resizable](../tables/columns/index.md#resizable).
* Tabs on a record's view page (or in any disabled form or layout) show their fields. They used to show no content.
* Iridium logs at the `info` level by default, so a new app no longer prints its internal diagnostics. Set
  [`InternalLogLevel`](./global_config.md#internal-log-level) to `config.LogLevelDebug` to see why a request was refused.
* A form field whose name matches no model field is no longer warned about in development: it's an
  [orphaned name](../forms/index.md#orphaned-names), and that's intended.
* The [agent guide](./first_steps/agents.md) fills in the gaps an agent hit building an app from it. Refresh your app's copy with
  `go tool iridium make:agents --force`.
* Smaller ones: a select shows the pointer cursor; a compact or mini table has no empty strip after its last column; an app with a
  user menu no longer logs a resolver warning at every start.

### v0.2.0-alpha.9
_December 4, 2026_

* An edit form's `ctx.Save()` with the GORM driver now saves its edits to related records too: a `Customer.Name` field, or a
  [repeater](../forms/components/layouts/repeater.md) over `Lines` (rows are created, updated and deleted to match the form). Only
  changed columns are written, one level deep. See [Saving related records](../drivers/data/gorm.md#saving-related-records). If you
  wrapped the driver to save relationships yourself, you can remove that.
* Pages read [`DefaultScreenSize`](./global_config.md#default-screen-size) when they render, so a page built before `NewApp` gets your
  setting instead of the default width.
* `make:resource` writes resources ready for the [type aliases](./code_gen.md): `resource.go` starts with the `//go:generate` line, and
  its functions are `New`, `ListTable` and `RecordForm` (they were `<Model>Resource`, `Table` and `Form`, which clashed with the
  generated aliases). It also links its pages: clicking a row opens the record's view page, and the view page has an **Edit** button
  (`EditButton`, in `edit.go`). Resources you scaffolded earlier are unchanged; see the [CLI guide](./first_steps/cli.md) to add the same.
* `AppDescription` defaults to empty, and the navigation shows no line under your app's name when it's empty. It used to default to
  `"v0.1.0"`, so set it if you relied on that line.
* The starter dashboard shows the Iridium version your app was built with.
* Startup is quieter: Iridium no longer logs every route and resolver it registers at debug level. The "Registering page" lines remain.
* Generated edit pages describe themselves as "Edit this Order." instead of "Editing a Order." Run `go generate ./...` to pick it up.
* The [agent guide](./first_steps/agents.md) is rewritten around how apps are built with Iridium, and matches the layout `init` and
  `make:resource` write. Refresh your app's copy with `go tool iridium make:agents --force`.
* Gates and policies are under active development and unsupported during the alpha, so the docs and agent guide no longer list
  them. Prefer checks on your user type in `CanAccess` and `Can`; see [Authorization](../authentication/index.md#authorization).

### v0.2.0-alpha.8
_December 3, 2026_

* <Badge type="danger" text="Breaking" /> The eleven mixed-case packages have lowercase names, following Go's convention: `ctxAction`, `ctxBase`, `ctxDriver`, `ctxForm`, `ctxNotification`, `ctxPanel`, `ctxRules`, `ctxTable`, `ctxWidget`, `fieldUtil` and `formConfig` are `ctxaction`, `ctxbase`, `ctxdriver`, `ctxform`, `ctxnotification`, `ctxpanel`, `ctxrules`, `ctxtable`, `ctxwidget`, `fieldutil` and `formconfig`, both in import paths (`core/context/ctxform`) and as identifiers (`*ctxform.Field[T]`). In your app's module:
  ```sh
  go get github.com/goiridium/iridium@v0.2.0-alpha.8
  perl -pi -e 's/\b(ctxAction|ctxBase|ctxDriver|ctxForm|ctxNotification|ctxPanel|ctxRules|ctxTable|ctxWidget|fieldUtil|formConfig)\b/lc($1)/ge' \
    $(grep -rlE 'ctx(Action|Base|Driver|Form|Notification|Panel|Rules|Table|Widget)|fieldUtil|formConfig' --include='*.go' --include='*.templ' .)
  go generate ./... && go tool templ generate && gofmt -w . && go build ./...
  ```
  The pattern also renames any variable with one of those names, which does no harm.
* The add-ons have releases built on alpha.8: upgrade them with Iridium (the logger to v0.3.4, the widget gallery to v0.3.3, the layout manager to v0.8.3).
* `TranslateText` (in `config`, off by default) shows your app's own static text (labels, titles, descriptions, tooltips, tab
  names, option labels) in the request's locale. Iridium looks each string up in the [translation catalogue](../customization/translations.md),
  using the text itself as the key. Text without an entry shows as written. See [translating your own text](../customization/translations.md#translating-your-own-text).

### v0.2.0-alpha.7
_December 2, 2026_

* Charts are drawn with [Chart.js](https://www.chartjs.org/) (MIT) instead of ApexCharts. ApexCharts' licence isn't open source:
  organizations over USD 2M in revenue needed a paid licence. `ChartData` keeps the same keys and types (`area`, `line`, `bar`,
  `pie`, `donut`), and adds `polarArea` and `radar`. The chart script is less than half its old size, and still loads only on pages that have a chart. If you
  wait for charts in your own scripts, the pending marker is `data-chart-pending` and the loaded event is `iridium:charts-loaded`.
* Every app serves its bundled third-party licence notices at `/static/assets/THIRD_PARTY_LICENSES.txt`.

### v0.2.0-alpha.6
_December 2, 2026_

* In production Iridium gzips its embedded JS and CSS on the first request and keeps the result, instead of shipping
  precompressed copies. Brotli is gone: clients that only accept brotli get the files uncompressed.

### v0.2.0-alpha.5
_December 2, 2026_

* <Badge type="danger" text="Breaking" /> The icons moved to `github.com/goiridium/iridium-icons` (v1.1.0), next to Iridium. They were `github.com/iridiumgo/iridium-icons`, in an organization name nobody holds any more. Iridium's APIs take the new path's `icon.Icon`, so update the icons with Iridium:
  ```sh
  go mod edit -droprequire=github.com/iridiumgo/iridium-icons
  perl -pi -e 's#github\.com/iridiumgo/iridium-icons#github.com/goiridium/iridium-icons#g' \
    $(grep -rl 'github.com/iridiumgo/iridium-icons' --include='*.go' --include='*.templ' .)
  go get github.com/goiridium/iridium@v0.2.0-alpha.5 github.com/goiridium/iridium-icons@v1.1.0
  go tool templ generate && go mod tidy
  ```
* The logger and layout manager plugins moved too: `github.com/goiridium/iridium-logger` (v0.3.0) and `github.com/goiridium/iridium-layout-manager` (v0.8.0).

### v0.2.0-alpha.4
_November 26, 2026_

* Visual fixes: when the sidebar has more links than fit, a line over its footer shows there are more below. The modern sidebar's collapsed rail no longer shows a tooltip with each link's name.

### v0.2.0-alpha.3
_November 23, 2026_

* The modern sidebar keeps priority header actions and the notifications bell in sight, and its collapsed rail no longer opens flyouts.
* A vertical mouse wheel scrolls tab strips that overflow sideways.
* Fixes for submenu placement and pointer handling in action menus.

### v0.2.0-alpha.2
_November 20, 2026_

* <Badge type="warning" text="Visual change" /> A new sidebar style, `panel.SidebarModern`, is now the default: the sidebar stays collapsed to its icons until the pointer rests beside it, and the top bar's controls move into its bottom row. To keep the old layout, call `SidebarStyle(panel.SidebarTraditional)` on your panel, or pick per request with `SidebarStyleFn`. `HideTopBar` and `RevealTopBar` only apply to the traditional style. See [Sidebar Style](../panels/index.md#sidebar-style).
* Action menus can nest: `Submenu(items...)` on a menu action opens a panel of more items, in grouped row actions, the right-click row menu and the user menu. See [Grouped actions](../tables/actions/grouped_row_actions.md#submenus).
* The CLI's `init` writes Iridium's agent guide (`AGENTS.md`, with a `CLAUDE.md` that imports it) into new apps, and `make:agents` writes it into an existing one. See [Building with agents](./first_steps/agents.md).
* Charts, FilePond and flatpickr load only on pages that use them, and a page downloads only the theme it shows.
* A language you add with `i18n.SetTranslator` now works in the browser too: the locale switcher, date picker and upload field use your catalogue's locales.
* Fix: a copied action's routes check the copy's permissions.

### v0.2.0-alpha.1
_November 18, 2026_

<Badge type="danger" text="Breaking" />

An API clean-up: shorter package and constructor names, one way to do each thing, and typed values where strings and
milliseconds used to be. Almost all of it shows up as compile errors. To upgrade:

1. Pull in the release: `go get github.com/goiridium/iridium@v0.2.0-alpha.1`.
2. Fix the imports below, then run `go generate ./...` so your `*_iridium.go` aliases use the new names.
3. Work through the compile errors with the list below.

**Packages**
* `core/field/components` is `core/field/fields`, `core/table/column/components` is `core/table/column/columns`,
  `core/table/filter` is `core/table/filters`, `core/table/action` is `core/table/tableactions`, `core/widget/table`
  is `core/widget/tablewidget` and `core/widget/form` is `core/widget/formwidget`. Drop the aliases you gave the old
  packages (`tableComponents`, `tableFilter`, `tableAction`, `widgetTable`, ...) and write the package's own name.
* `core/page/panel` is `core/page/pages`, and `core/page/panel/IPanel` is part of it: `pages.NewPanelTablePage`,
  `pages.DefaultOrder`.
* `core/context`'s own types are in `core/context/ctxBase` (`ctxBase.CustomContext`). `ctxForm`, `ctxDriver` and the
  other sub-packages keep their paths.
* A local variable named `fields`, `columns`, `filters` or `pages` hides the package in its scope: rename it.
* `bootstrap` keeps the [overrides](../advanced/overriding/index.md) (`OverrideView`, `OverrideResolver`, `ViewFor`,
  ...) and `ResolveConcreteWithRequest`. A package that adds a component of its own imports `bootstrap/extend` for
  `RegisterContextResolver`, `RegisterContextFactory` and the `MustResolve…` functions.

**Constructors**
* Constructors drop `Resolvable` and the package's own name: `fields.NewInput`, `actions.NewAction`, `form.New`,
  `table.New`, `panel.New`, `resource.New`, `menu.New`, `iridium.NewApp`, `config.New`, `config.Set`,
  `slicedriver.New` and `slicedriver.NewPtr`. Columns and filters drop their noun too: `columns.NewText`,
  `filters.NewSelect`. The widgets are `chart.New`, `stats.New`, `tablewidget.New` and `formwidget.New`.
* `gormdriver.Get[T]()` is `gormdriver.New[T]()`, and `NewGormDriver[T](db)` is `NewWithDB[T](db)`.
* Row and bulk actions take their name alone (drop a `nil` second argument); give another driver with `.Driver(d)`.
* A page outside a panel is standalone: `NewStandaloneFormPage`, `NewStandaloneTablePage` and
  `RegisterStandalonePages` (were `NewFormPage`, `NewTablePage` and `RegisterExternalPages`).

**Builders**
* Every callback builder's name ends in `Fn`: a display field's `StateFn`, `StateArrFn`, `FormatFn` and `URLFn`, a
  form's `SubmitButtonFn`, a page's `ViewFn`.
* Navigation builders are `NavLabel`, `NavIcon`, `NavGroup`, `NavOrder`, `NavHidden`, ... (were `Navigation…`), page
  tab builders `TabLabel`, `TabIcon`, `TabOrder`, ... (were `PageTab…`), and `ShowDeniedNavigation` is `NavShowDenied`.
* The table's and form's `FEID`, `FEIDFn` and `FEIDPrefix` are `ID`, `IDFn` and `IDPrefix`.
* Builders that took milliseconds take a `time.Duration` and drop `Ms`: `Debounce(300 * time.Millisecond)`,
  `Timeout(5 * time.Second)`, `PollInterval(2 * time.Second)`, `SearchDebounce`, `RemoteSearchDebounce` and
  `CollapseDuration`. Don't just delete `Ms`: a bare number is nanoseconds, and Iridium refuses it.
* Every on/off builder takes an optional bool: `Sortable()` turns it on, `Sortable(false)` off. `HideFooter(cond)` and
  the other `Disable…`/`Hide…` builders do too.
* Every `Attributes` builder takes a `templ.Attributes`, and `AttributesFn` callbacks return one. The button's
  `SetAttributes` is `Attributes`.
* `PerPage(25, 50, 100)` takes the sizes as arguments (was a `[]uint`).
* A table's own callbacks (`TitleFn`, `PerPageFn`, `EmptyMessageFn`, `LoadTableStateUsing`, `OnTableRequest`, ...)
  get a `*ctxDriver.Table`. Columns and filters keep their `*ctxDriver.Column`.
* On panels, `Middleware`, `PanelMiddleware` and `AuthMiddleware` add to their list, as a page's `Middleware` does;
  the `Append…` builders are gone.
* The middleware are `middleware.Recovery`, `CSRF`, `CORS` and `SecurityHeadersCSP`.

**Forms**
* Fields take the model alone: `*fields.SelectResolvable[Order]`, not `[Order, string]`.
* A typed builder (`DefaultValue`, `AfterStateUpdated`, `FormatStateUsing`, ...) reads the field's own type (a string,
  a bool for a switch, a time for a time field), and its `As` twin reads the type its argument names:
  `FormInput("Age").Integer().AfterStateUpdatedAs(func(state int, ...) (int, error))`. `Integer()`, `Multiple()` and
  the like no longer change the field's type. A form panics as it's built on an `As` callback its field can't hold.
* `ctx.Set("Age", 30)` takes a typed value, and `ctx.GetAs[int]("Age")` and `ctx.GetRawAs[int]("Age")` read one. The
  generated `Set[T]`, `Get[T]` and `GetRaw[T]` helpers are gone. See [reactivity](../forms/reactivity.md).
* `AfterStateUpdatedArr` and `FormatStateUsingArr` are gone: use the `As` builders with a `[]string`.
* A field's `MutateStateBeforeValidate` is `MutateStateBeforeValidation`, as on forms.
* `OptionsOrderedMap(m)` is `Options(m.Items())`, and a tab filter's `TabsOrderedMap(m)` is `Tabs(m.Items())`.
  `collections.Option(key, label)` builds one option.

**Contexts and config**
* `AppEnv` is a `config.Env`: `config.EnvDevelopment`, `config.EnvTest` or, its zero value, `config.EnvProduction`.
  `config.ParseEnv` reads a name such as `APP_ENV`. `InternalLogLevel` is a `config.LogLevel` (`config.LogLevelInfo`,
  ...), and `logger.ParseLevel` is `config.ParseLogLevel`. See [configuration](./global_config.md#environment).
* `ctx.UserAs[*User]()` reads the signed-in user as your type (was `user.As[*User](ctx)`).
* On the contexts, `GetPanelPath()` is `PanelPath()`, `GetAnonSession()` is `AnonSession()`, `GetRouteValue(name)` is
  `Param(name)`, and `UserPtr()` is gone (`u, ok := ctx.User()`).
* `ctx.HXRedirect`, `HXRedirectRaw` and `AppendHXTrigger` are `ctx.Redirect`, `RedirectRaw` and `Trigger`.
* A notification's `Persist` takes any number of users (`PersistAll` is gone), `n.Send(ctx)` and `n.SendTo(users...)`
  replace `notification.Notify` and `NotifyTo`, and `MustBeDismissed()` and `NotDismissable()` are `Sticky()` and
  `Dismissible(false)`.

**New**
* An action's modal text has callback twins: `ModalTitleFn`, `ModalDescriptionFn` and `ModalSubmitLabelFn`.
* [Text columns](../tables/columns/text.md) format their values as display text fields do: `Date`, `DateTime`, `Money`, `Limit`, `Prefix`, `Suffix` and `Placeholder`.
* A column's `StateFnAs` reads the cell's value as the type its callback names.

**Fixed**
* Tab strips stay on one row and scroll on narrow screens, and a table's top bar wraps only when it must.
* A table keeps its height while a shorter result replaces its rows.
* The custom select works from the keyboard, one option per arrow key.

### v0.1.1-alpha.1 and v0.1.0-alpha.26
_November 11, 2026_

**New**
* `HideConnectionNotifications` turns off the toasts shown while live updates reconnect. See
  [configuration](./global_config.md#hide-connection-notifications).
* `ServeListener` serves your app on a `net.Listener` you own until its context is done, for programs that run
  Iridium inside something else.

**Fixed**
* The phone sidebar drawer stays open through live refreshes, and the page-size select in table footers is centred
  from 560px.
* Platinum's primary colour is monochrome, and link-style notification actions line up with the message.

### v0.1.0-alpha.25
_November 11, 2026_

<Badge type="danger" text="Breaking" />

* Iridium's module path is now `github.com/goiridium/iridium` (it was `github.com/iridiumgo/iridium`). The icons keep their path, `github.com/iridiumgo/iridium-icons`. To move your app:
  1. Replace `github.com/iridiumgo/iridium` with `github.com/goiridium/iridium` in your imports and `//go:generate` lines, but leave `github.com/iridiumgo/iridium-icons` as it is.
  2. Remove the old `require` from your `go.mod`, then pull in the new path:
     ```sh
     go get github.com/goiridium/iridium@v0.1.0-alpha.25
     ```
  3. Regenerate and tidy: `go generate ./...`, `templ generate` (if you have templ files), then `go mod tidy`.
  4. If you set `GOPRIVATE` for the old path, you can remove that entry: the new path is public.

### v0.1.0-alpha.24
_November 11, 2026_

<Badge type="danger" text="Breaking" />

* A [file upload](../forms/components/fields/file_upload.md) with `Multiple()` is typed `[]string`, so its typed callbacks get every file. Call `Multiple()` before setting them. See [field types](../forms/field_types.md).
* A standalone `TablePage`'s `CanAccess` gets the page context (`*ctxPanel.PanelPage`), like [every other page's](../pages/common_methods.md#access).
* A panel at the root of your site (`Path("")` or `Path("/")`) [panics](../panels/index.md#path): give it a path of its own.
* Two fields with the same name side by side in a form panic, where the second used to replace the first silently.

**New**
* `Deletable(false)` turns a [file upload](../forms/components/fields/file_upload.md)'s delete off.
* [SSE](../forms/sse.md) streams are capped (`sse.MaxStreams`, `sse.MaxStreamsPerClient`), and a signed-out visitor's stream is renewed every 30 minutes.
* A halted request's response carries an `X-Iridium-Halt: true` header, and a halted save's toast is titled "Action failed" with your message beneath. See [forms](../forms/index.md).
* In development, saving a form logs a warning for each field whose name matches no field of your model (a typo, the wrong case, an unexported field).

**Fixed**
* Each chart series and slice takes its own colour from your theme (`--chart-1` to `--chart-5`); the CSS workaround is no longer needed.
* A file upload's limits and `FileRules` are checked again when the form is saved.
* A gate or policy that panics is logged as an error.
* A headless form modal's content starts below its close button.

### v0.1.0-alpha.23
_November 10, 2026_

* Iridium now needs Go 1.27.2 or newer, for that release's HTTP/2 security fixes.

### v0.1.0-alpha.22
_November 10, 2026_

<Badge type="danger" text="Breaking" />

* A view form (`Operation("view")`) refuses submits and live updates with a 400.
* A [select or tab filter](../tables/filters/index.md#hidden) ignores a value it doesn't offer, as if it weren't set. A filter without options still takes any value.
* A page's [sub-pages and nested pages](../pages/common_methods.md#middleware-routes) get the access their own `SkipAuth()`/`SkipPanel()` ask for, not their parent's: a public page's sub-pages are behind the login unless they skip it too.
* A [repeater](../forms/components/layouts/repeater.md) or [key value](../forms/components/fields/key_value.md) maximum of `0` allows no rows. Use `repeater.NoMaxCount` for no limit.
* A [scoped GORM driver](../drivers/data/gorm.md) (`WithGlobalQuery`) no longer saves related records on `Create` and `Upsert` unless you call `WithAssociations()`.
* Forms, uploads and actions stop reading a request body past [`MaxMultiPartFormSizeBytes`](./global_config.md#max-multipart-form-size) with a 413, with or without `MaxRequestBodySize`. Raise it if you take larger uploads.
* `sse.Broker.Send` is gone (it sent to everyone). Use `Broadcast`, `ForPanel(p).Broadcast` or `SendToUser`.
* A remote-search select in a form searches through the form's route (`<form>/form/search?field=...`). Only a custom select view that builds the URL itself needs changing.

**New**
* [Platinum](../customization/themes.md) is the built-in theme (cool greys with a teal accent, replacing orange), and the default [app icon](./global_config.md#app-icon) is the "Ir" mark (`config.IridiumMark`).
* [Badges](../tables/columns/badge.md#variant) come in `BadgeSuccess`, `BadgeWarning` and `BadgeInfo` too.

**Fixed**
* Signing in clears the table searches and filters saved in that browser, like signing out does.
* Duplicating a repeater row copies only the fields the user can change.
* Calling `RowActions`, `HeaderActions` (and the other action builders) again removes the replaced actions' routes too.
* A row whose click URL is a `javascript:` URL isn't clickable, chart labels are shown as text rather than HTML, and stored files aren't kept by shared caches.
* Plenty of security hardening from an audit; none of it should need changes to your app.

### v0.1.0-alpha.21
_November 9, 2026_

* [Registered assets](../customization/assets.md#other-files) get URLs that change with their content (`?v=<hash>`), cached for a year, so a deploy reaches browsers on their next page load.

### v0.1.0-alpha.20
_November 5, 2026_

**New**
* A [key value](../forms/components/fields/key_value.md) field (`FormKeyValue`) edits a list of string pairs, saved into a `[]Pair` on your model.
* [Display fields](../forms/components/display/index.md) (`DisplayText`, `DisplayBadge`, `DisplayIcon`, `DisplayImage`, `DisplayColor`, `DisplayKeyValue` and `DisplayRepeater`) show a record's values in place of inputs. A view page is now a form of display fields.
* `make:resource`'s `view.go` holds a `Details` form for display fields, where the view page used to be the edit form with every input disabled. `Form` is for the create and edit pages only.
* Each user can pick where their [toasts](../notifications/index.md#position) show (`user.NotificationPositionProvider`).
* [Error pages](../advanced/overriding/static_views.md#error-pages) have a button back to the panel; `middleware.ErrorPagesWithHome` points it elsewhere.

**Fixed**
* Saving a repeater with no rows keeps the record's empty list, where it used to come back `nil` (and a JSON column stored `null` instead of `[]`).
* A panel page's header actions stay on one row at the right, and the user menu centres a name without a description.

### v0.1.0-alpha.19
_November 3, 2026_

**Fixed**
* In the dark theme, the first chart series and stat icons take the primary colour, like they do in the light theme. Chart colours 3 and 5 changed to blue and yellow so they stand apart from it.
* A [row tint](../tables/index.md#row-styling) or badge colour that isn't a plain hex colour (`rgb()`, `oklch()`, `color-mix()`, `var()`, ...) keeps the theme's text colour, so a translucent tint stays readable in dark mode.
* Narrow tables (a table widget, a phone) stack their title and description, the page-size select no longer sits on the paginator, and a [live table](../tables/live.md) with nothing else in its top bar shows its pause toggle in the title or footer instead of an empty bar.
* A table widget is drawn in one card, a radio field's label lines up like every other field's, and a footer with one record says "Total: 1 record".

### v0.1.0-alpha.18
_October 28, 2026_

**New**
* [`ClickHiddenFn` and `DoubleClickHiddenFn`](../tables/index.md#click) turn a table's click or double-click off on some rows.
* [`MaxParallelUploads`](../forms/components/fields/file_upload.md#max-parallel-uploads) sets how many files a file upload sends at once.

**Fixed**
* Files uploaded together can no longer slip past the [temporary limits](../forms/components/fields/file_upload.md#temp-max-file-count).
* The file upload no longer shows a download icon beside each file (it didn't work).
* Infinite tables are capped in height before they first paint, rows no longer fade in, and a large toast stack collapses smoothly.

### v0.1.0-alpha.17
_October 26, 2026_

<Badge type="danger" text="Breaking" />

Most of this release is compile-time work: much less of Iridium is compiled and linked once per model, so apps with many models build faster and smaller. Apps using the builders and generated aliases shouldn't need to change, but code reaching into Iridium's internals may:
* `table.TableInstance`, `table.TableRowInstance` and `widget/table.TableWidgetInstance` lost their type parameter. Their [view overrides](../advanced/overriding/component_views.md#tables) now apply to every model's tables; an override for one model's column or tab filter still applies to that model only.
* A table widget for a model with no table page of its own no longer needs `batch.RegisterUserType`.
* `panel.PanelPageResolvable` and `panel.NewPanelPage` lost their model type parameter.
* Field builders lost their internal getters and setters (`GetName`, `GetDataPath`, `SetFormRoute`, `GetAfterStateUpdated`, ...). Read a field's name and place from `f.FieldNode()`. On a field type of your own, Iridium now only calls `FieldNode()`, `Resolve` and `Copy` (plus the state and layout interfaces it implements): a hook getter you define still compiles but is never asked, so set it with the field's builders instead.

**New**
* [`iridium prune:aliases`](./code_gen.md#pruning-unused-helpers) removes the generated helpers nothing in your module uses, so it compiles faster (a cold build of one real app went from about 143s to 55s). `go generate` brings them back.

### v0.1.0-alpha.16
_October 21, 2026_

**Fixed**
* A range [time filter or field](../tables/filters/time.md#range) closed after picking one day sends a range of that day, instead of nothing.
* Selecting text in a modal, the confirmation dialog or the notification centre and releasing past its edge no longer closes it.

### v0.1.0-alpha.15
_October 21, 2026_

<Badge type="danger" text="Breaking" />

* A page whose `CanAccess` refuses the user [leaves their sidebar and page tabs](../pages/common_methods.md#access), along with what's beneath it, instead of showing greyed out. Call `ShowDeniedNavigation()` on the panel (or on one page, group or resource) to keep showing denied entries greyed out.

**New**
* `CanAccess` on [navigation groups and resources](../panels/index.md#access) guards every page beneath them. The checks stack with the pages' own.
* [`SingleLine`](../forms/components/fields/select.md#single-line) keeps a multiple select's badges on one row that scrolls sideways, on form selects and [select filters](../tables/filters/select.md#single-line).
* [Tab filters](../tables/filters/tabs.md#label-description): `Label("")` shows no label above the tabs.

**Fixed**
* Field tooltips open above modals instead of being cut off by them, and work on touch screens.

### v0.1.0-alpha.14
_October 19, 2026_

<Badge type="danger" text="Breaking" />

* Iridium's cookie names come from the new [`CookiePrefix`](./global_config.md#cookie-prefix) (default `ir-`), so two apps on one host no longer sign each other out. The `ctxkeys.AuthSessionID`, `AnonSessionID`, `CSRFSession` and `FormBindingID` constants and `globals.CookieName` are gone: read the names with `cfg.SessionCookieName()`, `CSRFCookieName()` and `AnonCookieName()`. The default names are unchanged.

### v0.1.0-alpha.13 and v0.1.0-alpha.12
_October 19, 2026_

* A multi-value field (a multiple select, say) inside a [repeater](../forms/components/layouts/repeater.md) row is filled with its saved values.

### v0.1.0-alpha.11
_October 14, 2026_

* An untouched empty [password](../forms/components/fields/text.md#visual-password) no longer shows a validation error when another field updates live.

### v0.1.0-alpha.10
_October 14, 2026_

**New**
* [Rolling sessions](../authentication/logins/user_auth.md#keeping-active-users-signed-in): the opt-in `middleware.RefreshSession` keeps active users signed in, up to `AbsoluteMax` (24 hours by default).
* Tables move with [Page Up, Page Down, Home and End](../tables/index.md#keyboard).
* The header checkbox explains itself with a *Select visible rows* tooltip.

**Fixed**
* The submit spinner shows for every save, from the moment it's clicked, including a wizard's Submit and a save waiting on a live update.
* The [confirmation dialog](../actions/index.md#requires-confirmation) opens on its confirm button, so <kbd>Enter</kbd> confirms instead of cancelling.
* Row checkboxes stay on their records after a table refresh.
* Smaller polish: tab panels and wizard steps appear without a transition, the colour picker and the page-size select line up with the other inputs.

### v0.1.0-alpha.9
_October 13, 2026_

The last of the docs rewrite's open questions, decided.

<Badge type="danger" text="Breaking" />

* A [custom field](../forms/components/fields/custom.md) whose component sends nothing under its name keeps its stored value, instead of the form being refused. `ClearWhenOmitted()` empties it instead.
* A [colour field](../forms/components/fields/color.md) can be empty: it shows no colour and posts nothing, and a clear button empties a picked colour.
* A [wizard](../forms/components/layouts/wizard.md#grid-columns) step lays its fields out in a grid, like a tab: set `SchemaColumns` on the step, and `ColumnSpan` on its fields.
* Removed, since nothing is deprecated before a public release: `NavSideFullyCollapsible`, the pages' `Breadcrumbs`/`BreadcrumbsFn`, the view names nothing rendered, the duplicate resolver names (use `FormPanelPageResolver`, `FormResolverLive` and `FormResolverAction`), the layouts' `ColumnsFixed` (use `ColumnSpanFixed`), the chart concrete's `Options`, and the translations of rules Iridium doesn't have.

**New**
* [LiveOnBlur](../forms/reactivity.md#liveonblur): a field you type into sends its change when the user leaves it.
* `ColumnSpanFullFn` on [fields](../forms/components/fields/index.md#columnspanfull) and [layouts](../forms/components/layouts/index.md#columnspanfull).
* [NotRegex](../forms/validation.md#not-regex) and `NotRegexFn`.
* The generated aliases include `FormWizard` and `WizardStep`.

**Documented**
* `middleware.Lang` goes before `middleware.Spa` in `PanelMiddleware`, see [translations](../customization/translations.md#per-reader-language).

### v0.1.0-alpha.8
_October 12, 2026_

<Badge type="danger" text="Breaking" />

* An action's [attributes](../actions/index.md#attributes-client-side) now win over the ones Iridium sets to run it (`hx-post`, `hx-swap`, a link's `href` and `target`), the same way a field's already did. If you set one of those on an action by accident, it now changes what the button does.

### v0.1.0-alpha.7
_October 12, 2026_

Fixes from rewriting these docs: we tried every example on these pages, and we fixed nearly everything that didn't do what it said.

<Badge type="danger" text="Breaking" />

* Resources have no `Driver` or `DriverFn` any more (nothing read them, and a `DriverFn` that scoped rows scoped nothing). Delete them; each page's [table](../tables/data_source.md) and [form](../forms/index.md) takes the driver. `make:resource` no longer writes one.
* Policies are called explicitly instead of by method name, which also stops them bloating your binary: build one with `policy.For[Model]().Ability("view", p.View)`, or implement `policy.Policy` (`Authorize(ctx, ability, args...)`). `Before`/`After` methods become `BeforeFn`/`AfterFn`.
* A select or radio group's `MultipleFn` gives the field a `[]string` value, as `Multiple()` does, so typed callbacks set after it take `[]string`.
* `Set`, `SetArr` and the generated `Set[T]` return an error, and change nothing, for a value the field can't hold. Handle the error, and regenerate your [aliases](./code_gen.md).
* `TableDefinition.DefaultFilters()` returns `map[string]any`: a multiple filter's defaults are a `[]string`.
* A [range time filter](../tables/filters/time.md#range) sends its two dates as two values. In your own `WithFilter`, read them with `filter.Range()` instead of splitting the text.
* Tab filters render in the field wrapper (label, description, tooltip) and get `Disabled` and `Attributes`; a custom tab filter view implements the new methods.
* `NewColumn` makes a column that isn't sortable until you say so, and columns lose `WidthStr`/`GetWidth`, which nothing read.
* A `class` in `Attributes(...)` now joins the element's own classes instead of being ignored, so check the look of anything you gave a class. An `x-data` in the attributes of a table, card, repeater, tab container or wizard is dropped (and asserts).
* The sidebar and page tabs follow the order you register things in. An entry without a `NavigationOrder` sits at 1000, and entries of the same order keep their registration order instead of sorting by name. See [Panel items](../panels/index.md#panel-items).
* Time-only values are clocks on 0000-01-01 in UTC. Read them with `t.Clock()`.
* Fields on a slice's positions (`Tags[0]`, `Tags[1]`, ...) save one element per position, so switches left off save `false` instead of shortening the slice.
* A toast with `TimeoutMs(0)` stays until it's dismissed.
* Every widget's slug starts with `/`, so chart and stats widgets sit beneath their page's route.
* The `ContentTop` and `ContentBottom` hooks render around each page instead of in the shell, so they survive navigation. A custom page view renders them itself.
* Colour fields lose the string rules that can't tell colours apart (`Alpha`, `Uppercase`, `ExactLength`, ...).
* Smaller ones: a tab container's `Label` is shown, and its tab ids are plain and unique; a standalone `TablePage` is a whole document; `FileUploadResolvable.FilePondDriver` is nil until used (call `GetFilePondDriver()`); a logger installed with `SetLogger` only gets the levels `InternalLogLevel` allows; a translator's fallback locale is kept.

**Behaviour changes**

* [Standalone pages](../pages/index.md#standalone-pages) get their panel's notification stream and a `#content`, so toasts, `ctx.Reload` and the reload after a save work there. `RegisterExternalPages` serves its pages again.
* The theme is set before the page paints, and follows your user's system (light or dark) until they pick one.
* `InputDebounceMs`, your app's name, description and icon, and the file storage paths are read when they're used, so they apply to things you built before `NewIridiumApp` too. Before `NewIridiumApp` runs, internal asserts are off.
* A table's filters are checked against its driver when the table registers: a filter the driver can't apply stops your app in development.
* A table's header actions receive its current search, filters, sort and page; row actions get their `RowIndex`; bulk actions can `RefreshTable()`.
* A filter's `DefaultValueArr` applies every value, not just the first.
* `ctx.Halt` from a live field re-renders the form instead of answering an error; `HardReload` from an action reloads the page it was clicked on.
* A toast sent after its request ended (from a goroutine) still renders.
* Calling `Callback` twice on an action replaces the first instead of panicking.
* A field callback reading its own raw value gets its current value instead of crashing the server.

**New**

* Actions can be links: `URL`, `URLFn` and `OpenInNewTab`. See [Links](../actions/index.md#links).
* `bootstrap.OverrideView`, `OverrideStaticView` and `OverrideResolver` win whenever you call them, and `ViewFor`, `StaticViewFor` and `ResolverFor` hand you the view you replaced, to wrap it. See [overriding](../advanced/overriding/index.md).
* Columns get `Relationship(name)`; layouts get `ColumnSpanFixed`; uploads get `CaptureMode`; text filters take `Clearable(false)`; form selects and select columns take `NoScroll()`.
* A colour field shows and compares its colour as the browser keeps it (`#rrggbb`, lower case), and a read-only one doesn't open its picker.
* Wizards: Enter moves to the next step instead of submitting, markers reopen steps, disabled steps are skipped, and the last step has one Submit, labelled like the form's.
* Row action tooltips open above the table's sticky header.
* Many smaller fixes: upload `Deletable` and `Visibility`, `NoImplicitRules`, number inputs on integer fields, date rules and pickers with times, repeater cards that collapse, multi-series charts, and more.

### v0.1.0-alpha.6
_October 11, 2026_
* Table filters get `DefaultValueFn` and `DefaultValueArrFn`, and time filters `MinDateFn`, `MaxDateFn` and `WhitelistDatesFn`. They run on every request,
  so a default of "today" stays today in a long-running server. See [Default Value](../tables/filters/index.md#default-value) and [time filter bounds](../tables/filters/time.md#min-max-date).
* A table's [`DriverFn`](../tables/data_source.md#driverfn) now runs after your filters' defaults are applied, so on a first visit it sees a filter's default as if your user picked it.
* A time filter's picker shows its current value (its default, or a date from a shared link) instead of rendering empty.
* Table, form, record and custom pages leave a gap between [header widgets](../widgets/index.md#adding-widgets-to-a-page) and the content below them.

### v0.1.0-alpha.5
_October 6, 2026_
* [`LogoutUser`](../authentication/logins/user_auth.md#signing-out) sends the user to your panel's login page instead of reloading the current one.
* An unknown URL inside a panel (a 404 or 405 from the router) now goes through your panel's middleware, so it gets your panel's [error pages](../advanced/overriding/static_views.md#error-pages).
* Small visual fixes: compact toolbar filters are centred, and stacked toasts are clipped neatly behind the front one.

### v0.1.0-alpha.4
_October 5, 2026_

The big one: a long hardening pass over the whole framework. Read this one carefully if you're coming from alpha.3 or earlier.

<Badge type="danger" text="Breaking" />

* Iridium defaults to production settings. Only an `AppEnv` of `development`, `dev`, `local` or `test` relaxes the defaults; anything else,
  **unset included**, gets production settings (Secure cookies, cached assets, HSTS, asserts off, login throttling). Set `AppEnv` to `"development"` for local work. See [Environment](./global_config.md#environment).
* The app refuses to start unless `AppKey` decodes to at least 32 bytes and `AppEncryptionKey` to exactly 32. See [Keys](./global_config.md#keys).
* The default upload folders moved from `./test_files/storage` and `./test_files/tmp` to `./storage/files` and `./storage/tmp`.
  Move your files, or set the old paths in your [config](./global_config.md#file-storage-paths).
* Widget builders are named like the rest of the API: `SetName`/`SetNameFn` (and the chart's `WidgetName`/`WidgetNameFn`) are now
  `Label`/`LabelFn`, `SetHidden`/`SetHiddenFn` are `Hidden`/`HiddenFn` (with `Visible`/`VisibleFn`), and `SetLazyLoad` is gone. See [widgets](../widgets/index.md#common-methods).
* `Panel.Widgets` is removed (nothing ever rendered those widgets). List widgets in a page's `HeaderWidgets` or `FooterWidgets` instead.
* Layouts' `Attributes` and `AttributesFn` take `templ.Attributes`. A map literal still compiles; a callback declared to return `map[string]any` has to return `templ.Attributes`.
* A table's `PerPageFn` and `PaginationStyleFn` take a column context callback, and a column's `CellAttributesFn` a table cell context callback.
  (The old signatures were refused at runtime anyway.)
* The `Button` block renders `type="button"` unless you give it a type. If you built a submit button from it, set `type="submit"` in its attributes.
* `Rules(...)` adds to a field's rules instead of replacing them, so a rule set earlier in the chain (like `Email()`) now stays on the field.
* Removed: the form's unused `FooterActions` field and `Shortcut.ToJavaScript`. Iridium's request-context keys have their own type (`ctxkeys.Key`), so
  reading them with a plain string key no longer works.
* Outside development, a busy port makes `Serve` return an error instead of quietly moving to the next port.

**Behaviour changes**

* A [`Halt`](../forms/index.md#halt) returned from `BeforeAction`, `Action` or `AfterAction` answers like a failed validation (a `422`): the form re-renders with the user's input kept, instead of a `500`.
* Date-only [time fields](../forms/components/fields/time.md) hold a calendar date, stored as midnight UTC whatever the zones, and `MinDate`/`MaxDate` compare dates, so `MinDate(time.Now())` allows today.
  Time-only values are stored on year 0, so midnight is no longer read as "no value".
* [Text inputs](../forms/components/fields/text.md#max-length) have no default maximum length (it was 100 characters).
* An action whose [`Can`](../actions/index.md#authorization) refuses the request has its button hidden, not just its route refused (bulk actions excepted).
* Active filter chips show the [filter's label](../tables/filters/index.md#active-filters) instead of its key.
* A table's first `PerPage` option is its default page size (it was always 10). See [pagination](../tables/index.md#pagination).
* Upload fields have no storage folder size limit by default (it was 100 MB, shared app-wide). See [Storage Max Dir Size](../forms/components/fields/file_upload.md#storage-max-dir-size).
* A [colour field](../forms/components/fields/color.md) only accepts `#rrggbb` values.
* A hidden browser tab closes its SSE stream and refreshes its live tables and forms when it's shown again; bursts of refreshes are sent once. See [SSE](../forms/sse.md#what-a-refresh-does) and [notifications](../notifications/index.md#how-notifications-reach-the-browser).
* Calling `CanAccess` more than once adds checks instead of replacing the earlier one.
* `LoginUser` limits failed sign-ins and concurrent password checks outside development. See [Login Throttle](./global_config.md#login-throttle).
* `SecurityHeadersMiddleware` only sends its Content-Security-Policy in CSPMode, the new `SecurityHeaders` sends the other security headers without one, and HSTS no longer
  includes subdomains or preload by default. See [security](../security.md#secure-headers).
* Stored uploads are served as downloads unless they're images, PDFs or plain text.
* `gormdriver.Get` builds a new driver on every call, so a scope set on one table no longer leaks into another; `SetGlobalDB` alone sets its database. See the [GORM driver](../drivers/data/gorm.md#global-queries).

**New**

* Config options: [`NotificationPosition`](./global_config.md#notification-position), [`ReadTimeout`](./global_config.md#read-timeout), [`TrustedProxies`](./global_config.md#trusted-proxies),
  [`LoginThrottle`](./global_config.md#login-throttle), [`StrictTransportSecurity`](./global_config.md#strict-transport-security) and [`BulkActionMaxSelection`](./global_config.md#bulk-action-max-selection).
* Stats, table and form widgets show their `Label` as a heading.
* Table pages register their model's table views themselves, so a table page works without an explicit registration call.
* Bulk actions load their selected rows in one query with the built-in drivers. See [custom drivers](../drivers/data/custom.md#building-on-a-built-in-driver) if yours embeds one.
* Accessibility work: toasts are announced to screen readers, labels and validation messages are tied to their controls, icon-only buttons are named, and the page title names the page.
* Hundreds of smaller fixes across forms, repeaters, uploads, validation rules, tables, shortcuts and the CLI's scaffolding.

### v0.1.0-alpha.3
_September 25, 2026_
* A form whose custom `Action` succeeds is left clean, so your users don't get an unsaved-changes warning afterwards.
* Fixes for forms that stayed stuck "saving", the loading bar, and a disabled date picker losing its value.

### v0.1.0-alpha.2
_September 25, 2026_
* `Serve` returns an error instead of exiting the process when the server can't start. Check it: `log.Fatal(app.Serve(mux))`.
* A new default theme (sunset orange), with `--success`, `--warning` and `--info` colour tokens. See [theming](../customization/themes.md).
* Text columns get [`Numeric`](../tables/columns/text.md#numeric): right-aligned figures with your user's thousands separator.
* The panel's [SSE](../panels/index.md#sse) stream sits behind the panel's middleware, so anonymous clients no longer receive broadcasts.
* Navigating to another panel does a full page load, so the old panel's sidebar and theme don't stick around.
* Fixes: `StartCollapsed` on cards, wizards open the step holding a validation error, hidden tabs and widgets stay hidden, a failing widget no longer breaks its page,
  the slice driver assigns IDs to new rows with a zero integer ID (and refuses duplicates), and a table left past its last page shows the last page.

### v0.1.0-alpha.1
_September 22, 2026_

The first tagged alpha: panels, resources, forms, tables, widgets, actions, notifications, the slice and GORM drivers, and the `iridium` CLI.
