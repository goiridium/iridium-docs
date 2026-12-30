package morefields

import (
	"strings"

	"github.com/goiridium/iridium/core/context/ctxform"
	"github.com/goiridium/iridium/core/context/ctxrules"
	fieldConfig "github.com/goiridium/iridium/core/field/fields/config"
	"github.com/goiridium/iridium/core/files"
	"github.com/goiridium/iridium/core/rules"
)

// Examples for v1/docs/forms/components/fields/file_upload.md. Each region is
// what the page shows, and the live example below it runs that exact code.
//
// The live examples run in the reader's browser, which has no disk for the
// local driver, so they pass uploads, an in-memory driver (memdriver.go).
var uploads = newMemoryDriver()

func init() {
	basic :=
		// #region basic
		FormFileUpload("Attachment", uploads)
		// #endregion basic
	demo("file-upload-basic", basic)

	multiple :=
		// #region multiple
		FormFileUpload("Photos", uploads).
			Multiple() // model field: Photos []string
		// #endregion multiple
	demo("file-upload-multiple", multiple)

	draggable :=
		// #region draggable
		FormFileUpload("Attachment", uploads).
			Draggable()
		// #endregion draggable
	demo("file-upload-draggable", draggable)

	accept :=
		// #region accept
		FormFileUpload("Attachment", uploads).
			Accept([]string{"image/png", "image/jpeg"})
		// #endregion accept
	demo("file-upload-accept", accept)

	maxSize :=
		// #region max-size
		FormFileUpload("Attachment", uploads).
			MaxSizeBytes(100 << 10) // 100 KB
		// #endregion max-size
	demo("file-upload-max-size", maxSize)

	maxCount :=
		// #region storage-max-file-count
		FormFileUpload("Photos", uploads).
			Multiple().
			StorageMaxFileCount(2)
		// #endregion storage-max-file-count
	demo("file-upload-max-count", maxCount)

	nameLength :=
		// #region max-filename-length
		FormFileUpload("Attachment", uploads).
			MaxFilenameLength(12)
		// #endregion max-filename-length
	demo("file-upload-filename-length", nameLength)

	blocked :=
		// #region blocked-extensions
		FormFileUpload("Attachment", uploads).
			BlockedExtensions([]string{"exe", "php"})
		// #endregion blocked-extensions
	demo("file-upload-blocked-extensions", blocked)

	allowed :=
		// #region allowed-extensions
		FormFileUpload("Attachment", uploads).
			AllowedExtensions([]string{"txt", "csv"})
		// #endregion allowed-extensions
	demo("file-upload-allowed-extensions", allowed)

	mimeTypes :=
		// #region allowed-mime-types
		FormFileUpload("Attachment", uploads).
			AllowedMIMETypes([]string{"image/*"})
		// #endregion allowed-mime-types
	demo("file-upload-mime-types", mimeTypes)

	fileRules :=
		// #region file-rules
		FormFileUpload("Attachment", uploads).
			FileRules(&rules.FileRule{
				PerFile: true, // judge each new file on its own
				ValidationCallback: func(ctx ctxrules.ICtxRule, fs []rules.FileRuleData) error {
					for _, f := range fs {
						if strings.Contains(strings.ToLower(f.GetName()), "secret") {
							return rules.NewValidationError("No secrets, please.")
						}
					}
					return nil
				},
			})
		// #endregion file-rules
	demo("file-upload-file-rules", fileRules)

	required :=
		// #region required
		FormFileUpload("Attachment", uploads).
			Required()
		// #endregion required
	demo("file-upload-required", required)
}

// The callback forms and the options that need a real disk or device. They
// aren't served, but they compile with everything above so they can't drift.
func fileUploadCallbacks() {
	// #region default-driver
	FormFileUpload("Attachment") // Iridium's local file driver
	// #endregion default-driver

	// #region custom-driver
	driver := files.NewLocalFileUploader(
		"./uploads/tmp",   // temporary storage, until the form is saved
		"./uploads/files", // permanent storage
		false,             // send CORS headers when serving files back
	)
	FormFileUpload("Attachment", driver)
	// #endregion custom-driver

	// #region path
	FormFileUpload("Attachment").
		Path("invoices") // ./storage/files/invoices
	// #endregion path

	// #region path-fn
	FormFileUpload("Attachment").
		PathFn(func(ctx *ctxform.Field[Booking]) (string, error) {
			return "invoices", nil
		})
	// #endregion path-fn

	// #region capture-mode
	FormFileUpload("Photos").
		Accept([]string{"image/*"}).
		CaptureMode(fieldConfig.EnvironmentCapture) // the camera facing away
	// #endregion capture-mode

	// #region deletable-fn
	FormFileUpload("Attachment").
		// Once the booking is saved, its attachment stays
		DeletableFn(func(ctx *ctxform.Field[Booking]) (bool, error) {
			model, err := ctx.GetModel()
			return err != nil || model.ID == 0, nil
		})
	// #endregion deletable-fn

	// #region max-parallel-uploads
	FormFileUpload("Photos").
		Multiple().
		MaxParallelUploads(4) // upload four files at a time instead of two
	// #endregion max-parallel-uploads

	// #region visibility
	FormFileUpload("Attachment").
		Visibility(func(ctx *ctxform.Field[Booking], fileUID string) bool {
			// e.g. only the people who may see this booking's files
			return canSeeFiles(ctx)
		})
	// #endregion visibility

	// #region multiple-fn
	FormFileUpload("Photos").
		MultipleFn(func(ctx *ctxform.Field[Booking]) (bool, error) {
			return true, nil
		})
	// #endregion multiple-fn

	// #region draggable-fn
	FormFileUpload("Attachment").
		DraggableFn(func(ctx *ctxform.Field[Booking]) (bool, error) {
			return true, nil
		})
	// #endregion draggable-fn

	// #region accept-fn
	FormFileUpload("Attachment").
		AcceptFn(func(ctx *ctxform.Field[Booking]) ([]string, error) {
			return []string{"video/*"}, nil
		})
	// #endregion accept-fn

	// #region accept-labels
	FormFileUpload("Contract").
		Accept([]string{"application/pdf", "application/msword"}).
		AcceptLabels([]string{"PDF", "Word"}) // "Expects PDF or Word"
	// #endregion accept-labels

	// #region capture
	FormFileUpload("Photos").
		Accept([]string{"image/*"}).
		Capture()
	// #endregion capture

	// #region capture-fn
	FormFileUpload("Photos").
		Accept([]string{"image/*"}).
		CaptureFn(func(ctx *ctxform.Field[Booking]) (bool, error) {
			return true, nil
		})
	// #endregion capture-fn

	// #region max-size-fn
	FormFileUpload("Attachment").
		MaxSizeBytesFn(func(ctx *ctxform.Field[Booking]) (int64, error) {
			return 5 << 20, nil // 5 MB
		})
	// #endregion max-size-fn

	// #region storage-max-file-count-fn
	FormFileUpload("Photos").
		Multiple().
		StorageMaxFileCountFn(func(ctx *ctxform.Field[Booking]) (int, error) {
			return 5, nil
		})
	// #endregion storage-max-file-count-fn

	// #region temp-max-file-count
	FormFileUpload("Photos").
		Multiple().
		TempMaxFileCount(10)
	// #endregion temp-max-file-count

	// #region temp-max-file-count-fn
	FormFileUpload("Photos").
		Multiple().
		TempMaxFileCountFn(func(ctx *ctxform.Field[Booking]) (int, error) {
			return 10, nil
		})
	// #endregion temp-max-file-count-fn

	// #region storage-max-dir-size
	FormFileUpload("Photos").
		StorageMaxDirSize(10 << 30) // 10 GB across everything stored under this Path
	// #endregion storage-max-dir-size

	// #region storage-max-dir-size-fn
	FormFileUpload("Photos").
		StorageMaxDirSizeFn(func(ctx *ctxform.Field[Booking]) (int64, error) {
			return 10 << 30, nil
		})
	// #endregion storage-max-dir-size-fn

	// #region temp-max-dir-size
	FormFileUpload("Photos").
		TempMaxDirSize(500 << 20) // 500 MB
	// #endregion temp-max-dir-size

	// #region temp-max-dir-size-fn
	FormFileUpload("Photos").
		TempMaxDirSizeFn(func(ctx *ctxform.Field[Booking]) (int64, error) {
			return 500 << 20, nil
		})
	// #endregion temp-max-dir-size-fn

	// #region max-filename-length-fn
	FormFileUpload("Attachment").
		MaxFilenameLengthFn(func(ctx *ctxform.Field[Booking]) (int, error) {
			return 100, nil
		})
	// #endregion max-filename-length-fn

	// #region blocked-extensions-fn
	FormFileUpload("Attachment").
		BlockedExtensionsFn(func(ctx *ctxform.Field[Booking]) ([]string, error) {
			return []string{"php"}, nil
		})
	// #endregion blocked-extensions-fn

	// #region allowed-extensions-fn
	FormFileUpload("Attachment").
		AllowedExtensionsFn(func(ctx *ctxform.Field[Booking]) ([]string, error) {
			return []string{"png"}, nil
		})
	// #endregion allowed-extensions-fn

	// #region allowed-mime-types-fn
	FormFileUpload("Attachment").
		AllowedMIMETypesFn(func(ctx *ctxform.Field[Booking]) ([]string, error) {
			return []string{"image/png"}, nil
		})
	// #endregion allowed-mime-types-fn

	// #region built-in-file-rules
	FormFileUpload("Photos").
		Multiple().
		FileRules(
			rules.MaxFileSize(2<<20),
			rules.MaxFileCount(4),
			rules.AllowedExtensions([]string{"png", "jpg"}),
			rules.AllowedMIMETypes([]string{"image/png", "image/jpeg"}),
		)
	// #endregion built-in-file-rules
}

func canSeeFiles(ctx *ctxform.Field[Booking]) bool { return true }
