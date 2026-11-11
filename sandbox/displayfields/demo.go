// Package displayfields holds the examples for the display field pages.
package displayfields

import (
	"encoding/base64"
	"fmt"
	"time"

	"github.com/goiridium/iridium/core/context/ctxForm"
	"github.com/goiridium/iridium/core/field"

	"github.com/goiridium/iridium-specs/sandbox/examples"
)

// Each region is what the page shows, and the live example below it runs that
// exact code.

// monstera is the plant the live examples show, as a driver would load it.
func monstera(ctx *ctxForm.FormSubmit[Plant]) (*Plant, error) {
	supplier := uint(7)
	return &Plant{
		ID:          42,
		Name:        "Monstera deliciosa",
		SKU:         "PLT-0042",
		Status:      "low_stock",
		Light:       "bright",
		Price:       34.5,
		Stock:       1280,
		Height:      65,
		ListedAt:    time.Date(2026, 3, 14, 0, 0, 0, 0, time.UTC),
		RestockedAt: time.Date(2026, 11, 2, 9, 30, 0, 0, time.UTC),
		Description: "The Swiss cheese plant: large, glossy leaves that split as they mature. Happy in bright, indirect light and a chunky, well-draining mix; let the top few centimetres dry out between waterings.",
		CareGuide:   "https://example.com/care/monstera",
		Tags:        []string{"tropical", "easy care", "statement"},
		PetSafe:     false,
		Indoor:      true,
		Rating:      4,
		Photo:       leaf("#dcfce7", "#15803d"),
		Gallery:     []string{leaf("#dcfce7", "#15803d"), leaf("#fef3c7", "#a16207"), leaf("#e0f2fe", "#0369a1")},
		PotColour:   "#c2410c",
		PotColours:  []string{"#c2410c", "#f5f5f4", "#1c1917"},
		Specs: []Pair{
			{Key: "Botanical name", Value: "Monstera deliciosa"},
			{Key: "Origin", Value: "Southern Mexico"},
			{Key: "Pot", Value: "17 cm, terracotta"},
		},
		Sizes: []PlantSize{
			{Name: "Small", Height: 30, Price: 19, InStock: true},
			{Name: "Medium", Height: 65, Price: 34.5, InStock: true},
			{Name: "Large", Height: 120, Price: 89, InStock: false},
		},
		SupplierID: &supplier,
		Supplier:   &Supplier{ID: supplier, Name: "Greenhouse Co.", Country: "Canada"},
	}, nil
}

// seedling is a plant with almost nothing filled in.
func seedling(ctx *ctxForm.FormSubmit[Plant]) (*Plant, error) {
	return &Plant{ID: 43, Name: "Unnamed seedling"}, nil
}

// demo serves fields as the docs example <slug>: a view of monstera.
func demo(slug string, fields ...field.IFormFieldResolvable[Plant]) {
	examples.View(slug, Form().FillModel(monstera).SchemaColumnsFixed(2).Schema(fields...))
}

// leaf is a small picture of a leaf, as a data: URL the panel's content
// security policy allows.
func leaf(background, colour string) string {
	svg := fmt.Sprintf(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 96 96"><rect width="96" height="96" fill="%s"/><path d="M48 80C24 70 18 44 30 22c14 8 30 10 42 4 6 26-4 46-24 54z" fill="%s"/><path d="M48 80C46 60 40 44 32 30" stroke="%s" stroke-width="3" fill="none" opacity=".5"/></svg>`, background, colour, background)
	return "data:image/svg+xml;base64," + base64.StdEncoding.EncodeToString([]byte(svg))
}

// avatar is a supplier's initials in a circle, as a data: URL.
func avatar(initials, colour string) string {
	svg := fmt.Sprintf(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 96 96"><rect width="96" height="96" fill="%s"/><text x="48" y="60" font-family="sans-serif" font-size="36" font-weight="600" fill="white" text-anchor="middle">%s</text></svg>`, colour, initials)
	return "data:image/svg+xml;base64," + base64.StdEncoding.EncodeToString([]byte(svg))
}
