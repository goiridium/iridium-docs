package validation

import (
	"context"
	"reflect"
	"slices"
	"strings"
	"time"

	"github.com/goiridium/iridium/core/context/ctxform"
	"github.com/goiridium/iridium/core/context/ctxrules"
	"github.com/goiridium/iridium/core/rules"
)

// Examples for v1/docs/forms/validation.md. Each region is what the page
// shows, and the live example below it runs that exact code.

func init() {
	direct :=
		// #region direct
		FormInput("Name").
			Required(). // Shared by every field: must contain a value
			Ascii()     // A string rule: only ASCII characters
		// #endregion direct

	rulesList :=
		// #region rules-list
		FormInput("Username").
			Rules(
				rules.Required(),
				rules.Ascii(),
			)
		// #endregion rules-list
	demo("validation-basics", direct, rulesList)

	demo("validation-rule-callbacks",
		// #region rule-callbacks
		FormRadio("Country").
			Required().
			Options([]Pair{
				{Key: "CA", Value: "Canada"},
				{Key: "IE", Value: "Ireland"},
			}),

		FormInput("PostalCode").
			AlphaNumeric().
			ExactLengthFn(func(ctx *ctxform.Field[Signup]) (length int, run bool, _ error) {
				country, err := ctx.GetAs[string]("Country")
				if err != nil {
					// Country failed its own rules and shows its own error.
					return 0, false, nil
				}
				switch country {
				case "CA":
					return 6, true, nil // K1A0B1
				case "IE":
					return 7, true, nil // D02X285
				default:
					return 0, false, nil
				}
			}),
		// #endregion rule-callbacks
	)

	demo("validation-rules-fn",
		// #region rules-fn
		FormRadio("ContactBy").
			Options([]Pair{
				{Key: "email", Value: "Email"},
				{Key: "phone", Value: "Phone"},
			}),

		FormInput("Contact").
			RulesFn(func(ctx *ctxform.Field[Signup]) ([]*rules.Rule, error) {
				by, _ := ctx.GetAs[string]("ContactBy")
				if by == "phone" {
					return []*rules.Rule{rules.Required(), rules.Digits(10)}, nil
				}
				return []*rules.Rule{rules.Required(), rules.Email()}, nil
			}),
		// #endregion rules-fn
	)

	integer :=
		// #region implicit-integer
		FormInput("Age").
			Integer()
		// #endregion implicit-integer
	options :=
		// #region implicit-options
		FormSelect("Jobs").
			OptionsUnordered(map[string]string{
				"engineer": "Engineer",
				"lawyer":   "Lawyer",
			})
		// #endregion implicit-options
	url :=
		// #region implicit-url
		// Try `javascript:alert(1)`: your browser accepts it, Iridium doesn't.
		FormInput("Website").
			URL()
		// #endregion implicit-url
	demo("validation-implicit", integer, options, url)

	demo("validation-required-fn",
		// #region required-fn
		FormSwitch("IsBusiness").
			Live(),

		// Only businesses need to give us a VAT number.
		FormInput("VATNumber").
			RequiredFn(func(ctx *ctxform.Field[Signup]) (bool, error) {
				isBusiness, _ := ctx.GetAs[bool]("IsBusiness")
				return isBusiness, nil
			}),
		// #endregion required-fn
	)

	demo("validation-prohibits",
		// #region prohibits
		FormInput("Email"),

		// If Phone is filled, Email must be empty.
		// If Phone is empty, Email can be anything.
		FormInput("Phone").
			Prohibits("Email"),
		// #endregion prohibits
	)

	demo("validation-lengths",
		// #region lengths
		// 123 | 12345 -> Invalid
		// 1234 -> Valid
		FormInput("PIN").
			ExactLength(4),

		// Mo | Alexander -> Invalid
		// Joe | Harry -> Valid
		FormInput("Nickname").
			LengthBetween(3, 5),
		// #endregion lengths
	)

	demo("validation-bail",
		// #region bail
		// Type "12": both rules fail, and you see both errors.
		FormInput("Code").
			Rules(
				rules.Alpha(),
				rules.ExactLength(4),
			),

		// Type "12": Alpha fails, so ExactLength never runs.
		FormInput("CodeBail").
			Rules(
				rules.Bail(
					rules.Alpha(),
					rules.ExactLength(4),
				),
			),
		// #endregion bail
	)

	demo("validation-arrays",
		// #region arrays
		FormSelect("Tags").
			Multiple().
			Options([]Pair{
				{Key: "go", Value: "Go"},
				{Key: "rust", Value: "Rust"},
				{Key: "php", Value: "PHP"},
				{Key: "js", Value: "JavaScript"},
			}).
			ArrayContains("go").       // Go has to be picked
			ArrayDoesntContain("php"). // PHP can't be
			ArrayMaxCount(2),          // and no more than two
		// #endregion arrays
	)

	demo("validation-booleans",
		// #region booleans
		FormSwitch("Terms").
			Checkbox().
			Accepted(), // Must be ticked

		FormInput("Name"),

		// Taxed must be switched on when the Name is Joe.
		FormSwitch("Taxed").
			AcceptedFn(func(ctx *ctxform.Field[Signup]) (bool, error) {
				name, _ := ctx.GetAs[string]("Name")
				return name == "Joe", nil
			}),
		// #endregion booleans
	)

	demo("validation-dates",
		// #region dates
		// From today, and within the next 30 days. On a date picker
		// the bounds are compared as dates, so today itself is fine.
		FormTime("Appointment").
			DateAfterOrEqualFn(func(ctx *ctxform.Field[Signup]) (time.Time, bool, error) {
				return time.Now(), true, nil
			}).
			DateBeforeFn(func(ctx *ctxform.Field[Signup]) (time.Time, bool, error) {
				return time.Now().AddDate(0, 0, 30), true, nil
			}),
		// #endregion dates
	)

	demo("validation-numbers",
		// #region numbers
		// 0 | 1.999 | ten -> Invalid
		// 0.5 | 19.99 -> Valid
		FormInput("Price").
			Numeric().
			Decimals(2).
			GreaterThan(0),

		// Sold in packs of 6: 6, 12, 18...
		FormInput("Pack").
			Step(6),

		// 1999 -> Valid, 99 -> Invalid
		FormInput("Year").
			Digits(4),

		FormInput("Discount").
			NumberBetween(0, 100),
		// #endregion numbers
	)

	demo("validation-strings",
		// #region strings
		FormInput("Username").
			AlphaDash().
			Lowercase().
			DoesntStartWith("admin"),

		FormInput("Website").
			StartsWith("https://"),

		FormInput("Server").
			IPAddressWithPort(), // 10.0.0.1:8080 or [::1]:8080

		FormInput("SKU").
			Regex(`^[A-Z]{3}-\d{3}$`). // ABC-123
			NotRegex(`^XXX-`),         // but no placeholder codes

		FormTextArea("Metadata").
			JSON(),
		// #endregion strings
	)

	demo("validation-custom",
		// #region custom
		FormInput("Coupon").
			ValidateFn(func(ctx *ctxform.Field[Signup]) error {
				code, err := ctx.GetAs[string]("Coupon")
				if err != nil || code == "" {
					return nil // Leave empty values to Required
				}
				if !strings.HasPrefix(code, "IRIDIUM") {
					return rules.NewValidationError("That coupon doesn't exist")
				}
				return nil
			}),

		FormInput("Handle").
			Rules(NotReserved("admin", "root")),
		// #endregion custom
	)

	demo("validation-messages",
		// #region messages
		FormInput("SKU").
			Required().
			MaxLength(12).
			// Keyed by the catalogue key of the message each replaces.
			ValidationMessages(map[string]string{
				"validation.required":   "Every product needs a SKU",
				"validation.max_length": "A SKU has at most %d characters",
			}),
		// #endregion messages
	)

	demo("validation-cross-field",
		// #region cross-field
		FormInput("Password").
			Password().
			Required(),

		FormInput("PasswordConfirmation").
			Password().
			Same("Password"),

		FormInput("MinGuests").
			Integer(),

		// MaxGuests can't be below MinGuests.
		FormInput("MaxGuests").
			Integer().
			GreaterThanOrEqualFn(func(ctx *ctxform.Field[Signup]) (threshold float64, run bool, _ error) {
				min, err := ctx.GetAs[int]("MinGuests")
				return float64(min), err == nil, nil
			}),
		// #endregion cross-field
	)
}

// #region reusable-rule
// NotReserved is a rule you can attach to any field with Rules(...).
func NotReserved(words ...string) *rules.Rule {
	return &rules.Rule{
		ValidationCallback: func(ctx ctxrules.ICtxRule, value []string) error {
			for _, v := range value {
				if slices.Contains(words, strings.ToLower(v)) {
					return rules.NewValidationError(v + " is reserved")
				}
			}
			return nil
		},
	}
}

// #endregion reusable-rule

// #region query-rule
// KnownInvite is a rule that asks the database. ctxrules.Context gives it
// the context of the request it validates, for the query (and
// context.Background() when the rule is called outside a request).
func KnownInvite(exists func(ctx context.Context, code string) (bool, error)) *rules.Rule {
	return &rules.Rule{
		ValidationCallback: func(ctx ctxrules.ICtxRule, value []string) error {
			for _, v := range value {
				if v == "" {
					continue // Required's job
				}
				known, err := exists(ctxrules.Context(ctx), v)
				if err != nil {
					return err // the request fails: not a message for the user
				}
				if !known {
					return rules.NewValidationError("We don't know this code")
				}
			}
			return nil
		},
	}
}

// #endregion query-rule

// #region typed-value
// AfterStart is a rule that reads another field as a time.Time: Value
// decodes it as that field does (its validation, its format, its zone), as
// GetAs reads it in a field's callbacks.
func AfterStart(ctx ctxrules.ICtxRule, value []string) error {
	start, err := ctxrules.Value(ctx, "StartsAt", reflect.TypeFor[time.Time]())
	if err != nil {
		return nil // StartsAt shows its own error
	}
	for _, v := range value {
		end, err := time.Parse(time.DateOnly, v)
		if err == nil && !end.After(start.(time.Time)) {
			return rules.NewValidationError("Ends before it starts")
		}
	}
	return nil
}

// #endregion typed-value
