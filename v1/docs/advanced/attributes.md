# Attributes
Attributes are straightforward to understand, but an extremely powerful tool to shaping how Iridium behaves. They are a tool for scripting and customizing your components beyond what Iridium provides as options, without fully [overriding components](./resolution_pipeline.md).

Forms, Tables, and other components, generally offer a `Attributes` or `AttributesFn` function, that allows you to pass in `templ.Attributes` (which are just `map[string]any`).

This lets you pass your own HTML attributes directly to any component. Joining this along with HTMX & Alpine.JS allows you to make your components behave in multi-faceted ways.

Iridium uses `Attributes` internally to set field behaviour, including setting the required HTMX attributes to power the `Live` method on form fields so user interaction will run the validation lifecycle on that particular field.

:::danger Danger! - XSS risk
Please be exceptionally careful when using attributes if you start templating them. Injecting content into your attributes that can be sourced from your users or other untrusted sources introduces your application to <Tooltip text="XSS" tip="Cross-site scripting attacks. <a target='_' href='https://en.wikipedia.org/wiki/Cross-site_scripting'>Read more here</a>"> </Tooltip> attacks! Generally hardcoded attributes you write yourself are fine.
:::


## What can I do?
A fair amount, since you can include any HTML attribute including HTMX & Alpine attributes.

### Styling
* For styling, you can provide your own `class` or `style` attributes. Providing a class attribute will **NOT** merge your class with any existing class. It will override the class attribute entirely. <Tooltip tip="Hey buddy, i need to override your class not get rid of it! <a>See here</a>"></Tooltip> 

### Scripting
* For scripting, if you're not familiar with [HTMX](https://htmx.org/) or [Alpine.JS](https://alpinejs.dev/), reading their documentation is a good start.

:::tip What if I don't wanna/can't use HTMX or Alpine?
You are free to introduce your own dependencies into the root page of your Iridium application and call on them through our attributes' system.
:::


### Other
Again, since we expand your attribute map inline on your component's core tag (like an input), you can include anything. Disable the input if you want with a `"disabled": true` tag, for example.

```go
<input id="name" {i.AttributeMap...}/>
```

Need more? Here's a basic example:

## Examples

### Simple Scripting Example
Say you simply want to add a copy button on your form's input field. One way of doing this is including a postfix icon with a custom Alpine.JS attribute to copy the current input's value to the user's clipboard.

```go
TextInput("name").
    PostfixIcon(icons.Copy.
        Mutate().
        Attributes(map[string]any { 
            // This is applied to the icon's SVG tag, not the name input
            "@click": "
                navigator.clipboard.writeText($refs.name.value)
            "
        }
    ))
```

This will produce the following <Tooltip text="simplified" tip="I've removed some noise here from some tags for illustrative purposes. Your HTML will look different, but this gets the gist across. Inspect element helps or check out our <a href='https://github.com/goiridium/iridium/tree/main/view/components' target='_'>templ components!</a>"></Tooltip> HTML:

```html
<div x-data> <!-- container div with Alpine.JS x-data attribute -->
    <svg path="..." @click="navigator.clipboard.writeText($refs.name.value)"></svg> <!-- your click attribute runs here-->
    <input x-ref="name"/> <!-- x-ref binds this input to the name ref -->
</div>
```

Therefore, now when you click on your copy icon, you'll grab the value of the input field and insert that into the user's clipboard!

## Notes
### When attributes aren't enough

<Tooltip text="Trying to do something and attributes just can't cut it?" tip="For example, changing the actual HTML shape of your components"></Tooltip> It's time to talk [overriding](./resolution_pipeline.md).

### Attributes can be messy
If you're turned off by inlining your scripts, perhaps you'd rather [override](resolution_pipeline.md) your components, create a specific [Alpine data component](https://alpinejs.dev/globals/alpine-data), or call out to a JS script. 
Iridium is built off a lot of <Tooltip text="inline scripting" tip="Alpine.js is basically all inline scripting after-all."/>, but it's not for everything/everyone and can get a little sloppy.


## Another example
The following example allows you to copy a string from your server directly into a users clipboard client side.
```
MenuAction("CopyMeta").
    Label("Copy Metadata").
    Icon(icons.Database).
    Attributes(map[string]any{
        "@copy-to-clipboard.window": "navigator.clipboard.writeText($event.detail.text)",
    }).
    Callback(func(ctx *ctxTable.TableRowAction[events.Event]) {
        ctx.AppendHXTrigger("copy-to-clipboard", map[string]string{
            "text": "hello-world",
        })
        notification.New("Copied Row").Send(ctx)
    }),
```