package columns

import (
	"encoding/base64"
	"fmt"
	"strings"
	"sync"
	"time"

	"github.com/iridiumgo/iridium/core/driver"
	"github.com/iridiumgo/iridium/core/driver/slicedriver"

	"github.com/goiridium/iridium-specs/sandbox/examples"
)

// rows is the in-memory data every example in this package lists. It lives
// in the reader's browser, so changes last until the page is reloaded.
var (
	rows   = seed()
	rowsMu sync.RWMutex
)

func seed() []Product {
	products := []struct {
		name, category, color, description string
		price                              float64
		stock                              int
	}{
		{"Desk Lamp", "Lighting", "#f59e0b", "A warm, dimmable LED lamp with a weighted base and a flexible arm that stays where you put it.", 49.99, 1250},
		{"Mechanical Keyboard", "Peripherals", "#2563eb", "Hot-swappable switches, PBT keycaps and a gasket mount for a soft, quiet typing feel.", 129, 340},
		{"Noise-Cancelling Headphones", "Audio", "#7c3aed", "Over-ear headphones with adaptive noise cancelling and a 30 hour battery.", 299.5, 85},
		{"Standing Desk", "Furniture", "#059669", "A dual-motor desk that glides from sitting to standing height in under ten seconds.", 649, 12},
		{"Ergonomic Chair", "Furniture", "#dc2626", "Adjustable lumbar support, 4D armrests and a breathable mesh back for long days.", 489, 0},
		{"USB-C Hub", "Peripherals", "#0891b2", "Seven ports in one: HDMI, ethernet, SD, and power delivery up to 100 watts.", 59.95, 4300},
		{"Webcam", "Video", "#db2777", "A 4K webcam with autofocus, a privacy shutter and two noise-reducing microphones.", 159, 27},
		{"Monitor Arm", "Furniture", "#65a30d", "A gas-spring arm for monitors up to 32 inches, with cable management built in.", 119, 640},
		{"Wireless Mouse", "Peripherals", "#4f46e5", "A quiet, ergonomic mouse that pairs with three devices and charges over USB-C.", 79, 2210},
		{"Laptop Stand", "Furniture", "#ea580c", "A folding aluminium stand that raises your screen to eye level.", 39, 980},
		{"Desk Mat", "Accessories", "#475569", "A large felt mat that keeps your desk quiet and your mouse smooth.", 25, 15000},
		{"Cable Organiser", "Accessories", "#0d9488", "Magnetic clips and sleeves to tame the cables behind your desk.", 18.5, 7},
	}
	statuses := []string{"active", "draft", "archived"}
	start := time.Date(2026, 1, 5, 9, 0, 0, 0, time.UTC)
	out := make([]Product, len(products))
	for i, p := range products {
		out[i] = Product{
			ID:          uint(i + 1),
			Name:        p.name,
			SKU:         fmt.Sprintf("SKU-%04d", 1001+i*37),
			Description: p.description,
			Category:    p.category,
			Status:      statuses[i%len(statuses)],
			Featured:    i%4 == 0,
			Price:       p.price,
			Stock:       p.stock,
			Color:       p.color,
			Image:       productImage(p.name, p.color),
			CreatedAt:   start.AddDate(0, 0, i*9),
		}
	}
	return out
}

// productImage draws a small square SVG with the product's initials and
// returns it as a data: URI, so the image column works offline.
func productImage(name, color string) string {
	initials := ""
	for _, word := range strings.Fields(name) {
		initials += word[:1]
	}
	if len(initials) > 2 {
		initials = initials[:2]
	}
	svg := fmt.Sprintf(`<svg xmlns="http://www.w3.org/2000/svg" width="64" height="64" viewBox="0 0 64 64">`+
		`<rect width="64" height="64" fill="%s"/>`+
		`<text x="32" y="41" font-family="system-ui, sans-serif" font-size="24" font-weight="600" fill="#fff" text-anchor="middle">%s</text>`+
		`</svg>`, color, initials)
	return "data:image/svg+xml;base64," + base64.StdEncoding.EncodeToString([]byte(svg))
}

// getDriver returns a driver over rows.
func getDriver() driver.IDriver[Product] {
	return slicedriver.NewSliceDriver(&rows, &rowsMu)
}

// demo serves t as the docs example <slug>.
func demo(slug string, t *ProductTable) {
	examples.Table(slug, t)
}
