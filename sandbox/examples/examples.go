// Package examples collects the pages the docs embed. Each docs example is a
// page of the sandbox panel, served at /sandbox/<slug>; the slug is the id the
// <IridiumDemo> component loads.
package examples

import (
	"fmt"
	"reflect"
	"strings"

	"github.com/iridiumgo/iridium/core"
	"github.com/iridiumgo/iridium/core/context/ctxForm"
	"github.com/iridiumgo/iridium/core/form"
	"github.com/iridiumgo/iridium/core/notification"
	"github.com/iridiumgo/iridium/core/page/panel"
	"github.com/iridiumgo/iridium/core/page/panel/IPanel"
)

type Example struct {
	Slug string
	Page IPanel.IPanelPage
}

var all []Example

// Add registers p under slug. Slugs must be unique across the docs.
func Add(slug string, p IPanel.IPanelPage) {
	for _, e := range all {
		if e.Slug == slug {
			panic("examples: duplicate slug " + slug)
		}
	}
	all = append(all, Example{Slug: slug, Page: p})
}

// Form serves f as the docs example <slug>. Submitting it runs Iridium's
// validation and, when that passes, a toast shows what Go received.
func Form[T core.Model](slug string, f *form.FormDefinitionResolvable[T]) {
	Add(slug, panel.NewPanelFormPage[T](slug, slug, f.Action(received[T])))
}

func All() []Example { return all }

func Pages() []IPanel.IPanelItem {
	pages := make([]IPanel.IPanelItem, len(all))
	for i, e := range all {
		pages[i] = e.Page
	}
	return pages
}

func received[T core.Model](ctx *ctxForm.FormSubmit[T]) error {
	m, err := ctx.FormModel()
	if err != nil {
		return err
	}
	notification.New("Go received").
		Description(describe(m)).
		Success().
		Send(ctx)
	return nil
}

// describe lists the fields that were filled in, e.g. "Email: ada@example.com".
func describe(m any) string {
	v := reflect.Indirect(reflect.ValueOf(m))
	var parts []string
	for i := 0; i < v.NumField(); i++ {
		f := v.Field(i)
		if f.IsZero() || v.Type().Field(i).Name == "ID" {
			continue
		}
		parts = append(parts, fmt.Sprintf("%s: %v", v.Type().Field(i).Name, f.Interface()))
	}
	if len(parts) == 0 {
		return "An empty form, which passed validation."
	}
	return strings.Join(parts, " · ")
}
