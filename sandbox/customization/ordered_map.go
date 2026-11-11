package customization

import (
	"github.com/goiridium/iridium/core/collections"
)

// Examples for v1/docs/other/collections/ordered_map.md (compiled only).

func orderedMaps() {
	// #region build
	sizes := collections.NewOrderedMap[string, string]()
	sizes.Set("s", "Small")
	sizes.Set("m", "Medium")
	sizes.Set("l", "Large")
	sizes.Set("s", "Petite") // updates the value, keeps its position

	// Or build it from pairs, in order:
	colours := collections.NewOrderedMapFromVPairs(
		collections.Pair[string, string]{Key: "red", Value: "Red"},
		collections.Pair[string, string]{Key: "green", Value: "Green"},
	)
	// #endregion build

	// #region read
	label, ok := sizes.Get("m") // "Medium", true
	keys := sizes.Keys()        // [s m l]
	for _, p := range sizes.Items() {
		_ = p.Key + ": " + p.Value // s: Petite, m: Medium, l: Large
	}
	sizes.Delete("l")
	n := sizes.Len() // 2
	// #endregion read

	// #region use
	FormSelect("Size").OptionsOrderedMap(sizes)
	// #endregion use

	_, _, _, _, _ = colours, label, ok, keys, n
}

var _ = orderedMaps
