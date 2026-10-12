# Custom Column
The Custom Column allows you to provide your own templ component to be rendered in a new column. 

You create a custom column with `CustomColumn("my-custom-column")`, then give it a component with `Component` or `ComponentFn` (see below).

:::tip Creating your component
It's best to freshen up on [templ's documentation](https://templ.guide/core-concepts/components) for how to create a custom component.

Here, for the purposes of illustration, we're using templ component functions to inline our first custom components. We [recommend](../../getting-started/best_practices.md) for larger components, placing them in their own area in your project with a dedicated `.templ` file, like our [stock meter](#using-a-templ-file) below.
:::

Iridium renders the cell's `<td>` for you and places your component inside it, so your component only needs the cell's content.

### Common Methods
For a list of common column component methods, see [here](./index.md). `ClickToCopy` and `MaxTextWidth` aren't available on custom columns.

## Component
The component method allows you to provide a single templ component to be rendered in every cell of your custom column

<<< @/sandbox/columns/custom.go#component{go}

<IridiumDemo id="custom-column-component" />

:::info Two `context` packages
Iridium has its own `context` package, so if you import it next to Go's `context` (which `templ.ComponentFunc` uses), alias one of them to avoid the collision.
:::

## Component Callback
The `ComponentFn` method allows you to customize what templ component gets rendered on an individual cell basis. You'll be provided the current cell's context (with the row's `Model`), and can return the appropriate component based on your callback method

<<< @/sandbox/columns/custom.go#component-fn{go}

<IridiumDemo id="custom-column-component-fn" />

`templ.Raw` doesn't escape anything, so escape any of your data you put into it (as above), or use a `.templ` file, which escapes for you.

## Using a templ file
Anything bigger than a line of HTML reads better as a `.templ` file. Here's a small meter that shows how much stock is left:

<<< @/sandbox/columns/custom.templ#stock-meter{templ}

Then return it from `ComponentFn`, passing it what it needs from the row:

<<< @/sandbox/columns/custom.go#templ-column{go}

<IridiumDemo id="custom-column-templ" />

A custom column can still be [sortable](./index.md#sortable) or [searchable](./index.md#searchable) when its name matches a field, like `Stock` here.

## Tips
### Handling Click Events
You absolutely can include custom buttons or other click handling into your custom components. 

Please be aware though that when your table has a row click (say, to open a view page), a click on your button also counts as a click on its row. To stop that, add Alpine's `@click.stop` to your element:

<<< @/sandbox/columns/custom.templ#click-buttons{templ}

<<< @/sandbox/columns/custom.go#click{go}

<IridiumDemo id="custom-column-click" />

Click each button: the first one also clicks its row, the second one doesn't.

### Re-using Iridium Components
Iridium allows you to reuse its prebuilt components anywhere in your custom templ component by calling out to them. 
This means you could borrow our buttons, inputs, select boxes, etc. for your custom column.

You can learn more about that [here](../../customization/using_our_components.md).

### Re-using Iridium Classes
We recommend using *inspect element* or taking a look at our [iridium.css](https://github.com/goiridium/iridium/blob/main/static/iridium.css) file to find the relevant class for your custom component (the buttons above use `ir-btn-sm-outline`).

## Going Further (Advanced)
If you need even more control over your custom components, the pipeline that renders them, (*like other columns*) is overridable. See more [here](../../advanced/overriding/index.md)
