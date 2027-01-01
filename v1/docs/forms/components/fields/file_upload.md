# File Upload
The file upload component lets users pick files and upload them to your server.

Add one to your form like so:

<<< @/sandbox/morefields/file_upload.go#default-driver{go}

The field's value is the ID of the uploaded file, so back it with a `string` field on your model (or a `[]string` for [Multiple](#multiple)).

### Common Methods
For a list of common field component methods, see [here](./index.md).


## Getting started
:::danger Security
Accepting file uploads from your users can expose your application and its server to security risks that may not be immediately apparent.
Attackers often try to upload executable files (like `.php` files), files disguised as another type, or file names containing paths,
and then try to run those files by exploiting other parts of your application.

Iridium's built-in file driver and its configuration options are designed to mitigate common risks, but they aren't the whole job.
Additional measures, like [authentication](../../../authentication/index.md) and placing your application behind a firewall, are recommended.

Take your time with the options below, and restrict uploads as tightly as your use case allows.
:::

Iridium's file upload component is powered by [FilePond](https://pqina.nl/filepond/).

Files are uploaded as soon as your user picks them, into a temporary location tied to their form. When the form is saved, Iridium moves the form's files into permanent storage. If the user abandons the form, their temporary files never make it into storage.

A save waits for the files that are still uploading. After a second, the form says so by its Submit button ("Saving when the uploads finish"). A file that didn't upload, or that your field refused, holds the save: the field says why, until your user tries the file again or removes it.

Users can also paste a file, such as a screenshot. It goes to the upload field that has the focus, or else to the only one in view. While a modal is open, only the modal's own fields count.

## Drivers
The file upload component accepts a driver, which handles storing the files (following FilePond's server protocol).

By default, the file upload component uses our local file driver, which stores files on your server's disk (under `./storage/tmp` and `./storage/files`, see `RootFileTempStoragePath` and `RootFileStoragePath` in your [global config](../../../getting-started/global_config.md#file-storage-paths)). You can pass your own configured driver as the second argument:

<<< @/sandbox/morefields/file_upload.go#custom-driver{go}

You can also write
your own driver (any `files.FilePondDriver`, from `github.com/goiridium/iridium/core/files`) to store uploads anywhere else,
like AWS S3 or Google Cloud Storage. It's worth checking the [plugins](../../../plugins/index.md) page
to see if someone has already written a driver for your use case.

*Learn more about the [local file driver](../../../drivers/files/local.md).*

:::info About the live examples
The live examples on this page run entirely in your browser, which has no disk for the local driver to write to. They pass `uploads`, a small in-memory driver, as the second argument. Your uploads go nowhere but your own browser tab.
:::

<<< @/sandbox/morefields/file_upload.go#basic{go}

<IridiumDemo id="file-upload-basic" :min-height="160" />

## Path
The `Path` option sets the folder, inside your driver's storage, that this field's files are stored in.

::: code-group
<<< @/sandbox/morefields/file_upload.go#path{go} [static]
<<< @/sandbox/morefields/file_upload.go#path-fn{go} [callback]
:::

Every field, form and record using the same path shares that folder.

## Multiple
`Multiple` lets your field hold several files:

::: code-group
<<< @/sandbox/morefields/file_upload.go#multiple{go} [static]
<<< @/sandbox/morefields/file_upload.go#multiple-fn{go} [callback]
:::

<IridiumDemo id="file-upload-multiple" :min-height="220" />

A multiple upload's value is a `[]string` of file IDs. Its callbacks read it with the `As` builders and a `[]string` (see [Field Types](../../field_types.md#multiple-values)).

### Max Parallel Uploads
When several files are picked or dropped together, the browser uploads two at a time. `MaxParallelUploads` (or `MaxParallelUploadsFn`) changes that:

<<< @/sandbox/morefields/file_upload.go#max-parallel-uploads{go}

Uploads still stay within the field's [temporary limits](#temp-max-file-count).

## Draggable
The `Draggable` option lets users drag files onto your input box. Without it, users click the box and pick their files with their system's file picker.

::: code-group
<<< @/sandbox/morefields/file_upload.go#draggable{go} [static]
<<< @/sandbox/morefields/file_upload.go#draggable-fn{go} [callback]
:::

<IridiumDemo id="file-upload-draggable" :min-height="160" />

## Accept
The `Accept` method defines which types of files are accepted in your upload. It sets the input's [accept](https://developer.mozilla.org/en-US/docs/Web/HTML/Reference/Attributes/accept) attribute, so your user's file picker only offers matching files, and the server checks every upload against it too.

::: code-group
<<< @/sandbox/morefields/file_upload.go#accept{go} [static]
<<< @/sandbox/morefields/file_upload.go#accept-fn{go} [callback]
:::

<IridiumDemo id="file-upload-accept" :min-height="160" />

Someone who picks a file of another type is told what the field takes: "Expects .png or .jpg" above. Iridium names a type by the extension its files usually have, and a wildcard in words ("images"). `AcceptLabels` (or `AcceptLabelsFn`) names them your way:

<<< @/sandbox/morefields/file_upload.go#accept-labels{go}

`Accept` is another name for [AllowedMIMETypes](#allowed-mime-types). Both set the same list, so use one or the other.

## Capture
The `Capture` method is (mostly) a mobile option that lets users take a photo with their device's camera and upload it. It respects your [Accept](#accept) options. Read more on [MDN](https://developer.mozilla.org/en-US/docs/Web/HTML/Reference/Attributes/capture).

::: code-group
<<< @/sandbox/morefields/file_upload.go#capture{go} [static]
<<< @/sandbox/morefields/file_upload.go#capture-fn{go} [callback]
:::

With `Capture` the browser picks the camera. To pick it yourself, use `CaptureMode` (or `CaptureModeFn`) with `config.UserCapture` (the camera facing
the user) or `config.EnvironmentCapture` (the one facing away), from `github.com/goiridium/iridium/core/field/fields/config`:

<<< @/sandbox/morefields/file_upload.go#capture-mode{go}

`NoCapture()` and `NoCaptureFn(...)` turn it back off.

## Deletable
By default users can remove (or replace) the files a record already has. Call `Deletable(false)`, or return `false` from `DeletableFn`, to keep them: the uploader then offers
no remove or replace button for stored files, and the server refuses a save that drops one.

<<< @/sandbox/morefields/file_upload.go#deletable-fn{go}

Files the user uploaded since opening the form can always be taken back. `Deletable()` is the default.

## Visibility
`Visibility` decides, per file, whether the current user may open or download a stored file. The server answers `403` for a file it turns down.

<<< @/sandbox/morefields/file_upload.go#visibility{go}

A file the user can't see is still listed by name in the uploader, and a save keeps it.

## Max Size Bytes
The `MaxSizeBytes` option sets the maximum size of each file, in bytes. It defaults to 10 MB, and `0` means that the field has no limit of its own.

::: code-group
<<< @/sandbox/morefields/file_upload.go#max-size{go} [static]
<<< @/sandbox/morefields/file_upload.go#max-size-fn{go} [callback]
:::

<IridiumDemo id="file-upload-max-size" :min-height="160" />

The browser checks it to the byte as well, and shows sizes in units of 1024 bytes, as the server counts them: a limit of 5 MB is 5,242,880 bytes.

Every form request is capped as well, at [`MaxMultiPartFormSizeBytes`](../../../getting-started/global_config.md#max-multipart-form-size) (32 MB by default). The rest of the form is sent along with a file, so a field takes files up to 1 MB short of that: 31 MB by default. With `MaxSizeBytes(100 << 20)`, your user is told 31 MB, not 100, and in development your app logs a warning about it as it starts. To take larger files, raise the cap too.

*Checked on every upload.*

## Storage Max File Count
The `StorageMaxFileCount` option sets the maximum number of files your field can hold. There's no limit by default.

::: code-group
<<< @/sandbox/morefields/file_upload.go#storage-max-file-count{go} [static]
<<< @/sandbox/morefields/file_upload.go#storage-max-file-count-fn{go} [callback]
:::

<IridiumDemo id="file-upload-max-count" :min-height="220" />

On a single file field (without [Multiple](#multiple)), a new upload replaces the stored file, so only the new file is counted. When more files are
dropped or picked at once than the field takes, none of them is added, and a message says how many it takes.

*If you don't set a [TempMaxFileCount](#temp-max-file-count), it's 3 times the StorageMaxFileCount.*

*Checked on every upload, and [applies an implicit rule](../../validation.md#which-methods-have-implicit-rules) when the form is saved.*

## Temp Max File Count
The `TempMaxFileCount` option sets the maximum number of files one form can have waiting in temporary storage before it's saved.

::: code-group
<<< @/sandbox/morefields/file_upload.go#temp-max-file-count{go} [static]
<<< @/sandbox/morefields/file_upload.go#temp-max-file-count-fn{go} [callback]
:::

*Checked on every upload.*

## Storage Max Dir Size
The `StorageMaxDirSize` option sets the maximum total size, in bytes, of the storage folder for your field's [Path](#path). That folder is shared by every record using the path, so think of this as an app-wide quota: once it's full, every upload to the path is refused. There's no limit by default.

::: code-group
<<< @/sandbox/morefields/file_upload.go#storage-max-dir-size{go} [static]
<<< @/sandbox/morefields/file_upload.go#storage-max-dir-size-fn{go} [callback]
:::

*If you don't set a [TempMaxDirSize](#temp-max-dir-size), it's 2 times the StorageMaxDirSize.*

*Checked on every upload.*

## Temp Max Dir Size
The `TempMaxDirSize` option sets the maximum total size, in bytes, of the files one form can have waiting in temporary storage. It defaults to 100 MB.

::: code-group
<<< @/sandbox/morefields/file_upload.go#temp-max-dir-size{go} [static]
<<< @/sandbox/morefields/file_upload.go#temp-max-dir-size-fn{go} [callback]
:::

*Checked on every upload.*

## Max Filename Length
The `MaxFilenameLength` option sets the maximum length of a file name, in characters. It defaults to 250.

::: code-group
<<< @/sandbox/morefields/file_upload.go#max-filename-length{go} [static]
<<< @/sandbox/morefields/file_upload.go#max-filename-length-fn{go} [callback]
:::

<IridiumDemo id="file-upload-filename-length" :min-height="160" />

*Checked on every upload.*

## Blocked Extensions
The `BlockedExtensions` option sets the file extensions that can't be uploaded. You can write them with or without the leading `.`.

::: code-group
<<< @/sandbox/morefields/file_upload.go#blocked-extensions{go} [static]
<<< @/sandbox/morefields/file_upload.go#blocked-extensions-fn{go} [callback]
:::

<IridiumDemo id="file-upload-blocked-extensions" :min-height="160" />

:::warning Unsafe
Checking a file's extension is not a foolproof way to prevent malicious files from being uploaded. An honest user will be warned that their file is not
accepted due to their extension, but an attacker could simply rename a `.php` file to `.txt` and upload it.

For this reason, prefer [AllowedMIMETypes](#allowed-mime-types) instead.
:::

## Allowed Extensions
The `AllowedExtensions` option sets the only file extensions that can be uploaded.

::: code-group
<<< @/sandbox/morefields/file_upload.go#allowed-extensions{go} [static]
<<< @/sandbox/morefields/file_upload.go#allowed-extensions-fn{go} [callback]
:::

<IridiumDemo id="file-upload-allowed-extensions" :min-height="160" />

:::warning Unsafe
Checking a file's extension is not a foolproof way to prevent malicious files from being uploaded. An honest user will be warned that their file is not
accepted due to their extension, but an attacker could simply rename a `.php` file to `.txt` and upload it.

For this reason, prefer [AllowedMIMETypes](#allowed-mime-types) instead.
:::

## Allowed MIME Types
The `AllowedMIMETypes` option sets the MIME types that can be uploaded. Wildcards like `image/*` work too.

::: code-group
<<< @/sandbox/morefields/file_upload.go#allowed-mime-types{go} [static]
<<< @/sandbox/morefields/file_upload.go#allowed-mime-types-fn{go} [callback]
:::

<IridiumDemo id="file-upload-mime-types" :min-height="160" />

The server detects the MIME type from the file's contents (with Go's `http.DetectContentType`), so prefer this option over extension rules, which can
be spoofed.

A file whose name passes but whose content doesn't, such as a text file named `photo.png`, is refused with the types your field takes: "The file's content isn't of the expected type: .jpg, .png". They have the same names as in the browser's own message, your [`AcceptLabels`](#accept) included.

Content sniffing can't tell every format apart, so a few types also allow what they sniff as: text formats like `text/csv` or `application/json` allow plain text, XML formats like `image/svg+xml` allow XML, and Office documents allow zip archives (or any binary data, for the legacy formats). A file matched that way must also carry one of the type's usual extensions (`.csv`, `.json`, `.svg`, `.docx`, `.doc`, ...): `application/msword` takes `letter.doc`, but not a program named `setup.exe`. To take any file of the generic kind whatever its name, list the generic type itself (`text/plain`, `application/zip`, `application/octet-stream`).

## File Rules
The `FileRules` option allows you to add your own validation rules for your file uploads. They run on every upload, alongside the options above, and a failing rule refuses the upload with your message. They run again when the form is saved, along with the size and count limits (and [StorageMaxDirSize](#storage-max-dir-size)), so a save can't get around them.

<<< @/sandbox/morefields/file_upload.go#file-rules{go}

<IridiumDemo id="file-upload-file-rules" :min-height="160" />

A rule with `PerFile: true` only sees the file being uploaded. Any other rule sees your field's stored files plus the new one, which is handy for counting.

The `rules` package has the built-in file rules ready to use as well:

<<< @/sandbox/morefields/file_upload.go#built-in-file-rules{go}

## Validation & Rules
### Server Side
Every upload is checked by Iridium against your field's options and [file rules](#file-rules) **before** your driver ever sees it. This happens for custom drivers too, so you don't need to re-implement these checks in your own driver.

Your field's ordinary rules (`Required`, `Rules`, `ValidateFn`, ...) check the field's value, the list of file IDs, when the form is submitted:

<<< @/sandbox/morefields/file_upload.go#required{go}

<IridiumDemo id="file-upload-required" :min-height="160" />

### Client side
FilePond checks the file count, size, type, extension and name length in the browser as well, based on your component's options, so honest users get feedback before uploading anything. Options set with a callback, such as `MaxSizeBytesFn`, follow live updates. If you want greater control, we recommend [overriding](../../../advanced/overriding/index.md) the
file upload component yourself.
