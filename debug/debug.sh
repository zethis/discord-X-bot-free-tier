#!/bin/bash

# Debug script to test X API credentials
# This script helps you verify your X API setup before running the bot

set -e

echo "🔍 X API Debug Script"
echo "===================="
echo ""

# Load .env file if it exists
if [ -f .env ]; then
    echo "✓ Found .env file, loading variables..."
    export $(cat .env | grep -v '^#' | grep -v '^$' | xargs)
else
    echo "⚠ No .env file found. Make sure to set environment variables or use command-line args."
fi

echo ""
echo "Configuration:"
echo "-------------"
echo "X_API_BEARER_TOKEN: ${X_API_BEARER_TOKEN:0:20}... (${#X_API_BEARER_TOKEN} characters)"
echo "X_USER_ID: ${X_USER_ID}"
echo "X_USERNAME: @${X_USERNAME}"
echo "DISCORD_WEBHOOK_URL: ${DISCORD_WEBHOOK_URL:0:50}..."
echo ""

if [ -z "$X_API_BEARER_TOKEN" ]; then
    echo "❌ X_API_BEARER_TOKEN is not set!"
    exit 1
fi

# Support both modes: lookup by username OR use existing user ID
if [ -z "$X_USER_ID" ] && [ -z "$X_USERNAME" ]; then
    echo "❌ Either X_USER_ID or X_USERNAME must be set!"
    echo ""
    echo "Usage:"
    echo "  1. Set X_USER_ID in .env (recommended - saves API calls)"
    echo "  2. Or pass username as argument: ./debug.sh USERNAME"
    echo "  3. Or set X_USERNAME in .env for lookup"
    exit 1
fi

# Allow username as command-line argument
if [ -n "$1" ]; then
    X_USERNAME="$1"
fi

echo "Testing X API Connection..."
echo "============================"
echo ""

# If we have USER_ID, skip lookup
if [ -n "$X_USER_ID" ]; then
    echo "Using provided X_USER_ID: $X_USER_ID"
    USER_ID="$X_USER_ID"
    echo "✓ Skipping user lookup (saves 1 API call!)"
    echo ""
elif [ -n "$X_USERNAME" ]; then
    # Test 1: Get User ID (only if needed)
    echo "Test 1: Fetching user ID for @${X_USERNAME}..."
    echo "⚠️  Note: This uses 1 of your 1 daily user lookups!"
    USER_RESPONSE=$(curl -s -w "\nHTTP_CODE:%{http_code}" \
        -H "Authorization: Bearer ${X_API_BEARER_TOKEN}" \
        "https://api.twitter.com/2/users/by/username/${X_USERNAME}")

    HTTP_CODE=$(echo "$USER_RESPONSE" | grep "HTTP_CODE:" | cut -d: -f2)
    BODY=$(echo "$USER_RESPONSE" | grep -v "HTTP_CODE:")

    echo "Response Code: $HTTP_CODE"
    echo "Response Body:"
    echo "$BODY" | jq '.' 2>/dev/null || echo "$BODY"
    echo ""

    if [ "$HTTP_CODE" = "200" ]; then
        echo "✓ User lookup successful!"
        USER_ID=$(echo "$BODY" | jq -r '.data.id' 2>/dev/null)
        echo "  User ID: $USER_ID"
        echo ""
        echo "💡 TIP: Add this to your .env file to avoid future lookups:"
        echo "    X_USER_ID=$USER_ID"
        echo ""
    elif [ "$HTTP_CODE" = "429" ]; then
        echo "❌ Rate limit exceeded (429)!"
        echo ""
        echo "You've hit the rate limit. Free tier limits:"
        echo "  - 1 user lookup per 24 hours"
        echo ""
        echo "If you already know your user ID, add it to .env:"
        echo "  X_USER_ID=your_user_id_here"
        echo ""
        echo "Or find it at: https://tweeterid.com/"
        exit 1
    elif [ "$HTTP_CODE" = "404" ]; then
        echo "❌ User not found (404)!"
        echo ""
        echo "The username '@${X_USERNAME}' doesn't exist or is suspended."
        echo "Please check the username (without @ symbol)."
        exit 1
    else
        echo "❌ Failed to get user ID"
        exit 1
    fi
else
    echo "❌ No user ID or username available"
    exit 1
fi

if [ -n "$USER_ID" ]; then

    # Test 2: Get Tweets
    echo "Test 2: Fetching tweets for user ID ${USER_ID}..."
    TWEETS_RESPONSE=$(curl -s -w "\nHTTP_CODE:%{http_code}" \
        -H "Authorization: Bearer ${X_API_BEARER_TOKEN}" \
        "https://api.twitter.com/2/users/${USER_ID}/tweets?max_results=5&tweet.fields=created_at")

    TWEETS_HTTP_CODE=$(echo "$TWEETS_RESPONSE" | grep "HTTP_CODE:" | cut -d: -f2)
    TWEETS_BODY=$(echo "$TWEETS_RESPONSE" | grep -v "HTTP_CODE:")

    echo "Response Code: $TWEETS_HTTP_CODE"
    echo "Response Body:"
    echo "$TWEETS_BODY" | jq '.' 2>/dev/null || echo "$TWEETS_BODY"
    echo ""

    if [ "$TWEETS_HTTP_CODE" = "200" ]; then
        TWEET_COUNT=$(echo "$TWEETS_BODY" | jq '.meta.result_count' 2>/dev/null)
        echo "✓ Tweet fetch successful!"
        echo "  Found $TWEET_COUNT tweet(s)"
        echo ""
        echo "✅ All tests passed! Your X API credentials are working correctly."
        echo ""
        echo "📋 Summary:"
        echo "  User ID: $USER_ID"
        if [ -n "$X_USERNAME" ]; then
            echo "  Username: @$X_USERNAME"
        fi
        echo "  Tweets found: $TWEET_COUNT"
        echo ""
        echo "🎯 API Usage for this run:"
        if [ -n "$X_USER_ID" ]; then
            echo "  ✓ User lookup: 0 calls (used X_USER_ID)"
        else
            echo "  ⚠️  User lookup: 1 call (1/1 daily limit used)"
        fi
        echo "  ⚠️  Tweet fetch: 1 call (wait 15 mins before next call)"
    elif [ "$TWEETS_HTTP_CODE" = "429" ]; then
        echo "❌ Rate limit exceeded (429)!"
        echo ""
        echo "You've hit the rate limit. Free tier limits:"
        echo "  - 1 request per 15 minutes for tweets endpoint"
        echo "  - 100 tweet reads per month"
        echo ""
        echo "Wait 15 minutes and try again."
        echo "Check your usage at: https://developer.twitter.com/en/portal/dashboard"
    else
        echo "❌ Failed to fetch tweets"
        echo ""
        echo "Possible reasons:"
        echo "  - User ID ${USER_ID} has no tweets"
        echo "  - API permissions issue"
        echo "  - Rate limit exceeded"
    fi

fi

echo ""
echo "Debug complete."
