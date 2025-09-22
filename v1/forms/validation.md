# Validation
Iridium is a SSR UI framework, meaning validation is typically written once on the backend & validated on certain requests, like a when saving your form to a model.

Iridum supports basic client side validation based on [HTML input rules](https://developer.mozilla.org/en-US/docs/Web/HTML/Reference/Elements/input). It will support more complex client side validation using alpinejs hooks in the future (preset & custom rules) 

Iridium has a few built in validation functions you can use on your form elements with the option to write and apply your own custom rules

:::warning
Please remember when using client side validation to include the same rule on the backend. It is trivial for an attacker to skip your client side validation.
:::

## Rules
[[toc]]

### Required


### Email

### Min Length

### Max Length

### Length

### Length Between

### Numeric

### Alpha

### AlphaNumeric

### Matches

### In

### NotIn

### URL

### Phone

### Min Count

### Max Count

### Count Between

# Custom Rules
Iridium allows you to write your own custom validation methods.