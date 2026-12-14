package displayfields

import "github.com/goiridium/iridium/core/context/ctxform"

func init() {
	demo("display-image-basic",
		// #region image-basic
		DisplayImage("Photo").Alt("Monstera"),        // the value is the image's address
		DisplayImage("Gallery").Alt("Monstera leaf"), // a row of images
		// #endregion image-basic
	)

	demo("display-image-size",
		// #region image-size
		DisplayImage("Photo").Alt("Monstera").Size("xl"),        // 160px high
		DisplayImage("Gallery").Alt("Monstera leaf").Size("sm"), // 32px high
		// #endregion image-size
	)

	demo("display-image-circular",
		// #region image-circular
		DisplayImage("Supplier.Name").
			Label("Supplier").
			URLFn(supplierAvatar).
			Size("lg").
			Circular(),
		// #endregion image-circular
	)

	demo("display-image-url",
		// #region image-url
		DisplayImage("Supplier.Name").
			Label("Supplier").
			URLFn(func(value string, ctx *ctxform.Field[Plant]) (string, error) {
				// a stored value into its image's address, such as
				// "logos/greenhouse.png" into "/files/logos/greenhouse.png"
				return supplierAvatar(value, ctx)
			}).
			Alt("Supplier logo"), // the value's text without one
		// #endregion image-url
	)
}

// supplierAvatar draws a supplier's initials.
func supplierAvatar(value string, ctx *ctxform.Field[Plant]) (string, error) {
	if value == "" {
		return "", nil // no image
	}
	return avatar(value[:1], "#15803d"), nil
}
