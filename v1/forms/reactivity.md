# Reactivity
When you define a form with components & layouts, Iridium uses your definition to create a navigable component tree at run time to handle your form's request lifecycles.

This allows you to write reactive callbacks on your form components that can navigate and mutate different form elements when a user interacts with them. 

Users then
will see these changes *live* as they interact with your form. On a reasonably fast connection, it will appear like field validation & reactivity is happening client-side, while it actually happens
server-side.

### Benefits
* A server-side based reactive form requires you the developer to only write field level validation and reactivity one time (on the server in Go), rather than twice (once in JS on the client for reactivity and validation, and then once in Go for validation).
  * Since you only write field validation on the server, there can be no mismatch between client/server side validation which helps prevent regressions & bugs.

### Drawbacks
* Server-side reactivity is generally limited by how fast your network connection is. On slow connections, your form can take a bit to update after a user has interacted with it.

### When to use Reactivity
* Validate a field's data as a user interacts with it to immediately notify them if they have made an invalid choice.
* Display/Hide certain form elements based on the state of others.
* Mutate the current and other form values based on the state of your form.


## AfterStateUpdated
Form fields contain an `AfterStateUpdated` hook that allows you to write a custom callback that uses the current request to mutate it's and other form's values.

:::info Live
After writing a `AfterStateUpdated` method, if you want user input on that form element to trigger its callback in a *live* manner, you'll need to include the `Live()` method on your field. See more about `live` fields [here](#live).
:::

### Mutate the current value
Here we've set up the this `FormInput` to always upper case whatever text is written into it:

```go 
// Will run `AfterStateUpdated` if a user changes the `name`
FormInput("name").
    Live().
    AfterStateUpdated(func(state string, ctx FieldContext) (string, error) {
        return strings.ToUpper(state), nil
    },
),
```

## State Types
Behind the scenes, Iridium stores all form values as string arrays `[]string`. This is inline with how HTML forms work, and the `url.Values` variable in Go's `net/http` package which you generally parse your form data into.

However, working with string arrays directly to set default values, or read field values, would require you to write ugly type casting code everywhere if you intend to do anything useful.

Example:
```go
// Age should be an integer here. Lets see an example without Iridium's type casting.//

// - No Type Casting -
// Default type for a FormInput is `string`,
// hence `string` is passed to the callback and accepted as a default value
FormInput("Age").
    DefaultValue("1"). // Requires a string here - which is not ideal for an int.
    AfterStateUpdated(func(state string, ctx FieldContext) (string, error) {
         return strconv.Itoa(strconv.Atoi(state) + 1), nil // Messy...
         // Why is this even necessary? I know it's an integer!
    },

```

To avoid this, you can indicate to Iridium the value type for a form component through its different configuration methods and allow it to automatically cast your values for you.

For example, cast your `FormInput` with a call to it's `Integer()` method, and it now provides and accepts `int` values instead of `string` values.

```go 
// Age should be an integer here. Lets see an example with Iridium's type casting.//

// - With Type Casting -
// Defining the form input as an integer will cause the 
// callback to receive an `int` instead of a `string`
FormInput("Age").
    Integer().
    DefaultValue(1). // Accepts an int here
    AfterStateUpdated(func(state int, ctx FieldContext) (int, error) {
        return state + 1, nil // Nice!
    },
),
```

You can imagine the usefulness of this, particularly when dealing with a date/time input that already casts an nice array of dates for you to work with.

**Notes:** 
* Of course, inside of Iridium, that `int` is still a `[]string`, but working with [State Types](#state-types) gives you a much nicer developer experience.
* Also, while the first example is ugly since it requires you to write type casting code, it still works fine.

### Typing 'gotchas'
There are a few things to keep in mind when working with type casting.

#### 1. Order Matters
We recommend you write type-dependent methods after calling type mutating methods. 

For example, a `FormInput` for an integer should 
have it's `Integer()` method called before its `AfterStateUpdated` or `DefaultValue` method. This allows Iridium to correctly
recast your form component with an appropriate type.

```go
// ❌Not Recommended 
// Your `Integer` method was called after your `AfterStateUpdated` method,
// which prevents Iridium from correctly casting the value to an `int`
// This still works, but now you have to cast it yourself.
FormInput("Age").
    DefaultValue("1"). // Requires a string here - which is not ideal.
    AfterStateUpdated(func(state string, ctx FieldContext) (string, error) {
        return strconv.Itoa(strconv.Atoi(state) + 1), nil // Messy...
    }).
    Integer() // Should be before AfterStateUpdated & DefaultValue
),

// Correct ✅
FormInput("Age").
    Integer().
    DefaultValue(1). // Accepts an int here
    AfterStateUpdated(func(state int, ctx FieldContext) (int, error) {
        return state + 1, nil // Nice!
    })
),
```

#### 2. Empty/Default Single Values
Iridium can struggle to understand when a user input should be considered `null` or the type's default value.

For example, for a `FormInput` marked as `Integer`, does a blank string represent `0` or `null`? Furthermore, should it run the `AfterStateUpdated` callback with a blank string which is type corrected to `0`? If you return the state,
then a blank string magically becomes `0` on your form!

To overcome this ambiguity, you can pass a boolean directly after your `AfterStateUpdated` method to tell Iridium whether you want your method run on blank entries.

```go
// If a user has a "" value for the age field, this callback will be skipped!
FormInput("Age").
    Integer().
    AfterStateUpdated(func(state int, ctx FieldContext) (int, error) {
        return state + 1,
    }, true)
    
// If a user has a "" value for the age field, the callback will still run.
// You'll be provided the integer's default value of `0`
FormInput("Age").
    Integer().
    AfterStateUpdated(func(state int, ctx FieldContext) (int, error) {
        return state + 1,
    }, false)
```
:::info Important Cavet For Default Behaviour
By default, Iridium will skip `AfterStateUpdated` when the form's field is blank to guard against ambiguity.

However, this only applies to types which are not `string` or any array type. Those are not ambiguous, as they are simply passed blank strings or arrays with lengths of 0. Hence, these
types' `AfterStateUpdated` methods will always be called on blank entries by default.

You can still override any default behaviour by passing `true` or `false` directly after your `AfterStateUpdated` method however.
:::


## Set
The `Set` method allows you to set the value of another form field. `Set` is a generated method that is received from [type generation](../getting-started/code_gen.md).

Set accepts 4 pieces of information:
* The path to the field you want to set.
* The value you want to set it to.
* The current field context.
* A generic type. (Optional via inference)

### Basic Set Example
Here is a basic example of setting the value of a `FormInput` based on the value of another field.
```go 
// Here, when a user enters their name into the "Name" field,
// it will automatically grab their last name and set the "LastName" field

FormInput("Name").
    Live(). // <- Live indicates this field should trigger a request to the server when interacted with.
    AfterStateUpdated(func(state string, ctx FieldContext) (string, error) {
        names := strings.Split(state, " ")
        if len(names) < 2 {
            return state, nil
        }
    
        Set[string](ctx, "LastName", names[1]) 
        return state, nil
    })
FormInput("LastName").
  Readonly()
## Get
```

### Set Types
`Set` accepts a generic type parameter, to allow you to set the value of a field to a specific type. This type is inferred by Go based on the type of the value you pass to it, so it
can be omitted to save you some typing.

```go
// Explicit
Set[string](ctx, "LastName", "Smith") // Accepts a string
Set[int](ctx, "Age", 25) // Accepts an int
Set[[]time.Time](ctx, "DaysOff", []time.Time{time.Now(), time.Now().Add(24 * time.Hour)}) // Accepts []time.Time

// Example of inferred type
Set(ctx, "Statues", []bool{true,false,true})
```
#### Target Types
*A `Set` type should match the target field's type.*

*Int Target Example:*
```go
FormInput("Age").
    Integer()
    
FormSwitch("CanDrink").
    Live().
    AfterStateUpdated(func(state bool, ctx FieldContext) (bool, error) {
        if state {
            Set[int](ctx, "Age", 18)
        }
        return state, nil 
    })
```

*Array Target Example:*
```go
FormSelect("Statues").
    Multiple(). // Multiple changes `Statues` type from `string` to `[]string`
    OptionsUnordered(map[string]string{"joe": "Joe", "miranda": "Miranda", "larry": "Larry"})
    
FormSwitch("AutoSelectManagers").
    Live().
    AfterStateUpdated(func(state bool, ctx FieldContext) (bool, error) {
        if state {
            Set[[]string](ctx, "Statues", []string{"joe", "miranda"})
        }
        return state, nil 
    })
```

:::info Type Targets at Compile Time
Without more advanced code generation (that may come in the future), Iridium can not enforce correct type targets at compile time.
Please keep this in mind when mutating the underlying type of a targeted field. If a `FormInput` is marked as `Integer`, or `Float`,
you should update `Set` calls targeting it to correctly match it's type, and so on for other fields.

If a type mismatch occurs, Iridium will error.
:::

## Pathing
Navigation is done by providing a path in the FieldContext's [Get](#get)/[GetArr](#getarr) & [Set](#set)/[Set](#setarr) methods.

### Inward
In this example, we'll navigate into a `FormGrid` to set a value:

```go 
// If a user updates "name", it will grab their last_name and set the "last_name" field
// inside the "details" grid. Note the pathing
FormInput("name").
    Live().
    AfterStateHydrated(func (value string, ctx FieldContext) (string, error){
        names := strings.Split(value, " ")
        if len(names) < 2 {
            return value, errors.New("Name does not have a last name")
        }
        ctx.Set("./details/last_name", names[1])
        return value, nil
    }),
    
FormGrid("details").
    Schema(
        // Automatically set whenever a user types in the "name" field
        TextInput("last_name")
    )
```

### Outward
In this example, we'll navigate out of a grid, to set a field on the main form

```go 
// We'll have a user enter their age, 
// then toggle a `CanDrink` switch for them
FormGrid("details").
    Schema(
        TextInput("age").
          Live().
          Number(). // Mark this as a number input
          AfterStateHydrated(func (value string, ctx FieldContext) (string, error){
              if val, ok := strconv.Atoi(x); ok == nil {
                  over17 := val > 17
		          ctx.Set("../CanDrink", over17)
	          }
	          return value, nil
          }),
    ),
FormSwitch("CanDrink")
```

### Relative
Pathing is relative, so if two elements are within the same layout, they can directly reference each other:
```go 
// We'll have a user enter their age, 
// then toggle a `CanDrink` switch for them
FormGrid("details").
    Schema(
        TextInput("age").
          Live().
          Number(). // Mark this as a number input
          AfterStateHydrated(func (value string, ctx FieldContext) (string, error){
              if val, ok := strconv.Atoi(x); ok == nil {
                  over17 := val > 17
                  // Note! -> No pathing required.
                  // Both are inside the `details` layout
		          ctx.Set("CanDrink", string(over17))
	          }
	          return value, nil
          }),
          FormSwitch("CanDrink")
    )
```

[//]: # ()
[//]: # (This examples shows how to navigate your tree to access different fields.)

[//]: # (* `Name` -> navigates into the details grid to find the last_name via `./details/last_name`)

[//]: # (* `First Name` -> navigates up & out of the grid to the name component to get it's value)

[//]: # ()
[//]: # (**Note**: If last_name wanted to access the first_name field, it could do so with `ctx.Get&#40;"first_name"&#41;` since it's pathing is relative to itself. )

[//]: # ()
[//]: # (:::tip Tip)

[//]: # (Notice how the last_name field inside the grid has it's data pushed to it via the name's `Set` call, and the first_name field fetches the name via it's `Get` function? You're able to pass data around in different ways within your form.)

[//]: # ()
[//]: # (**Note:** `first_name`'s `LabelFn` function is re-run on each render, hence it will always check the `name` field before formatting it's own value.)

[//]: # (:::)

## Chains
When using `ctx.Set`, inside one form element to set the value of another, it will also run any `AfterStateUpdated` methods attached to that form element. This chain will continue for as many fields exist with `AfterStateUpdated` methods that set each other's values 

### Example
```go
FormInput("name").
    Live().
    AfterStateUpdated(func(state string, ctx FieldContext) (string, error) {
        ctx.Set("city", "hi")
        return state, nil
    },
),
FormInput("city").
    Live().
    AfterStateUpdated(func(state string, ctx FieldContext) (string, error) {
        // This `AfterStateUpdated` method was fired when you changed the 
        // value of this field in `AfterStateUpdated` method inside 
        // of the name field
        fmt.Print(state) // state is now "hi". 
        return state, nil
    },
),
```

:::danger Infinite Loops
You're probably wondering, and yes, you absolutely can chain together `AfterStateUpdated` functions forever, if two fields continually update each other, or some cycle appears.

This will blow up your stack and panic your app, so please be mindful of this pitfall. Please test your forms before shipping them!
:::

### Chain Validation
When interacting with a form component via a `live` request, it will run the validation for the current field and any other fields affected during its [chain](#chains).

Iridium does not validate the entire form during live requests to avoid blasting the users with errors, if they start editing only one field.


## Live
The `Live` method applies [attributes](../advanced/attributes.md) to your form field that will trigger a request to the server when interacted with. For certain form elements the request is trigger
with no delay (say for switchs, radios, date/time pickers, etc.), and for others like the text input field, the live request is triggered after a debounce.

Any field marked `Live` will run it's [AfterStateUpdated](#afterstateupdated) hook when triggered.

### Live Attributes
The attributes applied during a live request are similar the following:

```html
<input hx-post="/form/live" hx-trigger="changed input delay:500ms"
    hx-target="form" hx-swap="outerHTML"/>

<!-- For inputs like a switch, there is no included delay -->
```

### Live for validation
If a field does not include a [AfterStateUpdated](#afterstateupdated) hook, `Live` can still be applied to trigger that field's validation lifecycle after it receives some input to provide a warning to 
the user if they have entered incorrect information.



## FieldContext
The field context provides useful methods for mutating your form within the [AfterStateUpdated](#afterstateupdated) method.

### Set
The FieldContext's `Set` method can be used to set the values of other fields. *This is a wrapper for [SetArr](#setarr).*

A basic example is as follows. When the user updates the field "name", it will set another form field called "First Name" with the first word in the name.

```go 
// Will run `AfterStateUpdated` if a user changes the `name`
FormInput("name").
    Live().
    AfterStateUpdated(func(state string, ctx FieldContext) (string, error) {
        // get the first & last names
        names := strings.Split(state, " ")
        // set the "first_name" field to the first name
        ctx.Set("first_name", names[0])
        return state, nil
    },
),

// The value of `first_name` is updated via 
// the `ctx.Set` function inside name's AfterStateUpdated callback
FormInput("first_name").
    Label("First Name"),
```

### SetArr
The FieldContext's `SetArr` method is used to all of a field's values:

```go 
// Will automatically select all the models for a particular
// car make, when the make is typed in
FormInput("make").
    Live().
    AfterStateUpdated(func(state string, ctx FieldContext) (string, error) {
        // Example method
        var ids []string
        ids = GetModelIdsByCarMake(state)
        
        ctx.SetArr("first_name", ids)
        return state, nil
    },
),

// This field contains all the models
FormSelect("model").
  Multiple()
```


:::info  Set or SetArr?
All values for the form, include fields that support one or many values, are stored as `[]string` apart of a `url.Values` variable behind the scenes.

`SetArr` allows you to directly set that `[]string` value for each form element, which is necessary if the form element you are mutating has multiple values. [Set](#set) is just a convenience
wrapper when your targeted field only support one value (like a switch).
:::


### Get
The FieldContext's `Get` method is used to fetch a value from another form field. *`Get` is a wrapper for [GetArr](#getarr).*

```go
FormSwitch("UpperCase").
  Labe("Upper case all content?"),
FormTextArea("Content").
  Live().
  AfterStateUpdated(func(state string, ctx FieldContext) (string, error) {
      if ctx.Get("UpperCase") == "ok" {
        return strings.ToUpper(state), nil
      }
      return state, nil
  })
```

*This is example is a bit contrived. You'd also want `FormSwitch("Uppercase")` to uppercase everything when toggled as well*

### GetArr
`GetArr` will return all the values of your targeted field:

```go
// This form field could have many values
FormSelect("Jobs").
  Multiple()

// We'll always make the first line of content be a list of the jobs selected.
FormTextArea("Content").
  Live().
  AfterStateUpdated(func(state string, ctx FieldContext) (string, error) {
      jobs := ctx.GetArr("Jobs")

      if len(jobs) > 0 {
          state = "Write up on the following jobs: " + strings.Join(jobs, ", ") + "\n" + state
      }
      return state, nil
  })
```

:::info  Get or GetArr?
All values for the form, include fields that support one or many values, are stored as `[]string` apart of a `url.Values` variable behind the scenes.

`GetArr` allows you to directly get that `[]string` value for each form element, which is necessary if the form element you are targeting has multiple values. [Get](#get) is just a convenience
wrapper when your targeted field only support one value (like a switch).
:::


### Data

### Model

###





## Client Side Reactivity
Iridium's core focus is on server-side validation & reactivity, however client-side validation & reactivity still has it's place. 

Iridium natively supports some basic [HTML input rules](https://developer.mozilla.org/en-US/docs/Web/HTML/Reference/Elements/input) and will support better Alpine.js hook integration in the future.

If you need access to client-side logic today, you'll need to read through our [attributes](../advanced/attributes.md) section.