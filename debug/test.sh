#!/usr/bin/env bash
set -euo pipefail

# Colors
RED="\033[0;31m"
GREEN="\033[0;32m"
CYAN="\033[0;36m"
NC="\033[0m"

echo -e "${CYAN}🔍 X API Quota Test (with optional X_USER_ID)${NC}"
echo "=============================================="
echo ""

# Load .env
if [[ -f ".env" ]]; then
    echo -e "${GREEN}✓ Loading .env variables...${NC}"
    export $(grep -v '^#' .env | xargs -I{} sh -c 'echo {}' | sed 's/[[:space:]]*=[[:space:]]*/=/')
else
    echo -e "${RED}❌ No .env file found. Exiting.${NC}"
    exit 1
fi

# Validate required variables
if [[ -z "${X_API_BEARER_TOKEN:-}" ]]; then
    echo -e "${RED}❌ X_API_BEARER_TOKEN not set.${NC}"
    exit 1
fi

if [[ -z "${X_USERNAME:-}" && -z "${X_USER_ID:-}" ]]; then
    echo -e "${RED}❌ Either X_USERNAME or X_USER_ID must be set.${NC}"
    exit 1
fi

# Use X_USER_ID if set, otherwise fetch it via username
if [[ -n "${X_USER_ID:-}" ]]; then
    echo -e "${GREEN}✓ Using X_USER_ID from .env: $X_USER_ID${NC}"
else
    echo -e "${CYAN}Fetching user ID for @$X_USERNAME...${NC}"
    RESPONSE=$(curl -s -w "\nHTTP_CODE:%{http_code}" \
        -H "Authorization: Bearer ${X_API_BEARER_TOKEN}" \
        "https://api.twitter.com/2/users/by/username/${X_USERNAME}")

    HTTP_CODE=$(echo "$RESPONSE" | grep "HTTP_CODE:" | cut -d: -f2)
    BODY=$(echo "$RESPONSE" | grep -v "HTTP_CODE:")

    if [[ "$HTTP_CODE" != "200" ]]; then
        echo -e "${RED}❌ Failed to fetch user ID (HTTP $HTTP_CODE)${NC}"
        echo "$BODY"
        exit 1
    fi

    X_USER_ID=$(echo "$BODY" | jq -r '.data.id')
    echo -e "${GREEN}✓ User ID fetched: $X_USER_ID${NC}"
fi

# --- Step 2: Fetch last tweets (ID only) ---
echo -e "${CYAN}Fetching latest tweets for user ID $X_USER_ID...${NC}"

TWEETS_RESPONSE=$(curl -s -w "\nHTTP_CODE:%{http_code}" \
    -H "Authorization: Bearer ${X_API_BEARER_TOKEN}" \
    "https://api.twitter.com/2/users/${X_USER_ID}/tweets?max_results=5&tweet.fields=id,created_at,text")

HTTP_CODE=$(echo "$TWEETS_RESPONSE" | grep "HTTP_CODE:" | cut -d: -f2)
BODY=$(echo "$TWEETS_RESPONSE" | grep -v "HTTP_CODE:")

if [[ "$HTTP_CODE" == "200" ]]; then
    echo -e "${GREEN}✓ Success! Latest tweets:${NC}"
    echo "$BODY" | jq .
else
    echo -e "${RED}❌ Failed to fetch tweets (HTTP $HTTP_CODE)${NC}"
    echo "$BODY" | jq .
fi
