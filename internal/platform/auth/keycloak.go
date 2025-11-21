package auth

import (
	"context"
	"log"
	"my-monolith/internal/platform/config"

	"github.com/Nerzal/gocloak/v13"
)

// NewKeycloakClient creates and returns a new gocloak client
// Note: We are now returning the pointer type *gocloak.GoCloak
func NewKeycloakClient(cfg *config.Config) (*gocloak.GoCloak, string, error) {
	// Create a new client
	client := gocloak.NewClient(cfg.Keycloak.URL)

	// Get an admin token
	ctx := context.Background()
	token, err := client.LoginAdmin(
		ctx,
		cfg.Keycloak.AdminUser,
		cfg.Keycloak.AdminPass,
		"master", // We log in to the 'master' realm to manage our realm
	)
	if err != nil {
		// Since we return a pointer, we can just return nil
		return nil, "", err
	}
	log.Println("Keycloak admin client connection established.")

	// 'client' is already the pointer we need to return
	return client, token.AccessToken, nil
}