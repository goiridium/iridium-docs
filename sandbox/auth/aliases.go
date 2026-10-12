//go:generate go run github.com/iridiumgo/iridium/cmd/alias -type=Account -source=fields/account.go
package auth

import "github.com/goiridium/iridium-specs/sandbox/fields"

// Account is the model the login form and the policy examples use (it has
// Email and Password fields), borrowed from the fields examples.
type Account = fields.Account
