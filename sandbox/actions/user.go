package actions

import sandboxauth "github.com/goiridium/iridium-docs/sandbox/auth"

// User is the docs' account type (sandbox/auth), standing in for an app's
// own user model in the examples that read the signed-in user.
type User = sandboxauth.User
