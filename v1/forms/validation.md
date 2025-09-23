# Validation
Iridium is a SSR UI framework, meaning validation is typically written once on the backend & validated on certain requests, like a when saving your form to a model.

Iridum supports basic client side validation based on [HTML input rules](https://developer.mozilla.org/en-US/docs/Web/HTML/Reference/Elements/input). (It will support more complex client side validation using alpinejs hooks past V1)

Iridium has some built in validation functions you can use based on [Laravel's validation rules](https://laravel.com/docs/12.x/validation).

Feel free to attach these to your form elements, or write your own. Your form lifecycle also offers [hooks]() where additional validation rules can be written. 
:::warning
Please remember when using client side validation to include the same rule(s) on the backend. It is trivial for an attacker to skip your client side validation.
:::

# Rules
Golang natively interprets all your form elements as arrays of strings. Iridium's validation operates over these string arrays to apply your validation rules. 

We use some conviencence wrappers to convert a `[]string` to `string` for elements that do not support multi-values, like text inputs, or switches, for certain callback functions, but please know behind the scences, for both single and multi-value fields all values are handled as `[]string`. This is important when writing your own custom rules.

[[toc]]
## General

### Required
`Required` requires this field to be not empty.

### Required If
`Required If` requires this field when another field equals a particular value.

### Required Unless
`Required Unless` requires this field unless another field equals a particular value.

### Required With
`Required With` requires this field when any of the listed fields are not empty.

### Required With All
`Required With All` requires this field when **all** of the listed fields are not empty.

### Required Without

### Required Without All

### Sometimes

### Any Of

### Bail

### Filled

### Missing

### Missing If

### Missing Unless

### Missing With

### Missing With All

### Prohibited

### Prohibitied If

### Prohibited Unless

### Prohibits

## Arrays
### Array Between

### Array Contains

### Array Doesn't Contain

### Distinct

### In Array

### Min Count

### Max Count

### Count Between

### Array Max

### Array Min

### Array Size

### Array Distinct


## Booleans
### Accepted

### Accepted If

### Boolean

### Declined

### Declined If

## Dates
### Date Format

### After

### After or Equal

### Before

### Before or Equal

### Date Equals

### Different Date Field

### Timezone

## Numbers
### Numeric

### Decimal

### Integer Rule

### Between Number

### Different Number Field

### Digits

### DigitsBetween

### Greater Than

### Greater Than Or Equal



### Less Than

### Less Than Or Equal

### Max Number

### Max Digits

### Min Number

### Min Digits

### Multiple Of

### Size Number

## Strings

### Alpha

### Alpha Numeric

### Email

### In

### Not In

### Matches

### URL

### UUID

### Active URL

### AlphaDash

### Ascii

### Confirmed

### Different Field

### Doesn't Start With

### Doesn't End With

### Ends With

### Hex Colour

### IP Address

### Json

### Mac Address

### Not Regex Rule

### Same Field

### Starts With Rule

### Uppercase

### ULID 


## Driver
coming soon...

## Files
coming soon...


# Custom Rules
Iridium allows you to write your own custom validation methods.