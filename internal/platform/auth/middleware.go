// Package auth provides authentication and authorization middleware for the application.
//
// Features:
//   - JWT token validation using Keycloak's JWKS endpoint
//   - User context injection from Keycloak claims
//   - Role-based access control (RBAC) for both realm and client roles
//   - Permission-based access control using database-stored permissions
//   - Automatic user creation and synchronization from Keycloak
//   - Cached JWKS keys for performance
//
// Usage:
//   - Use RequireAuth() to protect routes that need authentication
//   - Use RequireRole() to check for realm-level roles
//   - Use RequireClientRole() to check for client-level roles
//   - Use RequirePermission() to check database-stored permissions
//   - Use helper functions like GetUser(), GetClaims(), HasRole() in handlers
package auth

import (
	"crypto/rsa"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"math/big"
	"net/http"
	"strings"
	"sync"
	"time"

	"my-monolith/internal/models"
	"my-monolith/internal/platform/config"
	"my-monolith/pkg/httperr"

	"github.com/Nerzal/gocloak/v13"
	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"gorm.io/gorm"
)

// ============================================================================
// Context Keys
// ============================================================================

type contextKey string

const (
	// UserContextKey is the key for storing authenticated user in context
	UserContextKey contextKey = "authenticated_user"
	// TokenContextKey is the key for storing decoded JWT claims in context
	TokenContextKey contextKey = "jwt_claims"
	// KeycloakIDContextKey is the key for storing Keycloak user ID
	KeycloakIDContextKey contextKey = "keycloak_id"
)

// ============================================================================
// JWT Claims Structure
// ============================================================================

// KeycloakClaims represents the claims from a Keycloak JWT token
type KeycloakClaims struct {
	jwt.RegisteredClaims
	Email             string                 `json:"email"`
	EmailVerified     bool                   `json:"email_verified"`
	Name              string                 `json:"name"`
	PreferredUsername string                 `json:"preferred_username"`
	GivenName         string                 `json:"given_name"`
	FamilyName        string                 `json:"family_name"`
	RealmAccess       RealmAccess            `json:"realm_access"`
	ResourceAccess    map[string]ClientRoles `json:"resource_access"`
}

// RealmAccess contains realm-level roles
type RealmAccess struct {
	Roles []string `json:"roles"`
}

// ClientRoles contains client-level roles
type ClientRoles struct {
	Roles []string `json:"roles"`
}

// ============================================================================
// JWKS (JSON Web Key Set) Management
// ============================================================================

// JWKS represents the JSON Web Key Set from Keycloak
type JWKS struct {
	Keys []JWK `json:"keys"`
}

// JWK represents a JSON Web Key
type JWK struct {
	Kid string   `json:"kid"`
	Kty string   `json:"kty"`
	Alg string   `json:"alg"`
	Use string   `json:"use"`
	N   string   `json:"n"`
	E   string   `json:"e"`
	X5c []string `json:"x5c"`
}

// JWKSCache manages the caching of JWKS
type JWKSCache struct {
	keys      map[string]*rsa.PublicKey
	mutex     sync.RWMutex
	lastFetch time.Time
	ttl       time.Duration
	url       string
}

// NewJWKSCache creates a new JWKS cache
func NewJWKSCache(keycloakURL, realm string) *JWKSCache {
	jwksURL := fmt.Sprintf("%s/realms/%s/protocol/openid-connect/certs", keycloakURL, realm)
	return &JWKSCache{
		keys: make(map[string]*rsa.PublicKey),
		ttl:  1 * time.Hour, // Cache keys for 1 hour
		url:  jwksURL,
	}
}

// GetPublicKey retrieves a public key by key ID
func (c *JWKSCache) GetPublicKey(kid string) (*rsa.PublicKey, error) {
	c.mutex.RLock()
	key, exists := c.keys[kid]
	shouldRefresh := time.Since(c.lastFetch) > c.ttl
	c.mutex.RUnlock()

	if exists && !shouldRefresh {
		return key, nil
	}

	// Refresh keys if needed
	if err := c.RefreshKeys(); err != nil {
		return nil, err
	}

	c.mutex.RLock()
	key, exists = c.keys[kid]
	c.mutex.RUnlock()

	if !exists {
		return nil, fmt.Errorf("key with kid '%s' not found", kid)
	}

	return key, nil
}

// RefreshKeys fetches new keys from Keycloak
func (c *JWKSCache) RefreshKeys() error {
	c.mutex.Lock()
	defer c.mutex.Unlock()

	// Prevent multiple simultaneous refreshes
	if time.Since(c.lastFetch) < 10*time.Second {
		return nil
	}

	resp, err := http.Get(c.url)
	if err != nil {
		return fmt.Errorf("failed to fetch JWKS: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("failed to fetch JWKS: status %d", resp.StatusCode)
	}

	var jwks JWKS
	if err := json.NewDecoder(resp.Body).Decode(&jwks); err != nil {
		return fmt.Errorf("failed to decode JWKS: %w", err)
	}

	// Convert JWKs to public keys
	newKeys := make(map[string]*rsa.PublicKey)
	for _, jwk := range jwks.Keys {
		if jwk.Kty != "RSA" {
			continue
		}

		key, err := jwkToPublicKey(jwk)
		if err != nil {
			log.Printf("Warning: failed to parse JWK with kid %s: %v", jwk.Kid, err)
			continue
		}

		newKeys[jwk.Kid] = key
	}

	c.keys = newKeys
	c.lastFetch = time.Now()

	log.Printf("Refreshed JWKS: %d keys loaded", len(c.keys))
	return nil
}

// jwkToPublicKey converts a JWK to an RSA public key
func jwkToPublicKey(jwk JWK) (*rsa.PublicKey, error) {
	// Decode base64url encoded values
	nBytes, err := base64.RawURLEncoding.DecodeString(jwk.N)
	if err != nil {
		return nil, fmt.Errorf("failed to decode N: %w", err)
	}

	eBytes, err := base64.RawURLEncoding.DecodeString(jwk.E)
	if err != nil {
		return nil, fmt.Errorf("failed to decode E: %w", err)
	}

	// Convert to big integers
	n := new(big.Int).SetBytes(nBytes)
	var e int
	if len(eBytes) <= 4 {
		for _, b := range eBytes {
			e = e<<8 | int(b)
		}
	} else {
		return nil, fmt.Errorf("exponent too large")
	}

	return &rsa.PublicKey{
		N: n,
		E: e,
	}, nil
}

// ============================================================================
// Auth Middleware
// ============================================================================

// AuthMiddleware manages authentication state
type AuthMiddleware struct {
	db             *gorm.DB
	keycloak       *gocloak.GoCloak
	jwksCache      *JWKSCache
	realm          string
	clientID       string
	enableRBAC     bool
	skipUserLookup bool // For testing or when user sync is not needed
}

// NewAuthMiddleware creates a new authentication middleware
func NewAuthMiddleware(db *gorm.DB, keycloak *gocloak.GoCloak, cfg *config.Config) *AuthMiddleware {
	jwksCache := NewJWKSCache(cfg.Keycloak.URL, cfg.Keycloak.Realm)

	// Pre-load keys on startup
	if err := jwksCache.RefreshKeys(); err != nil {
		log.Printf("Warning: failed to pre-load JWKS: %v", err)
	}

	return &AuthMiddleware{
		db:         db,
		keycloak:   keycloak,
		jwksCache:  jwksCache,
		realm:      cfg.Keycloak.Realm,
		clientID:   cfg.Keycloak.ClientID,
		enableRBAC: true,
	}
}

// ============================================================================
// Core Authentication Middleware
// ============================================================================

// RequireAuth validates JWT token and loads user
func (m *AuthMiddleware) RequireAuth() gin.HandlerFunc {
	return func(c *gin.Context) {
		// Extract token from Authorization header
		token := extractBearerToken(c)
		if token == "" {
			httperr.Unauthorized(c, "Missing or invalid authorization header")
			return
		}

		// Parse and validate JWT
		claims, err := m.validateToken(token)
		if err != nil {
			log.Printf("Token validation failed: %v", err)
			httperr.UnauthorizedWithCode(c, "Invalid or expired token", "INVALID_TOKEN")
			return
		}

		// Store claims in context
		c.Set(string(TokenContextKey), claims)
		c.Set(string(KeycloakIDContextKey), claims.Subject)

		// Load or create user in our database
		if !m.skipUserLookup {
			user, err := m.getOrCreateUser(claims)
			if err != nil {
				log.Printf("Error loading user: %v", err)
				httperr.InternalServerError(c, "Failed to load user information")
				return
			}

			// Store user in context
			c.Set(string(UserContextKey), user)
		}

		c.Next()
	}
}

// OptionalAuth validates token if present but doesn't require it
func (m *AuthMiddleware) OptionalAuth() gin.HandlerFunc {
	return m.optionalAuth(nil)
}

// ============================================================================
// Role-Based Access Control (RBAC) Middleware
// ============================================================================

// RequireRole checks if user has a specific realm role
func (m *AuthMiddleware) RequireRole(role string) gin.HandlerFunc {
	return func(c *gin.Context) {
		claims := GetClaims(c)
		if claims == nil {
			httperr.Unauthorized(c, "Authentication required")
			return
		}

		if !hasRealmRole(claims, role) {
			httperr.ForbiddenWithCode(c,
				fmt.Sprintf("Requires role: %s", role),
				"INSUFFICIENT_PERMISSIONS")
			return
		}

		c.Next()
	}
}

// RequireAnyRole checks if user has any of the specified roles
func (m *AuthMiddleware) RequireAnyRole(roles ...string) gin.HandlerFunc {
	return func(c *gin.Context) {
		claims := GetClaims(c)
		if claims == nil {
			httperr.Unauthorized(c, "Authentication required")
			return
		}

		for _, role := range roles {
			if hasRealmRole(claims, role) {
				c.Next()
				return
			}
		}

		httperr.ForbiddenWithCode(c,
			fmt.Sprintf("Requires one of roles: %v", roles),
			"INSUFFICIENT_PERMISSIONS")
	}
}

// RequireAllRoles checks if user has all specified roles
func (m *AuthMiddleware) RequireAllRoles(roles ...string) gin.HandlerFunc {
	return func(c *gin.Context) {
		claims := GetClaims(c)
		if claims == nil {
			httperr.Unauthorized(c, "Authentication required")
			return
		}

		for _, role := range roles {
			if !hasRealmRole(claims, role) {
				httperr.ForbiddenWithCode(c,
					fmt.Sprintf("Requires all roles: %v", roles),
					"INSUFFICIENT_PERMISSIONS")
				return
			}
		}

		c.Next()
	}
}

// RequirePermission checks if user has a specific permission in our database
func (m *AuthMiddleware) RequirePermission(permission string) gin.HandlerFunc {
	return func(c *gin.Context) {
		user := GetUser(c)
		if user == nil {
			httperr.Unauthorized(c, "Authentication required")
			return
		}

		// Load user with roles and permissions
		var userWithPerms models.User
		if err := m.db.Preload("Roles.Permissions").First(&userWithPerms, "id = ?", user.ID).Error; err != nil {
			httperr.InternalServerError(c, "Failed to check permissions")
			return
		}

		// Check if user has the required permission
		if !m.userHasPermission(&userWithPerms, permission) {
			httperr.ForbiddenWithCode(c,
				fmt.Sprintf("Requires permission: %s", permission),
				"INSUFFICIENT_PERMISSIONS")
			return
		}

		c.Next()
	}
}

// RequireAnyPermission checks if user has any of the specified permissions
func (m *AuthMiddleware) RequireAnyPermission(permissions ...string) gin.HandlerFunc {
	return func(c *gin.Context) {
		user := GetUser(c)
		if user == nil {
			httperr.Unauthorized(c, "Authentication required")
			return
		}

		// Load user with roles and permissions
		var userWithPerms models.User
		if err := m.db.Preload("Roles.Permissions").First(&userWithPerms, "id = ?", user.ID).Error; err != nil {
			httperr.InternalServerError(c, "Failed to check permissions")
			return
		}

		// Check if user has any of the required permissions
		for _, permission := range permissions {
			if m.userHasPermission(&userWithPerms, permission) {
				c.Next()
				return
			}
		}

		httperr.ForbiddenWithCode(c,
			fmt.Sprintf("Requires one of permissions: %v", permissions),
			"INSUFFICIENT_PERMISSIONS")
	}
}

// RequireClientRole checks if user has a specific client role
func (m *AuthMiddleware) RequireClientRole(clientID, role string) gin.HandlerFunc {
	return func(c *gin.Context) {
		claims := GetClaims(c)
		if claims == nil {
			httperr.Unauthorized(c, "Authentication required")
			return
		}

		if !hasClientRole(claims, clientID, role) {
			httperr.ForbiddenWithCode(c,
				fmt.Sprintf("Requires client role: %s for client: %s", role, clientID),
				"INSUFFICIENT_PERMISSIONS")
			return
		}

		c.Next()
	}
}

// RequireAnyClientRole checks if user has any of the specified client roles
func (m *AuthMiddleware) RequireAnyClientRole(clientID string, roles ...string) gin.HandlerFunc {
	return func(c *gin.Context) {
		claims := GetClaims(c)
		if claims == nil {
			httperr.Unauthorized(c, "Authentication required")
			return
		}

		for _, role := range roles {
			if hasClientRole(claims, clientID, role) {
				c.Next()
				return
			}
		}

		httperr.ForbiddenWithCode(c,
			fmt.Sprintf("Requires one of client roles: %v for client: %s", roles, clientID),
			"INSUFFICIENT_PERMISSIONS")
	}
}

// RequireAuthAndRole is a convenience middleware that requires both authentication and a specific role
func (m *AuthMiddleware) RequireAuthAndRole(role string) gin.HandlerFunc {
	return func(c *gin.Context) {
		// First validate authentication
		m.RequireAuth()(c)
		if c.IsAborted() {
			return
		}

		// Then check role
		m.RequireRole(role)(c)
	}
}

// RequireAuthAndPermission is a convenience middleware that requires both authentication and a specific permission
func (m *AuthMiddleware) RequireAuthAndPermission(permission string) gin.HandlerFunc {
	return func(c *gin.Context) {
		// First validate authentication
		m.RequireAuth()(c)
		if c.IsAborted() {
			return
		}

		// Then check permission
		m.RequirePermission(permission)(c)
	}
}

// ============================================================================
// Helper Functions
// ============================================================================

// validateToken validates and parses a JWT token
func (m *AuthMiddleware) validateToken(tokenString string) (*KeycloakClaims, error) {
	// Parse token without validation first to get the key ID
	token, err := jwt.ParseWithClaims(tokenString, &KeycloakClaims{}, func(token *jwt.Token) (interface{}, error) {
		// Verify signing algorithm
		if _, ok := token.Method.(*jwt.SigningMethodRSA); !ok {
			return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
		}

		// Get key ID from token header
		kid, ok := token.Header["kid"].(string)
		if !ok {
			return nil, errors.New("missing or invalid kid in token header")
		}

		// Get public key from JWKS cache
		return m.jwksCache.GetPublicKey(kid)
	})

	if err != nil {
		return nil, err
	}

	if !token.Valid {
		return nil, errors.New("invalid token")
	}

	claims, ok := token.Claims.(*KeycloakClaims)
	if !ok {
		return nil, errors.New("invalid claims type")
	}

	// Additional validations
	if err := m.validateClaims(claims); err != nil {
		return nil, err
	}

	return claims, nil
}

// validateClaims performs additional validation on claims
func (m *AuthMiddleware) validateClaims(claims *KeycloakClaims) error {
	// Check expiration
	if claims.ExpiresAt != nil && time.Now().After(claims.ExpiresAt.Time) {
		return errors.New("token has expired")
	}

	// Check not before (nbf)
	if claims.NotBefore != nil && time.Now().Before(claims.NotBefore.Time) {
		return errors.New("token not yet valid")
	}

	// Check issuer (recommended for security)
	// The issuer should contain our realm name as a security check
	// Example issuer: "http://keycloak:8080/realms/myrealm"
	if claims.Issuer != "" {
		// Verify issuer contains the realm name
		if !strings.Contains(claims.Issuer, m.realm) {
			log.Printf("Warning: unexpected issuer: %s (expected to contain realm: %s)", claims.Issuer, m.realm)
		}
	}

	// Check audience (aud) - token should be intended for this client
	// Audience can be a string or array of strings
	if len(claims.Audience) > 0 {
		audienceMatch := false
		for _, aud := range claims.Audience {
			if aud == m.clientID || aud == "account" {
				audienceMatch = true
				break
			}
		}
		if !audienceMatch && m.clientID != "" {
			log.Printf("Warning: token audience %v does not match client ID %s", claims.Audience, m.clientID)
		}
	}

	return nil
}

// getOrCreateUser retrieves or creates a user based on Keycloak claims
// It also updates user information if it has changed in Keycloak
func (m *AuthMiddleware) getOrCreateUser(claims *KeycloakClaims) (*models.User, error) {
	var user models.User

	// Try to find existing user by Keycloak ID
	err := m.db.Where("keycloak_id = ?", claims.Subject).First(&user).Error
	if err == nil {
		// User exists, update information if it has changed
		updated := false
		if claims.Email != "" && user.Email != claims.Email {
			user.Email = claims.Email
			updated = true
		}
		if claims.GivenName != "" && user.FirstName != claims.GivenName {
			user.FirstName = claims.GivenName
			updated = true
		}
		if claims.FamilyName != "" && user.LastName != claims.FamilyName {
			user.LastName = claims.FamilyName
			updated = true
		}

		if updated {
			if err := m.db.Save(&user).Error; err != nil {
				log.Printf("Warning: failed to update user info: %v", err)
			} else {
				log.Printf("Updated user info from Keycloak: %s (%s)", user.Email, user.KeycloakID)
			}
		}

		return &user, nil
	}

	if !errors.Is(err, gorm.ErrRecordNotFound) {
		// Database error
		return nil, err
	}

	// User doesn't exist, create new one
	user = models.User{
		KeycloakID: claims.Subject,
		Email:      claims.Email,
		FirstName:  claims.GivenName,
		LastName:   claims.FamilyName,
	}

	if err := m.db.Create(&user).Error; err != nil {
		return nil, err
	}

	log.Printf("Created new user from Keycloak: %s (%s)", user.Email, user.KeycloakID)
	return &user, nil
}

// userHasPermission checks if user has a specific permission
func (m *AuthMiddleware) userHasPermission(user *models.User, permission string) bool {
	for _, role := range user.Roles {
		for _, perm := range role.Permissions {
			if perm.Name == permission {
				return true
			}
		}
	}
	return false
}

// extractBearerToken extracts the JWT token from Authorization header
func extractBearerToken(c *gin.Context) string {
	authHeader := c.GetHeader("Authorization")
	if authHeader == "" {
		return ""
	}

	// Check for Bearer token
	parts := strings.SplitN(authHeader, " ", 2)
	if len(parts) != 2 || strings.ToLower(parts[0]) != "bearer" {
		return ""
	}

	return parts[1]
}

// hasRealmRole checks if claims contain a specific realm role
func hasRealmRole(claims *KeycloakClaims, role string) bool {
	for _, r := range claims.RealmAccess.Roles {
		if r == role {
			return true
		}
	}
	return false
}

// hasClientRole checks if claims contain a specific client role
func hasClientRole(claims *KeycloakClaims, clientID, role string) bool {
	if claims.ResourceAccess == nil {
		return false
	}

	clientRoles, exists := claims.ResourceAccess[clientID]
	if !exists {
		return false
	}

	for _, r := range clientRoles.Roles {
		if r == role {
			return true
		}
	}
	return false
}

// ============================================================================
// Context Helper Functions (for handlers to use)
// ============================================================================

// GetUser retrieves the authenticated user from context
func GetUser(c *gin.Context) *models.User {
	if user, exists := c.Get(string(UserContextKey)); exists {
		if u, ok := user.(*models.User); ok {
			return u
		}
	}
	return nil
}

// MustGetUser retrieves the user or panics (use with recovery middleware)
func MustGetUser(c *gin.Context) *models.User {
	user := GetUser(c)
	if user == nil {
		panic("user not found in context")
	}
	return user
}

// GetClaims retrieves the JWT claims from context
func GetClaims(c *gin.Context) *KeycloakClaims {
	if claims, exists := c.Get(string(TokenContextKey)); exists {
		if c, ok := claims.(*KeycloakClaims); ok {
			return c
		}
	}
	return nil
}

// GetKeycloakID retrieves the Keycloak user ID from context
func GetKeycloakID(c *gin.Context) string {
	if id, exists := c.Get(string(KeycloakIDContextKey)); exists {
		if s, ok := id.(string); ok {
			return s
		}
	}
	return ""
}

// GetUserRoles returns all realm roles for the authenticated user
func GetUserRoles(c *gin.Context) []string {
	claims := GetClaims(c)
	if claims == nil {
		return nil
	}
	return claims.RealmAccess.Roles
}

// HasRole checks if the authenticated user has a specific role
func HasRole(c *gin.Context, role string) bool {
	claims := GetClaims(c)
	if claims == nil {
		return false
	}
	return hasRealmRole(claims, role)
}

// HasClientRole checks if the authenticated user has a specific client role
func HasClientRole(c *gin.Context, clientID, role string) bool {
	claims := GetClaims(c)
	if claims == nil {
		return false
	}
	return hasClientRole(claims, clientID, role)
}

// GetClientRoles returns all client roles for a specific client
func GetClientRoles(c *gin.Context, clientID string) []string {
	claims := GetClaims(c)
	if claims == nil || claims.ResourceAccess == nil {
		return nil
	}

	clientRoles, exists := claims.ResourceAccess[clientID]
	if !exists {
		return nil
	}

	return clientRoles.Roles
}

// GetAllClientRoles returns all client roles for all clients
func GetAllClientRoles(c *gin.Context) map[string][]string {
	claims := GetClaims(c)
	if claims == nil || claims.ResourceAccess == nil {
		return nil
	}

	result := make(map[string][]string)
	for clientID, clientRoles := range claims.ResourceAccess {
		result[clientID] = clientRoles.Roles
	}

	return result
}

// HasPermission checks if the authenticated user has a specific permission (database-based)
// Note: This requires the user to be loaded with roles and permissions
func HasPermission(c *gin.Context, db *gorm.DB, permission string) bool {
	user := GetUser(c)
	if user == nil {
		return false
	}

	var userWithPerms models.User
	if err := db.Preload("Roles.Permissions").First(&userWithPerms, "id = ?", user.ID).Error; err != nil {
		return false
	}

	for _, role := range userWithPerms.Roles {
		for _, perm := range role.Permissions {
			if perm.Name == permission {
				return true
			}
		}
	}
	return false
}

// IsAuthenticated checks if a request is authenticated
func IsAuthenticated(c *gin.Context) bool {
	return GetUser(c) != nil || GetClaims(c) != nil
}