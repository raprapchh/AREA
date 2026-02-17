package connectors

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"golang.org/x/oauth2"
)

type RedditConnector struct {
	token      *oauth2.Token
	httpClient *http.Client
}

// RedditUser représente les informations d'un utilisateur Reddit
type RedditUser struct {
	Name         string `json:"name"`
	ID           string `json:"id"`
	LinkKarma    int    `json:"link_karma"`
	CommentKarma int    `json:"comment_karma"`
	Created      float64 `json:"created"`
}

// RedditPost représente un post Reddit
type RedditPost struct {
	ID          string  `json:"id"`
	Title       string  `json:"title"`
	Author      string  `json:"author"`
	Subreddit   string  `json:"subreddit"`
	Score       int     `json:"score"`
	URL         string  `json:"url"`
	Selftext    string  `json:"selftext"`
	CreatedUTC  float64 `json:"created_utc"`
	NumComments int     `json:"num_comments"`
	Permalink   string  `json:"permalink"`
}

// RedditComment représente un commentaire Reddit
type RedditComment struct {
	ID         string  `json:"id"`
	Author     string  `json:"author"`
	Body       string  `json:"body"`
	Score      int     `json:"score"`
	CreatedUTC float64 `json:"created_utc"`
	Permalink  string  `json:"permalink"`
}

// RedditMessage représente un message privé Reddit
type RedditMessage struct {
	ID      string  `json:"id"`
	Author  string  `json:"author"`
	Subject string  `json:"subject"`
	Body    string  `json:"body"`
	Created float64 `json:"created"`
	New     bool    `json:"new"`
}

// RedditListingResponse représente la réponse d'une liste Reddit
type RedditListingResponse struct {
	Kind string `json:"kind"`
	Data struct {
		Children []struct {
			Kind string          `json:"kind"`
			Data json.RawMessage `json:"data"`
		} `json:"children"`
		After  string `json:"after"`
		Before string `json:"before"`
	} `json:"data"`
}

// RedditSubmitResponse représente la réponse lors de la soumission d'un post
type RedditSubmitResponse struct {
	JSON struct {
		Errors [][]string `json:"errors"`
		Data   struct {
			URL string `json:"url"`
			ID  string `json:"id"`
		} `json:"data"`
	} `json:"json"`
}

func NewRedditConnector(token *oauth2.Token) *RedditConnector {
	return &RedditConnector{
		token:      token,
		httpClient: oauth2.NewClient(oauth2.NoContext, oauth2.StaticTokenSource(token)),
	}
}

// GetUserInfo récupère les informations de l'utilisateur
func (c *RedditConnector) GetUserInfo() (*RedditUser, error) {
	req, err := http.NewRequest("GET", "https://oauth.reddit.com/api/v1/me", nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}
	req.Header.Set("User-Agent", "AREA/1.0")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to get user info: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("API error (status %d): %s", resp.StatusCode, string(body))
	}

	var user RedditUser
	if err := json.NewDecoder(resp.Body).Decode(&user); err != nil {
		return nil, fmt.Errorf("failed to decode user: %w", err)
	}

	fmt.Printf("[Reddit] ✓ User info retrieved: %s\n", user.Name)
	return &user, nil
}

// GetUserPosts récupère les posts récents de l'utilisateur
func (c *RedditConnector) GetUserPosts(username string, limit int) ([]RedditPost, error) {
	if limit <= 0 {
		limit = 10
	}

	url := fmt.Sprintf("https://oauth.reddit.com/user/%s/submitted?limit=%d", username, limit)
	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}
	req.Header.Set("User-Agent", "AREA/1.0")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to get posts: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("API error (status %d): %s", resp.StatusCode, string(body))
	}

	var listing RedditListingResponse
	if err := json.NewDecoder(resp.Body).Decode(&listing); err != nil {
		return nil, fmt.Errorf("failed to decode listing: %w", err)
	}

	var posts []RedditPost
	for _, child := range listing.Data.Children {
		if child.Kind == "t3" { // t3 = post
			var post RedditPost
			if err := json.Unmarshal(child.Data, &post); err != nil {
				continue
			}
			posts = append(posts, post)
		}
	}

	fmt.Printf("[Reddit] ✓ Retrieved %d posts for user %s\n", len(posts), username)
	return posts, nil
}

// GetSubredditPosts récupère les posts récents d'un subreddit
func (c *RedditConnector) GetSubredditPosts(subreddit string, limit int) ([]RedditPost, error) {
	if limit <= 0 {
		limit = 10
	}

	url := fmt.Sprintf("https://oauth.reddit.com/r/%s/new?limit=%d", subreddit, limit)
	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}
	req.Header.Set("User-Agent", "AREA/1.0")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to get posts: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("API error (status %d): %s", resp.StatusCode, string(body))
	}

	var listing RedditListingResponse
	if err := json.NewDecoder(resp.Body).Decode(&listing); err != nil {
		return nil, fmt.Errorf("failed to decode listing: %w", err)
	}

	var posts []RedditPost
	for _, child := range listing.Data.Children {
		if child.Kind == "t3" {
			var post RedditPost
			if err := json.Unmarshal(child.Data, &post); err != nil {
				continue
			}
			posts = append(posts, post)
		}
	}

	fmt.Printf("[Reddit] ✓ Retrieved %d posts from r/%s\n", len(posts), subreddit)
	return posts, nil
}

// CheckNewPost vérifie s'il y a de nouveaux posts dans un subreddit
func (c *RedditConnector) CheckNewPost(subreddit string, since time.Time) (bool, *RedditPost, error) {
	posts, err := c.GetSubredditPosts(subreddit, 10)
	if err != nil {
		return false, nil, err
	}

	for _, post := range posts {
		postTime := time.Unix(int64(post.CreatedUTC), 0)
		if postTime.After(since) {
			fmt.Printf("[Reddit] ✓ New post found in r/%s: %s\n", subreddit, post.Title)
			return true, &post, nil
		}
	}

	return false, nil, nil
}

// CheckNewComment vérifie s'il y a de nouveaux commentaires de l'utilisateur
func (c *RedditConnector) CheckNewComment(username string, since time.Time) (bool, *RedditComment, error) {
	url := fmt.Sprintf("https://oauth.reddit.com/user/%s/comments?limit=10", username)
	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return false, nil, fmt.Errorf("failed to create request: %w", err)
	}
	req.Header.Set("User-Agent", "AREA/1.0")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return false, nil, fmt.Errorf("failed to get comments: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return false, nil, fmt.Errorf("API error (status %d): %s", resp.StatusCode, string(body))
	}

	var listing RedditListingResponse
	if err := json.NewDecoder(resp.Body).Decode(&listing); err != nil {
		return false, nil, fmt.Errorf("failed to decode listing: %w", err)
	}

	for _, child := range listing.Data.Children {
		if child.Kind == "t1" { // t1 = comment
			var comment RedditComment
			if err := json.Unmarshal(child.Data, &comment); err != nil {
				continue
			}
			commentTime := time.Unix(int64(comment.CreatedUTC), 0)
			if commentTime.After(since) {
				fmt.Printf("[Reddit] ✓ New comment found from %s\n", username)
				return true, &comment, nil
			}
		}
	}

	return false, nil, nil
}

// CheckUpvotesThreshold vérifie si un post a atteint un seuil d'upvotes
func (c *RedditConnector) CheckUpvotesThreshold(username string, threshold int) (bool, *RedditPost, error) {
	posts, err := c.GetUserPosts(username, 10)
	if err != nil {
		return false, nil, err
	}

	for _, post := range posts {
		if post.Score >= threshold {
			fmt.Printf("[Reddit] ✓ Post reached threshold: %s (score: %d)\n", post.Title, post.Score)
			return true, &post, nil
		}
	}

	return false, nil, nil
}

// GetMessages récupère les messages privés
func (c *RedditConnector) GetMessages(limit int) ([]RedditMessage, error) {
	if limit <= 0 {
		limit = 10
	}

	url := fmt.Sprintf("https://oauth.reddit.com/message/inbox?limit=%d", limit)
	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}
	req.Header.Set("User-Agent", "AREA/1.0")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to get messages: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("API error (status %d): %s", resp.StatusCode, string(body))
	}

	var listing RedditListingResponse
	if err := json.NewDecoder(resp.Body).Decode(&listing); err != nil {
		return nil, fmt.Errorf("failed to decode listing: %w", err)
	}

	var messages []RedditMessage
	for _, child := range listing.Data.Children {
		if child.Kind == "t4" { // t4 = message
			var msg RedditMessage
			if err := json.Unmarshal(child.Data, &msg); err != nil {
				continue
			}
			messages = append(messages, msg)
		}
	}

	fmt.Printf("[Reddit] ✓ Retrieved %d messages\n", len(messages))
	return messages, nil
}

// CheckNewMessage vérifie s'il y a de nouveaux messages
func (c *RedditConnector) CheckNewMessage(since time.Time) (bool, *RedditMessage, error) {
	messages, err := c.GetMessages(10)
	if err != nil {
		return false, nil, err
	}

	for _, msg := range messages {
		msgTime := time.Unix(int64(msg.Created), 0)
		if msgTime.After(since) && msg.New {
			fmt.Printf("[Reddit] ✓ New message from %s: %s\n", msg.Author, msg.Subject)
			return true, &msg, nil
		}
	}

	return false, nil, nil
}

// cleanHTML removes HTML tags and entities from text
func cleanHTML(text string) string {
	// Supprimer les balises HTML
	text = strings.ReplaceAll(text, "<p>", "")
	text = strings.ReplaceAll(text, "</p>", "\n")
	text = strings.ReplaceAll(text, "<br>", "\n")
	text = strings.ReplaceAll(text, "<br/>", "\n")
	text = strings.ReplaceAll(text, "<br />", "\n")
	text = strings.ReplaceAll(text, "<ul>", "\n")
	text = strings.ReplaceAll(text, "</ul>", "\n")
	text = strings.ReplaceAll(text, "<li>", "- ")
	text = strings.ReplaceAll(text, "</li>", "\n")
	text = strings.ReplaceAll(text, "<blockquote>", "\n> ")
	text = strings.ReplaceAll(text, "</blockquote>", "\n")
	
	// Supprimer les attributs data-*
	for strings.Contains(text, "<") && strings.Contains(text, ">") {
		start := strings.Index(text, "<")
		end := strings.Index(text[start:], ">")
		if end == -1 {
			break
		}
		text = text[:start] + text[start+end+1:]
	}
	
	// Décoder les entités HTML
	text = strings.ReplaceAll(text, "&nbsp;", " ")
	text = strings.ReplaceAll(text, "&amp;", "&")
	text = strings.ReplaceAll(text, "&lt;", "<")
	text = strings.ReplaceAll(text, "&gt;", ">")
	text = strings.ReplaceAll(text, "&quot;", "\"")
	
	// Nettoyer les lignes vides multiples
	for strings.Contains(text, "\n\n\n") {
		text = strings.ReplaceAll(text, "\n\n\n", "\n\n")
	}
	
	return strings.TrimSpace(text)
}

// SubmitPost publie un nouveau post
func (c *RedditConnector) SubmitPost(subreddit, title, text string) (string, error) {
	// Nettoyer le HTML du texte
	text = cleanHTML(text)
	
	fmt.Printf("[Reddit] Submitting post to r/%s: %s\n", subreddit, title)

	formData := url.Values{}
	formData.Set("sr", subreddit)
	formData.Set("kind", "self")
	formData.Set("title", title)
	formData.Set("text", text)
	formData.Set("api_type", "json")

	req, err := http.NewRequest("POST", "https://oauth.reddit.com/api/submit", strings.NewReader(formData.Encode()))
	if err != nil {
		return "", fmt.Errorf("failed to create request: %w", err)
	}
	req.Header.Set("User-Agent", "AREA/1.0")
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return "", fmt.Errorf("failed to submit post: %w", err)
	}
	defer resp.Body.Close()

	body, _ := io.ReadAll(resp.Body)
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("API error (status %d): %s", resp.StatusCode, string(body))
	}

	var submitResp RedditSubmitResponse
	if err := json.Unmarshal(body, &submitResp); err != nil {
		return "", fmt.Errorf("failed to decode response: %w", err)
	}

	if len(submitResp.JSON.Errors) > 0 {
		return "", fmt.Errorf("Reddit API error: %v", submitResp.JSON.Errors)
	}

	fmt.Printf("[Reddit] ✓ Post submitted successfully: %s\n", submitResp.JSON.Data.URL)
	return submitResp.JSON.Data.ID, nil
}

// SubmitComment publie un commentaire sur un post
func (c *RedditConnector) SubmitComment(postID, text string) (string, error) {
	// Nettoyer le HTML du texte
	text = cleanHTML(text)
	
	fmt.Printf("[Reddit] Submitting comment on post %s\n", postID)

	// Le postID doit être au format t3_xxxxx
	fullname := postID
	if !strings.HasPrefix(postID, "t3_") {
		fullname = "t3_" + postID
	}

	formData := url.Values{}
	formData.Set("thing_id", fullname)
	formData.Set("text", text)
	formData.Set("api_type", "json")

	req, err := http.NewRequest("POST", "https://oauth.reddit.com/api/comment", strings.NewReader(formData.Encode()))
	if err != nil {
		return "", fmt.Errorf("failed to create request: %w", err)
	}
	req.Header.Set("User-Agent", "AREA/1.0")
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return "", fmt.Errorf("failed to submit comment: %w", err)
	}
	defer resp.Body.Close()

	body, _ := io.ReadAll(resp.Body)
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("API error (status %d): %s", resp.StatusCode, string(body))
	}

	var result map[string]interface{}
	if err := json.Unmarshal(body, &result); err != nil {
		return "", fmt.Errorf("failed to decode response: %w", err)
	}

	fmt.Printf("[Reddit] ✓ Comment submitted successfully\n")
	return "", nil
}

// UpvotePost upvote un post
func (c *RedditConnector) UpvotePost(postID string) error {
	fmt.Printf("[Reddit] Upvoting post %s\n", postID)

	// Le postID doit être au format t3_xxxxx
	fullname := postID
	if !strings.HasPrefix(postID, "t3_") {
		fullname = "t3_" + postID
	}

	formData := url.Values{}
	formData.Set("id", fullname)
	formData.Set("dir", "1") // 1 = upvote, -1 = downvote, 0 = remove vote

	req, err := http.NewRequest("POST", "https://oauth.reddit.com/api/vote", strings.NewReader(formData.Encode()))
	if err != nil {
		return fmt.Errorf("failed to create request: %w", err)
	}
	req.Header.Set("User-Agent", "AREA/1.0")
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("failed to upvote: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("API error (status %d): %s", resp.StatusCode, string(body))
	}

	fmt.Printf("[Reddit] ✓ Post upvoted successfully\n")
	return nil
}

// SendMessage envoie un message privé
func (c *RedditConnector) SendMessage(to, subject, text string) error {
	fmt.Printf("[Reddit] Sending message to %s: %s\n", to, subject)

	formData := url.Values{}
	formData.Set("to", to)
	formData.Set("subject", subject)
	formData.Set("text", text)
	formData.Set("api_type", "json")

	req, err := http.NewRequest("POST", "https://oauth.reddit.com/api/compose", strings.NewReader(formData.Encode()))
	if err != nil {
		return fmt.Errorf("failed to create request: %w", err)
	}
	req.Header.Set("User-Agent", "AREA/1.0")
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("failed to send message: %w", err)
	}
	defer resp.Body.Close()

	body, _ := io.ReadAll(resp.Body)
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("API error (status %d): %s", resp.StatusCode, string(body))
	}

	var result map[string]interface{}
	if err := json.Unmarshal(body, &result); err != nil {
		return fmt.Errorf("failed to decode response: %w", err)
	}

	fmt.Printf("[Reddit] ✓ Message sent successfully\n")
	return nil
}

// ExecuteRedditAction exécute une action Reddit
func ExecuteRedditAction(actionName string, params map[string]interface{}, userID, token string) (bool, error) {
	oauthToken := &oauth2.Token{AccessToken: token}
	connector := NewRedditConnector(oauthToken)

	user, err := connector.GetUserInfo()
	if err != nil {
		return false, fmt.Errorf("failed to get user info: %w", err)
	}

	switch actionName {
	case "new_post":
		subreddit, _ := params["subreddit"].(string)
		if subreddit == "" {
			return false, fmt.Errorf("subreddit parameter is required")
		}
		
		// Récupérer le last_check depuis les params ou utiliser maintenant - 30 secondes
		var since time.Time
		if lastCheck, ok := params["last_check"].(float64); ok {
			since = time.Unix(int64(lastCheck), 0)
		} else {
			since = time.Now().Add(-30 * time.Second)
		}
		
		triggered, _, err := connector.CheckNewPost(subreddit, since)
		return triggered, err

	case "new_comment":
		var since time.Time
		if lastCheck, ok := params["last_check"].(float64); ok {
			since = time.Unix(int64(lastCheck), 0)
		} else {
			since = time.Now().Add(-30 * time.Second)
		}
		
		triggered, _, err := connector.CheckNewComment(user.Name, since)
		return triggered, err

	case "upvotes_threshold":
		threshold, ok := params["threshold"].(float64)
		if !ok {
			return false, fmt.Errorf("threshold parameter is required")
		}
		
		triggered, _, err := connector.CheckUpvotesThreshold(user.Name, int(threshold))
		return triggered, err

	case "new_message":
		var since time.Time
		if lastCheck, ok := params["last_check"].(float64); ok {
			since = time.Unix(int64(lastCheck), 0)
		} else {
			since = time.Now().Add(-30 * time.Second)
		}
		
		triggered, _, err := connector.CheckNewMessage(since)
		return triggered, err

	default:
		return false, fmt.Errorf("unknown action: %s", actionName)
	}
}

// ExecuteRedditReaction exécute une réaction Reddit
func ExecuteRedditReaction(reactionName string, params map[string]interface{}, userID, token string, actionData interface{}) error {
	oauthToken := &oauth2.Token{AccessToken: token}
	connector := NewRedditConnector(oauthToken)

	switch reactionName {
	case "submit_post":
		subreddit, _ := params["subreddit"].(string)
		title, _ := params["title"].(string)
		text, _ := params["text"].(string)
		
		if subreddit == "" || title == "" {
			return fmt.Errorf("subreddit and title parameters are required")
		}
		
		_, err := connector.SubmitPost(subreddit, title, text)
		return err

	case "submit_comment":
		postID, _ := params["post_id"].(string)
		text, _ := params["text"].(string)
		
		if postID == "" || text == "" {
			return fmt.Errorf("post_id and text parameters are required")
		}
		
		_, err := connector.SubmitComment(postID, text)
		return err

	case "upvote_post":
		postID, _ := params["post_id"].(string)
		
		if postID == "" {
			return fmt.Errorf("post_id parameter is required")
		}
		
		return connector.UpvotePost(postID)

	case "send_message":
		to, _ := params["to"].(string)
		subject, _ := params["subject"].(string)
		text, _ := params["text"].(string)
		
		if to == "" || subject == "" || text == "" {
			return fmt.Errorf("to, subject and text parameters are required")
		}
		
		return connector.SendMessage(to, subject, text)

	case "get_user_info":
		_, err := connector.GetUserInfo()
		return err

	default:
		return fmt.Errorf("unknown reaction: %s", reactionName)
	}
}
