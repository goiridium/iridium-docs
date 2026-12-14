package columns

import (
	"fmt"

	"github.com/a-h/templ"
	"github.com/goiridium/iridium/core/context/ctxdriver"
)

// Examples for v1/docs/tables/columns/image.md. Each region is what the page
// shows, and the live example below it runs that exact code. The images are
// small SVGs drawn in demo.go, inlined as data: URIs so the examples work
// offline.

func init() {
	demo("image-column-intro",
		Table(getDriver()).Columns(
			// #region intro
			ImageColumn("Image"), // Product.Image holds the image URL
			// #endregion intro
			TextColumn("Name"),
		),
	)

	pathFn :=
		// #region path-fn
		// any name works: PathFn decides the image
		ImageColumn("Thumbnail").
			PathFn(func(ctx *ctxdriver.TableCell[Product]) (string, error) {
				return thumbnailURL(ctx.Model.Name, ctx.Model.Color), nil
			})
		// #endregion path-fn
	demo("image-column-path", Table(getDriver()).Columns(pathFn, TextColumn("Name")))

	_ =
		// #region path
		ImageColumn("Logo").
			Path("/static/logo.png") // the same image in every row
		// #endregion path

	_ =
		// #region path-remote
		ImageColumn("Avatar").
			PathFn(func(ctx *ctxdriver.TableCell[Product]) (string, error) {
				return fmt.Sprintf("https://cdn.example.com/products/%d.png", ctx.Model.ID), nil
			})
		// #endregion path-remote

	alt :=
		// #region alt
		ImageColumn("Image").
			AltPathFn(func(ctx *ctxdriver.TableCell[Product]) (string, error) {
				return "Photo of " + ctx.Model.Name, nil
			})
		// #endregion alt
	_ = alt

	rounded :=
		// #region rounded
		ImageColumn("Image").
			Rounded()
		// #endregion rounded
	roundedFn :=
		// #region rounded-fn
		ImageColumn("Image").
			RoundedFn(func(ctx *ctxdriver.TableCell[Product]) (bool, error) {
				return ctx.Model.Featured, nil
			})
		// #endregion rounded-fn
	_ = rounded
	demo("image-column-rounded", Table(getDriver()).Columns(roundedFn, TextColumn("Name"), TextColumn("Featured")))

	size :=
		// #region size
		ImageColumn("Image").
			ComponentAttributes(templ.Attributes{
				"style": "width: 3rem; height: 3rem; border-radius: 0.5rem",
			})
		// #endregion size
	demo("image-column-size", Table(getDriver()).Columns(size, TextColumn("Name")))
}

// thumbnailURL stands in for a URL your app builds, e.g. to a CDN.
func thumbnailURL(name, color string) string {
	return productImage(name, color)
}
