package client

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

// DiscordWebhookPayload represents the payload to send to Discord
type DiscordWebhookPayload struct {
	Content string         `json:"content,omitempty"`
	Embeds  []DiscordEmbed `json:"embeds,omitempty"`
}

// DiscordEmbed represents an embed in a Discord message
type DiscordEmbed struct {
	Title       string        `json:"title,omitempty"`
	Description string        `json:"description,omitempty"`
	URL         string        `json:"url,omitempty"`
	Color       int           `json:"color,omitempty"`
	Timestamp   string        `json:"timestamp,omitempty"`
	Footer      DiscordFooter `json:"footer,omitempty"`
	Image       *DiscordImage `json:"image,omitempty"`
}

// DiscordImage represents an image in a Discord embed
type DiscordImage struct {
	URL string `json:"url"`
}

// DiscordFooter represents the footer of a Discord embed
type DiscordFooter struct {
	Text string `json:"text,omitempty"`
}

// DiscordClient handles interactions with Discord webhooks
type DiscordClient struct {
	webhookURL string
	httpClient *http.Client
}

// NewDiscordClient creates a new Discord webhook client
func NewDiscordClient(webhookURL string) *DiscordClient {
	return &DiscordClient{
		webhookURL: webhookURL,
		httpClient: &http.Client{
			Timeout: 10 * time.Second,
		},
	}
}

// SendPost sends an X post to Discord via webhook
func (c *DiscordClient) SendPost(post XPost, username string, media []XMedia) error {
	// Clean tweet text - remove t.co links that are for media
	text := post.Text
	for _, url := range post.Entities.Urls {
		// If this URL is a media link (pic.twitter.com), remove it from text
		if strings.Contains(url.DisplayURL, "pic.twitter.com") || strings.Contains(url.DisplayURL, "pic.x.com") {
			text = strings.Replace(text, url.URL, "", 1)
		}
	}
	text = strings.TrimSpace(text)

	// Format the full tweet content
	description := text

	// Add hashtags if present
	if len(post.Entities.Hashtags) > 0 {
		var tags []string
		for _, tag := range post.Entities.Hashtags {
			tags = append(tags, "#"+tag.Tag)
		}
		description += "\n\n🏷️ " + strings.Join(tags, " ")
	}

	// Add link to original tweet at the bottom
	description += fmt.Sprintf("\n\n🔗 [Voir sur X](https://twitter.com/%s/status/%s)", username, post.ID)

	// Create Discord embed with full content
	embed := DiscordEmbed{
		Title:       fmt.Sprintf(":croissant: Nouveau tweet de @%s", username),
		Description: description,
		Color:       1942002, // Twitter blue color
		Timestamp:   post.CreatedAt.Format(time.RFC3339),
		Footer: DiscordFooter{
			Text: "X (Twitter) • Posted",
		},
	}

	// Add first media image if available
	if len(post.Attachments.MediaKeys) > 0 && len(media) > 0 {
		// Find the first media item
		for _, m := range media {
			if m.MediaKey == post.Attachments.MediaKeys[0] {
				if m.Type == "photo" && m.URL != "" {
					embed.Image = &DiscordImage{URL: m.URL}
				} else if m.Type == "video" && m.PreviewImageURL != "" {
					embed.Image = &DiscordImage{URL: m.PreviewImageURL}
				}
				break
			}
		}
	}

	payload := DiscordWebhookPayload{
		Content: "<@&1334496313290784829>",
		Embeds:  []DiscordEmbed{embed},
	}

	jsonData, err := json.Marshal(payload)
	if err != nil {
		return err
	}

	req, err := http.NewRequest("POST", c.webhookURL, bytes.NewBuffer(jsonData))
	if err != nil {
		return err
	}

	req.Header.Set("Content-Type", "application/json")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusNoContent {
		body, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("Discord webhook returned status %d: %s", resp.StatusCode, string(body))
	}

	return nil
}
