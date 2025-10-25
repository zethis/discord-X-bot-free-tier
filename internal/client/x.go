package client

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

// XPost represents a tweet/post from X (Twitter)
type XPost struct {
	ID        string    `json:"id"`
	Text      string    `json:"text"`
	CreatedAt time.Time `json:"created_at"`
	Entities  struct {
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
	} `json:"entities"`
	PublicMetrics struct {
		RetweetCount    int `json:"retweet_count"`
		ReplyCount      int `json:"reply_count"`
		LikeCount       int `json:"like_count"`
		QuoteCount      int `json:"quote_count"`
		ImpressionCount int `json:"impression_count"`
		BookmarkCount   int `json:"bookmark_count"`
	} `json:"public_metrics"`
	Attachments struct {
		MediaKeys []string `json:"media_keys"`
	} `json:"attachments"`
}

// XMedia represents media attached to a tweet
type XMedia struct {
	MediaKey        string `json:"media_key"`
	Type            string `json:"type"`
	URL             string `json:"url"`
	PreviewImageURL string `json:"preview_image_url"`
	Width           int    `json:"width"`
	Height          int    `json:"height"`
}

// XAPIResponse represents the response from X API
type XAPIResponse struct {
	Data     []XPost `json:"data"`
	Includes struct {
		Media []XMedia `json:"media"`
	} `json:"includes"`
	Meta struct {
		ResultCount int    `json:"result_count"`
		NewestID    string `json:"newest_id"`
	} `json:"meta"`
}

// XClient handles interactions with the X (Twitter) API
type XClient struct {
	apiKey     string
	httpClient *http.Client
}

// NewXClient creates a new X API client
func NewXClient(apiKey string) *XClient {
	return &XClient{
		apiKey: apiKey,
		httpClient: &http.Client{
			Timeout: 10 * time.Second,
		},
	}
}

// GetUserID retrieves the user ID from a username
func (c *XClient) GetUserID(username string) (string, error) {
	url := fmt.Sprintf("https://api.twitter.com/2/users/by/username/%s", username)

	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return "", fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("Authorization", fmt.Sprintf("Bearer %s", c.apiKey))

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return "", fmt.Errorf("failed to execute request: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", fmt.Errorf("failed to read response body: %w", err)
	}

	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("X API returned status %d: %s\nURL: %s\nResponse: %s",
			resp.StatusCode, resp.Status, url, string(body))
	}

	var result struct {
		Data struct {
			ID       string `json:"id"`
			Name     string `json:"name"`
			Username string `json:"username"`
		} `json:"data"`
		Errors []struct {
			Message string `json:"message"`
			Type    string `json:"type"`
		} `json:"errors"`
	}

	if err := json.Unmarshal(body, &result); err != nil {
		return "", fmt.Errorf("failed to parse JSON response: %w\nResponse body: %s", err, string(body))
	}

	if len(result.Errors) > 0 {
		return "", fmt.Errorf("X API returned errors: %s (type: %s)",
			result.Errors[0].Message, result.Errors[0].Type)
	}

	if result.Data.ID == "" {
		return "", fmt.Errorf("no user ID found in response. Response: %s", string(body))
	}

	return result.Data.ID, nil
}

// FetchRecentPosts retrieves recent posts from a user with media
func (c *XClient) FetchRecentPosts(userID string, maxResults int) ([]XPost, []XMedia, error) {
	url := fmt.Sprintf("https://api.twitter.com/2/users/%s/tweets?max_results=%d&tweet.fields=created_at,text,author_id,public_metrics,entities,attachments&expansions=attachments.media_keys&media.fields=url,type,width,height,preview_image_url",
		userID, maxResults)

	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return nil, nil, fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("Authorization", fmt.Sprintf("Bearer %s", c.apiKey))

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, nil, fmt.Errorf("failed to execute request: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, nil, fmt.Errorf("failed to read response body: %w", err)
	}

	if resp.StatusCode != http.StatusOK {
		return nil, nil, fmt.Errorf("X API returned status %d: %s\nURL: %s\nResponse: %s",
			resp.StatusCode, resp.Status, url, string(body))
	}

	var apiResponse XAPIResponse
	if err := json.Unmarshal(body, &apiResponse); err != nil {
		return nil, nil, fmt.Errorf("failed to parse JSON response: %w\nResponse body: %s", err, string(body))
	}

	if len(apiResponse.Data) == 0 {
		return nil, nil, fmt.Errorf("no tweets found for user ID %s. The user may not have any tweets", userID)
	}

	return apiResponse.Data, apiResponse.Includes.Media, nil
}

// IsRateLimitError checks if an error is a rate limit error
func IsRateLimitError(err error) bool {
	return err != nil && strings.Contains(err.Error(), "429")
}
