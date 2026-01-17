# Validation
Iridium is a SSR UI framework, meaning validation is typically written once on the backend and validated on certain requests, like when saving your form to a model.

You can attach rules directly to form elements, as well as write your own with a custom callback and validation message.

### Example
```go
FormInput("name").
    Required().
    Max(10)
```

[//]: # (:::details Behind the scenes)

[//]: # (Golang natively interprets all your form elements as arrays of strings. Iridium's validation operates over these string arrays to apply your validation rules.)

[//]: # ()
[//]: # (We use some conviencence wrappers to convert a `[]string` to `string` for elements that do not support multi-values, like text inputs, or switches, for certain callback functions, but please know behind the scences, for both single and multi-value fields all values are handled as `[]string`. This is important when writing your own custom rules.)

[//]: # (:::)


## Implicit Rules
Some form elements have implicit rules applied to them based on your chosen settings.

Implicit rules are designed to prevent mistakes during development where you, for example set your form input to only accept numbers using the `Number` method,
and forget to apply the `Numeric` rule as well.

Another example would be if you create a select box with options A, B, and C, you'd expect only those values to be accepted.

Hence, for certain methods, implicit rules are applied automatically.

### Which methods have implicit rules?
In our documentation, you'll find references to implicit rules, to know which methods apply relevant rules and which do not.
Due to the complexity/vagueness of certain rules, like the `Telephone` method on a `FormInput`, we've opted to not apply implicit rules for these methods.

*Please be cautious to write your own custom rules for methods without implicit rules.*

### Disable Implicit Rules
If you wish to disable these implicit rules, you can apply `NoImplicitRules` to your form element. 

Your rules and custom rules will still be applied, but all *implicit* rules will be skipped.

:::warning 
Please apply the `NoImplicitRules` attribute *before* any other methods on your form element.
```go
FormInput("name").NoImplicitRules().Numeric() ✅ // Numeric's implicit rule was skipped
FormInput("name").Numeric().NoImplicitRules() ❌ // Numeric's implicit rule was applied!
```
:::
## General

### Required
Ensures the field has at least one non-empty value (trimmed). Empty or all-whitespace values fail.

```go
FormInput("name").Required()
```

### Required If
Conditional Required when another field’s first value equals a specific string.

```go
FormSwitch("over25")

// Only require a user's age if they are over 25.
FormInput("Age").
    RequiredIf("over25", "false")
```


### Required With
Required if any of the listed fields are present (non-empty after trimming).

```go
// A car's make and model are both optional
// but if you specifiy a `Make` you must specify a `Model`.
FormSwitch("Make")

FormInput("Model").
    RequiredWith("Make")
```

### Filled
Passes if at least one value is non-empty (trimmed). Otherwise, fails.

```go
// We don't care what the note is, just that it's not empty.
FormInput("Notes").
    Filled()
```

### Prohibited
Field must not be sent. Any non-empty value fails with “This field is prohibited”.

### Prohibits
Mutual exclusion helper: if this field is present (non-empty), the “other” field must be empty.

## Arrays

### Array Contains
Passes if any submitted value equals the provided needle (exact string match).

```go
FormSelect("tags").
    UnorderedOptions([]string{"tag1", "tag2"})
    ArrayContains("tag1")
```



### Array Doesn’t Contain
Fails if any submitted value equals the provided needle.

### Distinct
Non-empty trimmed values must be unique.

### In Array
Every non-empty value must appear in another field’s values (set membership against the other field).

### Min Count
Requires at least N non-empty values.

### Max Count
Requires at most N non-empty values.

### Count Between
Non-empty count must be within [min, max].

### Array Max
Alias of Max Count.

### Array Min
Alias of Min Count.

### Array Size
Exactly N non-empty values (Count Between with same bounds).

### Array Distinct
Alias of Distinct.

## Booleans

Empty values are skipped for these checks.

### Accepted
Every non-empty value must be one of: yes, on, 1, true (case-insensitive).

### Accepted If
Applies Accepted only when another field equals a specific value.

### Boolean
Every non-empty value must be one of: true, false, 1, 0, on, off, yes, no (case-insensitive).

### Declined
Every non-empty value must be one of: no, off, 0, false (case-insensitive).

### Declined If
Applies Declined only when another field equals a specific value.

## Dates

Each non-empty value is parsed using a Go time layout you provide (e.g., 2006-01-02).

### Date Format
Must parse with the provided layout. Fails with “Invalid date”.

### After
Parsed date must be strictly after the provided min (same layout).

### After or Equal
Parsed date must be >= min.

### Before
Parsed date must be strictly before max.

### Before or Equal
Parsed date must be <= max.

### Date Equals
Parsed date must equal the provided exact date.

### Different Date Field
Parsed date must differ from the other field’s first parsed date (same layout).

### Timezone
Must be a valid IANA timezone (loadable via time.LoadLocation).

## Numbers

Empty values are skipped unless noted; comparisons parse as float64 unless the rule states string comparison.

### Numeric
Digits only (0–9).

### Decimal
Optional sign, digits, optional fractional part with up to maxDecimalPlaces.

### Integer Rule
Optional sign; digits only.

### Between Number
Parsed number within [min, max].

### Different Number Field
Must differ from the other field’s first value (string compare).

### Digits
Exactly N digits.

### DigitsBetween
Digit length within [min, max].

### Greater Than
Parsed number > threshold.

### Greater Than Or Equal
Parsed number >= threshold.

### Less Than
Parsed number < threshold.

### Less Than Or Equal
Parsed number <= threshold.

### Max Number
Convenience alias of ≤ max.

### Max Digits
At most N digits.

### Min Number
Convenience alias of ≥ min.

### Min Digits
At least N digits.

### Multiple Of
Parsed number must be an exact multiple of k.

### Size Number
Parsed number must equal exact.

## Strings

Format/style checks skip empty values.

### Alpha
Letters A–Z only.

### Alpha Numeric
Letters and digits only.

### Email
Basic email pattern check.

### In
Every value must be in the allowed set (exact match).

### Not In
No value may be in the forbidden set.

### Matches
Must match the provided regex. Error message can be customized.

### URL
Must start with http(s):// and include a host.

### UUID
Canonical UUID v1–v5.

### Active URL
Basic “active-style” URL: http(s) scheme + host.

### AlphaDash
Letters, hyphen, underscore.

### Ascii
ASCII printable characters only.

### Confirmed
Must equal the other field’s first value (e.g., password confirmation).

### Different Field
Must differ from the other field’s first value (string compare).

### Doesn’t Start With
May not start with any of the provided prefixes.

### Doesn’t End With
May not end with any of the provided suffixes.

### Ends With
Must end with at least one of the provided suffixes.

### Hex Colour
#RGB, #RRGGBB, or #RRGGBBAA.

### IP Address
Valid IPv4 or IPv6 textual address.

### Json
Must be valid JSON (any JSON type).

### Mac Address
Standard hex-byte forms (e.g., 01:23:45:67:89:ab).

### Not Regex Rule
Must NOT match the provided regex.

### Same Field
Must equal the other field’s first value (string compare).

### Starts With Rule
Must start with at least one of the provided prefixes.

### Uppercase
Must be all uppercase.

### ULID
Valid 26-char Crockford Base32; first char not 0.

## Driver
coming soon...

## Files
coming soon...

----

## Custom Rules
Custom rules allow you define your own rules on for your form element. As discussed above, all validation is done against `[]string` which is golangs default way of parsing form data.

Your custom rule must return a boolean and string. Boolean indicates if the validation passed (true == pass), and the string is the message to display on a failure.
### Example
```go
.Rules(
    rules.Custom[models.User](
        func(val []string, ctx *context.FieldContext[models.User]) (bool, string) {
            if model, err := ctx.GetModel(); err != nil && model.Name != "Joe Smith" {
                return false, "Need to be Joe Smith"
            }
            return true, ""
        },
    ),
)
```

## Client-side validation
Iridum supports basic client side validation based on [HTML input rules](https://developer.mozilla.org/en-US/docs/Web/HTML/Reference/Elements/input). <Tooltip tip="It will support more complex client side validation using alpinejs hooks past V1"/>

You are also able to utilize our [attributes](../advanced/attributes.md) system for client side validation with [Alpine.js](https://alpinejs.dev/).
:::warning
Please remember when using client side validation to include the same rule(s) on the backend. It is trivial for an attacker to skip your client side validation.
:::
