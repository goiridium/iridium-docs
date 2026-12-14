package fields

import (
	"slices"
	"strings"

	"github.com/goiridium/iridium-icons/icon/icons"
	"github.com/goiridium/iridium/core/collections"
	"github.com/goiridium/iridium/core/context/ctxform"
)

// Examples for v1/docs/forms/components/fields/select.md. Each region is what
// the page shows, and the live example below it runs that exact code.

func init() {
	{
		// #region ordered-map
		myOrderedMap := collections.NewOrderedMap[string, string]()
		myOrderedMap.Set("toronto", "Toronto")
		// ... add more if desired
		// #endregion ordered-map
		_ = myOrderedMap
	}

	// #region ordered-map-pairs
	pairs := []collections.Pair[string, string]{
		{Key: "toronto", Value: "The 6ix"},
		{Key: "vancouver", Value: "Vancity"},
		{Key: "montreal", Value: "Sin City"},
		{Key: "calgary", Value: "Cowtown"},
	}

	myOrderedMap := collections.NewOrderedMapFromPairs(pairs)
	// #endregion ordered-map-pairs

	options :=
		// #region options
		FormSelect("City").
			Options(myOrderedMap.Items()) // <- see above for creating one
		// #endregion options
	demo("select-options", options)

	unordered :=
		// #region options-unordered
		FormSelect("City").
			OptionsUnordered(map[string]string{"toronto": "Toronto", "halifax": "Halifax"})
		// #endregion options-unordered
	demo("select-options-unordered", unordered)

	multiple :=
		// #region multiple
		FormSelect("Cities").
			Options(myOrderedMap.Items()).
			Multiple()
		// #endregion multiple
	demo("select-multiple", multiple)

	singleLine :=
		// #region single-line
		FormSelect("Cities").
			Options(myOrderedMap.Items()).
			Multiple().
			SingleLine()
		// #endregion single-line
	demo("select-single-line", singleLine)

	minimum :=
		// #region min
		FormSelect("Cities").
			Options(myOrderedMap.Items()).
			Multiple().
			Min(2)
		// #endregion min
	demo("select-min", minimum)

	maximum :=
		// #region max
		FormSelect("Cities").
			Options(myOrderedMap.Items()).
			Multiple().
			Max(2)
		// #endregion max
	demo("select-max", maximum)

	searchable :=
		// #region searchable
		FormSelect("City").
			Options(myOrderedMap.Items()).
			Searchable()
		// #endregion searchable
	demo("select-searchable", searchable)

	scrollable :=
		// #region scrollable
		FormSelect("Country").
			Options(countries).
			Scrollable()
		// #endregion scrollable
	demo("select-scrollable", scrollable)

	noScroll :=
		// #region no-scroll
		FormSelect("Country").
			Options(countries).
			NoScroll() // the dropdown grows to fit every option
		// #endregion no-scroll
	demo("select-no-scroll", noScroll)

	nullable :=
		// #region nullable
		FormSelect("City").
			Options(myOrderedMap.Items()).
			Nullable()
		// #endregion nullable
	demo("select-nullable", nullable)

	placeholder :=
		// #region placeholder
		FormSelect("City").
			Options(myOrderedMap.Items()).
			Placeholder("Pick a city")
		// #endregion placeholder
	demo("select-placeholder", placeholder)

	noResults :=
		// #region no-results
		FormSelect("City").
			Options(myOrderedMap.Items()).
			Searchable().
			NoResults("No matching cities")
		// #endregion no-results
	demo("select-no-results", noResults)

	search :=
		// #region search-results-using
		FormSelect("City").
			Searchable().
			SearchResultsUsing(func(ctx *ctxform.SelectSearch) ([]Pair, error) {
				return searchCities(ctx.Search), nil
			}).
			OptionLabelFromValue(func(ctx *ctxform.Field[Account], value string) (string, error) {
				return value, nil // the keys are the city names themselves
			})
		// #endregion search-results-using
	demo("select-search", search)

	pairsExample :=
		// #region options-pairs
		FormSelect("City").
			Options([]Pair{
				{Key: "toronto", Value: "Toronto"},
				{Key: "vancouver", Value: "Vancouver"},
				{Key: "montreal", Value: "Montreal"},
			})
		// #endregion options-pairs
	demo("select-options-pairs", pairsExample)

	disabledOptions :=
		// #region disabled-options
		FormSelect("City").
			Options(myOrderedMap.Items()).
			DisabledOptions([]string{"montreal"})
		// #endregion disabled-options
	demo("select-disabled-options", disabledOptions)

	betweenExample :=
		// #region array-count-between
		FormSelect("Cities").
			Options(myOrderedMap.Items()).
			Multiple().
			ArrayCountBetween(2, 3)
		// #endregion array-count-between
	demo("select-array-count-between", betweenExample)

	selectIcons :=
		// #region icons
		FormSelect("City").
			Options(myOrderedMap.Items()).
			PrefixIcon(icons.MapPin)
		// #endregion icons
	demo("select-icons", selectIcons)

	native :=
		// #region native
		FormSelect("City").
			Options(myOrderedMap.Items()).
			Native()
		// #endregion native
	demo("select-native", native)
}

// #region search-cities
// searchCities stands in for a database query: the first 20 cities whose
// name contains the search. With GORM this would be a Where("name ILIKE ?").
func searchCities(search string) []Pair {
	var results []Pair
	for _, city := range worldCities {
		if strings.Contains(strings.ToLower(city), strings.ToLower(search)) {
			results = append(results, Pair{Key: city, Value: city})
			if len(results) == 20 {
				break
			}
		}
	}
	return results
}

// #endregion search-cities

// The callback forms and the options that don't change what you see. They
// aren't served, but they compile with everything above so they can't drift.
func selectCallbacks() {
	// #region intro
	FormSelect("City")
	// #endregion intro

	// #region options-fn
	FormSelect("City").
		OptionsFn(func(ctx *ctxform.Field[Account]) ([]Pair, error) {
			// This is also a great spot to access your database
			// or a model from the `ctx` variable to set your options!
			return []Pair{
				{Key: "toronto", Value: "Toronto"},
			}, nil
		})
	// #endregion options-fn

	// #region options-unordered-fn
	FormSelect("City").
		OptionsUnorderedFn(func(ctx *ctxform.Field[Account]) (map[string]string, error) {
			return map[string]string{"toronto": "Toronto"}, nil
		})
	// #endregion options-unordered-fn

	// #region multiple-fn
	FormSelect("Cities").
		Options([]Pair{
			{Key: "toronto", Value: "Toronto"},
			{Key: "calgary", Value: "Calgary"},
		}).
		MultipleFn(func(ctx *ctxform.Field[Account]) (bool, error) {
			return true, nil
		}).
		AfterStateUpdatedAs(func(state []string, ctx *ctxform.Field[Account]) ([]string, error) {
			return state, nil // every selection, as with Multiple()
		})
	// #endregion multiple-fn

	// #region min-fn
	FormSelect("Cities").
		Multiple().
		MinFn(func(ctx *ctxform.Field[Account]) (int, error) {
			return 2, nil
		})
	// #endregion min-fn

	// #region max-fn
	FormSelect("Cities").
		Multiple().
		MaxFn(func(ctx *ctxform.Field[Account]) (int, error) {
			return 2, nil
		})
	// #endregion max-fn

	// #region searchable-fn
	FormSelect("City").
		SearchableFn(func(ctx *ctxform.Field[Account]) (bool, error) {
			return false, nil
		})
	// #endregion searchable-fn

	// #region scrollable-fn
	FormSelect("Country").
		ScrollableFn(func(ctx *ctxform.Field[Account]) (bool, error) {
			return true, nil
		})
	// #endregion scrollable-fn

	// #region nullable-fn
	FormSelect("City").
		NullableFn(func(ctx *ctxform.Field[Account]) (bool, error) {
			return true, nil
		})
	// #endregion nullable-fn

	// #region placeholder-fn
	FormSelect("City").
		PlaceholderFn(func(ctx *ctxform.Field[Account]) (string, error) {
			return "Please make your selection", nil
		})
	// #endregion placeholder-fn

	// #region no-results-fn
	FormSelect("City").
		NoResultsFn(func(ctx *ctxform.Field[Account]) (string, error) {
			return "No matching cities", nil
		})
	// #endregion no-results-fn

	// #region search-results-using-unordered
	FormSelect("City").
		Searchable().
		SearchResultsUsingUnordered(map[string]string{"toronto": "Toronto"})
	// #endregion search-results-using-unordered

	// #region option-label-from-value
	// Each option's key is a user's ID, and its label is the user's name.
	FormSelect("AssigneeID").
		Label("Assignee").
		OptionLabelFromValue(func(ctx *ctxform.Field[Account], value string) (string, error) {
			return userNameByID(value)
		})
	// #endregion option-label-from-value

	// #region validate-key
	FormSelect("City").
		Searchable().
		SearchResultsUsing(func(ctx *ctxform.SelectSearch) ([]Pair, error) {
			return searchCities(ctx.Search), nil
		}).
		ValidateKey(func(ctx *ctxform.Field[Account], value string) bool {
			// accept any city we know about, even beyond the first results
			return slices.Contains(worldCities, value)
		})
	// #endregion validate-key

	// #region disabled-options-fn
	FormSelect("City").
		DisabledOptionsFn(func(ctx *ctxform.Field[Account]) ([]string, error) {
			return []string{"montreal"}, nil
		})
	// #endregion disabled-options-fn
}

var _ = selectCallbacks

// userNameByID stands in for loading a user by ID and returning their name.
func userNameByID(id string) (string, error) { return id, nil }
