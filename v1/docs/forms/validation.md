# Validation
Iridium renders on the server, so validation is written once, in Go, and runs on the server for requests like submitting your form or a live request.

When a rule fails, its message is shown under the field and the form isn't submitted. The message stays until the field is fixed, even while your user edits other fields. Every demo on this page is
live, so go ahead and try to break them.

### Directly Accessible
Many rules are methods on the form elements themselves.

Some rules are [General](#general) and are shared by all form components, while others are more specific. String rules
like `Ascii` only exist on fields that hold text (`FormInput`, `FormTextArea`, `FormSelect`):

<<< @/sandbox/validation/validation.go#direct{go}

:::info Conditional rules
To apply a rule only some of the time, use its `Fn` variant, such as [RequiredFn](#requiredfn). For anything the built-in rules don't cover, use `Regex`/`NotRegex`, [Same](#same), or a [custom rule](#custom-rules).
:::

### Rules List
All form elements also have a `Rules` method, which takes a list of rules for greater control:

<<< @/sandbox/validation/validation.go#rules-list{go}

<IridiumDemo id="validation-basics" />

`Rules` accepts any rule from the `github.com/goiridium/iridium/core/rules` package, including ones that have no method
on the field itself (like `rules.URL("ftp")`, `rules.HexColor()` or `rules.Date()`). You can call it as many times as
you like; each call adds to the rules already on the field.

### Rule Callbacks
Rules also have callback variants. These share the same name as fixed rules, but have a suffix of `Fn`.

Rules without arguments (`RequiredFn`, `EmailFn`, `AlphaFn`, ...) take a function returning a `bool`, which decides
whether the rule runs on this request.

Rules with arguments expect a function that returns the same values as their fixed version's arguments, in addition to a
trailing `run` bool that indicates whether or not to run the rule.

An example illustrates this best:

<<< @/sandbox/validation/validation.go#rule-callbacks{go}

<IridiumDemo id="validation-rule-callbacks" />

### Dynamic Rule Sets
If the rules a field needs depend on the request, `RulesFn` builds them per request. They run alongside the field's other rules:

<<< @/sandbox/validation/validation.go#rules-fn{go}

<IridiumDemo id="validation-rules-fn" />

## Value Arrays
All field values are held behind the scenes as `[]string`. For example, a form input set to the word "Hello" will
have its value contained as `[]string{"Hello"}`.

Rules iterate through these string arrays and check each individual string value.

### Example
Imagine the form submission data as:

<<< @/sandbox/validation/snippets.go#value-arrays-data{go}

Since "Joe" is no more than 5 characters, this will pass validation.

<<< @/sandbox/validation/snippets.go#value-arrays-rule{go}

If you have a multi-value input that expects many values (like a Select box), its rules apply to all options, and if
any value fails, it fails validation for that field.

:::tip Empty values
Most rules skip empty values, so `Email()` on its own accepts an empty field. Add [Required](#required) when a
value has to be there.
:::

## Implicit Rules
When you configure a form input, Iridium often applies a matching server-side rule on your behalf, so you can't forget
to validate what that configuration allows.

### Integer Example
`Integer` not only sets the `<input/>` type to `number` (with a step of 1), but automatically applies the `Integer`
rule on your behalf.

<<< @/sandbox/validation/validation.go#implicit-integer{go}

### Options Example
`OptionsUnordered` applies the `In` rule automatically to ensure the only accepted values
server-side are either `engineer` or `lawyer`.

<<< @/sandbox/validation/validation.go#implicit-options{go}

### URL Example
Browsers accept `javascript:` and `data:` links in a `url` input. `URL` adds the `URL` rule, which only accepts
absolute `http` and `https` links.

<<< @/sandbox/validation/validation.go#implicit-url{go}

<IridiumDemo id="validation-implicit" :min-height="300" />

### Which methods have implicit rules?
The field pages mention implicit rules where they apply. Here's what each field adds on its own:

| Field | Implicit rules |
|---|---|
| Every field | `Required` when the field is marked `Required()` / `RequiredFn` |
| `FormInput` (text types) | `MinLength` / `MaxLength` when you set them (`LengthBetween` when you set both). A text input has no length limit by default |
| `FormInput().Email()` | `Email` |
| `FormInput().URL()` | `URL` (http and https only) |
| `FormInput().Pattern(p)` | `Regex`, matched against the whole value like the browser does |
| `FormInput().Number()` / `Float()` | `Numeric`, `NumberBetween(MinValue, MaxValue)`, and `Step` + `Decimals` from `NumericStep` (0.01 by default). On an integer model field, `Number()` has `Integer`'s rules |
| `FormInput().Integer()` | `Integer`. A value that passes it is then checked with `NumberBetween(MinValue, MaxValue)` and `Step`, from `NumericStep` (1 by default) |
| `FormTextArea` | `Single`, plus `MinLength` / `MaxLength` when you set them |
| `FormSelect` | `In` (the options' keys), `NotIn` (any `DisabledOptions`), `Single`. The messages name the options by their labels, and [say so](./components/fields/select.md#when-an-option-is-gone) when a stored option is gone |
| `FormSelect().Multiple()` | `In`, `NotIn`, and `ArrayCountBetween(Min, Max)`. `Min` is 1 unless the select is `Nullable()`; `Max` defaults to the number of options |
| `FormRadio` | `In` (the options' keys), and `Single` unless it's `Multiple()` |
| `FormSwitch` | `Single`, `Boolean` |
| `FormTime` | `DateTime`, `Single` in single mode, and `TimeBeforeOrEqual` / `TimeAfterOrEqual` / `TimeInDates` / `HourIncrement` / `MinuteIncrement` from `MaxDate`, `MinDate`, `WhitelistDates`, `HourIncrement` and `MinuteIncrement`. A date picker's bounds are compared as dates, a time only picker's as clocks ([more](./components/fields/time.md#min-max-date)) |
| `FormRange` | `Single`, `NumberBetween(Min, Max)`, and `Step` counted from `Min` |
| `FormColorPicker` | `HexColor` (`#` and six hex digits) |
| `FormFileUpload` | `ArrayMaxCount(StorageMaxFileCount)`, plus the upload limits on the [file upload](./components/fields/file_upload.md) page |

:::danger No Implicit Rules
If a check isn't listed above as implicit, it is your responsibility as the developer to write a [custom rule](#custom-rules) to ensure it's server-side validated.
:::

### Disable Implicit Rules
To disable these implicit rules, call `NoImplicitRules` on your form element.

Your rules and custom rules will still be applied, but all *implicit* rules will be skipped. `Required()` and `RequiredFn` still apply, since they add a rule of their own.

<<< @/sandbox/validation/snippets.go#no-implicit{go}

It works wherever you call it in the chain, before or after the methods that add implicit rules.

## General
General rules are shared by all form components, and are methods on nearly all of them.
`FormFileUpload` has `Required`, `Prohibited`, `Prohibits`, `In`, `NotIn` and `Same`, `FormCustom` only has `Required`,
`Rules`, `RulesFn` and `ValidateFn`, and on `FormTime`, `Single()` picks the picker's mode rather than adding a rule.

Disabled and read-only fields skip their rules, since users can't edit them. The exceptions are a read-only field marked `Dehydrated`, whose value is saved,
and the locked fields of repeater rows, which still run their rules when the row is saved.

### Required
Ensures that:
1. The length of the value array for this field is > 0
2. No value is empty, or only whitespace

It also shows the red asterisk next to the field's label. `FormInput("Name").Required()`

### RequiredFn
To make a field required only some of the time, use `RequiredFn` and read the other field with `ctx.GetAs`. Make the
other field `Live()` if you'd like the asterisk to follow along as the user types.

<<< @/sandbox/validation/validation.go#required-fn{go}

<IridiumDemo id="validation-required-fn" />

Every rule without arguments has the same kind of `Fn` variant, so `AcceptedFn`, `ProhibitedFn`, `EmailFn` and friends
work the same way.

### Prohibited
Field must either be a length of zero, or contain only empty (or whitespace) strings: `FormInput("Name").Prohibited()`

### Prohibits
Mutual exclusion helper: if this field is present (non-empty), the "other" field must be empty. The error shows on the
field with the rule, and names the other field by its label.

<<< @/sandbox/validation/validation.go#prohibits{go}

<IridiumDemo id="validation-prohibits" />

### Single
Fails if more than one value is submitted. Most single-value fields already apply it [implicitly](#which-methods-have-implicit-rules).

### Is
Fails unless the submitted values are exactly the ones you expect, e.g. `Is([]string{"draft"})`.

### Unique
Refuses a value that another record already has, with "This value is already taken":

<<< @/sandbox/validation/snippets.go#unique{go}

`FormInput`, `FormTextArea`, `FormSelect`, `FormRadio`, `FormRange` and `FormColorPicker` have it. It looks for the value through the form's [driver](../drivers/data/index.md), so only among the records that driver sees: with a driver
[scoped](../drivers/data/index.md#scoping-rows) to a tenant, two tenants can use the same value. The record being edited doesn't count, and an empty value passes. It looks on every save, and when a live update brings a new value.

Text is compared the way your database compares it: SQLite and Postgres tell `Ada@example.com` from `ada@example.com`, while MySQL usually doesn't. If they should count as one, [lower-case the value first](./index.md#mutatestatebeforevalidation).

:::warning Keep your unique index
Two people can save the same value at the same moment, and a record outside the driver's scope isn't seen. `Unique` tells your users what's wrong, but only the column's unique index in your database keeps the values apart.
Without `Unique`, that index's refusal reads "An unexpected error occurred".
:::

The field must be a column of the form's model that holds one text, number or boolean, and the form needs a driver. Otherwise your app panics when it starts, with the reason. For anything else
(two columns that are unique together, a value in a repeater's rows), write a [custom rule](#custom-rules).

### Max Length
Ensures all values have lengths below or at the max length `N`. Lengths are counted in characters, not bytes.

On `FormInput` and `FormTextArea`, `MaxLength(N)` also sets the HTML `maxlength` attribute. On the other fields it's
just the rule.

### Min Length
Ensures all values have lengths above or at the min length `N`. Like `MaxLength`, it sets the HTML `minlength`
attribute on `FormInput` and `FormTextArea`.

### Exact Length
Ensures all values have lengths `N`.

### Length Between
Ensures all values are between `N` & `M` inclusive.

<<< @/sandbox/validation/validation.go#lengths{go}

<IridiumDemo id="validation-lengths" />

### Bail
When validating, all rules are run sequentially, and then all errors are reported back.

To stop at the first rule that fails, use `Bail`:

<<< @/sandbox/validation/validation.go#bail{go}

<IridiumDemo id="validation-bail" />

*`Bail` is only accessible when using the [Rules](#rules-list) method. Implicit rules still run after it.*

## Arrays
The following rules deal with the `[]string` array directly, and are used for multi-value
fields like `FormSelect` and `FormRadio`.

<<< @/sandbox/validation/validation.go#arrays{go}

<IridiumDemo id="validation-arrays" :min-height="260" />

### Array Contains
Passes if any submitted value equals the provided needle (exact string match): `ArrayContains("go")`

### Array Doesn't Contain
Fails if any submitted value equals the provided needle: `ArrayDoesntContain("php")`

### Distinct
All non-empty values, after being trimmed, must be unique in the array: `ArrayDistinct()`

### Array Count
The length of the value array must equal `N` exactly: `ArrayCount(3)`

:::tip
[ArrayCount](#array-count) counts every entry, `""` included. [ArrayMinCount](#array-min-count) only counts entries
that aren't blank, and [ArrayMaxCount](#array-max-count) only counts entries that aren't empty.
:::

### Array Min Count
The number of non-blank values must be greater than or equal to `N`: `ArrayMinCount(2)`

### Array Max Count
The number of non-empty values must be less than or equal to `N`: `ArrayMaxCount(5)`

### Array Count Between
The number of values must be between `N` & `M` inclusive: `ArrayCountBetween(2, 5)`. A multiple `FormSelect` already
applies this one from its `Min` and `Max`.

## Booleans
Rules which apply to validating boolean states. They live on `FormSwitch`.

<<< @/sandbox/validation/validation.go#booleans{go}

<IridiumDemo id="validation-booleans" />

### Accepted
Every value must be one of: yes, on, 1, true (case-insensitive). An empty value fails too, and the field is marked as required.

### Accepted If
There's no `AcceptedIf`. Use `AcceptedFn`, like `Taxed` in the example above.

### Boolean
Every non-empty value must be one of: true, false, 1, 0, on, off, yes, no (case-insensitive). `FormSwitch` already applies it implicitly.

### Declined
Every value must be one of: no, off, 0, false (case-insensitive). An empty value fails too, and the field is marked as required.

### Declined If
There's no `DeclinedIf`. Use `DeclinedFn`, which runs `Declined` only when your function returns `true`.

## Dates
Date rules are intended to be used with the `FormTime` component. They compare their bound the way the field holds its values
(see [time](./components/fields/time.md#getting-started)), like `MinDate` and `MaxDate` do: a date picker compares dates, so
`DateAfterOrEqual(time.Now())` accepts today, a time only picker compares clocks, and a picker with `ShowTime` compares instants in the field's time zone.

<<< @/sandbox/validation/validation.go#dates{go}

<IridiumDemo id="validation-dates" :min-height="380" />

### Date After
The date must be strictly after the provided time: `DateAfter(t)`

### Date After or Equal
The date must be after or equal to the provided time: `DateAfterOrEqual(t)`. `MinDate(t)` applies it implicitly (with `t`'s date on a date
picker), and also stops users from picking earlier dates.

### Date Before
The date must be strictly before the provided time: `DateBefore(t)`

### Date Before or Equal
The date must be before or equal to the provided time: `DateBeforeOrEqual(t)`. `MaxDate(t)` applies it implicitly.

### Date Equals
The date must exactly match the provided time: `DateEquals(t)`

### Hour Increment
`HourIncrement(2)` sets the picker's hour step, and implicitly checks the hours are a multiple of it (03:00 is invalid, 04:00 is valid).

### Minute Increment
`MinuteIncrement(15)` sets the picker's minute step, and implicitly checks the minutes are a multiple of it (03:10 is invalid, 03:30 is valid).

### Rules Package Only
These have no method on `FormTime`, but you can add them through [Rules](#rules-list):
- `rules.DateTime()`: values must parse as a date and time. `FormTime` applies it implicitly.
- `rules.Date()`: values must parse as `2006-01-02`. Handy on a `FormInput` with a `date` type.
- `rules.Time()`: values must be a time of day: `15:04`, `15:04:05`, or the value a time only `FormTime` posts. A value with a date fails.
- `rules.TimeInDates(dates)`: the date must be one of the provided days. `WhitelistDates` applies it implicitly.

## Numbers
Applies rules related to numbers. They live on `FormInput` and `FormRange`.

Number comparisons are done in float64. `Equals`, `GreaterThanOrEqual`, `LessThanOrEqual` and `Step` accept an optional
epsilon (`1e-9` by default), which you can override.

<<< @/sandbox/validation/validation.go#numbers{go}

<IridiumDemo id="validation-numbers" />

### Numeric
Ensures each value is a number, i.e. passes `strconv.ParseFloat`. `NaN`, `Inf` and hexadecimal numbers are refused.

### Decimals
Ensures each value has at most `N` decimal places: `Decimals(2)` accepts 1, 1.1 and 0.55, but refuses 1.234.

### Integer
Ensures each value is a whole number, i.e. passes `strconv.ParseInt`. On `FormInput`, `Integer()` sets the input type and
applies this rule [implicitly](#integer-example). On `FormRange` it's a rule method, and elsewhere use `rules.Integer()`.

### Number Between
Parsed number within `[min, max]`, inclusive: `NumberBetween(12.00, 99.99)`. A number input applies it from its `MinValue` and `MaxValue`; with only one of them, its message names that one ("Must be at least 1").

### Digits
Ensures each value is exactly `N` digits (0-9) long: `Digits(2)` refuses 2, 323 and 0, but accepts 22 and 03.

### Equals Integer
Parses each value into an int64 and compares it with the target: `EqualsInteger(25)`

### Equals
Parses each value into a float64 and compares it to the target: `Equals(12.03021)`, or with a custom epsilon `Equals(12.030231, 1e-7)`.

### Greater Than
Parsed number > threshold: `GreaterThan(12.01)`

### Greater Than Or Equal
Parsed number >= threshold: `GreaterThanOrEqual(12.01)`, or with a custom epsilon `GreaterThanOrEqual(12.01, 1e-7)`.

### Less Than
Parsed number < threshold: `LessThan(12.01)`

### Less Than Or Equal
Parsed number <= threshold: `LessThanOrEqual(12.01)`, or with a custom epsilon `LessThanOrEqual(12.01, 1e-7)`.

### Step
Validates the provided value is a multiple of a chosen increment `N`: `Step(5)`, or with a custom epsilon `Step(0.0001, 1e-6)`.
To count steps from somewhere other than zero, use `rules.StepFrom(base, step)`.

On `FormRange`, `Step` sets the slider's step instead, which applies the rule [implicitly](#which-methods-have-implicit-rules).

## Strings

Format/style checks skip empty values. They live on `FormInput`, `FormTextArea` and `FormSelect`. `FormColorPicker` only has the ones that can tell
colours apart: `In`, `NotIn`, `Regex`, `NotRegex` and the starts/ends with rules.

<<< @/sandbox/validation/validation.go#strings{go}

<IridiumDemo id="validation-strings" />

### Alpha
Letters A–Z (upper or lower case) only.

### Alpha Numeric
Letters A–Z and digits only.

### AlphaDash
Letters, digits, hyphens and underscores.

### Ascii
ASCII characters only.

### Email
Must be a bare email address (`joe@example.com`, not `Joe <joe@example.com>`). `FormInput().Email()` applies it
implicitly; `FormTextArea` and `FormSelect` have an `Email()` rule method.

### In
Every value must be in the allowed set (exact match): `In("small", "medium", "large")`

The message lists the set: "Must be one of: small, medium, large", or "Must be small" for a set of one. If your users know the values by other words, use the rule itself and add those: `Rules(rules.In([]string{"s", "m"}, "Small", "Medium"))` says "Must be one of: Small, Medium".

### Not In
No value may be in the forbidden set: `NotIn("admin", "root")`. Its message lists the set ("Can't be one of: admin, root"), and `rules.NotIn` takes other words for it like `rules.In` does.

### Regex
Must match the provided regular expression: `Regex("^[A-Z]{3}-\\d{3}$")`. The pattern isn't anchored for you, so
add `^` and `$` when the whole value has to match. On `FormInput`, `Pattern` sets the HTML `pattern` attribute and
applies an anchored `Regex` for you.

### Not Regex
Must *not* match the provided regular expression: `NotRegex("^XXX-")`. Like `Regex`, the pattern isn't anchored for you.
`NotRegexFn` decides per request: it returns the pattern, and whether to run the rule at all.

### URL
Must be an absolute URL with a host. Only `http` and `https` are allowed, unless you pass your own schemes to
`rules.URL("ftp", "sftp")`. `FormInput().URL()` applies it implicitly.

### Starts With
Must start with at least one of the provided prefixes: `StartsWith("https://")`

### Doesn't Start With
May not start with any of the provided prefixes: `DoesntStartWith("admin")`

### Ends With
Must end with at least one of the provided suffixes: `EndsWith(".com", ".ca")`

### Doesn't End With
May not end with any of the provided suffixes: `DoesntEndWith(".exe")`

### Hex Colour
`#` followed by six hex digits (`#1e90ff`), the format a colour input sends. Use `rules.HexColor()`; `FormColorPicker`
applies it implicitly.

### IP Address
Valid IPv4 or IPv6 textual address: `IPAddress()`. `IPAddressWithPort()` also requires a port, like `10.0.0.1:8080` or `[::1]:8080`.

### JSON
Must be valid JSON (any JSON type): `JSON()`

### Same
Must equal the other field's values exactly, e.g. a password confirmation: `Same("Password")`. Its message names the other field by its
label. See [Cross-field Validation](#cross-field-validation).

### Uppercase
Must be all uppercase.

### Lowercase
Must be all lowercase.

## Files
File upload limits (size, count, extensions and MIME types) are covered on the [file upload](./components/fields/file_upload.md) page.

----

## Custom Rules
Custom rules allow you to define your own rules for your form element. Use `ValidateFn` and return an error to fail
the field; the error's text is what the user sees.

You can also build a plain `*rules.Rule`, which works against the field's `[]string` values like the built-in rules do,
and reuse it on any field through `Rules`:

<<< @/sandbox/validation/validation.go#custom{go}

<<< @/sandbox/validation/validation.go#reusable-rule{go}

<IridiumDemo id="validation-custom" />

To check that no other record has a value, use [Unique](#unique). Any other rule that needs a database (an invitation code that must exist, say) gets the request's context from `ctxrules.Context(ctx)`, to run its query in. An error that isn't a `rules.NewValidationError` fails the request rather than the field, so a broken query never reads as "we don't know this code":

<<< @/sandbox/validation/validation.go#query-rule{go}

A rule reads other fields as text through `ctx`. For another field's typed value, as that field decodes it (its format, its time zone), use `ctxrules.Value(ctx, path, type)`; it returns an error when that field fails its own rules:

<<< @/sandbox/validation/validation.go#typed-value{go}

A rule that knows the model's field but not where the form puts it gets the path from `ctxrules.PathOf(ctx, "Address.City")`; see [by data path](./reactivity.md#by-data-path).

Inside any field callback (a `ValidateFn`, a `MutateStateBeforeValidation` hook, ...) you can also call `ctx.Fail("message")`
to fail the field with your message without returning an error.

:::warning
Whatever error you return is shown to the user as is. If a check can fail for a reason the user shouldn't see (a database
error, say), log it and return a message written for them with `rules.NewValidationError(...)`.
:::

### Tips
Field level validation can run multiple times from multiple different areas of your form. You have no control over how often these hooks run, since they are dependent on your user interacting with the form. Therefore:
1. *Validation should be pure*:
    Your custom validation hooks shouldn't change state in your application (beyond other form fields). That's what form hooks are for.
2. *Validation should be relatively quick*:
    If field level validation requires a long or resource intensive check (like multiple table joins, etc.), it's better to place those in a form hook like `BeforeAction` and stop the submit with [ctx.Halt](./index.md#halt), which shows users your message
    so they know a field or the form in general could not pass validation.

## Custom Messages
`ValidationMessages` words a field's messages itself. Each key is the catalogue key of the message it replaces (`validation.required`, `validation.max_length`, ...: see Iridium's `i18n/translations/en.go`), and the message can use the rule's arguments as the catalogue does. Keys you leave out keep Iridium's wording:

<<< @/sandbox/validation/validation.go#messages{go}

<IridiumDemo id="validation-messages" />

`ValidationMessagesFn` builds the map per request. A custom rule's message is its own, unless the rule builds it with `rules.Message(ctx, key, args...)`: then a field can replace it by that key too.

There's no form-wide validation hook: put each check on the field it's about (with `ValidateFn` or a rule), so its message shows under that field. For a check that needs the whole record, stop the save from a form hook like `BeforeAction` with [ctx.Halt](./index.md#halt).

## Cross-field Validation
Rules often depend on another field. You have a few ways to do this:
- `Same` and `Prohibits` take the other field's name (its path), and their messages show its label.
- Any `Fn` variant can read other fields with `ctx.GetAs`, like `MaxGuests` below.
- `ValidateFn` and `RulesFn` can read whatever they like.

<<< @/sandbox/validation/validation.go#cross-field{go}

<IridiumDemo id="validation-cross-field" />

`GetAs` runs the other field's rules first and returns an error if they fail, so a broken `MinGuests` skips the
`MaxGuests` check here. See [reactivity](./reactivity.md) for more on `GetAs`.

## Client-side validation
Iridium supports basic client-side validation based on [HTML input rules](https://developer.mozilla.org/en-US/docs/Web/HTML/Reference/Elements/input).

You can also use the [attributes](../advanced/attributes.md) system for client-side validation with [Alpine.js](https://alpinejs.dev/).
:::warning
If you add client-side validation, always include the same rules on the server. It is trivial for an attacker to skip client-side checks.
:::
