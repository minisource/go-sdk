package auth

import (
	"strings"

	"github.com/golang-jwt/jwt/v5"
)

// ─── Principal (Actor Model) ───────────────────────────────

// Principal represents the authenticated actor extracted from a validated JWT.
// It is the canonical identity model for all MiniSource services.
//
// Architecture rule:
//
//	JWT determines actor/owner.
//	Request body determines domain resource data.
//	Principal must NOT be used to auto-create domain entities.
//
// Usage in services:
//
//	func (s *Service) CreatePerson(ctx context.Context, actor Principal, req CreatePersonRequest)
//
// The Principal carries only authentication/authorization data (who the caller is).
// It does NOT carry domain data (what they want to create).
type Principal struct {
	// UserID is the authenticated user's unique identifier (from JWT sub).
	// Required. Never empty for authenticated requests.
	UserID string `json:"userId"`

	// Email is the user's email address (from JWT claims, optional).
	Email string `json:"email,omitempty"`

	// Roles are the user's assigned roles (from JWT claims, optional).
	Roles []string `json:"roles,omitempty"`

	// Permissions are the user's granular permissions (from JWT claims, optional).
	Permissions []string `json:"permissions,omitempty"`

	// TenantID is the user's tenant identifier (from JWT claims, optional).
	// nil means no tenant context.
	TenantID *string `json:"tenantId,omitempty"`

	// IsSuperAdmin indicates whether the user has super admin privileges.
	IsSuperAdmin bool `json:"isSuperAdmin,omitempty"`

	// SessionID is the session/device identifier (from JWT claims, optional).
	SessionID string `json:"sessionId,omitempty"`

	// DisplayName is the user's display name (from JWT claims, optional).
	DisplayName string `json:"displayName,omitempty"`

	// Subject is the raw JWT sub claim.
	Subject string `json:"-"`
}

// HasRole checks if the principal has a specific role (case-insensitive).
func (p Principal) HasRole(role string) bool {
	for _, r := range p.Roles {
		if strings.EqualFold(r, role) {
			return true
		}
	}
	return false
}

// HasAnyRole checks if the principal has any of the given roles.
func (p Principal) HasAnyRole(roles ...string) bool {
	for _, required := range roles {
		if p.HasRole(required) {
			return true
		}
	}
	return false
}

// HasPermission checks if the principal has a specific permission (case-insensitive).
func (p Principal) HasPermission(perm string) bool {
	for _, r := range p.Permissions {
		if strings.EqualFold(r, perm) {
			return true
		}
	}
	return false
}

// IsAdmin returns true if the principal has admin or super_admin role.
func (p Principal) IsAdmin() bool {
	return p.HasAnyRole("admin", "super_admin")
}

// ─── ParsedTokenClaims → Principal ─────────────────────────

// ToPrincipal converts ParsedTokenClaims into a Principal.
func (c *ParsedTokenClaims) ToPrincipal() Principal {
	p := Principal{
		UserID:       c.UserID,
		Email:        c.Email,
		Roles:        c.Roles,
		Permissions:  c.Permissions,
		SessionID:    c.SessionID,
		IsSuperAdmin: c.IsSuperAdmin,
		Subject:      c.Subject,
	}
	if c.TenantID != "" {
		p.TenantID = &c.TenantID
	}
	// Fall back to Subject when UserID is empty (some tokens use sub instead of userId claim)
	if p.UserID == "" && c.Subject != "" {
		p.UserID = c.Subject
	}
	return p
}

// ─── JWTUserClaims → Principal ─────────────────────────────

// ToPrincipal converts JWTUserClaims into a Principal.
func (c *JWTUserClaims) ToPrincipal() Principal {
	p := Principal{
		UserID:       c.UserID,
		Email:        c.Email,
		Roles:        c.Roles,
		Permissions:  c.Permissions,
		SessionID:    c.SessionID,
		IsSuperAdmin: c.IsSuperAdmin,
		Subject:      c.Subject,
	}
	if c.TenantID != "" {
		p.TenantID = &c.TenantID
	}
	// Fall back to Subject when UserID is empty
	if p.UserID == "" && c.Subject != "" {
		p.UserID = c.Subject
	}
	return p
}

// ─── JWT Registration ──────────────────────────────────────

// RegisteredClaims returns the JWT registered claims extracted from the Principal.
// This is only populated for the Subject field; use ParsedTokenClaims for full JWT data.
func (p Principal) RegisteredClaims() *jwt.RegisteredClaims {
	rc := &jwt.RegisteredClaims{
		Subject: p.Subject,
	}
	return rc
}


