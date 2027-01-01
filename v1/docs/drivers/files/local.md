# Local File Driver
Iridium bundles a local file driver to get you started with uploading files to your server's disk.

Our driver is one interpretation of a server-side file store designed to work with [filepond](https://pqina.nl/filepond/), the uploader behind the [FileUpload](../../forms/components/fields/file_upload.md) field.

#### Forking
We encourage you to fork our driver and customize it if our interpretation doesn't fit your requirements.
The source code is in Iridium's `core/files/local_file_upload.go`.

Create a new file in your project, copy our contents, and start customizing. It must implement our `files.FilePondDriver` interface (see [Writing your own](#writing-your-own)) and meet the expectations of [filepond](https://pqina.nl/filepond/docs/api/server/).

## Introduction
Create a `LocalFileUploader` and pass it to your [FileUpload](../../forms/components/fields/file_upload.md):

<<< @/sandbox/drivers/files.go#new{go}

* The first argument is the root directory for temporary files: uploads wait there until their form is saved.
* The second is the root directory for permanent files.
* The third adds an `Access-Control-Expose-Headers: Content-Disposition` header when files are served back, so a page on another origin can read the file's name. Leave it `false` unless you need that.

A `FileUpload` without a driver uses this driver too, with your [config's](../../getting-started/global_config.md) `RootFileTempStoragePath` and `RootFileStoragePath` (`./storage/tmp` and `./storage/files` by default).
It reads those paths each time the field is used, so a form built before `iridium.NewApp(cfg)` runs (in a package-level variable, say) still stores its files where your config says.

You can also change the directories after creating the driver:

<<< @/sandbox/drivers/files.go#setters{go}

:::tip
Keep both directories on the same disk: files are moved into permanent storage with a rename, which can't cross file systems.
:::

## Directories
The roots passed into the file driver are just that, roots. Each `FileUpload` stores its files in a folder below them, set with its `Path`:

<<< @/sandbox/drivers/files.go#path{go}

Every field, form and record using the same path shares that folder. `PathFn` picks the path per request, but it must give a record's form the same folder every time, or the form won't find the files it saved. Build it from values you control: the path isn't cleaned, so a value a user can change could point outside your storage. See [Path](../../forms/components/fields/file_upload.md#path).

For a field with `Path("planets")`, files end up at:
* `./storage/tmp/planets/.drafts/<draft>/<uuid>_<name>` while the form is open, one folder per form draft so users never see each other's uploads,
* `./storage/files/planets/<uuid>_<name>` once the form is saved.

### Brief introduction to filepond
We encourage you to read the [official documentation](https://pqina.nl/filepond/docs/api/server/)
to learn more about how filepond talks to a server.

Here's a summary of how our driver works:
1. A user selects a file in the file uploader.
2. The file is uploaded right away, into the form's folder in temporary storage.
3. The server returns a unique identifier (a UUID) for the file to the browser. If the user removes the file before saving, it's deleted from temporary storage.
4. When the user submits the form, the UUIDs are sent back with it. Once the form passes validation, and before your form's action runs, Iridium moves those files from temporary to permanent storage. Your model's field holds their UUIDs. If the action then fails without saving, the moved files are deleted again.
5. A file the user removed from an existing record is deleted from storage once the saved record no longer references it.

*If a user uploads a file, then doesn't submit the form, or leaves the page, etc., the file stays in temporary storage forever.* This is by design: enable our prebuilt [janitor](#janitor) to periodically clean up temporary storage, or implement your own cleanup.

## UUIDs and file names
Our driver gives every upload a UUID, and stores the file as `<uuid>_<original name>`, so two files with the same name never collide. Names too long for the file system are shortened, keeping their extension.

When a file is served back, the UUID is stripped and the original file name is returned. Images, PDFs and plain text are shown in the browser; everything else (HTML and SVG included) is downloaded, so an uploaded page can never run on your site.

## Janitor
We have written a simple janitor that you can enable, or use as a reference for your own. It deletes the files in a directory that are older than a maximum age, checking at an interval (by default every 30 minutes, for files older than 24 hours):

<<< @/sandbox/drivers/files.go#janitor{go}

Only point it at your temporary directory: it deletes every old file it finds, in every folder below.

Each uploader runs its own janitor: calling `StartJanitor` again on the same uploader stops its previous one, and another uploader's (another app's) keeps running. The uploader's `StopJanitor` stops it:

<<< @/sandbox/drivers/files.go#stop-janitor{go}

To run the sweep on a schedule of your own instead (one sweep per server, from your job runner), call `files.SweepTemp(dir, olderThan)` once each time: it's the janitor's sweep, run once.

## Writing your own
To store files elsewhere (S3, Google Cloud Storage, a database), write a type that implements `files.FilePondDriver` and pass it to your `FileUpload` instead. Check the [plugins](../../plugins/index.md) first, in case someone already has.

```go
type FilePondDriver interface {
	Process(ctx context.Context, files []*FileMetadata, tmpDirectory, owner string) (string, error)
	MoveProcessed(ctx context.Context, fileUID, storageDirectory, owner string) error
	Revert(ctx context.Context, fileUID, tmpDirectory, owner string) error
	Load(w http.ResponseWriter, r *http.Request, fileUID, storageDirectory string) error
	Delete(ctx context.Context, fileUID, storageDirectory string) error
	StatStorageFile(ctx context.Context, fileUID, storageDirectory string) (*FileReadData, error)
	ListStorageFiles(ctx context.Context, storageDirectory string) (map[string]*FileReadData, error)
	ListTempFiles(ctx context.Context, tmpDirectory, owner string) (map[string]*FileReadData, error)
}
```

Every method but `Load` (which has the request) runs in `ctx`, the request's context: pass it to your storage service's calls. The directory arguments are a field's [path](#directories), not full paths: your driver decides where they live. Uploads always belong to a form draft (`owner` is the draft's ID), which keeps each draft's temporary files apart. `Process` gets one file per call, and returns the ID your other methods look it up by.

* `StatStorageFile` returns one stored file, or `nil, nil` when there is none: an object store's HEAD, a database's lookup by key. Iridium looks the files a value refers to up this way, one at a time, rather than listing the directory.
* `ListStorageFiles` lists a directory. Iridium only calls it to enforce a field's [`StorageMaxDirSize`](../../forms/components/fields/file_upload.md).
* `ListTempFiles` lists one draft's temporary files. Iridium calls it to enforce the temporary limits, to check that a file a form names is one of
  the draft's uploads, and when it renders a field that holds a file it hasn't stored yet, to describe that upload to the browser.
* When `MoveProcessed` finds the file already in storage (another submit of the same form stored it), return `files.ErrAlreadyStored`. Iridium then knows this save didn't store the file, and won't delete it if the save fails.

## Limitations
* Our driver doesn't support chunked uploads, or filepond's `fetch` and `restore`.
* Files live on one server's disk. If you run several servers, give them shared storage or use a driver for a storage service.
