package state

import (
	"encoding/json"
	"log"
	"os"
	"time"
)

const stateFile = ".bot_state.json"

// State represents the bot's state to track last processed tweet
type State struct {
	LastTweetID string    `json:"last_tweet_id"`
	LastRun     time.Time `json:"last_run"`
}

// LoadState loads the bot state from file
func LoadState() State {
	data, err := os.ReadFile(stateFile)
	if err != nil {
		// File doesn't exist or can't be read, return empty state
		return State{}
	}

	var state State
	if err := json.Unmarshal(data, &state); err != nil {
		log.Printf("Warning: failed to parse state file: %v\n", err)
		return State{}
	}

	return state
}

// SaveState saves the bot state to file
func SaveState(state State) {
	data, err := json.MarshalIndent(state, "", "  ")
	if err != nil {
		log.Printf("Warning: failed to marshal state: %v\n", err)
		return
	}

	if err := os.WriteFile(stateFile, data, 0644); err != nil {
		log.Printf("Warning: failed to save state file: %v\n", err)
	}
}
