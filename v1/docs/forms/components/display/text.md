# Text
The text display field shows a value as text: plain, as the label of a stored key ([Options](./index.md#options)), or formatted as a number, an amount of money, a date, a link or a list.

## Getting Started
Name the field after the value to show:

<<< @/sandbox/displayfields/text.go#text-basic{go}

<IridiumDemo id="display-text-basic" :min-height="200" />

## Numbers
`Numeric()` groups a plain decimal value with the reader's locale separators, as a numeric [text column](../../../tables/columns/text.md) does: `1234567.5` shows as `1,234,567.5` in English and `1.234.567,5` in German. `Prefix` and `Suffix` add text around each value, such as a unit:

<<< @/sandbox/displayfields/text.go#text-numeric{go}

<IridiumDemo id="display-text-numeric" :min-height="200" />

A value that isn't a plain decimal is shown as it is.

## Money
`Money` shows a number as an amount of a currency, given as its ISO 4217 code (`"USD"`, `"EUR"`, `"CAD"`), in the reader's locale:

<<< @/sandbox/displayfields/text.go#text-money{go}

<IridiumDemo id="display-text-money" :min-height="160" />

The amount takes the currency's usual decimals (two for USD, none for JPY), and the symbol goes first in every locale. The symbol is the currency's standard one, so CAD reads `CA$` outside Canada. `MoneyFn` picks the currency per request.

## Dates
`Date()` shows a time as its date, and `DateTime()` as its date and time of day, the way the reader's language writes them:

<<< @/sandbox/displayfields/text.go#text-dates{go}

<IridiumDemo id="display-text-dates" :min-height="200" />

| Language | `Date()` | `DateTime()` |
| --- | --- | --- |
| English | 10 Feb 2024 | 10 Feb 2024, 15:04 |
| French | 10 févr. 2024 | 10 févr. 2024, 15:04 |
| German | 10. Feb. 2024 | 10. Feb. 2024, 15:04 |
| Spanish | 10 feb 2024 | 10 feb 2024, 15:04 |
| Portuguese | 10 de fev. de 2024 | 10 de fev. de 2024, 15:04 |
| Japanese, Chinese | 2024年2月10日 | 2024年2月10日 15:04 |
| Korean | 2024년 2월 10일 | 2024년 2월 10일 15:04 |
| Arabic | ١٠ فبراير ٢٠٢٤ | ١٠ فبراير ٢٠٢٤، ١٥:٠٤ |

Both take an optional Go [time layout](https://pkg.go.dev/time#Layout), which reads the same in every language, with month and day names in English:

<<< @/sandbox/displayfields/text.go#text-date-layout{go}

<IridiumDemo id="display-text-date-layout" :min-height="200" />

- `DateTime` shows the time in your app's time zone (`TimeZone` in the [configuration](../../../getting-started/global_config.md)).
- `Date` shows a date stored without a time (at midnight UTC, as a [date field](../fields/time.md) stores it) as that date, so it doesn't fall on the day before in a zone behind UTC. Any other time shows its date in your app's zone.
- For the English form in every language, pass it as the layout: `Date(display.DateLayout)`, `DateTime(display.DateTimeLayout)` (from `github.com/goiridium/iridium/core/field/display`).
- To change the way a language writes its dates, or to give one to a language you add, see [dates](../../../customization/translations.md#dates) in your catalogue.

A value that isn't a time is shown as it is.

## Limit
`Limit` cuts each value to at most that many characters, ending it with an ellipsis. It counts what your reader sees as one character, so it never cuts an emoji or an accented letter in two. The full text is in its title, so hovering shows it:

<<< @/sandbox/displayfields/text.go#text-limit{go}

<IridiumDemo id="display-text-limit" :min-height="160" />

## Lists
A slice shows each value on its own line, or as a bulleted list with `Bulleted()`:

<<< @/sandbox/displayfields/text.go#text-list{go}

<IridiumDemo id="display-text-list" :min-height="220" />

## Links
`URLFn` links each value to the address your function returns for it. An empty address leaves that value unlinked, and `OpenURLInNewTab()` opens the links in a new tab:

<<< @/sandbox/displayfields/text.go#text-url{go}

<IridiumDemo id="display-text-url" :min-height="200" />

Unsafe schemes such as `javascript:` are refused, and a new tab's link gets `rel="noopener noreferrer"`.

## Copyable
`Copyable()` copies a value when it's clicked. What's copied is the text as shown, formatting included:

<<< @/sandbox/displayfields/text.go#text-copyable{go}

<IridiumDemo id="display-text-copyable" :min-height="200" />

A value that [`URLFn`](#links) links isn't copyable: clicking it follows the link. `CopyableFn` decides per request. For the methods every display field shares, see [Display Fields](./index.md#common-methods).
