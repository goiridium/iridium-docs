package forms

import (
	"errors"
	"fmt"
	"strings"

	"github.com/a-h/templ"
	"github.com/goiridium/iridium/core/context/ctxdriver"
	"github.com/goiridium/iridium/core/context/ctxform"
	"github.com/goiridium/iridium/core/driver"
	"github.com/goiridium/iridium/core/formstate"
	"github.com/goiridium/iridium/core/notification"
)

// Examples for v1/docs/forms/index.md. Each region is what the page shows,
// and the live example below it runs that exact code.

func init() {
	intro :=
		// #region intro
		// A form definition that acts over your `Order` model,
		// allowing you to create, view, and edit orders.
		Form().
			Schema(
				FormInput("Customer"), // Reads/Writes `Customer` on Order
				FormInput("Email"),    // Reads/Writes `Email` on Order
				FormSwitch("Paid"),    // Reads/Writes `Paid` on Order
			)
		// #endregion intro
	demoForm("forms-intro", intro)

	schema :=
		// #region schema
		Form().
			Schema(
				FormSwitch("Paid"),
				FormInput("Quantity").Integer(),
				FormGrid("customer").
					Schema(
						FormInput("Customer"),
						FormInput("Email"),
					),
			)
		// #endregion schema
	demoForm("forms-schema", schema)

	columnsFixed :=
		// #region columns-fixed
		Form().
			SchemaColumnsFixed(3).
			Schema(
				// All three sit side-by-side in the form
				FormInput("Customer"),
				FormInput("Email"),
				FormInput("Quantity").Integer(),
			)
		// #endregion columns-fixed
	demoForm("forms-columns-fixed", columnsFixed)

	// #region columns-fixed-fn
	Form().
		SchemaColumnsFixedFn(func(ctx *ctxform.FormSubmit[Order]) (int, error) {
			return 3, nil
		})
	// #endregion columns-fixed-fn

	columns :=
		// #region columns
		Form().
			SchemaColumns(map[string]int{
				"xs": 1, // one on top of the other on phones
				"sm": 2, // Customer + Email share a row from 640px up
				"lg": 3, // all three on one row from 1024px up
			}).
			Schema(
				FormInput("Customer"),
				FormInput("Email"),
				FormInput("Quantity").Integer(),
			)
		// #endregion columns
	demoForm("forms-columns", columns)

	// #region columns-fn
	Form().
		SchemaColumnsFn(func(ctx *ctxform.FormSubmit[Order]) (map[string]int, error) {
			return map[string]int{"xs": 1, "sm": 2, "lg": 3}, nil
		})
	// #endregion columns-fn

	disabled :=
		// #region disabled
		Form().
			Disabled().
			Schema(
				FormInput("Customer"),
				FormSwitch("Paid"),
			)
		// #endregion disabled
	demoForm("forms-disabled", disabled)

	// #region disabled-fn
	Form().
		DisabledFn(func(ctx *ctxform.FormSubmit[Order]) (bool, error) {
			// e.g. lock the form once an order has been paid
			order, err := ctx.Record()
			return err == nil && order != nil && order.Paid, nil
		})
	// #endregion disabled-fn

	card :=
		// #region card
		Form().
			Card().
			Schema(
				FormInput("Customer"),
				FormInput("Email"),
			)
		// #endregion card
	demoForm("forms-card", card)

	submitLabel :=
		// #region submit-label
		Form().
			SubmitLabel("Place order").
			SubmitTooltip("We'll email you a receipt").
			Schema(
				FormInput("Customer"),
			)
		// #endregion submit-label
	demoForm("forms-submit-label", submitLabel)

	submitButton :=
		// #region submit-button
		Form().
			SubmitButtonFn(func(ctx *ctxform.FormSubmit[Order]) (templ.Component, error) {
				// Any component works, as long as it renders a type="submit" control
				return templ.Raw(`<button type="submit" class="ir-btn-destructive">Cancel order</button>`), nil
			}).
			Schema(
				FormInput("Customer"),
			)
		// #endregion submit-button
	demoForm("forms-submit-button", submitButton)

	confirmation :=
		// #region confirmation
		Form().
			RequiresConfirmation().
			ConfirmationTitle("Place this order?").
			ConfirmationMessage("Your card will be charged straight away.").
			Schema(
				FormInput("Customer").Required(),
			)
		// #endregion confirmation
	demoForm("forms-confirmation", confirmation)

	hideFooter :=
		// #region hide-footer
		Form().
			HideFooter().
			Schema(
				FormInput("Customer"),
			)
		// #endregion hide-footer
	_ = hideFooter // a form without a button makes a dull demo

	// Lifecycle hooks

	fillModel :=
		// #region fill-model
		Form().
			FillModel(func(ctx *ctxform.FormSubmit[Order]) (*Order, error) {
				// Build or look up the model the form starts from
				return &Order{
					Customer: "Ada Lovelace",
					Quantity: 2,
				}, nil
			}).
			Schema(
				FormInput("Customer"),
				FormInput("Quantity").Integer(),
			)
		// #endregion fill-model
	demoForm("forms-fill-model", fillModel)

	fillState :=
		// #region fill-state
		Form().
			FillState(func(ctx *ctxform.FormSubmit[Order]) error {
				// Set a field's starting value directly by its path
				return ctx.SetStateValue("Quantity", formstate.Present("1"))
			}).
			Schema(
				FormInput("Customer"),
				FormInput("Quantity").Integer(),
			)
		// #endregion fill-state
	demoForm("forms-fill-state", fillState)

	mutateBeforeFill :=
		// #region mutate-before-fill
		Form().
			FillModel(func(ctx *ctxform.FormSubmit[Order]) (*Order, error) {
				return &Order{Customer: "Ada", Email: "ADA@Example.COM"}, nil
			}).
			MutateStateBeforeFill(func(ctx *ctxform.FormSubmit[Order]) error {
				// Normalise the loaded email before the fields are filled
				email, ok := ctx.State().Get("Email")
				if !ok || len(email.Values()) == 0 {
					return nil
				}
				lower := strings.ToLower(email.Values()[0])
				return ctx.SetStateValue("Email", formstate.Present(lower))
			}).
			Schema(
				FormInput("Customer"),
				FormInput("Email"),
			)
		// #endregion mutate-before-fill
	demoForm("forms-mutate-before-fill", mutateBeforeFill)

	// #region after-fill
	Form().
		AfterFill(func(ctx *ctxform.FormSubmit[Order]) error {
			// Every field now holds its starting value
			fmt.Println("rendering order", ctx.GetRecordID())
			return nil
		})
	// #endregion after-fill

	mutateBeforeValidation :=
		// #region mutate-before-validation
		Form().
			MutateStateBeforeValidation(func(ctx *ctxform.FormSubmit[Order]) error {
				// Write the address in lower case before the rules check it
				email, ok := ctx.State().Get("Email")
				if !ok || len(email.Values()) == 0 {
					return nil
				}
				lower := strings.ToLower(email.Values()[0])
				return ctx.SetStateValue("Email", formstate.Present(lower))
			}).
			Schema(
				FormInput("Email").
					Email().
					Required().
					EndsWith("@example.com"),
			)
		// #endregion mutate-before-validation
	demoForm("forms-mutate-before-validation", mutateBeforeValidation)

	beforeAction :=
		// #region before-action
		Form().
			BeforeAction(func(ctx *ctxform.FormSubmit[Order]) error {
				// Validation passed. One last change before Action sees the order:
				// an empty quantity means one item.
				order, err := ctx.FormModel()
				if err != nil {
					return err
				}
				if order.Quantity == 0 {
					return ctx.SetStateValue("Quantity", formstate.Present("1"))
				}
				return nil
			}).
			Schema(
				FormInput("Customer"),
				FormInput("Quantity").Integer(),
			)
		// #endregion before-action
	demoForm("forms-before-action", beforeAction)

	action :=
		// #region action
		Form().
			Schema(
				FormInput("Customer").Required(),
				FormInput("Quantity").Integer().Required(),
			).
			Action(func(ctx *ctxform.FormSubmit[Order]) error {
				// FormModel builds a fresh *Order from the submitted, validated values
				order, err := ctx.FormModel()
				if err != nil {
					return err
				}
				// Save it, queue a job, call an API... we'll just say thanks
				notification.New("Order placed").
					Description(fmt.Sprintf("%d item(s) for %s", order.Quantity, order.Customer)).
					Success().
					Send(ctx)
				return nil
			})
		// #endregion action
	serve("forms-action", action)

	halt :=
		// #region halt
		Form().
			Schema(
				FormInput("Customer").Required(),
			).
			Action(func(ctx *ctxform.FormSubmit[Order]) error {
				if err := chargeCard(); err != nil {
					// Stops the lifecycle, shows the message as a danger
					// notification, and leaves the user's input in place
					return ctx.Halt("We couldn't reach the payment provider, please try again.")
				}
				return nil
			})
		// #endregion halt
	serve("forms-halt", halt)

	haltLive :=
		// #region halt-live
		Form().
			Schema(
				FormInput("Email").
					Live().
					AfterStateUpdated(func(email string, ctx *ctxform.Field[Order]) (string, error) {
						if err := lookUpCustomer(email); err != nil {
							// The form comes back with what the user typed,
							// and the message shows as a notification
							return email, ctx.Halt("We couldn't look you up right now, please try again.")
						}
						return email, nil
					}),
				FormInput("Customer"),
			)
		// #endregion halt-live
	serve("forms-halt-live", haltLive)

	afterAction :=
		// #region after-action
		Form().
			Schema(
				FormInput("Customer").Required(),
			).
			Action(func(ctx *ctxform.FormSubmit[Order]) error {
				return nil // pretend we saved it
			}).
			AfterAction(func(ctx *ctxform.FormSubmit[Order]) error {
				order, err := ctx.FormModel()
				if err != nil {
					return err
				}
				notification.New("Saved").
					Description("Thanks " + order.Customer + "!").
					Success().
					Send(ctx)
				return nil
			})
		// #endregion after-action
	serve("forms-after-action", afterAction)

	successNotification :=
		// #region success-notification
		Form().
			Schema(
				FormInput("Customer").Required(),
			).
			Action(func(ctx *ctxform.FormSubmit[Order]) error {
				return nil // pretend we saved it
			}).
			SuccessNotification(
				notification.New("Order saved").Success(),
			)
		// #endregion success-notification
	serve("forms-success-notification", successNotification)

	rerender :=
		// #region rerender
		Form().
			RerenderAfterSubmit().
			Schema(
				FormInput("Quantity").Integer().Required(),
				FormInput("Total").ReadOnly(), // orphaned, filled in by Action
			).
			Action(func(ctx *ctxform.FormSubmit[Order]) error {
				order, err := ctx.FormModel()
				if err != nil {
					return err
				}
				total := fmt.Sprintf("$%d.00", order.Quantity*5)
				// The form comes back with this value in place
				return ctx.SetStateValue("Total", formstate.Present(total))
			})
		// #endregion rerender
	serve("forms-rerender", rerender)
}

// chargeCard stands in for a payment provider that is down.
func chargeCard() error { return errors.New("connection refused") }

// lookUpCustomer stands in for a CRM that is down.
func lookUpCustomer(string) error { return errors.New("connection refused") }

// The snippets below need a database or a router, so they're compiled but
// never served.

func withDriver(myDriver driver.IDriver[Order]) []*OrderForm {
	register :=
		// #region register-driver
		// Pass a driver (here a GORM one) for Order straight into Form
		Form(myDriver).
			Schema(
				FormInput("Customer"),
			)
		// #endregion register-driver

	setDriver :=
		// #region driver-method
		Form().
			Driver(myDriver)
		// #endregion driver-method

	driverFn :=
		// #region driver-fn
		Form().
			DriverFn(func(ctx *ctxdriver.Resolve) (driver.IDriver[Order], error) {
				// Use the request to create or find the appropriate driver
				// for this form, e.g. one scoped to the current tenant.
				return myDriver, nil
			})
		// #endregion driver-fn

	save :=
		// #region action-save
		Form(myDriver).
			Action(func(ctx *ctxform.FormSubmit[Order]) error {
				// Creates the record on a create page, updates it on an edit page
				_, err := ctx.Save()
				return err
			})
		// #endregion action-save

	saved :=
		// #region action-saved-model
		Form(myDriver).
			Action(func(ctx *ctxform.FormSubmit[Order]) error {
				// Save returns the model the driver handed back:
				// IDs, timestamps and defaults included
				order, err := ctx.Save()
				if err != nil {
					return err
				}
				return sendReceipt(order)
			})
		// #endregion action-saved-model

	redirect :=
		// #region after-action-redirect
		Form(myDriver).
			AfterAction(func(ctx *ctxform.FormSubmit[Order]) error {
				// Send the user back to the order list once the save went through
				ctx.Redirect("/orders")
				return nil
			})
		// #endregion after-action-redirect

	return []*OrderForm{register, setDriver, driverFn, save, saved, redirect}
}

func sendReceipt(*Order) error { return nil }
