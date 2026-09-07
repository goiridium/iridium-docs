# Using our components
You're able to use a lot of Iridium's components directly inside your custom pages.

Most components have `concrete` varients, you can call and configure directly from anywhere. <Tooltip tip="What's a varient? For the purposes of this page, it doesn't matter. It relates to our rendering pipeline you can read more about <a href='../advanced/overriding/views'>here</a>"/>

## Using a component
You can call and configure our components similarly to how you do in the rest of Iridium.

**Critically, there is no callback methods like `LabelFn` allowed on these components. You're limited to calls like `Label`**

## Example
In a custom templ component, you can initilalize and use our label component as so

```go
// some_templ_file.templ
import "github.com/goiridium/iridium/core/field/components"


templ MyComponent() {
    @components.NewInputConcrete("my-input").
        Label("Hi").
        Description("Bye").
        Component()
    // Your other custom HTML
}
```

<<<<<<< Updated upstream
## Note
For the first iteration of Iridium, we're going a little light on the documentation for these. We recommened in the time being, to look through our concrete varients. [Link](https://github.com/iridiumgo/iridium/tree/main/core/field/components)
=======
## Component
Calling `Component` asks the bootstrap registry for the view registered to that concrete type. It does not bypass Iridium's view overrides.

```go
@input.Component()
```

Some concrete components return `templ.NopComponent` when configured as hidden.

## Choosing a concrete component
Concrete APIs are lower-level than normal resource definitions and are not kept identical across every field. Look at the constructor and setters for the concrete type you want to render rather than assuming every resolvable method exists.

The current field concrete types live in [`core/field/components`](https://github.com/goiridium/iridium/tree/main/core/field/components). Tables, actions, layouts, and widgets keep their concrete types in their own core packages.
>>>>>>> Stashed changes
