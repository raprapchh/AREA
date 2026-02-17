package connectors

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

// DribbbleConnector handles interactions with Dribbble API
type DribbbleConnector struct {
	Token  string
	Client *http.Client
}

// DribbbleShot represents a Dribbble shot (design)
type DribbbleShot struct {
	ID            int       `json:"id"`
	Title         string    `json:"title"`
	Description   *string   `json:"description"`  // Can be null
	LikesCount    int       `json:"likes_count"`
	ViewsCount    int       `json:"views_count"`
	CommentsCount int       `json:"comments_count"`
	PublishedAt   time.Time `json:"published_at"` // Changed from created_at to published_at
	UpdatedAt     time.Time `json:"updated_at"`
	ImagesURL     struct {
		Normal string `json:"normal"`
		Teaser string `json:"teaser"`
	} `json:"images"`
	HTMLURL string `json:"html_url"`
}

// DribbbleUser represents a Dribbble user
type DribbbleUser struct {
	ID             int    `json:"id"`
	Name           string `json:"name"`
	Login          string `json:"login"`
	Bio            string `json:"bio"`
	Location       string `json:"location"`
	FollowersCount int    `json:"followers_count"`
	FollowingCount int    `json:"followings_count"`
	LikesCount     int    `json:"likes_count"`
	ShotsCount     int    `json:"shots_count"`
	AvatarURL      string `json:"avatar_url"`
	HTMLURL        string `json:"html_url"`
}

// DribbbleLike represents a like on a shot
type DribbbleLike struct {
	ID        int       `json:"id"`
	CreatedAt time.Time `json:"created_at"`
}

// NewDribbbleConnector creates a new Dribbble connector
func NewDribbbleConnector(token string) *DribbbleConnector {
	return &DribbbleConnector{
		Token:  token,
		Client: &http.Client{Timeout: 30 * time.Second},
	}
}

// GetUserInfo retrieves the authenticated user's information
func (d *DribbbleConnector) GetUserInfo() (*DribbbleUser, error) {
	req, err := http.NewRequest("GET", "https://api.dribbble.com/v2/user", nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("Authorization", "Bearer "+d.Token)

	resp, err := d.Client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to get user info: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("dribbble API error: %s (status: %d)", string(body), resp.StatusCode)
	}

	var user DribbbleUser
	if err := json.NewDecoder(resp.Body).Decode(&user); err != nil {
		return nil, fmt.Errorf("failed to decode user info: %w", err)
	}

	fmt.Printf("[Dribbble] User info retrieved: %s (%s)\n", user.Name, user.Login)
	return &user, nil
}

// GetUserShots retrieves the user's shots
func (d *DribbbleConnector) GetUserShots(perPage int) ([]DribbbleShot, error) {
	if perPage <= 0 {
		perPage = 10
	}

	url := fmt.Sprintf("https://api.dribbble.com/v2/user/shots?per_page=%d", perPage)
	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("Authorization", "Bearer "+d.Token)

	resp, err := d.Client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to get shots: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("dribbble API error: %s (status: %d)", string(body), resp.StatusCode)
	}

	// Read the response body for debugging
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response: %w", err)
	}
	fmt.Printf("[Dribbble] API Response: %s\n", string(body))

	var shots []DribbbleShot
	if err := json.Unmarshal(body, &shots); err != nil {
		return nil, fmt.Errorf("failed to decode shots: %w", err)
	}

	fmt.Printf("[Dribbble] Retrieved %d shots\n", len(shots))
	// Log details of each shot for debugging
	for i, shot := range shots {
		fmt.Printf("[Dribbble]   Shot %d: ID=%d, Title='%s', PublishedAt=%s\n", i+1, shot.ID, shot.Title, shot.PublishedAt.Format(time.RFC3339))
	}
	return shots, nil
}

// CheckNewShot checks if a new shot has been published since the given time
func (d *DribbbleConnector) CheckNewShot(since time.Time) (bool, *DribbbleShot, error) {
	shots, err := d.GetUserShots(10)
	if err != nil {
		return false, nil, err
	}

	for _, shot := range shots {
		if shot.PublishedAt.After(since) {
			fmt.Printf("[Dribbble] New shot found: '%s' (ID: %d)\n", shot.Title, shot.ID)
			return true, &shot, nil
		}
	}

	fmt.Printf("[Dribbble] No new shots since %s\n", since.Format(time.RFC3339))
	return false, nil, nil
}

// CheckLikesThreshold checks if any shot has reached a likes threshold
func (d *DribbbleConnector) CheckLikesThreshold(threshold int) (bool, *DribbbleShot, error) {
	shots, err := d.GetUserShots(10)
	if err != nil {
		return false, nil, err
	}

	for _, shot := range shots {
		if shot.LikesCount >= threshold {
			fmt.Printf("[Dribbble] Shot '%s' has %d likes (threshold: %d)\n", shot.Title, shot.LikesCount, threshold)
			return true, &shot, nil
		}
	}

	fmt.Printf("[Dribbble] No shots reached likes threshold of %d\n", threshold)
	return false, nil, nil
}

// CheckViewsThreshold checks if any shot has reached a views threshold
func (d *DribbbleConnector) CheckViewsThreshold(threshold int) (bool, *DribbbleShot, error) {
	shots, err := d.GetUserShots(10)
	if err != nil {
		return false, nil, err
	}

	for _, shot := range shots {
		if shot.ViewsCount >= threshold {
			fmt.Printf("[Dribbble] Shot '%s' has %d views (threshold: %d)\n", shot.Title, shot.ViewsCount, threshold)
			return true, &shot, nil
		}
	}

	fmt.Printf("[Dribbble] No shots reached views threshold of %d\n", threshold)
	return false, nil, nil
}

// GetFollowers retrieves the user's followers
func (d *DribbbleConnector) GetFollowers() (int, error) {
	user, err := d.GetUserInfo()
	if err != nil {
		return 0, err
	}
	return user.FollowersCount, nil
}

// CheckNewFollower checks if the user has gained new followers
func (d *DribbbleConnector) CheckNewFollower(lastCount int) (bool, int, error) {
	currentCount, err := d.GetFollowers()
	if err != nil {
		return false, 0, err
	}

	if currentCount > lastCount {
		newFollowers := currentCount - lastCount
		fmt.Printf("[Dribbble] New follower(s) detected: %d -> %d (+%d)\n", lastCount, currentCount, newFollowers)
		return true, currentCount, nil
	}

	fmt.Printf("[Dribbble] No new followers: %d\n", currentCount)
	return false, currentCount, nil
}

// CheckFollowerThreshold checks if the user has reached a follower threshold
func (d *DribbbleConnector) CheckFollowerThreshold(threshold int) (bool, int, error) {
	count, err := d.GetFollowers()
	if err != nil {
		return false, 0, err
	}

	if count >= threshold {
		fmt.Printf("[Dribbble] Follower threshold reached: %d (threshold: %d)\n", count, threshold)
		return true, count, nil
	}

	fmt.Printf("[Dribbble] Follower threshold not reached: %d < %d\n", count, threshold)
	return false, count, nil
}

// GetShotDetails retrieves details of a specific shot by ID
func (d *DribbbleConnector) GetShotDetails(shotID int) (*DribbbleShot, error) {
	url := fmt.Sprintf("https://api.dribbble.com/v2/shots/%d", shotID)
	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("Authorization", "Bearer "+d.Token)

	resp, err := d.Client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to get shot details: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("dribbble API error: %s (status: %d)", string(body), resp.StatusCode)
	}

	var shot DribbbleShot
	if err := json.NewDecoder(resp.Body).Decode(&shot); err != nil {
		return nil, fmt.Errorf("failed to decode shot details: %w", err)
	}

	fmt.Printf("[Dribbble] Retrieved shot details: '%s' (ID: %d)\n", shot.Title, shot.ID)
	return &shot, nil
}

// LikeShot likes a specific shot (Note: Dribbble API v2 may not support this directly)
func (d *DribbbleConnector) LikeShot(shotID int) error {
	// Note: L'API Dribbble v2 ne supporte pas directement le like via API
	// Cette fonction est un placeholder pour une future implémentation
	fmt.Printf("[Dribbble] Like shot requested for ID: %d (API limitation)\n", shotID)
	return fmt.Errorf("liking shots via API is not supported by Dribbble v2")
}

// ExecuteDribbbleAction executes a Dribbble action
func ExecuteDribbbleAction(actionName string, params map[string]interface{}, userID, token string) (bool, map[string]interface{}, error) {
	connector := NewDribbbleConnector(token)

	switch actionName {
	case "new_shot":
		var since time.Time
		if lastCheck, ok := params["last_check"].(string); ok && lastCheck != "" {
			parsedTime, err := time.Parse(time.RFC3339, lastCheck)
			if err == nil {
				since = parsedTime
			}
		}
		if since.IsZero() {
			since = time.Now().Add(-30 * time.Second)
		}

		triggered, shot, err := connector.CheckNewShot(since)
		if err != nil {
			return false, nil, err
		}

		if triggered && shot != nil {
			return true, map[string]interface{}{
				"shot_id":    shot.ID,
				"title":      shot.Title,
				"likes":      shot.LikesCount,
				"views":      shot.ViewsCount,
				"url":        shot.HTMLURL,
				"published_at": shot.PublishedAt.Format(time.RFC3339),
			}, nil
		}
		return false, nil, nil

	case "likes_threshold":
		threshold := 10
		if t, ok := params["threshold"].(float64); ok {
			threshold = int(t)
		}

		triggered, shot, err := connector.CheckLikesThreshold(threshold)
		if err != nil {
			return false, nil, err
		}

		if triggered && shot != nil {
			return true, map[string]interface{}{
				"shot_id": shot.ID,
				"title":   shot.Title,
				"likes":   shot.LikesCount,
				"url":     shot.HTMLURL,
			}, nil
		}
		return false, nil, nil

	case "views_threshold":
		threshold := 100
		if t, ok := params["threshold"].(float64); ok {
			threshold = int(t)
		}

		triggered, shot, err := connector.CheckViewsThreshold(threshold)
		if err != nil {
			return false, nil, err
		}

		if triggered && shot != nil {
			return true, map[string]interface{}{
				"shot_id": shot.ID,
				"title":   shot.Title,
				"views":   shot.ViewsCount,
				"url":     shot.HTMLURL,
			}, nil
		}
		return false, nil, nil

	case "new_follower":
		lastCount := 0
		if count, ok := params["last_follower_count"].(float64); ok {
			lastCount = int(count)
		}

		triggered, currentCount, err := connector.CheckNewFollower(lastCount)
		if err != nil {
			return false, nil, err
		}

		if triggered {
			return true, map[string]interface{}{
				"follower_count": currentCount,
				"new_followers":  currentCount - lastCount,
			}, nil
		}
		return false, map[string]interface{}{"follower_count": currentCount}, nil

	case "follower_threshold":
		threshold := 100
		if t, ok := params["threshold"].(float64); ok {
			threshold = int(t)
		}

		triggered, count, err := connector.CheckFollowerThreshold(threshold)
		if err != nil {
			return false, nil, err
		}

		if triggered {
			return true, map[string]interface{}{
				"follower_count": count,
				"threshold":      threshold,
			}, nil
		}
		return false, nil, nil

	default:
		return false, nil, fmt.Errorf("unknown action: %s", actionName)
	}
}

// ExecuteDribbbleReaction executes a Dribbble reaction
func ExecuteDribbbleReaction(reactionName string, params map[string]interface{}, userID, token string, actionData map[string]interface{}) error {
	connector := NewDribbbleConnector(token)

	switch reactionName {
	case "get_profile":
		user, err := connector.GetUserInfo()
		if err != nil {
			return fmt.Errorf("failed to get profile: %w", err)
		}
		fmt.Printf("[Dribbble] ✓ Profile retrieved: %s (Shots: %d, Followers: %d)\n", user.Name, user.ShotsCount, user.FollowersCount)
		return nil

	case "get_recent_shots":
		limit := 5
		if l, ok := params["limit"].(float64); ok {
			limit = int(l)
		}

		shots, err := connector.GetUserShots(limit)
		if err != nil {
			return fmt.Errorf("failed to get recent shots: %w", err)
		}
		fmt.Printf("[Dribbble] ✓ Retrieved %d recent shots\n", len(shots))
		return nil

	case "get_followers":
		count, err := connector.GetFollowers()
		if err != nil {
			return fmt.Errorf("failed to get followers: %w", err)
		}
		fmt.Printf("[Dribbble] ✓ Follower count: %d\n", count)
		return nil

	case "get_shot_details":
		shotID := 0
		if id, ok := params["shot_id"].(float64); ok {
			shotID = int(id)
		} else if actionData != nil {
			if id, ok := actionData["shot_id"].(int); ok {
				shotID = id
			} else if id, ok := actionData["shot_id"].(float64); ok {
				shotID = int(id)
			}
		}

		if shotID == 0 {
			return fmt.Errorf("shot_id parameter is required")
		}

		shot, err := connector.GetShotDetails(shotID)
		if err != nil {
			return fmt.Errorf("failed to get shot details: %w", err)
		}
		fmt.Printf("[Dribbble] ✓ Shot details: '%s' (Likes: %d, Views: %d)\n", shot.Title, shot.LikesCount, shot.ViewsCount)
		return nil

	default:
		return fmt.Errorf("unknown reaction: %s", reactionName)
	}
}
