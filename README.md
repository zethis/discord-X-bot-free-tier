# X Discord Bot

A simple Go application that retrieves posts from an X (Twitter) account and forwards them to Discord using webhooks.

## Features

- Fetch the latest post from any public X (Twitter) account
- Display full tweet content with engagement metrics for users without X accounts
- Send posts to Discord as rich formatted embeds
- State tracking to avoid duplicate posts
- Simple command-line interface
- No database required
- Optimized for X API free tier (fetches 5 tweets, only posts new ones)
- Mock mode for development when rate limited
- Smart rate limit handling with helpful error messages

## Project Structure

```
x-discord-bot/
├── cmd/
│   └── bot/
│       └── main.go           # Application entry point
├── internal/
│   ├── client/
│   │   ├── x.go             # X (Twitter) API client
│   │   ├── discord.go       # Discord webhook client
│   │   └── mock.go          # Mock client for testing
│   └── state/
│       └── state.go         # State management
├── go.mod                    # Go module definition
├── .env.example             # Environment variables template
├── .gitignore              # Git ignore rules
├── Makefile                # Build automation
├── debug.sh                # Debug/setup script
└── README.md               # Documentation
```

## Prerequisites

- Go 1.21 or higher
- X (Twitter) API Bearer Token (v2 API access - Free tier supported)
- X User ID (not the username - we'll show you how to get it)
- Discord Webhook URL

## Getting X API Credentials

1. Go to [Twitter Developer Portal](https://developer.twitter.com/en/portal/dashboard)
2. Create a new project and app (or use an existing one)
3. Navigate to your app's "Keys and Tokens" section
4. Generate a Bearer Token
5. Copy the Bearer Token for use with this application

## Getting Your X User ID

The bot requires your X User ID (not username) to minimize API calls. Here are three ways to get it:

**Option 1: Use the debug script (recommended)**
```bash
./debug.sh YOUR_USERNAME
```
This will show your User ID and save it for your .env file.

**Option 2: Use an online tool**
Visit [TweeterId.com](https://tweeterid.com/) and enter your username.

**Option 3: Manual API call**
```bash
curl -H "Authorization: Bearer YOUR_API_KEY" \
  "https://api.twitter.com/2/users/by/username/YOUR_USERNAME"
```

⚠️ **Note:** User lookup uses 1 of your 1 daily lookup calls, so save the User ID once you have it!

## Getting Discord Webhook URL

1. Open Discord and go to the channel where you want to post tweets
2. Click the gear icon next to the channel name (Edit Channel)
3. Go to "Integrations" → "Webhooks"
4. Click "New Webhook" or use an existing one
5. Copy the Webhook URL

## Installation

### Option 1: Docker (Recommended for Production)

```bash
git clone <repository-url>
cd x-discord-bot
./docker-setup.sh
```

See [DOCKER.md](DOCKER.md) for complete Docker deployment guide.

### Option 2: Local Installation

```bash
git clone <repository-url>
cd x-discord-bot
go mod download
```

### Development Setup

For development, you can use a `.env` file to store your credentials:

1. Copy the example environment file:
```bash
cp .env.example .env
```

2. Get your X User ID using the debug script:
```bash
./debug.sh YOUR_USERNAME
```

3. Edit `.env` and add your credentials:
```bash
X_API_BEARER_TOKEN=your_x_api_bearer_token_here
DISCORD_WEBHOOK_URL=https://discord.com/api/webhooks/your_webhook_id/your_webhook_token
X_USER_ID=1234567890123456789  # From debug script or tweeterid.com
X_USERNAME=twitter_username_without_at_symbol  # For display only
```

4. Build and run the application (it will automatically load from `.env`):
```bash
make build
./x-discord-bot
```

Or run directly:
```bash
go run cmd/bot/main.go
```

**Note:** The `.env` file is gitignored by default to protect your credentials.

## Deployment

### Docker Daemon (Recommended)

Run the bot as a daemon in Docker with automatic scheduling:

```bash
# Quick setup
./docker-setup.sh

# Or manually
docker compose up -d
```

Features:
- 🐳 Runs as Docker container
- ⏰ Automatic hourly execution via cron
- 🔔 Error notifications to Discord monitoring channel
- 📊 Persistent logging
- 🔄 Auto-restart on failure

See [DOCKER.md](DOCKER.md) for complete documentation.

### Manual Cron (Alternative)

For local deployment without Docker, use cron:

```bash
# Edit crontab
crontab -e

# Add this line (runs every hour)
0 * * * * cd /path/to/x-discord-bot && ./x-discord-bot >> logs/bot.log 2>&1
```

## Usage

### Using Command-Line Arguments

First, build the application:
```bash
make build
```

Then run with command-line arguments:
```bash
./x-discord-bot \
  -x-api-key "YOUR_X_API_BEARER_TOKEN" \
  -webhook-url "YOUR_DISCORD_WEBHOOK_URL" \
  -user-id "1234567890123456789" \
  -username "twitter_username"
```

Or run directly without building:
```bash
go run cmd/bot/main.go \
  -x-api-key "YOUR_X_API_BEARER_TOKEN" \
  -webhook-url "YOUR_DISCORD_WEBHOOK_URL" \
  -user-id "1234567890123456789" \
  -username "twitter_username"
```

### Using .env File (Development)

For development, create a `.env` file (see [Development Setup](#development-setup)) and simply run:

```bash
./x-discord-bot
```

Or without building:

```bash
go run cmd/bot/main.go
```

The application will automatically load credentials from the `.env` file.

### Hybrid Approach

You can also combine both methods. Environment variables from `.env` are used as defaults, but command-line arguments will override them:

```bash
# Use .env for API key and webhook, but override user
./x-discord-bot -user-id "9876543210" -username "different_user"

# Or with go run
go run cmd/bot/main.go -user-id "9876543210" -username "different_user"
```

### Command-Line Arguments Reference

- `-x-api-key`: Your X (Twitter) API Bearer Token (or set `X_API_BEARER_TOKEN` in .env)
- `-webhook-url`: Your Discord Webhook URL (or set `DISCORD_WEBHOOK_URL` in .env)
- `-user-id`: The X user ID to monitor (or set `X_USER_ID` in .env) - **Required**
- `-username`: The X username for display purposes (or set `X_USERNAME` in .env) - **Required**
- `-max-results`: Maximum number of recent posts to retrieve (default: 5, API minimum is 5)
- `-mock`: Enable mock mode with fake data (useful when rate limited for testing)
- `-force`: Force post the latest tweet even if already posted (ignores state file)
- `-monitoring-url`: Discord webhook URL for error monitoring (or set `DISCORD_MONITORING_WEBHOOK_URL` in .env) - **Optional**

**Note:** All arguments are required either via command-line or environment variables (.env file).

### Examples

**Using environment variables (.env file):**
```bash
make build
./x-discord-bot
```

**Using command-line arguments:**
```bash
go run cmd/bot/main.go \
  -x-api-key "YOUR_API_KEY" \
  -webhook-url "https://discord.com/api/webhooks/123456789/abcdefgh" \
  -user-id "44196397" \
  -username "elonmusk"
```

**Using mock mode (when rate limited):**
```bash
go run cmd/bot/main.go -mock
```

**Force post latest tweet (recovery/testing):**
```bash
go run cmd/bot/main.go -force
```

## How It Works

1. The bot loads configuration from `.env` file or command-line arguments
2. It loads the state file (`.bot_state.json`) to check what was last posted
3. It retrieves the most recent 5 tweets using the provided user ID (API minimum)
   - **No user lookup needed** - saves API calls!
   - Only posts tweets that are **new** (not in state)
4. It validates that the latest tweet from X matches the state
5. It filters out already posted tweets (unless `-force` flag is used)
6. Each new post is formatted as a rich Discord embed with:
   - Post title with username
   - Full tweet text content (multiple lines preserved, cleaned of t.co media URLs)
   - Engagement metrics (replies, retweets, likes, impressions)
   - Hashtags formatted nicely
   - Embedded media images (photos shown directly in Discord)
   - Link to the original post
   - Timestamp
   - Twitter branding
7. Posts are sent to Discord in chronological order (oldest first)
8. State is saved after successful posting to prevent duplicate posts on next run

This means if you run the bot multiple times, it will only post **new** tweets to Discord!

### Monitoring

The bot can send notifications to a dedicated Discord monitoring channel:

- **🚀 Startup notifications** - Bot started
- **✅ Success notifications** - Posts sent successfully with count
- **⚠️ Warning notifications** - Rate limits or non-critical issues
- **🚨 Error notifications** - Critical errors with details

Configure monitoring by setting `DISCORD_MONITORING_WEBHOOK_URL` in `.env`.

### State Management

The bot uses `.bot_state.json` to track the last posted tweet:
- **Normal mode**: Only posts new tweets that aren't in state
- **Force mode** (`-force`): Posts the latest tweet regardless of state
- **Recovery**: If state file is lost, use `-force` to post the current latest tweet

```bash
# Normal run - only new tweets
./x-discord-bot

# Force post latest tweet (useful for recovery or testing)
./x-discord-bot -force

# Reset state and start fresh
rm .bot_state.json
./x-discord-bot -force
```

## X API Free Tier Considerations

The free tier of X API v2 has the following limits:
- **1 request per 15 minutes** for tweet fetching (most restrictive!)
- **100 tweet reads per month**
- 1,500 tweets posted per month

### How This Bot Optimizes for Free Tier

✅ **Fetches 5 tweets per run** (API minimum requirement)
✅ **Only 1 API call per run** (no user lookup needed - uses User ID directly)
✅ **Only posts NEW tweets** (state tracking prevents duplicates)
✅ **Re-reading same tweets doesn't count** toward 100/month limit

**Example Usage:**
- Run every hour = 24 calls/day = ~730 calls/month
- Fetches 5 tweets each time = 3,650 tweet reads/month
- But only NEW tweets count toward the 100 limit!
- If you post 1 new tweet per day = 30 tweets/month (well within 100 limit)

### Rate Limit Handling

If you hit the rate limit (429 error), the bot will:
- Display a helpful error message explaining the limits
- Tell you to wait 15 minutes before trying again
- Suggest using `-mock` flag for testing
- Provide a link to check your usage

## Debugging and Setup

### Get Your User ID

If you don't have your User ID yet, use the debug script:

```bash
./debug.sh YOUR_USERNAME
```

This will:
- Fetch your User ID (uses 1 of your 1 daily lookups)
- Test your API credentials
- Show you what to add to your `.env` file
- Verify tweet fetching works

### Test Your Configuration

Once your `.env` is set up with `X_USER_ID`, run the debug script without arguments:

```bash
./debug.sh
```

This will:
- Load your `.env` file
- Skip user lookup (saves API calls!)
- Test tweet fetching
- Show detailed error messages with solutions

## Mock Mode (Development)

When you hit the rate limit during development, use mock mode to test with fake data:

```bash
go run cmd/bot/main.go -mock
```

This allows you to:
- Test Discord webhook integration
- Verify message formatting
- Test state tracking
- Continue development without using API quota

### Scheduling Example (Cron)

**Docker (Recommended):**
```bash
# Built-in scheduling - see DOCKER.md
docker compose up -d
```

**Manual Cron:**

```bash
# Run every hour (recommended - well within 15min rate limit)
0 * * * * cd /path/to/x-discord-bot && ./x-discord-bot >> /var/log/x-discord-bot.log 2>&1

# Or run every 30 minutes for faster updates
*/30 * * * * cd /path/to/x-discord-bot && ./x-discord-bot >> /var/log/x-discord-bot.log 2>&1

# Conservative: run every 4 hours
0 */4 * * * cd /path/to/x-discord-bot && ./x-discord-bot >> /var/log/x-discord-bot.log 2>&1
```

**Important:** Wait at least 15 minutes between runs to respect rate limits.

## Rate Limiting

The bot includes basic rate limiting:
- 1-second delay between Discord messages to avoid hitting rate limits
- HTTP timeouts set to 10 seconds

## Error Handling

The bot provides detailed error messages:
- **401 Unauthorized**: Invalid API Bearer Token
- **403 Forbidden**: App doesn't have Read permissions
- **404 Not Found**: User ID doesn't exist or tweets endpoint unavailable
- **429 Rate Limited**: Exceeded 15-minute rate limit (wait 15 mins or use `-mock` flag)

Individual Discord posting failures are logged but don't stop the bot from processing remaining posts.

## Build Commands

Using the Makefile:
```bash
make build      # Build the binary
make install    # Install dependencies
make run        # Build and run (use ARGS="..." for arguments)
make clean      # Remove built binaries
make help       # Show available commands
```

Examples:
```bash
# Build
make build

# Run with arguments
make run ARGS="-mock"

# Clean and rebuild
make clean && make build
```

## Notes

- This bot fetches posts once per execution. For continuous monitoring, schedule it with cron or similar tools
- The X API v2 is used (free tier compatible)
- **Always use User ID** instead of username to save API calls
- Re-fetching the same tweets doesn't count against your 100/month read limit
- Wait at least 15 minutes between runs to respect rate limits
- Make sure your X API app has read permissions
- Discord webhook URLs should be kept secret to prevent abuse
- For development, use the `.env` file to store credentials securely
- **For production, use Docker deployment** - see [DOCKER.md](DOCKER.md)
- For manual cron, consider using system environment variables or a secrets manager
- The `.bot_state.json` file tracks posted tweets - don't delete it unless recovering
- Use `-force` flag if you need to repost the latest tweet (recovery scenario)
- Set up monitoring webhook to get notified of errors and rate limits

## License

MIT License
