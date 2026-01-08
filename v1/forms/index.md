# Forms
Iridium's Forms allow you to use a DSL to define different form elements, how they appear, interact, hydrate, etc.

## Getting Started
Each form and all it's dependent structs like fields, layouts, actions, etc. are typed with the struct you provide when instantiating them.

Essentially, you're letting Iridium know what the underlying model your form will operate over. It will then use reflection to automatically retrieve and set those fields during 
different phases of your form's lifecycle.

An example explains this best:
```go
// Underlying model/struct for your form is `User`
type User struct {
    Name string
    Email string
    Active bool
}

// A form definition that will act over your `User` model/struct
// allowing you to create, view, and edit users.
Form(). 
    Schema(
        FormInput("Name"),    // Reads/Writes `Name` field on User struct
        FormInput("Email"),   // Reads/Writes `Email` field on User struct
        FormSwitch("Active"), // Reads/Writes `Active` field on User struct
    )
```

`Form()` is a method created through [type generation](../getting-started/code_gen.md). It's actually equivalent to `form.NewForm[models.User](nil)`, but this is aliased to reduce visual noise.




## Form components
A form's `Schema` allows you to list form components that will then be displayed.  They are split into two categories: 

### **[Fields](./components/fields/index.md)**
* [Text](./components/fields/text.md)
* [Select](./components/fields/text.md)
* [Time](./components/fields/text.md)
* [Radio](./components/fields/text.md)
* [Range](./components/fields/text.md)
* [Switch](./components/fields/swi)
* [Text Area](./components/fields/text.md)
* [File Upload](./components/fields/text.md)
* [Custom](./components/fields/custom.md)


### **[Layouts](./components/layouts/index.md)**
* [Grid](./components/layouts/grid.md)
* [Card](./components/layouts/card.md)
* [Tabs](./components/layouts/tabs.md)
* [Repeater](./components/layouts/repeater.md)

## Naming Components
The names components receive, like `FormInput("Name")`, have special properties and cavets:

### Binding
To bind a component name to a struct's field, their names must be exact matches:

```go
type User struct {
    Name string
}

FormInput("Name") // <- Correct, this will bind.
FormInput("name") // <- Will not bind.
```

### Orphaned Names
Form components do **not** need a matching struct field to exist. In fact, orphaned components are extremely useful for [reactive](./reactivity.md) forms and for use with
your form's hooks.

For example orphaned components can:
* Provide additional form data that is not directly saved to a model
* Used to configure other form elements

#### Example:
While the 'Over25' field is never directly saved to your User model, it can be used  to prevent ages under 25 from being entered
if it is toggled. You'll want to see the [rules](./validation.md) & [reactivity](./reactivity.md) sections to understand how to do this.
```go
type User struct {
    Age int
}

Form().
    Schema(
        FormSwitch("Over25"), // Temporary - Will not be saved
        FormInput("Age")      // Will be saved
    )
```

### Relationships
Names can also represent relationships, which allow you to source data from embedded structs, or from database relationships.

```go
type Person struct {
    Name string
    Car Car 
}
type Car struct {
    Make string
}

// A form for the Person struct
Form().
    Schema(
        FormInput("Name"),      // Name of the person
        FormInput("Car.Make")   // Make of their car
    )
```

*You can learn more about form relationships [here](./relationships.md)*

## Data Sources / Drivers
Forms are often registered with Iridium drivers in order to populate and persist data automatically and to different sources.
Drivers are bridges between Iridium and a particular data source like a database, in-memory array, file, etc.

See our [drivers](../drivers/index.md) section for a better understanding of how to create a driver for your form.

### Registering a driver
You can register a [driver](../drivers/index.md) with your form, by passing it directly in the `Form()` call:

```go
// Get a GORM-based driver for the User struct
userDriver := gormdriver.Get[User]()

// Register that userDriver with your form
Form(userDriver).
    Schema()
```

### Driverless forms
Forms do not require drivers.
```go
Form() // This form is driverless
```

However, to get much use out of them, you'll still need to provide a `FillModelCallback` or `FillCallback` methods directly on the form
in order to fill fields with data. See [hooks](#hooks) for more details.

Driverless forms can be useful when you don't care so much about persisting your form's data to a database say, and just need a way to generate some kind of struct server-side from
user input. For example, say you're launching a process from your server and want users to configure it in their UI.

Additionally, driverless forms come in handy when you don't want to write an entire [custom driver](../drivers/custom.md) just to manipulate some data.

<br/>

## Hooks
Forms have a series of hooks to customize their behaviour throughout their lifecycle:

**Action**
* Action
* Before Action
* After Action

**Data**
* Fill
* FillModel

**Hydration**
* Mutate Form Data Before Fill
* After Fill

**Validation**
* Mutate Form Data Before Validation
* After Validation
