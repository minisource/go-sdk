package auth

import (
	"strings"

	"github.com/gofiber/fiber/v2"
)

// ─── Fiber Middleware Adapter ───────────────────────────────

// FiberAuthConfig holds configuration for the Fiber auth middleware.
type FiberAuthConfig struct {
	// Validator is the token validator (JWKS, introspection, or HS256).
	Validator TokenValidator

	// SkipPaths are paths that bypass authentication.
	SkipPaths []string

	// ContextKey is the key used to store Principal in Fiber.Locals.
	// Defaults to "principal".
	ContextKey string
}

// DefaultSkipPaths returns the standard set of public paths.
func DefaultSkipPaths() []string {
	return []string{"/health", "/ready", "/live", "/metrics", "/swagger", "/circuit-breakers"}
}

// JWKSAuthMiddleware creates a Fiber middleware that:
// 1. Validates JWT using the provided TokenValidator
// 2. Extracts claims into a Principal
// 3. Stores Principal in Fiber context for downstream handlers
//
// Usage:
//
//	validator := auth.NewJWKSValidator(auth.JWKSValidatorConfig{
//	    JWKSURL: "http://auth:9001/.well-known/jwks.json",
//	    Issuer:  "minisource-auth",
//	})
//	app.Use(auth.JWKSAuthMiddleware(auth.FiberAuthConfig{
//	    Validator:  validator,
//	}))
func JWKSAuthMiddleware(cfg FiberAuthConfig) fiber.Handler {
	if cfg.ContextKey == "" {
		cfg.ContextKey = "principal"
	}
	if cfg.SkipPaths == nil {
		cfg.SkipPaths = DefaultSkipPaths()
	}

	return func(c *fiber.Ctx) error {
		path := c.Path()

		for _, prefix := range cfg.SkipPaths {
			if strings.HasPrefix(path, prefix) {
				return c.Next()
			}
		}

		authHeader := c.Get("Authorization")
		if authHeader == "" {
			return unauthorized(c, "AUTH_REQUIRED", "Authorization header is required")
		}

		tokenString := strings.TrimPrefix(authHeader, "Bearer ")
		if tokenString == authHeader || tokenString == "" {
			return unauthorized(c, "AUTH_REQUIRED", "Bearer token is required")
		}

		claims, err := cfg.Validator.ValidateToken(tokenString)
		if err != nil {
			code := "INVALID_TOKEN"
			msg := "Invalid or expired token"

			switch err.Error() {
			case "TOKEN_EXPIRED":
				msg = "Token has expired"
			case "INVALID_ISSUER":
				msg = "Invalid token issuer"
			case "INVALID_AUDIENCE":
				msg = "Invalid token audience"
			case "AUTH_SERVICE_UNAVAILABLE":
				msg = "Auth service is temporarily unavailable"
			}

			return unauthorized(c, code, msg)
		}

		principal := claims.ToPrincipal()

		// Store in Fiber locals for handler access
		c.Locals(cfg.ContextKey, principal)
		c.Locals("principal", principal)
		c.Locals("userId", principal.UserID)
		c.Locals("roles", principal.Roles)
		c.Locals("permissions", principal.Permissions)

		return c.Next()
	}
}

// GetPrincipal retrieves the Principal from Fiber context.
// Returns zero-value Principal if not found.
func GetPrincipal(c *fiber.Ctx) Principal {
	if p, ok := c.Locals("principal").(Principal); ok {
		return p
	}
	return Principal{}
}

// ─── Response Helpers ──────────────────────────────────────

func unauthorized(c *fiber.Ctx, code, message string) error {
	return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
		"success": false,
		"error": fiber.Map{
			"code":    code,
			"message": message,
		},
	})
}

func forbidden(c *fiber.Ctx, code, message string) error {
	return c.Status(fiber.StatusForbidden).JSON(fiber.Map{
		"success": false,
		"error": fiber.Map{
			"code":    code,
			"message": message,
		},
	})
}

// RequireAdmin returns middleware that enforces admin role.
func RequireAdmin() fiber.Handler {
	return func(c *fiber.Ctx) error {
		principal := GetPrincipal(c)
		if !principal.IsAdmin() {
			return forbidden(c, "FORBIDDEN", "Admin role required")
		}
		return c.Next()
	}
}

// RequireRole returns middleware that enforces specific roles.
func RequireRole(roles ...string) fiber.Handler {
	return func(c *fiber.Ctx) error {
		principal := GetPrincipal(c)
		if !principal.HasAnyRole(roles...) {
			return forbidden(c, "FORBIDDEN", "Insufficient permissions")
		}
		return c.Next()
	}
}
