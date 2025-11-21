#!/bin/bash

# Keycloak Automated Initialization Script
# This script automatically configures Keycloak on first startup
# It creates realm, client, roles, and test users

set -e

# Colors for output
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
NC='\033[0m' # No Color

echo -e "${BLUE}========================================${NC}"
echo -e "${BLUE}  Keycloak Auto-Initialization${NC}"
echo -e "${BLUE}========================================${NC}"
echo ""

# Configuration from environment variables
KEYCLOAK_URL="${KEYCLOAK_URL:-http://keycloak:8080}"
KEYCLOAK_ADMIN="${KEYCLOAK_ADMIN:-admin}"
KEYCLOAK_ADMIN_PASSWORD="${KEYCLOAK_ADMIN_PASSWORD:-admin}"
REALM_NAME="${KEYCLOAK_REALM:-myrealm}"
CLIENT_ID="${KEYCLOAK_CLIENT_ID:-my-go-app}"
CLIENT_SECRET="${KEYCLOAK_CLIENT_SECRET:-}"

echo -e "${YELLOW}Configuration:${NC}"
echo "  Keycloak URL: $KEYCLOAK_URL"
echo "  Realm: $REALM_NAME"
echo "  Client ID: $CLIENT_ID"
echo ""

# Wait for Keycloak to be ready
echo -e "${YELLOW}Waiting for Keycloak to be ready...${NC}"
max_attempts=60
attempt=0
while [ $attempt -lt $max_attempts ]; do
    if curl -sf "$KEYCLOAK_URL/health/ready" > /dev/null 2>&1; then
        echo -e "${GREEN}✓ Keycloak is ready!${NC}"
        break
    fi
    attempt=$((attempt + 1))
    echo -n "."
    sleep 2
done

if [ $attempt -eq $max_attempts ]; then
    echo -e "${RED}✗ Keycloak failed to start within timeout${NC}"
    exit 1
fi

echo ""
sleep 5  # Extra wait for stability

# Get admin access token
echo -e "${YELLOW}Getting admin access token...${NC}"
TOKEN_RESPONSE=$(curl -s -X POST "$KEYCLOAK_URL/realms/master/protocol/openid-connect/token" \
    -H "Content-Type: application/x-www-form-urlencoded" \
    -d "username=$KEYCLOAK_ADMIN" \
    -d "password=$KEYCLOAK_ADMIN_PASSWORD" \
    -d "grant_type=password" \
    -d "client_id=admin-cli")

ADMIN_TOKEN=$(echo "$TOKEN_RESPONSE" | grep -o '"access_token":"[^"]*' | cut -d'"' -f4)

if [ -z "$ADMIN_TOKEN" ]; then
    echo -e "${RED}✗ Failed to get admin token${NC}"
    echo "Response: $TOKEN_RESPONSE"
    exit 1
fi
echo -e "${GREEN}✓ Admin token obtained${NC}"

# Function to make authenticated requests
keycloak_api() {
    local method=$1
    local endpoint=$2
    local data=$3
    
    if [ -n "$data" ]; then
        curl -s -X "$method" "$KEYCLOAK_URL/admin/realms$endpoint" \
            -H "Authorization: Bearer $ADMIN_TOKEN" \
            -H "Content-Type: application/json" \
            -d "$data"
    else
        curl -s -X "$method" "$KEYCLOAK_URL/admin/realms$endpoint" \
            -H "Authorization: Bearer $ADMIN_TOKEN" \
            -H "Content-Type: application/json"
    fi
}

# Check if realm exists
echo -e "\n${YELLOW}Checking if realm exists...${NC}"
REALM_CHECK=$(keycloak_api GET "/$REALM_NAME" 2>/dev/null || echo "")

if echo "$REALM_CHECK" | grep -q "\"realm\":\"$REALM_NAME\""; then
    echo -e "${GREEN}✓ Realm '$REALM_NAME' already exists${NC}"
else
    echo -e "${YELLOW}Creating realm '$REALM_NAME'...${NC}"
    
REALM_DATA='{
        "realm": "'$REALM_NAME'",
        "enabled": true,
        "displayName": "My Application Realm",
        
        "accessTokenLifespan": 21600,
        "ssoSessionIdleTimeout": 604800,
        "ssoSessionMaxLifespan": 604800,
        
        "offlineSessionIdleTimeout": 2592000,
        "accessCodeLifespan": 60,
        "accessCodeLifespanUserAction": 300,
        "accessCodeLifespanLogin": 1800,
        "registrationAllowed": false,
        "resetPasswordAllowed": true,
        "editUsernameAllowed": false,
        "bruteForceProtected": true
    }'
    
    REALM_RESPONSE=$(keycloak_api POST "" "$REALM_DATA")
    
    if [ $? -eq 0 ]; then
        echo -e "${GREEN}✓ Realm created successfully${NC}"
    else
        echo -e "${RED}✗ Failed to create realm${NC}"
        exit 1
    fi
fi

# Create or get client
echo -e "\n${YELLOW}Checking if client exists...${NC}"
CLIENTS=$(keycloak_api GET "/$REALM_NAME/clients")
CLIENT_UUID=$(echo "$CLIENTS" | grep -o "\"id\":\"[^\"]*\",\"clientId\":\"$CLIENT_ID\"" | grep -o "\"id\":\"[^\"]*" | cut -d'"' -f4 | head -1)

if [ -n "$CLIENT_UUID" ]; then
    echo -e "${GREEN}✓ Client '$CLIENT_ID' already exists${NC}"
else
    echo -e "${YELLOW}Creating client '$CLIENT_ID'...${NC}"
    
    # Generate client secret if not provided
    if [ -z "$CLIENT_SECRET" ]; then
        CLIENT_SECRET=$(openssl rand -hex 32)
        echo -e "${BLUE}Generated client secret: $CLIENT_SECRET${NC}"
    fi
    
    CLIENT_DATA='{
        "clientId": "'$CLIENT_ID'",
        "name": "My Go Application",
        "description": "Main application client",
        "enabled": true,
        "clientAuthenticatorType": "client-secret",
        "secret": "'$CLIENT_SECRET'",
        "redirectUris": [
            "http://api.localhost/*",
            "http://localhost:8000/*",
            "http://localhost:3000/*"
        ],
        "webOrigins": [
            "http://api.localhost",
            "http://localhost:8000",
            "http://localhost:3000"
        ],
        "publicClient": false,
        "protocol": "openid-connect",
        "directAccessGrantsEnabled": true,
        "serviceAccountsEnabled": true,
        "authorizationServicesEnabled": false,
        "standardFlowEnabled": true,
        "implicitFlowEnabled": false,
        "bearerOnly": false
    }'
    
    keycloak_api POST "/$REALM_NAME/clients" "$CLIENT_DATA"
    
    # Get the newly created client UUID
    sleep 2
    CLIENTS=$(keycloak_api GET "/$REALM_NAME/clients")
    CLIENT_UUID=$(echo "$CLIENTS" | grep -o "\"id\":\"[^\"]*\",\"clientId\":\"$CLIENT_ID\"" | grep -o "\"id\":\"[^\"]*" | cut -d'"' -f4 | head -1)
    
    echo -e "${GREEN}✓ Client created successfully${NC}"
    echo -e "${BLUE}Generated Client Secret: $CLIENT_SECRET${NC}"
    echo -e "${YELLOW}⚠ NOTE: Please add this secret to your .env file manually${NC}"
    echo -e "${BLUE}KEYCLOAK_CLIENT_SECRET=$CLIENT_SECRET${NC}"
fi

# Create realm roles
echo -e "\n${YELLOW}Creating realm roles...${NC}"

ROLES=("admin" "user" "manager" "viewer")
ROLE_DESCRIPTIONS=(
    "Full system administrator access"
    "Standard user access"
    "Management and reporting access"
    "Read-only access"
)

for i in "${!ROLES[@]}"; do
    ROLE="${ROLES[$i]}"
    DESCRIPTION="${ROLE_DESCRIPTIONS[$i]}"
    
    # Check if role exists
    ROLE_CHECK=$(keycloak_api GET "/$REALM_NAME/roles/$ROLE" 2>/dev/null || echo "")
    
    if echo "$ROLE_CHECK" | grep -q "\"name\":\"$ROLE\""; then
        echo -e "${GREEN}✓ Role '$ROLE' already exists${NC}"
    else
        ROLE_DATA='{
            "name": "'$ROLE'",
            "description": "'$DESCRIPTION'",
            "composite": false,
            "clientRole": false
        }'
        
        keycloak_api POST "/$REALM_NAME/roles" "$ROLE_DATA"
        echo -e "${GREEN}✓ Created role: $ROLE${NC}"
    fi
done

# Create test users
echo -e "\n${YELLOW}Creating test users...${NC}"

# User 1: Admin User
create_user() {
    local username=$1
    local email=$2
    local firstname=$3
    local lastname=$4
    local password=$5
    shift 5
    local roles=("$@")
    
    # Check if user exists
    USERS=$(keycloak_api GET "/$REALM_NAME/users?username=$username")
    USER_ID=$(echo "$USERS" | grep -o "\"id\":\"[^\"]*" | cut -d'"' -f4 | head -1)
    
    if [ -n "$USER_ID" ]; then
        echo -e "${GREEN}✓ User '$username' already exists${NC}"
    else
        USER_DATA='{
            "username": "'$username'",
            "email": "'$email'",
            "firstName": "'$firstname'",
            "lastName": "'$lastname'",
            "enabled": true,
            "emailVerified": true,
            "credentials": [{
                "type": "password",
                "value": "'$password'",
                "temporary": false
            }]
        }'
        
        keycloak_api POST "/$REALM_NAME/users" "$USER_DATA"
        
        # Get the newly created user ID
        sleep 1
        USERS=$(keycloak_api GET "/$REALM_NAME/users?username=$username")
        USER_ID=$(echo "$USERS" | grep -o "\"id\":\"[^\"]*" | cut -d'"' -f4 | head -1)
        
        echo -e "${GREEN}✓ Created user: $username${NC}"
    fi
    
    # Assign roles to user
    for role in "${roles[@]}"; do
        # Get role ID
        ROLE_DATA=$(keycloak_api GET "/$REALM_NAME/roles/$role")
        ROLE_ID=$(echo "$ROLE_DATA" | grep -o "\"id\":\"[^\"]*" | cut -d'"' -f4 | head -1)
        ROLE_NAME=$(echo "$ROLE_DATA" | grep -o "\"name\":\"[^\"]*" | cut -d'"' -f4 | head -1)
        
        if [ -n "$ROLE_ID" ]; then
            ROLE_MAPPING='[{
                "id": "'$ROLE_ID'",
                "name": "'$ROLE_NAME'"
            }]'
            
            keycloak_api POST "/$REALM_NAME/users/$USER_ID/role-mappings/realm" "$ROLE_MAPPING" > /dev/null 2>&1
            echo -e "  ${BLUE}→ Assigned role: $role${NC}"
        fi
    done
}

# Create users with roles
create_user "admin" "admin@example.com" "Admin" "User" "Admin123!" "admin" "user"
create_user "manager" "manager@example.com" "Manager" "User" "Manager123!" "manager" "user"
create_user "john" "john@example.com" "John" "Doe" "User123!" "user"
create_user "testuser" "testuser@example.com" "Test" "User" "password123" "user"

# Create service account user (for machine-to-machine communication)
echo -e "\n${YELLOW}Creating service account user...${NC}"
create_user "service-account" "service@example.com" "Service" "Account" "Service123!" "admin"

echo -e "\n${BLUE}========================================${NC}"
echo -e "${GREEN}  Keycloak Initialization Complete!${NC}"
echo -e "${BLUE}========================================${NC}"
echo ""
echo -e "${YELLOW}Summary:${NC}"
echo "  Realm: $REALM_NAME"
echo "  Client ID: $CLIENT_ID"
echo "  Client Secret: $CLIENT_SECRET"
echo ""
echo -e "${YELLOW}Test Users Created:${NC}"
echo "  1. admin / Admin123! (roles: admin, user)"
echo "  2. manager / Manager123! (roles: manager, user)"
echo "  3. john / User123! (role: user)"
echo "  4. testuser / password123 (role: user)"
echo "  5. service-account / Service123! (role: admin)"
echo ""
echo -e "${YELLOW}Next Steps:${NC}"
echo -e "  ${YELLOW}1. Add the client secret above to your .env file if not already done${NC}"
echo "  2. Restart your Go application: docker-compose restart go-app"
echo "  3. Test authentication: ./scripts/test-auth.sh"
echo ""
echo -e "${GREEN}Your Keycloak is now fully configured and ready to use!${NC}"
echo ""