# Text Area
The text area component allows users to enter in multi-line text into a resizable box.

You can create a text area component as so:

```go
FormTextArea("notes")
```

## Placeholder
You can define the placeholder text inside your form text area using the `Placeholder` method. (This is not a default value and is never submitted with your form. For default values see [here](../../index.md))

```go
// static
FormTextArea("notes").
    Placeholder("Please write your notes here!")

// callback
FormTextArea("notes").
    PlaceholderFn(
        func (ctx FieldContext) string {
            return "Place write your notes here!"
        }
    )
```

## Resizeable
You can deceide whether the user can resize your text area box as so:

```go
// static
FormTextArea("notes").
    Resizable()

// callback
FormTextArea("notes").
    ResizeableFn(
        func (ctx FieldContext) bool {
            return false
        }
    )
```