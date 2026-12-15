package drivers

import (
	"time"

	"github.com/goiridium/iridium/core/files"
)

// Examples for v1/docs/drivers/files/local.md. The local file driver writes
// to disk, which the docs' in-browser sandbox doesn't have, so these compile
// but aren't served.
func localFileSnippets() {
	// #region new
	uploader := files.NewLocalFileUploader(
		"./storage/tmp",   // temporary storage, until the form is saved
		"./storage/files", // permanent storage
		false,             // expose Content-Disposition to cross-origin requests
	)

	FormFileUpload("Photo", uploader)
	// #endregion new

	// #region setters
	files.NewLocalFileUploader("", "", false).
		TempStoragePath("/var/lib/app/uploads/tmp").
		StoragePath("/var/lib/app/uploads/files").
		LoadCORSEnabled(true)
	// #endregion setters

	// #region path
	FormFileUpload("Photo", uploader).
		Path("planets") // ./storage/files/planets
	// #endregion path

	// #region janitor
	// Every 30 minutes, delete temporary files older than 24 hours.
	uploader.StartJanitor("./storage/tmp", 30*time.Minute, 24*time.Hour)
	// #endregion janitor

	// #region stop-janitor
	uploader.StopJanitor() // stops the janitor this uploader started
	// #endregion stop-janitor
}

// #region interface
// The compiler checks the local driver is a files.FilePondDriver.
var _ files.FilePondDriver = (*files.LocalFileUploader)(nil)

// #endregion interface
