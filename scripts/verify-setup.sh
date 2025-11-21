#!/bin/bash

# Setup Verification Script
# Verifies that all services are running and properly configured

set -e

# Colors
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
NC='\033[0m'

echo -e "${BLUE}========================================${NC}"
echo -e "${BLUE}  System Setup Verification${NC}"
echo -e "${BLUE}========================================${NC}"
echo ""

# Function to check service
check_service() {
    local service_name=$1
    local check_command=$2
    
    echo -n "Checking $service_name... "
    if eval $check_command > /dev/null 2>&1; then
        echo -e "${GREEN}✓ OK${NC}"
        return 0
    else
        echo -e "${RED}✗ FAILED${NC}"
        return 1
    fi
}

# Function to check URL
check_url() {
    local name=$1
    local url=$2
    local expected_status=$3
    
    echo -n "Checking $name ($url)... "
    status=$(curl -s -o /dev/null -w "%{http_code}" "$url" 2>/dev/null || echo "000")
    
    if [ "$status" = "$expected_status" ]; then
        echo -e "${GREEN}✓ OK (HTTP $status)${NC}"
        return 0
    else
        echo -e "${RED}✗ FAILED (HTTP $status, expected $expected_status)${NC}"
        return 1
    fi
}

all_passed=true

# Check Docker Containers
echo -e "\n${YELLOW}=== Docker Containers ===${NC}"
check_service "Traefik" "docker ps | grep -q traefik" || all_passed=false
check_service "Keycloak" "docker ps | grep -q keycloak" || all_passed=false
check_service "PostgreSQL (App)" "docker ps | grep -q postgres" || all_passed=false
check_service "PostgreSQL (Keycloak)" "docker ps | grep -q keycloak-db" || all_passed=false
check_service "Redis" "docker ps | grep -q redis" || all_passed=false
check_service "SeaweedFS Master" "docker ps | grep -q seaweedfs-master" || all_passed=false
check_service "SeaweedFS Volume" "docker ps | grep -q seaweedfs-volume" || all_passed=false
check_service "Go Application" "docker ps | grep -q go-app" || all_passed=false

# Check Keycloak Init
echo -n "Checking Keycloak Init... "
if docker ps -a --filter "name=keycloak-init" --format "{{.Names}}" | grep -q "keycloak-init"; then
    # Check if the success message is in the logs
    if docker logs keycloak-init 2>&1 | grep -q "Your Keycloak is now fully configured and ready to use!"; then
        echo -e "${GREEN}✓ Completed Successfully${NC}"
    else
        # Check if still running
        if docker ps --filter "name=keycloak-init" --format "{{.Names}}" | grep -q "keycloak-init"; then
            echo -e "${YELLOW}⚠ Still Running${NC}"
        else
            echo -e "${RED}✗ Failed (check logs: docker logs keycloak-init)${NC}"
            all_passed=false
        fi
    fi
else
    echo -e "${BLUE}ℹ Not Found (run: docker-compose up -d keycloak-init)${NC}"
fi

# Check HTTP Endpoints
echo -e "\n${YELLOW}=== HTTP Endpoints ===${NC}"

check_url "Traefik Dashboard" "http://localhost:8080/api/rawdata" "200" || all_passed=false

# Keycloak - Check health endpoint instead of root
check_url "Keycloak Health" "http://auth.localhost/health/ready" "200" || all_passed=false
check_url "Keycloak Realm" "http://auth.localhost/realms/myrealm" "200" || all_passed=false

check_url "API Health Check" "http://api.localhost/health" "200" || all_passed=false

# PgAdmin - Accept 302 redirect to login as valid
echo -n "Checking PgAdmin (http://localhost:5050)... "
status=$(curl -s -o /dev/null -w "%{http_code}" "http://localhost:5050" 2>/dev/null || echo "000")
if [[ "$status" == "200" || "$status" == "302" ]]; then
    echo -e "${GREEN}✓ OK (HTTP $status)${NC}"
else
    echo -e "${RED}✗ FAILED (HTTP $status)${NC}"
    all_passed=false
fi

check_url "Redis Commander" "http://localhost:8081" "200" || all_passed=false


# Check Environment Configuration
echo -e "\n${YELLOW}=== Environment Configuration ===${NC}"

if [ -f ".env" ]; then
    echo -e "${GREEN}✓ .env file exists${NC}"
    
    # Check required variables
    required_vars=("DB_HOST" "KEYCLOAK_URL" "KEYCLOAK_REALM" "KEYCLOAK_CLIENT_ID" "KEYCLOAK_CLIENT_SECRET")
    
    for var in "${required_vars[@]}"; do
        echo -n "  Checking $var... "
        if grep -q "^${var}=..*$" .env; then
            value=$(grep "^${var}=" .env | cut -d'=' -f2)
            if [ -n "$value" ]; then
                echo -e "${GREEN}✓ Set${NC}"
            else
                echo -e "${RED}✗ Empty${NC}"
                all_passed=false
            fi
        else
            echo -e "${RED}✗ Missing${NC}"
            all_passed=false
        fi
    done
else
    echo -e "${RED}✗ .env file not found${NC}"
    all_passed=false
fi

# Check Keycloak Configuration
echo -e "\n${YELLOW}=== Keycloak Configuration ===${NC}"

# Load client secret from .env
if [ -f ".env" ]; then
    export $(grep KEYCLOAK_CLIENT_SECRET .env | xargs)
fi

if [ -n "$KEYCLOAK_CLIENT_SECRET" ]; then
    echo -e "${GREEN}✓ Client secret is configured${NC}"
    
    # Try to get a token
    echo -n "  Testing token acquisition... "
    token_response=$(curl -s -X POST "http://auth.localhost/realms/myrealm/protocol/openid-connect/token" \
        -H "Content-Type: application/x-www-form-urlencoded" \
        -d "grant_type=password" \
        -d "client_id=my-go-app" \
        -d "client_secret=$KEYCLOAK_CLIENT_SECRET" \
        -d "username=admin" \
        -d "password=Admin123!" 2>/dev/null || echo "{}")
    
    if echo "$token_response" | grep -q "access_token"; then
        echo -e "${GREEN}✓ Success${NC}"
        
        # Extract and test token
        access_token=$(echo "$token_response" | grep -o '"access_token":"[^"]*' | cut -d'"' -f4)
        
        # Test authenticated API call
        echo -n "  Testing authenticated API call... "
        api_response=$(curl -s -o /dev/null -w "%{http_code}" \
            -H "Authorization: Bearer $access_token" \
            "http://api.localhost/api/v1/users/me" 2>/dev/null || echo "000")
        
        if [ "$api_response" = "200" ]; then
            echo -e "${GREEN}✓ Success (HTTP $api_response)${NC}"
        else
            echo -e "${YELLOW}⚠ API returned HTTP $api_response${NC}"
            echo -e "    ${YELLOW}(This is normal if endpoints aren't implemented yet)${NC}"
        fi
    else
        echo -e "${RED}✗ Failed${NC}"
        echo "    Response: ${token_response:0:100}..."
        all_passed=false
    fi
else
    echo -e "${RED}✗ Client secret not set${NC}"
    echo "    Run: docker-compose run --rm keycloak-init"
    all_passed=false
fi

# Check Database
echo -e "\n${YELLOW}=== Database ===${NC}"
echo -n "Testing PostgreSQL connection... "
if docker exec postgres psql -U myuser -d mydb -c "SELECT 1" > /dev/null 2>&1; then
    echo -e "${GREEN}✓ OK${NC}"
    
    # Check if tables exist
    echo -n "  Checking migrations... "
    tables=$(docker exec postgres psql -U myuser -d mydb -t -c "SELECT COUNT(*) FROM information_schema.tables WHERE table_schema='public'" 2>/dev/null | tr -d ' ')
    
    if [ "$tables" -gt 0 ]; then
        echo -e "${GREEN}✓ Tables exist ($tables tables)${NC}"
    else
        echo -e "${YELLOW}⚠ No tables found (migrations may not have run)${NC}"
    fi
else
    echo -e "${RED}✗ Connection failed${NC}"
    all_passed=false
fi

# Check Logs for Errors
echo -e "\n${YELLOW}=== Recent Errors in Logs ===${NC}"
echo -n "Checking go-app logs... "
error_count=$(docker logs go-app 2>&1 | grep -i "error\|failed\|fatal" | wc -l)
if [ "$error_count" -eq 0 ]; then
    echo -e "${GREEN}✓ No errors${NC}"
else
    echo -e "${YELLOW}⚠ Found $error_count error messages${NC}"
    echo "  Last 3 errors:"
    docker logs go-app 2>&1 | grep -i "error\|failed\|fatal" | tail -3 | sed 's/^/    /'
fi

# Summary
echo -e "\n${BLUE}========================================${NC}"
if [ "$all_passed" = true ]; then
    echo -e "${GREEN}  ✓ All Checks Passed!${NC}"
    echo -e "${BLUE}========================================${NC}"
    echo ""
    echo -e "${GREEN}Your system is fully operational!${NC}"
    echo ""
    echo "Next steps:"
    echo "  1. Test authentication: ./scripts/test-auth.sh"
    echo "  2. Access Keycloak admin: http://auth.localhost"
    echo "  3. Access API: http://api.localhost"
    echo "  4. View Traefik dashboard: http://localhost:8080"
    echo ""
else
    echo -e "${RED}  ✗ Some Checks Failed${NC}"
    echo -e "${BLUE}========================================${NC}"
    echo ""
    echo -e "${YELLOW}Please review the failures above.${NC}"
    echo ""
    echo "Common solutions:"
    echo "  1. Wait a bit longer (services may still be starting)"
    echo "  2. Check logs: docker-compose logs -f"
    echo "  3. Restart services: docker-compose restart"
    echo "  4. Re-run init: docker-compose run --rm keycloak-init"
    echo "  5. Full reset: docker-compose down -v && docker-compose up --build"
    echo ""
fi

# Useful Commands
echo -e "${YELLOW}Useful Commands:${NC}"
echo "  View all logs:       docker-compose logs -f"
echo "  View specific logs:  docker logs -f <container-name>"
echo "  Restart service:     docker-compose restart <service-name>"
echo "  Stop all:            docker-compose down"
echo "  Full reset:          docker-compose down -v"
echo ""