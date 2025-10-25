package client

import (
	"log"
	"time"
)

// MockXClient is a mock X API client for testing when rate limited
type MockXClient struct {
	username string
}

// NewMockXClient creates a new mock X API client
func NewMockXClient(username string) *MockXClient {
	log.Println("⚠️  MOCK MODE: Using fake data (rate limit workaround)")
	return &MockXClient{
		username: username,
	}
}

// GetUserID returns a mock user ID
func (c *MockXClient) GetUserID(username string) (string, error) {
	log.Printf("📝 Mock: Getting user ID for @%s\n", username)
	return "1234567890", nil
}

// FetchRecentPosts returns mock posts with media
func (c *MockXClient) FetchRecentPosts(userID string, maxResults int) ([]XPost, []XMedia, error) {
	log.Printf("📝 Mock: Fetching %d tweet(s)\n", maxResults)

	now := time.Now()

	mockPosts := []XPost{
		{
			ID:        "1234567890123456789",
			Text:      "This is a test tweet from the mock API! 🚀 #testing #bot\n\nThis is a complete mock tweet with multiple lines of content to show how the full tweet will be displayed in Discord for users who don't have X accounts.",
			CreatedAt: now.Add(-1 * time.Hour),
			PublicMetrics: struct {
				RetweetCount    int `json:"retweet_count"`
				ReplyCount      int `json:"reply_count"`
				LikeCount       int `json:"like_count"`
				QuoteCount      int `json:"quote_count"`
				ImpressionCount int `json:"impression_count"`
				BookmarkCount   int `json:"bookmark_count"`
			}{
				RetweetCount:    42,
				ReplyCount:      15,
				LikeCount:       156,
				QuoteCount:      8,
				ImpressionCount: 5432,
				BookmarkCount:   23,
			},
			Entities: struct {
				Urls []struct {
					Start       int    `json:"start"`
					End         int    `json:"end"`
					URL         string `json:"url"`
					ExpandedURL string `json:"expanded_url"`
					DisplayURL  string `json:"display_url"`
				} `json:"urls"`
				Hashtags []struct {
					Start int    `json:"start"`
					End   int    `json:"end"`
					Tag   string `json:"tag"`
				} `json:"hashtags"`
				Mentions []struct {
					Start    int    `json:"start"`
					End      int    `json:"end"`
					Username string `json:"username"`
				} `json:"mentions"`
			}{
				Hashtags: []struct {
					Start int    `json:"start"`
					End   int    `json:"end"`
					Tag   string `json:"tag"`
				}{
					{Tag: "testing"},
					{Tag: "bot"},
				},
			},
		},
		{
			ID:        "1234567890123456790",
			Text:      "Another mock tweet with some content. Check out this amazing bot!\n\nIt fetches tweets from X and posts them to Discord so everyone can read them without needing an X account.",
			CreatedAt: now.Add(-2 * time.Hour),
			PublicMetrics: struct {
				RetweetCount    int `json:"retweet_count"`
				ReplyCount      int `json:"reply_count"`
				LikeCount       int `json:"like_count"`
				QuoteCount      int `json:"quote_count"`
				ImpressionCount int `json:"impression_count"`
				BookmarkCount   int `json:"bookmark_count"`
			}{
				RetweetCount:    23,
				ReplyCount:      8,
				LikeCount:       89,
				QuoteCount:      3,
				ImpressionCount: 2341,
				BookmarkCount:   12,
			},
		},
		{
			ID:        "1234567890123456791",
			Text:      "Third mock tweet. Lorem ipsum dolor sit amet, consectetur adipiscing elit.\n\nThis demonstrates how longer tweets with multiple paragraphs will be displayed in the Discord webhook.",
			CreatedAt: now.Add(-3 * time.Hour),
			PublicMetrics: struct {
				RetweetCount    int `json:"retweet_count"`
				ReplyCount      int `json:"reply_count"`
				LikeCount       int `json:"like_count"`
				QuoteCount      int `json:"quote_count"`
				ImpressionCount int `json:"impression_count"`
				BookmarkCount   int `json:"bookmark_count"`
			}{
				RetweetCount:    12,
				ReplyCount:      5,
				LikeCount:       67,
				QuoteCount:      2,
				ImpressionCount: 1876,
				BookmarkCount:   8,
			},
		},
	}

	// Mock media attachments
	mockMedia := []XMedia{
		{
			MediaKey: "3_1234567890",
			Type:     "photo",
			URL:      "https://pbs.twimg.com/media/mock_image.jpg",
			Width:    1200,
			Height:   675,
		},
	}

	// Return only the requested number of posts
	if maxResults > len(mockPosts) {
		maxResults = len(mockPosts)
	}

	return mockPosts[:maxResults], mockMedia, nil
}
