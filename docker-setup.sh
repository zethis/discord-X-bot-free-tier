#!/bin/bash

# Docker Setup Script for X Discord Bot
# This script helps you set up and run the bot in Docker

set -e

echo "🐳 X Discord Bot - Docker Setup"
echo "=================================="
echo ""

# Check if Docker is installed
if ! command -v docker &> /dev/null; then
    echo "❌ Docker is not installed!"
    echo "Please install Docker from: https://docs.docker.com/get-docker/"
    exit 1
fi

# Check if Docker Compose is installed
if ! command -v docker compose &> /dev/null && ! command -v docker-compose &> /dev/null; then
    echo "❌ Docker Compose is not installed!"
    echo "Please install Docker Compose from: https://docs.docker.com/compose/install/"
    exit 1
fi

echo "✓ Docker is installed"
echo "✓ Docker Compose is installed"
echo ""

# Check if .env exists
if [ ! -f .env ]; then
    echo "⚠️  No .env file found!"
    echo ""
    echo "Creating .env from .env.example..."
    cp .env.example .env
    echo "✓ .env file created"
    echo ""
    echo "📝 Please edit .env and add your credentials:"
    echo "   - X_API_BEARER_TOKEN"
    echo "   - DISCORD_WEBHOOK_URL"
    echo "   - DISCORD_MONITORING_WEBHOOK_URL (optional)"
    echo "   - X_USER_ID"
    echo "   - X_USERNAME"
    echo ""
    read -p "Press Enter when you've configured .env..."
fi

# Validate .env
echo "🔍 Validating .env configuration..."

source .env

if [ -z "$X_API_BEARER_TOKEN" ] || [ "$X_API_BEARER_TOKEN" = "your_x_api_bearer_token_here" ]; then
    echo "❌ X_API_KEY is not configured in .env"
    exit 1
fi

if [ -z "$DISCORD_WEBHOOK_URL" ] || [ "$DISCORD_WEBHOOK_URL" = "https://discord.com/api/webhooks/your_webhook_id/your_webhook_token" ]; then
    echo "❌ DISCORD_WEBHOOK_URL is not configured in .env"
    exit 1
fi

if [ -z "$X_USER_ID" ] || [ "$X_USER_ID" = "1234567890123456789" ]; then
    echo "❌ X_USER_ID is not configured in .env"
    echo ""
    echo "💡 TIP: Get your User ID by running:"
    echo "   ./debug.sh YOUR_TWITTER_USERNAME"
    exit 1
fi

if [ -z "$X_USERNAME" ] || [ "$X_USERNAME" = "twitter_username_without_at_symbol" ]; then
    echo "❌ X_USERNAME is not configured in .env"
    exit 1
fi

echo "✓ Configuration validated"
echo ""

# Create directories
echo "📁 Creating directories..."
mkdir -p data logs
echo "✓ Directories created"
echo ""

# Build the Docker image
echo "🔨 Building Docker image..."
docker compose build
echo "✓ Docker image built"
echo ""

# Show configuration summary
echo "📋 Configuration Summary"
echo "========================"
echo "Bot monitoring: @$X_USERNAME (ID: $X_USER_ID)"
if [ -n "$DISCORD_MONITORING_WEBHOOK_URL" ] && [ "$DISCORD_MONITORING_WEBHOOK_URL" != "https://discord.com/api/webhooks/your_monitoring_webhook_id/your_monitoring_webhook_token" ]; then
    echo "Monitoring: ✓ Enabled"
else
    echo "Monitoring: ⚠️  Not configured (optional)"
fi
echo ""

# Ask to start
echo "🚀 Ready to start!"
echo ""
echo "Available commands:"
echo "  docker compose up -d           Start bot in background"
echo "  docker compose logs -f         View live logs"
echo "  docker compose down            Stop bot"
echo "  docker compose restart         Restart bot"
echo ""
read -p "Start the bot now? (y/n) " -n 1 -r
echo ""

if [[ $REPLY =~ ^[Yy]$ ]]; then
    echo "Starting bot..."
    docker compose up -d
    echo ""
    echo "✅ Bot is running!"
    echo ""
    echo "📊 View logs with: docker compose logs -f"
    echo "🛑 Stop with: docker compose down"
    echo ""
    echo "The bot will check for new tweets every hour."
    echo "Check your Discord monitoring channel for status updates!"
else
    echo ""
    echo "Setup complete! Start the bot when ready with:"
    echo "  docker compose up -d"
fi
