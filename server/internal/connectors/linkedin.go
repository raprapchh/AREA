package connectors

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"

	"golang.org/x/oauth2"
)

type LinkedInConnector struct {
	token      *oauth2.Token
	httpClient *http.Client
}

type LinkedInProfile struct {
	Sub           string `json:"sub"`
	Name          string `json:"name"`
	GivenName     string `json:"given_name"`
	FamilyName    string `json:"family_name"`
	Picture       string `json:"picture"`
	Email         string `json:"email"`
	EmailVerified bool   `json:"email_verified"`
}

type LinkedInPost struct {
	ID        string    `json:"id"`
	Author    string    `json:"author"`
	Text      string    `json:"text"`
	CreatedAt time.Time `json:"created"`
	Likes     int       `json:"likeCount"`
	Comments  int       `json:"commentCount"`
	Shares    int       `json:"shareCount"`
}

type LinkedInShareResponse struct {
	Activity string `json:"activity"`
}

func NewLinkedInConnector(token *oauth2.Token) *LinkedInConnector {
	return &LinkedInConnector{
		token:      token,
		httpClient: oauth2.NewClient(oauth2.NoContext, oauth2.StaticTokenSource(token)),
	}
}

// GetProfile récupère les informations du profil LinkedIn via OpenID Connect
func (c *LinkedInConnector) GetProfile() (*LinkedInProfile, error) {
	// Utiliser l'endpoint OpenID Connect au lieu de l'ancien /v2/me
	req, err := http.NewRequest("GET", "https://api.linkedin.com/v2/userinfo", nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to get profile: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("API error (status %d): %s", resp.StatusCode, string(body))
	}

	var profile LinkedInProfile
	if err := json.NewDecoder(resp.Body).Decode(&profile); err != nil {
		return nil, fmt.Errorf("failed to decode profile: %w", err)
	}

	fmt.Printf("[LinkedIn] ✓ Profile retrieved: %s (email: %s)\n", profile.Sub, profile.Email)
	return &profile, nil
}

// SharePost partage un post sur LinkedIn en utilisant l'API v2 UGC Posts
func (c *LinkedInConnector) SharePost(text string, personURN string) (string, error) {
	fmt.Printf("[LinkedIn] Sharing post with text: %s\n", text)

	// Nouvelle structure pour l'API LinkedIn v2 avec les nouveaux scopes
	shareData := map[string]interface{}{
		"author": personURN,
		"lifecycleState": "PUBLISHED",
		"specificContent": map[string]interface{}{
			"com.linkedin.ugc.ShareContent": map[string]interface{}{
				"shareCommentary": map[string]interface{}{
					"text": text,
				},
				"shareMediaCategory": "NONE",
			},
		},
		"visibility": map[string]interface{}{
			"com.linkedin.ugc.MemberNetworkVisibility": "PUBLIC",
		},
	}

	jsonData, err := json.Marshal(shareData)
	if err != nil {
		return "", fmt.Errorf("failed to marshal share data: %w", err)
	}

	fmt.Printf("[LinkedIn] Request body: %s\n", string(jsonData))

	req, err := http.NewRequest("POST", "https://api.linkedin.com/v2/ugcPosts", bytes.NewBuffer(jsonData))
	if err != nil {
		return "", fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Restli-Protocol-Version", "2.0.0")

	fmt.Printf("[LinkedIn] Sending POST request to /v2/ugcPosts\n")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return "", fmt.Errorf("failed to share post: %w", err)
	}
	defer resp.Body.Close()

	body, _ := io.ReadAll(resp.Body)
	fmt.Printf("[LinkedIn] Response status: %d, body: %s\n", resp.StatusCode, string(body))

	if resp.StatusCode != http.StatusCreated {
		return "", fmt.Errorf("API error (status %d): %s", resp.StatusCode, string(body))
	}

	var shareResp LinkedInShareResponse
	if err := json.Unmarshal(body, &shareResp); err != nil {
		// Si le décodage échoue, ce n'est pas grave, le post a été créé
		fmt.Printf("[LinkedIn] ✓ Post shared successfully (response decode failed but post created)\n")
		return "success", nil
	}

	fmt.Printf("[LinkedIn] ✓ Post shared successfully: %s\n", shareResp.Activity)
	return shareResp.Activity, nil
}

// LikePost like un post LinkedIn
func (c *LinkedInConnector) LikePost(postURN string) error {
	fmt.Printf("[LinkedIn] Liking post: %s\n", postURN)

	likeData := map[string]interface{}{
		"actor": postURN,
	}

	jsonData, err := json.Marshal(likeData)
	if err != nil {
		return fmt.Errorf("failed to marshal like data: %w", err)
	}

	url := fmt.Sprintf("https://api.linkedin.com/v2/reactions/%s", postURN)
	req, err := http.NewRequest("POST", url, bytes.NewBuffer(jsonData))
	if err != nil {
		return fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Restli-Protocol-Version", "2.0.0")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("failed to like post: %w", err)
	}
	defer resp.Body.Close()

	body, _ := io.ReadAll(resp.Body)
	if resp.StatusCode != http.StatusCreated && resp.StatusCode != http.StatusOK {
		return fmt.Errorf("API error (status %d): %s", resp.StatusCode, string(body))
	}

	fmt.Printf("[LinkedIn] ✓ Post liked successfully\n")
	return nil
}

// CommentOnPost commente un post LinkedIn
func (c *LinkedInConnector) CommentOnPost(postURN string, comment string) error {
	fmt.Printf("[LinkedIn] Commenting on post %s: %s\n", postURN, comment)

	commentData := map[string]interface{}{
		"actor": postURN,
		"object": postURN,
		"message": map[string]interface{}{
			"text": comment,
		},
	}

	jsonData, err := json.Marshal(commentData)
	if err != nil {
		return fmt.Errorf("failed to marshal comment data: %w", err)
	}

	req, err := http.NewRequest("POST", "https://api.linkedin.com/v2/socialActions/comments", bytes.NewBuffer(jsonData))
	if err != nil {
		return fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Restli-Protocol-Version", "2.0.0")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("failed to comment on post: %w", err)
	}
	defer resp.Body.Close()

	body, _ := io.ReadAll(resp.Body)
	if resp.StatusCode != http.StatusCreated && resp.StatusCode != http.StatusOK {
		return fmt.Errorf("API error (status %d): %s", resp.StatusCode, string(body))
	}

	fmt.Printf("[LinkedIn] ✓ Comment posted successfully\n")
	return nil
}

// SendMessage envoie un message LinkedIn
func (c *LinkedInConnector) SendMessage(recipientURN string, message string) error {
	fmt.Printf("[LinkedIn] Sending message to %s: %s\n", recipientURN, message)

	messageData := map[string]interface{}{
		"recipients": []string{recipientURN},
		"subject": "Message from AREA",
		"body": message,
	}

	jsonData, err := json.Marshal(messageData)
	if err != nil {
		return fmt.Errorf("failed to marshal message data: %w", err)
	}

	req, err := http.NewRequest("POST", "https://api.linkedin.com/v2/messages", bytes.NewBuffer(jsonData))
	if err != nil {
		return fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Restli-Protocol-Version", "2.0.0")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("failed to send message: %w", err)
	}
	defer resp.Body.Close()

	body, _ := io.ReadAll(resp.Body)
	if resp.StatusCode != http.StatusCreated && resp.StatusCode != http.StatusOK {
		return fmt.Errorf("API error (status %d): %s", resp.StatusCode, string(body))
	}

	fmt.Printf("[LinkedIn] ✓ Message sent successfully\n")
	return nil
}

// GetUserPosts récupère les posts récents de l'utilisateur
func (c *LinkedInConnector) GetUserPosts(personURN string, count int) ([]LinkedInPost, error) {
	fmt.Printf("[LinkedIn] Fetching user posts (count: %d)...\n", count)

	url := fmt.Sprintf("https://api.linkedin.com/v2/ugcPosts?q=authors&authors=%s&count=%d", personURN, count)
	
	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to get posts: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("API error (status %d): %s", resp.StatusCode, string(body))
	}

	var result struct {
		Elements []LinkedInPost `json:"elements"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, fmt.Errorf("failed to decode posts: %w", err)
	}

	fmt.Printf("[LinkedIn] ✓ Retrieved %d posts\n", len(result.Elements))
	return result.Elements, nil
}

// CheckNewPost vérifie s'il y a de nouveaux posts depuis une date donnée
func (c *LinkedInConnector) CheckNewPost(personURN string, since time.Time) (bool, *LinkedInPost, error) {
	fmt.Printf("[LinkedIn] Checking for new posts since %s...\n", since.Format(time.RFC3339))

	posts, err := c.GetUserPosts(personURN, 10)
	if err != nil {
		return false, nil, err
	}

	for _, post := range posts {
		if post.CreatedAt.After(since) {
			fmt.Printf("[LinkedIn] ✓ New post found: %s\n", post.ID)
			return true, &post, nil
		}
	}


	return false, nil, nil
}

// ExecuteLinkedInAction exécute une action LinkedIn
func ExecuteLinkedInAction(actionName string, params map[string]interface{}, userID, token string) (bool, error) {
	fmt.Printf("[LinkedIn] Executing action '%s' for user %s\n", actionName, userID)

	oauthToken := &oauth2.Token{
		AccessToken: token,
	}
	connector := NewLinkedInConnector(oauthToken)

	switch actionName {
	case "new_post":
		// Récupérer le profil pour obtenir le personURN
		profile, err := connector.GetProfile()
		if err != nil {
			return false, fmt.Errorf("failed to get profile: %w", err)
		}
		
		personURN := fmt.Sprintf("urn:li:person:%s", profile.Sub)
		
		// Vérifier les nouveaux posts
		since := time.Now().Add(-1 * time.Hour) // Par défaut, dernière heure
		if lastCheck, ok := params["last_check"].(time.Time); ok {
			since = lastCheck
		}
		
		hasNew, _, err := connector.CheckNewPost(personURN, since)
		if err != nil {
			return false, err
		}
		return hasNew, nil

	default:
		return false, fmt.Errorf("unknown action: %s", actionName)
	}
}

// ExecuteLinkedInReaction exécute une réaction LinkedIn
func ExecuteLinkedInReaction(reactionName string, params map[string]interface{}, userID, token string) error {
	fmt.Printf("[LinkedIn] Executing reaction '%s' for user %s\n", reactionName, userID)

	oauthToken := &oauth2.Token{
		AccessToken: token,
	}
	connector := NewLinkedInConnector(oauthToken)

	switch reactionName {
	case "share_post":
		text, ok := params["text"].(string)
		if !ok || text == "" {
			return fmt.Errorf("text parameter is required")
		}

		// Récupérer le profil pour obtenir le personURN
		profile, err := connector.GetProfile()
		if err != nil {
			return fmt.Errorf("failed to get profile: %w", err)
		}
		
		personURN := fmt.Sprintf("urn:li:person:%s", profile.Sub)
		
		_, err = connector.SharePost(text, personURN)
		return err

	case "like_latest_post":
		// Récupérer le profil pour obtenir le personURN
		profile, err := connector.GetProfile()
		if err != nil {
			return fmt.Errorf("failed to get profile: %w", err)
		}
		personURN := fmt.Sprintf("urn:li:person:%s", profile.Sub)
		
		// Récupérer le dernier post
		posts, err := connector.GetUserPosts(personURN, 1)
		if err != nil {
			return fmt.Errorf("failed to get posts: %w", err)
		}
		if len(posts) == 0 {
			return fmt.Errorf("no posts found")
		}
		
		// Liker le dernier post
		return connector.LikePost(posts[0].ID)

	case "comment_on_latest_post":
		comment, ok := params["comment"].(string)
		if !ok || comment == "" {
			return fmt.Errorf("comment parameter is required")
		}
		
		// Récupérer le profil pour obtenir le personURN
		profile, err := connector.GetProfile()
		if err != nil {
			return fmt.Errorf("failed to get profile: %w", err)
		}
		personURN := fmt.Sprintf("urn:li:person:%s", profile.Sub)
		
		// Récupérer le dernier post
		posts, err := connector.GetUserPosts(personURN, 1)
		if err != nil {
			return fmt.Errorf("failed to get posts: %w", err)
		}
		if len(posts) == 0 {
			return fmt.Errorf("no posts found")
		}
		
		// Commenter le dernier post
		return connector.CommentOnPost(posts[0].ID, comment)

	default:
		return fmt.Errorf("unknown reaction: %s", reactionName)
	}
}
