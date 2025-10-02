# File Upload
The file upload component allows users to select files and then upload them to your server.

Iridium is not a batteries included framework (we just do your UI), so the setup process for our file upload component is more involved & requires you to make personal decisions about how your app handles files.

You can include a file upload component as so:
```go
FormFileUpload("spreadsheets")
```

## Multiple
You can define if your `FileUpload` component allows multi files as so:

```go
// static
FormFileUpload("spreadsheets").
    Multiple()


// callback
FormFileUpload("spreadsheets").
    MultipleFn(
        func (ctx FieldContext) bool {
            return false
        }
    )
```

## Max Files
The `MaxFiles` method will specify the maximum number of files allowed.

This is generally used along side the [multiple](#multiple) configuration option.

```go
// static
FormFileUpload("images").
    MaxFiles(3)

// callback
FormFileUpload("images").
    MaxFilesFn(
        func (ctx FieldContext) int {
            return 5
        }
    )
```

## Draggable 
The `Draggable` option will allow users to drag file(s) into your input box. The default behaviour requires users to click on the box and then select their files with their system's file manager.

```go
// static
FormFileUpload("spreadsheets").
    Draggable()

// callback
FormFileUpload("spreadsheets").
    DraggableFn(
        func (ctx FieldContext) bool {
            return false
        }
    )
```

## Accept
The accepted method will define which types of files are accepted in your upload. This applies the following HTML input tag as seen [here](https://developer.mozilla.org/en-US/docs/Web/HTML/Reference/Attributes/accept).

```go
// static
FormFileUpload("images").
    Accept([]string{
        "image/png", "image/jpeg"
    })

// callback
FormFileUpload("images").
    Accept(
        func (ctx FieldContext) []string {
            return []string{
                "video/*",
            }
        }
    )
```

## Capture
The Capture method is (generally) a mobile specific option that allows users to open specific device camera to generate a image file to upload. It will respect your [Accept](#accept) options. Read more [here](https://developer.mozilla.org/en-US/docs/Web/HTML/Reference/Attributes/capture).

```go
// static
FormFileUpload("images").
    Capture(config.UserCapture). // for front facing camera
    Caputre(config.EnvironmentCapture) // for back facing camera

// callback
FormFileUpload("images").
    CaptureFn(
        func (ctx FieldContext) config.FileUploadCapture {
            return config.UserCapture
        }
    )
```

## Max Size KB
The `MaxSizeKB` option will specify the maximum file sizes allowed in KB.

If using the [multiple](#multiple) option, this will limit the file size of each file provided.

```go
// static
FormFileUpload("images").
    MaxSizeKB(1024)

// callback
FormFileUpload("images").
    MaxSizeKBFn(
        func (ctx FieldContext) int {
            return 2048
        }
    )
```

## Async
The `Async` method allows you to immediantly upload a user's chosen file as soon as it is selected. The default file upload box will wait till the user submits their form to post their files.

```go
// static
FormFileUpload("images").
    Async()

// callback
FormFileUpload("images").
    AsyncFn(
        func (ctx FieldContext) bool {
            return true
        }
    }
```