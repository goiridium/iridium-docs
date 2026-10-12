package auth

import (
	"net/http"
	"net/netip"
	"os"
	"time"

	"github.com/iridiumgo/iridium/config"
	corepanel "github.com/iridiumgo/iridium/core/panel"
	"github.com/iridiumgo/iridium/network/middleware"
)

// Examples for v1/docs/security.md and the login throttling section of
// v1/docs/authentication/logins/login_page.md. Compiled only: they need a
// real server (HTTPS, a network, environment variables).

func securePanel(mux *http.ServeMux) *corepanel.Panel {
	// #region middleware
	return corepanel.NewPanel(mux).
		ID("admin").
		Path("admin").
		// Every route of the panel, the login page included.
		Middleware(
			middleware.RecoveryMiddleware, // a panic becomes a 500, not a dropped connection
			middleware.SecurityHeaders,    // no framing by other sites, no sniffing, HSTS, ...
			middleware.CSRFMiddleware,     // POST, PUT, ... must carry the page's token
			middleware.MaxRequestBodySize, // refuses bodies over MaxMultiPartFormSizeBytes
		).
		PanelMiddleware(
			middleware.Compression,
			middleware.Spa,
			middleware.ErrorPages,
		).
		AuthMiddleware(middleware.RequireUserAccount)
	// #endregion middleware
}

func secureConfig() *config.IridiumConfig {
	// #region keys
	cfg := config.NewIridiumConfig()
	cfg.AppKey = os.Getenv("APP_KEY")                      // signs cookies: openssl rand -base64 64
	cfg.AppEncryptionKey = os.Getenv("APP_ENCRYPTION_KEY") // encrypts them: openssl rand -base64 32
	cfg.SessionMaxAge = 2 * time.Hour                      // a session (and any copy of it) ends after 2 hours
	// #endregion keys

	// #region csp
	cfg.CSPMode = true
	// ...and on each panel, middleware.SecurityHeadersMiddleware in place of
	// middleware.SecurityHeaders: it sends the policy and the page's nonce.
	// #endregion csp
	return cfg
}

func throttleConfig() *config.IridiumConfig {
	// #region throttle
	cfg := config.NewIridiumConfig()
	cfg.LoginThrottle = config.LoginThrottle{
		MaxFailures:              10, // per email and client address
		MaxFailuresPerIdentifier: -1, // a negative limit is off
	}
	// Behind a load balancer, count the client it forwards, not the balancer.
	cfg.TrustedProxies = []netip.Prefix{
		netip.MustParsePrefix("10.0.0.0/8"),
	}
	// #endregion throttle
	return cfg
}
