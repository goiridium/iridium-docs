# Forms

Iridium's Forms allow you to use a DSL to define different form elements, how they appear, interact, hydrate, etc.

## Underlying Structs
Each form and all it's dependent structs like fields, layouts, actions, etc. are typed with the struct you provide when instantiating them.

Essentially, you're letting Iridium know what the underlying model your form will operate over. An example explains this best

```go
// user.go
type User struct {
    Name string
    Email string
    Active bool
}

// user_form.go
form.NewForm[models.User](). // Often just Form() if defining on a resource.
    Schema(
        FormInput("name"), // Reads/Writes `Name` field on User struct
        FormInput("email"), // Reads/Writes `Email` field on User struct
        FormSwitch("active"), // Reads/Writes `Active` field on User struct
    )
```

In this example you're creating a new form based on your `User` struct. This allows Iridium to use ***reflection*** to automatically retrieve and set those form fields for you during your form's lifecycle.

Your form field names are case-insensitive, so a field called `Name` will map to a form input with the name of `Name`, `NAME`, or `name` (though `name` is preferred).

:::warning
**Names must be unique within your form**.
:::
:::info Important
Your struct is **NOT** required to have all the fields your form contains & vice-versa. Iridium will read and write to your struct fields if a matching field is provided in your form's schema.

Struct fields not mapped to a form field are ignored. Form fields without a struct field are never commited (unless you override our form hooks), but can still be very useful for all sorts of things: please see our [reactivity](./reactivity.md) section.
:::

## Data Sources / Drivers
Iridium can interpret your structs using ***reflection***, but it still needs to understand where to fetch and commit data to. That is where `drivers` come into play.


Iridium ships with two basic drivers (GORM or arrays). We'll examine the **GORM** driver here, since most users will likely be using that to drive their forms. **(See [drivers](../drivers/index.md) for more info on array & custom drivers to get more out of your forms)**

### Gorm Driver 
When working with a GORM struct, you can provide your form a GORM driver to have it automatically fetch and commit values directly to your form.

#### Example:
```go
//user.go
type User struct {
	gorm.Model
	Name   string
	Email  string 
	Active bool
}

//user_form.go
gormDriver := drivers.NewGormDriver[models.User](db)
form.NewForm[models.User]().
    Driver(gormDriver)
    Schema(
        FormInput("name"),
        FormInput("email"), 
        FormSwitch("active"), 
    )
```

In this example, you've instantiated a new GORM driver based off your `models.User` struct, passed in your `*gorm.DB` pointer called `db`,  and then passed that driver to your form definition.

Now Iridium will automatically read and write to your GORM model, and hence, your database table.

:::details On your DB pointer
Iridium does not own or maintain a GORM DB pointer for you. It's your responsibilty to properly migrate your GORM structs and maintain your own database connection with your own database driver.

So you'll have to write some basic setup for GORM for your application and provide this DB pointer to Iridium when required. Please refer to the [GORM docs](https://gorm.io/docs/), and/or see our [demo application]() for an example of how to handle this.

:::