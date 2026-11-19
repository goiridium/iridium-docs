package fields

import (
	"time"
	"slices"
	"strings"

	"github.com/iridiumgo/iridium-icons/icon/icons"
	"github.com/goiridium/iridium/core/collections"
	"github.com/goiridium/iridium/core/context/ctxForm"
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
			Placeholder("Please make your selection!")
		// #endregion placeholder
	demo("select-placeholder", placeholder)

	noResults :=
		// #region no-results
		FormSelect("City").
			Options(myOrderedMap.Items()).
			Searchable().
			NoResults("Hey! No results were found. Sorry!")
		// #endregion no-results
	demo("select-no-results", noResults)

	search :=
		// #region search-results-using
		FormSelect("City").
			Searchable().
			SearchResultsUsing(func(ctx *ctxForm.SelectSearch) ([]Pair, error) {
				return searchCities(ctx.Search), nil
			}).
			OptionLabelFromValue(func(ctx FieldContext, value string) (string, error) {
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
		OptionsFn(func(ctx FieldContext) []Pair {
			// This is also a great spot to access your database
			// or a model from the `ctx` variable to set your options!
			return []Pair{
				{Key: "toronto", Value: "Toronto"},
			}
		})
	// #endregion options-fn

	// #region options-unordered-fn
	FormSelect("City").
		OptionsUnorderedFn(func(ctx FieldContext) map[string]string {
			return map[string]string{"toronto": "Toronto"}
		})
	// #endregion options-unordered-fn

	// #region multiple-fn
	FormSelect("Cities").
		Options([]Pair{
			{Key: "toronto", Value: "Toronto"},
			{Key: "calgary", Value: "Calgary"},
		}).
		MultipleFn(func(ctx FieldContext) bool {
			return true
		}).
		AfterStateUpdatedAs(func(state []string, ctx FieldContext) ([]string, error) {
			return state, nil // every selection, as with Multiple()
		})
	// #endregion multiple-fn

	// #region min-fn
	FormSelect("Cities").
		Multiple().
		MinFn(func(ctx FieldContext) int {
			return 2
		})
	// #endregion min-fn

	// #region max-fn
	FormSelect("Cities").
		Multiple().
		MaxFn(func(ctx FieldContext) int {
			return 2
		})
	// #endregion max-fn

	// #region searchable-fn
	FormSelect("City").
		SearchableFn(func(ctx FieldContext) bool {
			return false
		})
	// #endregion searchable-fn

	// #region scrollable-fn
	FormSelect("Country").
		ScrollableFn(func(ctx FieldContext) bool {
			return true
		})
	// #endregion scrollable-fn

	// #region nullable-fn
	FormSelect("City").
		NullableFn(func(ctx FieldContext) bool {
			return true
		})
	// #endregion nullable-fn

	// #region placeholder-fn
	FormSelect("City").
		PlaceholderFn(func(ctx FieldContext) string {
			return "Please make your selection"
		})
	// #endregion placeholder-fn

	// #region no-results-fn
	FormSelect("City").
		NoResultsFn(func(ctx FieldContext) string {
			return "Nothing here!"
		})
	// #endregion no-results-fn

	// #region search-results-using-unordered
	FormSelect("City").
		Searchable().
		SearchResultsUsingUnordered(map[string]string{"toronto": "Toronto"})
	// #endregion search-results-using-unordered

	// #region option-label-from-value
	// Here, please assume we're working on a form for a `User` model.
	// While the key of your dropdown options is the `User` ID,
	// Iridium still needs to be told how that value maps to a label.
	FormSelect("City").
		OptionLabelFromValue(func(ctx FieldContext, value string) (string, error) {
			return labelForKey(value)
		})
	// #endregion option-label-from-value

	// #region validate-key
	FormSelect("City").
		Searchable().
		SearchResultsUsing(func(ctx *ctxForm.SelectSearch) ([]Pair, error) {
			return searchCities(ctx.Search), nil
		}).
		ValidateKey(func(ctx FieldContext, value string) bool {
			// accept any city we know about, even beyond the first results
			return slices.Contains(worldCities, value)
		})
	// #endregion validate-key

	// #region disabled-options-fn
	FormSelect("City").
		DisabledOptionsFn(func(ctx FieldContext) []string {
			return []string{"montreal"}
		})
	// #endregion disabled-options-fn

	// #region remote-search-debounce
	FormSelect("City").
		RemoteSearchDebounce(1000 * time.Millisecond)
	// #endregion remote-search-debounce

	// #region remote-search-debounce-fn
	FormSelect("City").
		RemoteSearchDebounceFn(func(ctx FieldContext) time.Duration {
			return 235 * time.Millisecond
		})
	// #endregion remote-search-debounce-fn
}

var _ = selectCallbacks

// labelForKey stands in for a lookup such as loading a user by ID.
func labelForKey(key string) (string, error) { return key, nil }
