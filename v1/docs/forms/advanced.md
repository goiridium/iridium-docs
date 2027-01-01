# How Forms Work
This page is for the curious. You don't need any of it to build forms, but it explains what Iridium does with each request, and why a form refuses some of them.

## The Three Requests
A form goes through three kinds of request, each running its own [lifecycle](./index.md#form-lifecycle-hooks):

1. **Load.** A `GET` of the form's route. Iridium loads the record (through the driver or your `FillModel`), fills the fields, renders the form, and seals its state into a token.
2. **Live.** A `POST` to the form's live route, sent when a [`Live`](./reactivity.md#live) field changes. Iridium runs the field's hooks, such as `AfterStateUpdated`, and answers with the re-rendered form, which htmx morphs into the page.
3. **Submit.** A `POST` to the form's action route. Iridium validates every field, runs your action hooks, saves, and answers with the next page or the re-rendered form.

A file upload and a remote-search select have small routes of their own beneath the form's route. They open the form's token too, with the same checks on what it's bound to.

## The Form's State
Iridium doesn't keep a form's draft on the server between requests. Each render puts the whole draft in a hidden `_iridium_state` field, as a token:

* **Encrypted.** The token is sealed with XChaCha20-Poly1305 under a key derived (with HKDF-SHA256) from your `AppEncryptionKey`, which is never used directly. The browser can't read or change anything inside it.
* **Bound.** The token is tied to the form, its route values, its panel, its operation (`create`, `edit`, `view`), its record, the signed-in user and the browser's session. A token taken from one of these doesn't open for another: it can't be replayed against a different record, by a different user, or while its user is signed out. It opens again once the same user [signs back in](../authentication/logins/user_auth.md#when-a-session-ends) on that browser.
* **Short-lived.** Every response issues a fresh token, valid for `FormStateTokenLifetime` (8 hours by default). A form can be kept going that way for at most `FormStateDraftLifetime` (24 hours) from its first render.

Because the state travels with the form, any instance of your app can serve any request, as long as every instance shares the same keys. See [Deployment](../deployment/index.md).

The token holds more than the values. It records the controls the render gave the browser (which fields, which of them the user may edit) and the order and identity of each [repeater](./components/layouts/repeater.md)'s rows.

## Why It Works This Way
A form's draft has to live somewhere between requests. There are three places it could go, and each has a problem:

* **In the page, as plain form fields.** The browser only sends the inputs that are on the page. When a field is hidden (by its `HiddenFn`, a collapsed section, a wizard step that isn't shown), its input leaves the page, and its value goes with it. A user who hides a field and shows it again would find it empty, and a submit couldn't tell "left empty" from "wasn't on the page". The browser could also send any value it likes for a field it was never shown.
* **On the server, in memory or a database.** The draft survives, but every open form then costs your server storage that has to be cleaned up, and every instance of your app has to share it.
* **In the page, sealed.** This is what Iridium does. The whole draft travels with the form, encrypted, so nothing is stored on your server and any instance can serve any request.

Sealing the draft brings these guarantees:
* A field that leaves the page keeps its value in the draft, and shows it again when it comes back.
* A disabled or read-only field can't be changed by a crafted request: its value comes from the draft, and a request that changes it is refused.
* A submit is checked against the exact form the user was shown.

## What a Request Goes Through
A live request and a submit go through the same steps before any of your code runs:

1. **Open the token.** Iridium checks the token's seal, its expiry, and that it's bound to this form, record, user and session.
2. **Check the submission against the render.** The browser sends every control the form rendered. Iridium refuses a control the form didn't render, an editable field that sent nothing, several values for a single-value field, and a read-only field whose value changed.
3. **Apply repeater changes.** Adding, removing, moving or duplicating a repeater row travels in a separate `_iridium_meta` field, as a command naming the row. Iridium checks each command against the repeater's current settings (can rows be added here, has the limit been reached) before applying it.
4. **Resolve the form again.** The form's definition is built afresh for this request, so access checks, `Disabled`, each field's visibility and a select's options reflect who the user is now, not when the form was shown. See [What a submit checks](./index.md#what-a-submit-checks).

Only then does the lifecycle run: your hooks, the [validation](./validation.md) rules, and on a submit, your action. The response carries the re-rendered form (or a redirect) and the next token.

When a check fails, Iridium refuses the whole request, and the user sees "This form can no longer be continued. Reload it to continue." Iridium logs the reason at the `debug` level; [Troubleshooting](../troubleshooting.md#this-form-can-no-longer-be-continued-reload-it-to-continue) explains each one.

## Configuration
These [config](../getting-started/global_config.md) fields tune form state. The defaults suit most apps.

| Field | Default | What it does |
|---|---|---|
| `FormStateTokenLifetime` | 8 hours | How long each token is valid. A form idle for longer has to be reloaded |
| `FormStateDraftLifetime` | 24 hours | How long a form can be kept going in all, however active it is. Must be at least `FormStateTokenLifetime` |
| `FormStateLimits` | `formstate.DefaultLimits()` | Caps on the token's size, the number of fields and values, repeater rows, and so on. A person whose form goes over a limit is told "This form holds too much. Shorten or remove some of it and try again.", and your log names the limit. A value over `MaxStringBytes` (64 KB) that a browser sends is refused on its field instead, and the rest of the form is kept. A longer text that a record already holds counts only towards `MaxPlaintextBytes` (768 KB), which bounds all of a form's values together |
| `FormStateKeyID` | `"app"` | The name of the current key, written into each token |
| `FormStatePreviousKeys` | none | Up to two older keys (`formstate.Key{ID, Material}`), each with its own ID and 32 bytes of key material, whose tokens still open while you rotate keys. New tokens always use the current key |

When you raise `MaxStringBytes` for [long texts](./components/fields/text_area.md#max-length), raise the limits on the whole form with it if a form holds several: `MaxPlaintextBytes` (768 KB), and `MaxEncodedTokenBytes` (1 MB), which has to be at least a third more than that.

## Testing Against It
A test that posts to a form has to send the `_iridium_state` it was given, untouched, with every field the form rendered. See [Testing](../testing.md).
