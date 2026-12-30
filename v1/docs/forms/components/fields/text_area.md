# Text Area
The text area component lets users enter multi-line text into a `<textarea>` box.

Create one like so:

<<< @/sandbox/fields/text_area.go#basic{go}

<IridiumDemo id="text-area-basic" />

Browsers send a text area's line breaks as `\r\n`. Iridium turns them into `\n`, so your model, `ctx.FormModel()` and `ctx.FormValues()` all see `\n`.
`ctx.Request.FormValue(...)` still has the `\r\n`, so read values through the form instead.
Unlike a [text input](./text.md#spaces), a text area keeps the spaces around its text.

### Common Methods
For a list of common field component methods, see [here](./index.md).


## Placeholder
`Placeholder` sets the placeholder text inside your text area. It isn't a default value and is never submitted with your form; for that, see [DefaultValue](./index.md#defaultvalue).

::: code-group
<<< @/sandbox/fields/text_area.go#placeholder{go} [static]
<<< @/sandbox/fields/text_area.go#placeholder-fn{go} [callback]
:::

<IridiumDemo id="text-area-placeholder" />

## Resizable
Text areas are not resizable by default. You can let users resize the box by dragging its corner:

::: code-group
<<< @/sandbox/fields/text_area.go#resizable{go} [static]
<<< @/sandbox/fields/text_area.go#resizable-fn{go} [callback]
:::

<IridiumDemo id="text-area-resizable" />

## Rows
`Rows` sets how many lines of text are visible at once (the HTML [rows](https://developer.mozilla.org/en-US/docs/Web/HTML/Reference/Elements/textarea#rows) attribute), and longer text scrolls inside the box. Without it, the text area grows to fit its content, in browsers that support CSS [field-sizing](https://developer.mozilla.org/en-US/docs/Web/CSS/field-sizing).

::: code-group
<<< @/sandbox/fields/text_area.go#rows{go} [static]
<<< @/sandbox/fields/text_area.go#rows-fn{go} [callback]
:::

<IridiumDemo id="text-area-rows" />

## Max Length
You can set a maximum length for your text area:

::: code-group
<<< @/sandbox/fields/text_area.go#max-length{go} [static]
<<< @/sandbox/fields/text_area.go#max-length-fn{go} [callback]
:::

<IridiumDemo id="text-area-max-length" />

Text areas have no maximum length by default. `MaxLength` sets the browser's [maxlength](https://developer.mozilla.org/en-US/docs/Web/HTML/Reference/Attributes/maxlength) attribute *and* adds an implicit [Max Length](../../validation.md#max-length) rule, so it's checked again on the server.

However long you let a text be, a form takes at most 64 KB (65,536 bytes) of one value. A longer one is refused on its field, with a message that gives its size: *This is too long: it takes up 83.1 KB, and the limit is 64 KB*. The limit counts bytes, so accented letters and other scripts reach it in fewer characters.

A record can hold a longer text than that, such as one your own code imported. Its form shows the text, and a save keeps it as it is until someone changes it. The new text is then held to the limit.

A `MaxLength` over the limit stops your app as it starts. To take longer texts, raise [`FormStateLimits.MaxStringBytes`](../../advanced.md#configuration) first.

*[Has implicit rule](../../validation.md#which-methods-have-implicit-rules)*

## Min Length
You can set a minimum length for your text area:

::: code-group
<<< @/sandbox/fields/text_area.go#min-length{go} [static]
<<< @/sandbox/fields/text_area.go#min-length-fn{go} [callback]
:::

<IridiumDemo id="text-area-min-length" />

Like `MaxLength`, this sets the browser's [minlength](https://developer.mozilla.org/en-US/docs/Web/HTML/Reference/Attributes/minlength) attribute and adds an implicit [Min Length](../../validation.md#min-length) rule for the server. An empty text area passes; add [Required](./index.md#required) if a value must be given.

*[Has implicit rule](../../validation.md#which-methods-have-implicit-rules)*

## SpellCheck
You can turn on the browser's [spellchecking](https://developer.mozilla.org/en-US/docs/Web/HTML/Reference/Global_attributes/spellcheck) for your text area:

::: code-group
<<< @/sandbox/fields/text_area.go#spell-check{go} [static]
<<< @/sandbox/fields/text_area.go#spell-check-fn{go} [callback]
:::

<IridiumDemo id="text-area-spell-check" />

:::info
`SpellCheck` renders `spellcheck="true"`, and a `SpellCheckFn` returning `false` renders `spellcheck="false"`, turning it off. Leaving both off leaves the choice
to the browser, and most browsers check text areas by default.
:::
