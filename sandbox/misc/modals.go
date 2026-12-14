package misc

import (
	"fmt"
	"github.com/a-h/templ"
	"net/http"

	"github.com/goiridium/iridium-icons/icon"
	"github.com/goiridium/iridium-icons/icon/icons"
	"github.com/goiridium/iridium/core/action/actions"
	"github.com/goiridium/iridium/core/context/ctxform"
	"github.com/goiridium/iridium/core/context/ctxtable"
	irpages "github.com/goiridium/iridium/core/page/pages"
	corepanel "github.com/goiridium/iridium/core/panel"
	"github.com/goiridium/iridium/network/middleware"
	"github.com/goiridium/iridium/network/wrapper"

	"github.com/goiridium/iridium-docs/sandbox/examples"
	"github.com/goiridium/iridium-docs/sandbox/pages"
	"github.com/goiridium/iridium/core/context/ctxdriver"
)

// Examples for v1/tutorials/attributes/index.md. Each region is what the
// page shows, and the live example below it runs that exact code.

// BookRowAction is the type of a row action on the shelf table.
type BookRowAction = actions.ActionResolvable[*ctxtable.TableRowAction[pages.Book], *ctxtable.TableRowAction[pages.Book], pages.Book]

func init() {
	examples.Table("modals-table", shelfTable())
	examples.Table("modals-edit", shelfTable().RowActions(editAction()))
	examples.Table("modals-confirm", shelfTable().RowActions(lendAction(lend)))

	// The last steps need a page of their own (for its route), so they're
	// whole panels.
	modalsPanel("modals-preview", func() *irpages.PanelTablePage[pages.Book] {
		return NewShelfPage(previewAction())
	})
	modalsPanel("modals-shelf", func() *irpages.PanelTablePage[pages.Book] {
		return NewFullShelfPage()
	})
}

func modalsPanel(slug string, page func() *irpages.PanelTablePage[pages.Book]) {
	examples.Panel(slug, "shelf", func(mux *http.ServeMux, path string) *corepanel.Panel {
		return corepanel.New(mux).
			ID(slug).
			Path(path).
			PanelItems(page()).
			PanelMiddleware(middleware.Spa)
	})
}

// #region table
func shelfTable() *BookTable {
	return Table(getDriver()).
		Columns(
			TextColumn("Title"),
			TextColumn("Author"),
			IconColumn("InStock").
				Label("In stock").
				IconFn(func(ctx *ctxdriver.TableCell[pages.Book]) (*icon.Icon, error) {
					if ctx.Model.InStock {
						return icons.Check, nil
					}
					return icons.Minus, nil
				}),
		)
}

// #endregion table

// #region edit
func editAction() *BookRowAction {
	return RowAction("Edit").
		Icon(icons.Pencil).
		Outline().
		ModalTitle("Edit book").
		ModalSubmitLabel("Save").
		ModalForm(
			// The form loads the clicked row through its driver
			Form(getDriver()).
				Schema(
					FormInput("Title").Required(),
					FormInput("Author").Required(),
					FormInput("Year").Integer(),
				).
				Action(func(ctx *ctxform.FormSubmit[pages.Book]) error {
					_, err := ctx.Save()
					return err
				}),
		)
}

// #endregion edit

// #region confirm
func lendAction(callback func(ctx *ctxtable.TableRowAction[pages.Book]) error) *BookRowAction {
	return RowAction("Lend").
		Icon(icons.Handshake).
		Outline().
		HiddenFn(func(ctx *ctxtable.TableRowAction[pages.Book]) (bool, error) {
			return !ctx.Model.InStock, nil
		}).
		RequiresConfirmation().
		ConfirmationTitleFn(func(ctx *ctxtable.TableRowAction[pages.Book]) (string, error) {
			return "Lend " + ctx.Model.Title + "?", nil
		}).
		ConfirmationMessage("It'll be marked as out of stock until it comes back.").
		Callback(callback)
}

// lend marks the clicked book as out on loan.
func lend(ctx *ctxtable.TableRowAction[pages.Book]) error {
	ctx.Model.InStock = false
	if _, err := getDriver().Update(ctx.Request.Context(), ctx.Model); err != nil {
		return err
	}
	ctx.RefreshTable()
	return nil
}

// #endregion confirm

// #region preview-page
func NewShelfPage(rowActions ...actions.IActionResolvable[pages.Book]) *irpages.PanelTablePage[pages.Book] {
	return PanelTablePage("Shelf", shelfTable().RowActions(rowActions...)).
		// Served at <panel>/shelf/preview/{id}, behind the page's middleware
		CustomRoutes(func(mux wrapper.IMux) {
			mux.HandleFunc("GET /preview/{id}", func(w http.ResponseWriter, r *http.Request) {
				book, err := getDriver().FindByID(r.Context(), r.PathValue("id"))
				if err != nil || book == nil {
					http.NotFound(w, r)
					return
				}
				bookPreview(*book).Render(r.Context(), w)
			})
		})
}

// #endregion preview-page

// #region preview-action
func previewAction() *BookRowAction {
	return RowAction("Preview").
		Icon(icons.Eye).
		Outline().
		// No Callback: clicking only runs the attributes below
		AttributesFn(func(ctx *ctxtable.TableRowAction[pages.Book]) (templ.Attributes, error) {
			url := fmt.Sprintf("%s/shelf/preview/%d", ctx.PanelPath(), ctx.Model.ID)
			return templ.Attributes{
				// Iridium's modal opens on an `open-modal` event,
				// and loads `url` into itself
				"@click": fmt.Sprintf("$dispatch('open-modal', { url: '%s', size: 'sm' })", url),
			}, nil
		})
}

// #endregion preview-action

// #region server-open
// lendAndShow lends the book, then opens its preview from the server.
func lendAndShow(ctx *ctxtable.TableRowAction[pages.Book]) error {
	if err := lend(ctx); err != nil {
		return err
	}
	// The same event as the Preview button's, sent by the server this time
	ctx.Trigger("open-modal", map[string]string{
		"url":  fmt.Sprintf("%s/shelf/preview/%d", ctx.PanelPath(), ctx.Model.ID),
		"size": "sm",
	})
	return nil
}

// #endregion server-open

// #region full
func NewFullShelfPage() *irpages.PanelTablePage[pages.Book] {
	return NewShelfPage(
		previewAction(),
		editAction(),
		lendAction(lendAndShow),
	)
}

// #endregion full
