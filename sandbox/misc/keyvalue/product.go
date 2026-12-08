//go:generate go run github.com/goiridium/iridium/cmd/alias -type=Product -source=misc/keyvalue/product.go
package keyvalue

import "github.com/goiridium/iridium/core/collections"

// Examples for v1/docs/forms/components/fields/key_value.md.

// #region model
type Product struct {
	ID         uint
	Name       string
	Attributes []collections.Pair[string, string] `gorm:"serializer:json"`
}

// #endregion model
