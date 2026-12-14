package reactivity

import (
	"github.com/goiridium/iridium/core/context/ctxform"
	"strconv"
	"strings"
	"time"
)

// More examples for v1/docs/forms/reactivity.md: debouncing, conditional
// live fields, blank values and failing a live field.

func init() {
	demo("reactivity-debounce",
		// #region debounce
		// Sends a live request on every keystroke
		FormInput("Name").
			Live().
			Debounce(0*time.Millisecond).
			AfterStateUpdated(func(state string, ctx *ctxform.Field[Person]) (string, error) {
				return strings.ToUpper(state), nil
			}),

		// Waits until the user has stopped typing for 1.5 seconds
		FormInput("City").
			Live().
			Debounce(1500*time.Millisecond).
			AfterStateUpdated(func(state string, ctx *ctxform.Field[Person]) (string, error) {
				return strings.ToUpper(state), nil
			}),
		// #endregion debounce
	)

	demo("reactivity-live-on-blur",
		// #region live-on-blur
		// Sends its live request once, when the user leaves the field
		FormInput("Name").
			LiveOnBlur().
			AfterStateUpdated(func(state string, ctx *ctxform.Field[Person]) (string, error) {
				return strings.ToUpper(state), nil
			}),
		// #endregion live-on-blur
	)

	demo("reactivity-live-fn",
		// #region live-fn
		FormSwitch("UpperCase").
			Label("Upper case my name as I type").
			Live(),

		// Only live while the switch is on
		FormInput("Name").
			LiveFn(func(ctx *ctxform.Field[Person]) (bool, error) {
				on, _ := ctx.GetAs[bool]("UpperCase")
				return on, nil
			}).
			AfterStateUpdated(func(state string, ctx *ctxform.Field[Person]) (string, error) {
				return strings.ToUpper(state), nil
			}),
		// #endregion live-fn
	)

	demo("reactivity-blank",
		// #region blank
		// A []string callback hands you the raw values, so a cleared
		// field ("") and a typed 0 ("0") are no longer the same thing.
		FormInput("Age").
			Integer().
			Live().
			AfterStateUpdatedAs(func(state []string, ctx *ctxform.Field[Person]) ([]string, error) {
				if len(state) == 0 || state[0] == "" {
					return state, nil // Leave blank entries alone
				}
				age, err := strconv.Atoi(state[0])
				if err != nil {
					return state, nil // Not a number: the field's own rules will say so
				}
				return []string{strconv.Itoa(age + 1)}, nil
			}),
		// #endregion blank
	)

	demo("reactivity-touched",
		// #region touched
		// Type a letter into Name: only Name complains, even though
		// City and Make are required too.
		FormInput("Name").
			Live().
			MinLength(3),
		FormInput("City").
			Live().
			Required(),
		FormInput("Make").
			Required(),
		// #endregion touched
	)

	// #region fail
	taken := []string{"admin", "root", "iridium"}

	username := FormInput("Name").
		Label("Username").
		Live().
		AfterStateUpdated(func(state string, ctx *ctxform.Field[Person]) (string, error) {
			for _, name := range taken {
				if strings.EqualFold(state, name) {
					// Shown under the field, like any other rule failing
					ctx.Fail("That username is taken")
				}
			}
			return state, nil
		})
	// #endregion fail
	demo("reactivity-fail", username)
}
