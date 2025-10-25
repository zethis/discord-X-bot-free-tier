package main

import (
	"flag"
	"fmt"
	"log"
	"os"
	"time"

	"github.com/joho/godotenv"
	"github.com/s.dommergues/x-discord-bot/internal/client"
	"github.com/s.dommergues/x-discord-bot/internal/monitoring"
	"github.com/s.dommergues/x-discord-bot/internal/state"
)

// min returns the minimum of two integers
func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}

func main() {
	// Load .env file for development (ignore error if file doesn't exist)
	_ = godotenv.Load()

	// Parse command-line arguments
	xAPIKey := flag.String("x-api-key", os.Getenv("X_API_BEARER_TOKEN"), "X (Twitter) API Bearer Token (required)")
	webhookURL := flag.String("webhook-url", os.Getenv("DISCORD_WEBHOOK_URL"), "Discord Webhook URL (required)")
	monitoringURL := flag.String("monitoring-url", os.Getenv("DISCORD_MONITORING_WEBHOOK_URL"), "Discord Monitoring Webhook URL (optional)")
	userID := flag.String("user-id", os.Getenv("X_USER_ID"), "X user ID to monitor (required)")
	username := flag.String("username", os.Getenv("X_USERNAME"), "X username for display purposes (required)")
	maxResults := flag.Int("max-results", 5, "Maximum number of posts to retrieve (default: 5, API minimum)")
	mockMode := flag.Bool("mock", false, "Enable mock mode (use fake data, useful when rate limited)")
	forcePost := flag.Bool("force", false, "Force post the latest tweet even if already posted (ignores state)")
	flag.Parse()

	// Validate required arguments
	if *xAPIKey == "" || *webhookURL == "" || *userID == "" || *username == "" {
		log.Fatal("Error: -x-api-key, -webhook-url, -user-id, and -username are required (via args or .env file)")
	}

	log.Printf("Starting X to Discord bot for user: @%s (ID: %s)\n", *username, *userID)
	log.Printf("API Key prefix: %s...\n", (*xAPIKey)[:min(10, len(*xAPIKey))])

	// Initialize monitoring
	monitor := monitoring.NewMonitor(*monitoringURL, *username)
	if *monitoringURL != "" {
		log.Println("✓ Monitoring enabled")
		if err := monitor.SendStartup(); err != nil {
			log.Printf("Warning: Failed to send startup notification: %v\n", err)
		}
	}

	// Load previous state
	botState := state.LoadState()
	if *forcePost {
		log.Println("⚠️  FORCE MODE: Will post latest tweet regardless of state")
		botState.LastTweetID = "" // Clear state to force posting
	} else if botState.LastTweetID != "" {
		log.Printf("Last processed tweet ID: %s (from %s)\n", botState.LastTweetID, botState.LastRun.Format(time.RFC3339))
	}

	// Initialize clients
	discordClient := client.NewDiscordClient(*webhookURL)

	// Use mock client if mock mode is enabled
	var posts []client.XPost
	var media []client.XMedia

	if *mockMode {
		mockClient := client.NewMockXClient(*username)

		log.Printf("Fetching up to %d recent post(s) (MOCK)...\n", *maxResults)
		var err error
		posts, media, err = mockClient.FetchRecentPosts(*userID, *maxResults)
		if err != nil {
			log.Fatalf("Mock client failed: %v", err)
		}
	} else {
		xClient := client.NewXClient(*xAPIKey)

		// Fetch recent posts directly using user ID (no lookup needed!)
		log.Printf("Fetching up to %d recent post(s) from user ID %s...\n", *maxResults, *userID)
		var err error
		posts, media, err = xClient.FetchRecentPosts(*userID, *maxResults)
		if err != nil {
			log.Printf("Error details: %v\n", err)
			if client.IsRateLimitError(err) {
				errMsg := "Rate limit exceeded. X API Free tier limits:\n" +
					"- 1 request per 15 minutes for /tweets endpoint\n" +
					"- 100 tweet reads per month\n" +
					"Please wait 15 minutes before trying again, or check your usage at: https://developer.twitter.com/en/portal/dashboard\n\n" +
					"💡 TIP: Use -mock flag to test with fake data: go run cmd/bot/main.go -mock"
				monitor.SendWarning("Rate Limit Exceeded", map[string]string{
					"User": fmt.Sprintf("@%s (ID: %s)", *username, *userID),
					"Info": "Wait 15 minutes before next attempt",
				})
				log.Fatalf(errMsg)
			}
			monitor.SendError("Failed to Fetch Posts", err.Error(), map[string]string{
				"User": fmt.Sprintf("@%s (ID: %s)", *username, *userID),
			})
			log.Fatalf("Failed to fetch posts: %v\n\nNote: User @%s (ID: %s) may not have any tweets yet", err, *username, *userID)
		}
	}

	log.Printf("✓ Retrieved %d post(s)\n", len(posts))

	// Validate state: check if latest tweet matches what we have in state
	if len(posts) > 0 && !*forcePost && botState.LastTweetID != "" {
		latestTweetID := posts[0].ID
		if botState.LastTweetID == latestTweetID {
			log.Printf("✓ Latest tweet (ID: %s) already posted to Discord\n", latestTweetID)
		} else {
			log.Printf("ℹ️  State mismatch: Latest tweet is %s, state shows %s\n", latestTweetID, botState.LastTweetID)
		}
	}

	// Filter out already processed posts (unless force mode is enabled)
	newPosts := []client.XPost{}
	if *forcePost {
		// In force mode, post all retrieved tweets
		newPosts = posts
		log.Println("⚠️  Force mode: will post all tweets regardless of state")
	} else {
		// Normal mode: only post new tweets
		for _, post := range posts {
			if post.ID != botState.LastTweetID {
				newPosts = append(newPosts, post)
			} else {
				// Stop when we reach the last processed tweet
				break
			}
		}
	}

	if len(newPosts) == 0 {
		log.Println("✓ No new posts to process (all posts already sent)")
		log.Println("💡 TIP: Use -force flag to repost the latest tweet")
		return
	}

	log.Printf("✓ Found %d new post(s) to send\n", len(newPosts))

	// Send each new post to Discord
	var lastProcessedID string
	var successCount int
	var failCount int
	for i := len(newPosts) - 1; i >= 0; i-- {
		post := newPosts[i]
		err := discordClient.SendPost(post, *username, media)
		if err != nil {
			log.Printf("✗ Failed to send post %s to Discord: %v", post.ID, err)
			failCount++
			monitor.SendError("Failed to Post Tweet", err.Error(), map[string]string{
				"Tweet ID": post.ID,
				"User":     fmt.Sprintf("@%s", *username),
			})
		} else {
			log.Printf("✓ Successfully sent post %s to Discord", post.ID)
			lastProcessedID = post.ID
			successCount++
		}

		// Rate limit: wait a bit between Discord messages
		if i > 0 {
			time.Sleep(1 * time.Second)
		}
	}

	// Update state with the latest processed tweet
	if lastProcessedID != "" {
		botState.LastTweetID = lastProcessedID
		botState.LastRun = time.Now()
		state.SaveState(botState)
		log.Printf("✓ Updated state: last tweet ID %s\n", lastProcessedID)
	}

	// Send success summary if any posts were processed
	if successCount > 0 {
		monitor.SendSuccess("Posts Sent Successfully", map[string]string{
			"Posts Sent":   fmt.Sprintf("%d", successCount),
			"Posts Failed": fmt.Sprintf("%d", failCount),
			"Latest Tweet": lastProcessedID,
			"User":         fmt.Sprintf("@%s", *username),
		})
	}

	log.Println("✓ Bot finished successfully")
}
