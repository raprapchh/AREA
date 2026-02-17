package connectors

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

type TwitchConnector struct {
	token  string
	client *http.Client
}

// Twitch API Structures
type TwitchUser struct {
	ID              string `json:"id"`
	Login           string `json:"login"`
	DisplayName     string `json:"display_name"`
	Type            string `json:"type"`
	BroadcasterType string `json:"broadcaster_type"`
	Description     string `json:"description"`
	ProfileImageURL string `json:"profile_image_url"`
	ViewCount       int    `json:"view_count"`
	CreatedAt       string `json:"created_at"`
}

type TwitchStream struct {
	ID           string   `json:"id"`
	UserID       string   `json:"user_id"`
	UserLogin    string   `json:"user_login"`
	UserName     string   `json:"user_name"`
	GameID       string   `json:"game_id"`
	GameName     string   `json:"game_name"`
	Type         string   `json:"type"`
	Title        string   `json:"title"`
	ViewerCount  int      `json:"viewer_count"`
	StartedAt    string   `json:"started_at"`
	Language     string   `json:"language"`
	ThumbnailURL string   `json:"thumbnail_url"`
	TagIDs       []string `json:"tag_ids"`
	IsMature     bool     `json:"is_mature"`
}

type TwitchFollower struct {
	UserID       string `json:"user_id"`
	UserLogin    string `json:"user_login"`
	UserName     string `json:"user_name"`
	FollowedAt   string `json:"followed_at"`
}

type TwitchSubscriber struct {
	UserID    string `json:"user_id"`
	UserLogin string `json:"user_login"`
	UserName  string `json:"user_name"`
	Tier      string `json:"tier"`
}

type TwitchClip struct {
	ID              string `json:"id"`
	URL             string `json:"url"`
	EmbedURL        string `json:"embed_url"`
	BroadcasterID   string `json:"broadcaster_id"`
	BroadcasterName string `json:"broadcaster_name"`
	CreatorID       string `json:"creator_id"`
	CreatorName     string `json:"creator_name"`
	VideoID         string `json:"video_id"`
	GameID          string `json:"game_id"`
	Language        string `json:"language"`
	Title           string `json:"title"`
	ViewCount       int    `json:"view_count"`
	CreatedAt       string `json:"created_at"`
	ThumbnailURL    string `json:"thumbnail_url"`
	Duration        float64 `json:"duration"`
}

type TwitchResponse struct {
	Data       json.RawMessage `json:"data"`
	Pagination struct {
		Cursor string `json:"cursor"`
	} `json:"pagination"`
}

// NewTwitchConnector creates a new Twitch connector
func NewTwitchConnector(token string) *TwitchConnector {
	return &TwitchConnector{
		token:  token,
		client: &http.Client{Timeout: 30 * time.Second},
	}
}

// makeRequest makes an authenticated request to Twitch API
func (tc *TwitchConnector) makeRequest(method, url string, body io.Reader, clientID string) ([]byte, error) {
	req, err := http.NewRequest(method, url, body)
	if err != nil {
		return nil, fmt.Errorf("error creating request: %w", err)
	}

	req.Header.Set("Authorization", "Bearer "+tc.token)
	req.Header.Set("Client-Id", clientID)
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}

	resp, err := tc.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("error making request: %w", err)
	}
	defer resp.Body.Close()

	bodyBytes, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("error reading response: %w", err)
	}

	if resp.StatusCode >= 400 {
		return nil, fmt.Errorf("Twitch API error (status %d): %s", resp.StatusCode, string(bodyBytes))
	}

	return bodyBytes, nil
}

// GetUserInfo retrieves the authenticated user's information
func (tc *TwitchConnector) GetUserInfo(clientID string) (*TwitchUser, error) {
	fmt.Println("[Twitch] Fetching user info...")

	bodyBytes, err := tc.makeRequest("GET", "https://api.twitch.tv/helix/users", nil, clientID)
	if err != nil {
		return nil, err
	}

	var response struct {
		Data []TwitchUser `json:"data"`
	}
	if err := json.Unmarshal(bodyBytes, &response); err != nil {
		return nil, fmt.Errorf("error unmarshaling response: %w", err)
	}

	if len(response.Data) == 0 {
		return nil, fmt.Errorf("no user data found")
	}

	fmt.Printf("[Twitch] ✓ User info retrieved: %s\n", response.Data[0].DisplayName)
	return &response.Data[0], nil
}

// GetStreamInfo retrieves stream information for a user
func (tc *TwitchConnector) GetStreamInfo(userID, clientID string) (*TwitchStream, error) {
	url := fmt.Sprintf("https://api.twitch.tv/helix/streams?user_id=%s", userID)
	bodyBytes, err := tc.makeRequest("GET", url, nil, clientID)
	if err != nil {
		return nil, err
	}

	var response struct {
		Data []TwitchStream `json:"data"`
	}
	if err := json.Unmarshal(bodyBytes, &response); err != nil {
		return nil, fmt.Errorf("error unmarshaling response: %w", err)
	}

	if len(response.Data) == 0 {
		return nil, nil // Stream is offline
	}

	return &response.Data[0], nil
}

// CheckStreamOnline checks if the stream just went online
func (tc *TwitchConnector) CheckStreamOnline(userID, clientID string, lastCheck time.Time) (bool, *TwitchStream, error) {
	fmt.Printf("[Twitch] Checking if stream is online for user %s...\n", userID)

	stream, err := tc.GetStreamInfo(userID, clientID)
	if err != nil {
		return false, nil, err
	}

	if stream == nil {
		fmt.Println("[Twitch] Stream is offline")
		return false, nil, nil
	}

	// Check if stream started after last check
	startedAt, err := time.Parse(time.RFC3339, stream.StartedAt)
	if err != nil {
		return false, nil, fmt.Errorf("error parsing start time: %w", err)
	}

	fmt.Printf("[Twitch] Stream is online. StartedAt: %s, LastCheck: %s\n", startedAt.Format(time.RFC3339), lastCheck.Format(time.RFC3339))

	if startedAt.After(lastCheck) {
		fmt.Printf("[Twitch] ✓ Stream just went online: %s\n", stream.Title)
		return true, stream, nil
	}

	fmt.Printf("[Twitch] ✗ Stream was already online before last check (started %v ago)\n", time.Since(startedAt).Round(time.Second))
	return false, stream, nil
}

// CheckStreamOffline checks if the stream just went offline
func (tc *TwitchConnector) CheckStreamOffline(userID, clientID string, wasOnline bool) (bool, error) {
	fmt.Printf("[Twitch] Checking if stream is offline for user %s...\n", userID)

	stream, err := tc.GetStreamInfo(userID, clientID)
	if err != nil {
		return false, err
	}

	if stream == nil && wasOnline {
		fmt.Println("[Twitch] ✓ Stream just went offline")
		return true, nil
	}

	return false, nil
}

// GetFollowerCount retrieves the number of followers
func (tc *TwitchConnector) GetFollowerCount(broadcasterID, clientID string) (int, error) {
	url := fmt.Sprintf("https://api.twitch.tv/helix/channels/followers?broadcaster_id=%s&first=1", broadcasterID)
	bodyBytes, err := tc.makeRequest("GET", url, nil, clientID)
	if err != nil {
		return 0, err
	}

	var response struct {
		Total int `json:"total"`
	}
	if err := json.Unmarshal(bodyBytes, &response); err != nil {
		return 0, fmt.Errorf("error unmarshaling response: %w", err)
	}

	return response.Total, nil
}

// CheckNewFollower checks if there are new followers
func (tc *TwitchConnector) CheckNewFollower(broadcasterID, clientID string, lastCount int) (bool, int, error) {
	fmt.Printf("[Twitch] Checking for new followers (last count: %d)...\n", lastCount)

	currentCount, err := tc.GetFollowerCount(broadcasterID, clientID)
	if err != nil {
		return false, 0, err
	}

	if currentCount > lastCount {
		fmt.Printf("[Twitch] ✓ New follower(s) detected! Count: %d -> %d\n", lastCount, currentCount)
		return true, currentCount, nil
	}

	return false, currentCount, nil
}

// SendChatMessage sends a message to a Twitch chat
func (tc *TwitchConnector) SendChatMessage(broadcasterID, senderID, message, clientID string) error {
	fmt.Printf("[Twitch] Sending chat message: %s\n", message)

	payload := map[string]string{
		"broadcaster_id": broadcasterID,
		"sender_id":      senderID,
		"message":        message,
	}

	jsonData, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("error marshaling payload: %w", err)
	}

	_, err = tc.makeRequest("POST", "https://api.twitch.tv/helix/chat/messages", strings.NewReader(string(jsonData)), clientID)
	if err != nil {
		fmt.Printf("[Twitch] ✗ Failed to send message: %v\n", err)
		return err
	}

	fmt.Println("[Twitch] ✓ Chat message sent successfully")
	return nil
}

// UpdateStreamTitle updates the stream title
func (tc *TwitchConnector) UpdateStreamTitle(broadcasterID, title, clientID string) error {
	fmt.Printf("[Twitch] Updating stream title to: %s\n", title)

	payload := map[string]string{
		"title": title,
	}

	jsonData, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("error marshaling payload: %w", err)
	}

	url := fmt.Sprintf("https://api.twitch.tv/helix/channels?broadcaster_id=%s", broadcasterID)
	_, err = tc.makeRequest("PATCH", url, strings.NewReader(string(jsonData)), clientID)
	if err != nil {
		fmt.Printf("[Twitch] ✗ Failed to update stream title: %v\n", err)
		return err
	}

	fmt.Println("[Twitch] ✓ Stream title updated successfully")
	return nil
}

// CreateClip creates a clip from the current stream
func (tc *TwitchConnector) CreateClip(broadcasterID, clientID string) (*TwitchClip, error) {
	fmt.Println("[Twitch] Creating clip...")

	// First, check if the stream is online
	fmt.Printf("[Twitch] Checking if stream is online for broadcaster %s...\n", broadcasterID)
	streamInfo, err := tc.GetStreamInfo(broadcasterID, clientID)
	if err != nil {
		fmt.Printf("[Twitch] ✗ Failed to check stream status: %v\n", err)
		return nil, fmt.Errorf("failed to check stream status: %w", err)
	}

	if streamInfo == nil {
		fmt.Println("[Twitch] ✗ Cannot create clip: Stream is not live")
		return nil, fmt.Errorf("stream is not live - clips can only be created during an active stream")
	}

	fmt.Printf("[Twitch] ✓ Stream is live: %s\n", streamInfo.Title)

	url := fmt.Sprintf("https://api.twitch.tv/helix/clips?broadcaster_id=%s", broadcasterID)
	bodyBytes, err := tc.makeRequest("POST", url, nil, clientID)
	if err != nil {
		fmt.Printf("[Twitch] ✗ Failed to create clip: %v\n", err)
		return nil, err
	}

	fmt.Printf("[Twitch] API Response: %s\n", string(bodyBytes))

	var response struct {
		Data []struct {
			ID      string `json:"id"`
			EditURL string `json:"edit_url"`
		} `json:"data"`
	}
	if err := json.Unmarshal(bodyBytes, &response); err != nil {
		return nil, fmt.Errorf("error unmarshaling response: %w", err)
	}

	if len(response.Data) == 0 {
		fmt.Println("[Twitch] ✗ No clip data returned from API")
		return nil, fmt.Errorf("no clip data returned - this may happen if the stream just started")
	}

	fmt.Printf("[Twitch] ✓ Clip created successfully!\n")
	fmt.Printf("[Twitch]   - Clip ID: %s\n", response.Data[0].ID)
	fmt.Printf("[Twitch]   - Edit URL: %s\n", response.Data[0].EditURL)
	fmt.Printf("[Twitch]   - Note: Clip may take 15-30 seconds to process and appear on Twitch\n")
	
	// Return basic clip info
	clip := &TwitchClip{
		ID:  response.Data[0].ID,
		URL: response.Data[0].EditURL,
	}
	
	return clip, nil
}

// ExecuteTwitchAction executes a Twitch action
func ExecuteTwitchAction(actionName string, params map[string]interface{}, userID, token, clientID string) (bool, map[string]interface{}, error) {
	fmt.Printf("[Twitch] Executing action: %s\n", actionName)
	
	connector := NewTwitchConnector(token)
	user, err := connector.GetUserInfo(clientID)
	if err != nil {
		return false, nil, fmt.Errorf("failed to get user info: %w", err)
	}

	switch actionName {
	case "new_follower":
		lastCount := 0
		if lc, ok := params["last_follower_count"].(float64); ok {
			lastCount = int(lc)
		}
		
		hasNew, newCount, err := connector.CheckNewFollower(user.ID, clientID, lastCount)
		if err != nil {
			return false, nil, err
		}
		
		return hasNew, map[string]interface{}{
			"last_follower_count": newCount,
		}, nil

	case "stream_online":
		lastCheckStr, _ := params["last_check"].(string)
		lastCheck := time.Now().Add(-1 * time.Hour)
		if lastCheckStr != "" {
			if t, err := time.Parse(time.RFC3339, lastCheckStr); err == nil {
				lastCheck = t
			}
		}

		isOnline, stream, err := connector.CheckStreamOnline(user.ID, clientID, lastCheck)
		if err != nil {
			return false, nil, err
		}

		result := map[string]interface{}{
			"last_check": time.Now().Format(time.RFC3339),
		}

		if stream != nil {
			result["stream_title"] = stream.Title
			result["viewer_count"] = stream.ViewerCount
			result["game_name"] = stream.GameName
		}

		return isOnline, result, nil

	case "stream_offline":
		wasOnlineVal, _ := params["was_online"].(bool)
		
		isOffline, err := connector.CheckStreamOffline(user.ID, clientID, wasOnlineVal)
		if err != nil {
			return false, nil, err
		}

		stream, _ := connector.GetStreamInfo(user.ID, clientID)
		return isOffline, map[string]interface{}{
			"was_online": stream != nil,
		}, nil

	default:
		return false, nil, fmt.Errorf("unknown action: %s", actionName)
	}
}

// ExecuteTwitchReaction executes a Twitch reaction
func ExecuteTwitchReaction(reactionName string, params map[string]interface{}, userID, token, clientID string) error {
	fmt.Printf("[Twitch] Executing reaction: %s\n", reactionName)
	
	connector := NewTwitchConnector(token)
	user, err := connector.GetUserInfo(clientID)
	if err != nil {
		return fmt.Errorf("failed to get user info: %w", err)
	}

	switch reactionName {
	case "send_chat_message":
		message, ok := params["message"].(string)
		if !ok || message == "" {
			return fmt.Errorf("message parameter is required")
		}
		return connector.SendChatMessage(user.ID, user.ID, message, clientID)

	case "update_stream_title":
		title, ok := params["title"].(string)
		if !ok || title == "" {
			return fmt.Errorf("title parameter is required")
		}
		return connector.UpdateStreamTitle(user.ID, title, clientID)

	case "create_clip":
		_, err := connector.CreateClip(user.ID, clientID)
		return err

	default:
		return fmt.Errorf("unknown reaction: %s", reactionName)
	}
}
