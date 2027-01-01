# Files
`laravelfiles` stores Iridium's [file uploads](../docs/forms/components/fields/file_upload.md) on Laravel's disks, `s3` included.

```go
import "github.com/goiridium/iridium-laravel/laravelfiles"

var images = laravelfiles.Disk("public")

FormFileUpload("Image", images).Path("posts").
	Accept([]string{"image/*"}).
	MaxSizeBytes(5 << 20)

ImageColumn("Image").StateFn(laravelfiles.ColumnURL[models.Post](images, "posts"))
```

The column holds the file's name. Its path on the disk is `laravelfiles.Path("posts", name)`.

## URLs
A file's URL is the disk's own: public, signed or presigned, depending on the disk. For a disk Laravel doesn't serve, it's the plugin's signed file route, `iridium.files`.

| Helper | For |
|---|---|
| `ColumnURL[T](disk, dir)` | A table column's `StateFn` |
| `DisplayURL[T](disk, dir)` | A form display field |
| `disk.URL(ctx, dir, name)` | Your own code |

## Temporary uploads
Uploads wait on Laravel's `local` disk until the form is saved. When several servers share uploads, keep them on a disk they all reach:

```go
laravelfiles.Disk("s3").TempOn("s3")
```

An hourly tick deletes abandoned uploads. `laravelfiles.Sweep(ctx, olderThan)` runs the same cleanup yourself.

## Deleting a record's file
Deleting a record doesn't delete its file. Listen for the model's `Deleted` event and remove it from the disk, as you would for a file a Laravel handler stored.

```go
// listeners/post_images.go
func DeletePostImage(ctx context.Context, e model.Deleted[models.Post]) error {
	if e.Model.Image == "" {
		return nil
	}
	return storage.Use("public").Delete(ctx, laravelfiles.Path("posts", e.Model.Image))
}

// listeners/listeners.go: laravel.Listen(DeletePostImage)
```
