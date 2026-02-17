package connectors

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"strings"
	"time"

	"golang.org/x/oauth2"
)

type GitHubConnector struct {
	client *http.Client
	token  *oauth2.Token
}

func NewGitHubConnector(token *oauth2.Token) *GitHubConnector {
	ctx := context.Background()
	client := oauth2.NewClient(ctx, oauth2.StaticTokenSource(token))

	return &GitHubConnector{
		client: client,
		token:  token,
	}
}

type GitHubIssue struct {
	ID        int64     `json:"id"`
	Number    int       `json:"number"`
	Title     string    `json:"title"`
	Body      string    `json:"body"`
	State     string    `json:"state"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
	HTMLURL   string    `json:"html_url"`
	User      struct {
		Login string `json:"login"`
	} `json:"user"`
}

type GitHubPullRequest struct {
	ID        int64     `json:"id"`
	Number    int       `json:"number"`
	Title     string    `json:"title"`
	Body      string    `json:"body"`
	State     string    `json:"state"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
	HTMLURL   string    `json:"html_url"`
	User      struct {
		Login string `json:"login"`
	} `json:"user"`
	Head      struct {
		Ref string `json:"ref"`
	} `json:"head"`
	Base      struct {
		Ref string `json:"ref"`
	} `json:"base"`
}

type GitHubStargazer struct {
	User struct {
		Login string `json:"login"`
	} `json:"user"`
	StarredAt time.Time `json:"starred_at"`
}

type GitHubCommit struct {
	SHA    string `json:"sha"`
	Commit struct {
		Message string `json:"message"`
		Author  struct {
			Name  string    `json:"name"`
			Email string    `json:"email"`
			Date  time.Time `json:"date"`
		} `json:"author"`
	} `json:"commit"`
	HTMLURL string `json:"html_url"`
}

// CheckNewIssue checks if there's a new issue in the repository
func (g *GitHubConnector) CheckNewIssue(owner, repo string, since time.Time) (*GitHubIssue, error) {
	url := fmt.Sprintf("https://api.github.com/repos/%s/%s/issues?state=open&sort=created&direction=desc&per_page=1", owner, repo)
	log.Printf("[GitHub] Checking for new issues in %s/%s since %s", owner, repo, since.Format(time.RFC3339))

	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %v", err)
	}

	resp, err := g.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to get issues: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("GitHub API error: %s - %s", resp.Status, string(body))
	}

	var issues []GitHubIssue
	if err := json.NewDecoder(resp.Body).Decode(&issues); err != nil {
		return nil, fmt.Errorf("failed to decode response: %v", err)
	}

	if len(issues) == 0 {
		log.Printf("[GitHub] No issues found in %s/%s", owner, repo)
		return nil, nil
	}

	issue := issues[0]
	log.Printf("[GitHub] Latest issue #%d created at %s (checking against %s)", issue.Number, issue.CreatedAt.Format(time.RFC3339), since.Format(time.RFC3339))
	// Check if issue was created after the 'since' time
	if issue.CreatedAt.After(since) {
		log.Printf("[GitHub] ✓ New issue detected: #%d - %s", issue.Number, issue.Title)
		return &issue, nil
	}

	log.Printf("[GitHub] ✗ Issue #%d is too old (created before last check)", issue.Number)
	return nil, nil
}

// CheckNewPullRequest checks if there's a new pull request in the repository
func (g *GitHubConnector) CheckNewPullRequest(owner, repo string, since time.Time) (*GitHubPullRequest, error) {
	url := fmt.Sprintf("https://api.github.com/repos/%s/%s/pulls?state=open&sort=created&direction=desc&per_page=1", owner, repo)

	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %v", err)
	}

	resp, err := g.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to get pull requests: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("GitHub API error: %s - %s", resp.Status, string(body))
	}

	var prs []GitHubPullRequest
	if err := json.NewDecoder(resp.Body).Decode(&prs); err != nil {
		return nil, fmt.Errorf("failed to decode response: %v", err)
	}

	if len(prs) == 0 {
		return nil, nil
	}

	pr := prs[0]
	// Check if PR was created after the 'since' time
	if pr.CreatedAt.After(since) {
		return &pr, nil
	}

	return nil, nil
}

// CreateIssue creates a new issue in the repository
func (g *GitHubConnector) CreateIssue(owner, repo, title, body string) (*GitHubIssue, error) {
	url := fmt.Sprintf("https://api.github.com/repos/%s/%s/issues", owner, repo)

	payload := map[string]string{
		"title": title,
		"body":  body,
	}

	jsonData, err := json.Marshal(payload)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal payload: %v", err)
	}

	req, err := http.NewRequest("POST", url, strings.NewReader(string(jsonData)))
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %v", err)
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := g.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to create issue: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusCreated {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("GitHub API error: %s - %s", resp.Status, string(body))
	}

	var issue GitHubIssue
	if err := json.NewDecoder(resp.Body).Decode(&issue); err != nil {
		return nil, fmt.Errorf("failed to decode response: %v", err)
	}

	return &issue, nil
}

// CheckNewStar checks if there's a new star on the repository
func (g *GitHubConnector) CheckNewStar(owner, repo string, since time.Time) (*GitHubStargazer, error) {
	// Fetch recent stars (up to 30) to find the most recent one
	url := fmt.Sprintf("https://api.github.com/repos/%s/%s/stargazers?per_page=30", owner, repo)

	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %v", err)
	}
	// Required header to get starred_at timestamp
	req.Header.Set("Accept", "application/vnd.github.v3.star+json")

	resp, err := g.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to get stargazers: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("GitHub API error: %s - %s", resp.Status, string(body))
	}

	var stargazers []GitHubStargazer
	if err := json.NewDecoder(resp.Body).Decode(&stargazers); err != nil {
		return nil, fmt.Errorf("failed to decode response: %v", err)
	}

	if len(stargazers) == 0 {
		return nil, nil
	}

	// Find the most recent star (stargazers are returned in chronological order)
	var mostRecentStar *GitHubStargazer
	for i := range stargazers {
		if mostRecentStar == nil || stargazers[i].StarredAt.After(mostRecentStar.StarredAt) {
			mostRecentStar = &stargazers[i]
		}
	}

	// Check if the most recent star was added after the 'since' time
	if mostRecentStar.StarredAt.After(since) {
		return mostRecentStar, nil
	}
	return nil, nil
}

// CheckNewCommit checks if there's a new commit on a branch
func (g *GitHubConnector) CheckNewCommit(owner, repo, branch string, since time.Time) (*GitHubCommit, error) {
	url := fmt.Sprintf("https://api.github.com/repos/%s/%s/commits?sha=%s&per_page=1", owner, repo, branch)

	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %v", err)
	}

	resp, err := g.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to get commits: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("GitHub API error: %s - %s", resp.Status, string(body))
	}

	var commits []GitHubCommit
	if err := json.NewDecoder(resp.Body).Decode(&commits); err != nil {
		return nil, fmt.Errorf("failed to decode response: %v", err)
	}

	if len(commits) == 0 {
		return nil, nil
	}

	commit := commits[0]
	// Check if commit was created after the 'since' time
	if commit.Commit.Author.Date.After(since) {
		return &commit, nil
	}

	return nil, nil
}

// CommentOnIssue adds a comment to an issue
func (g *GitHubConnector) CommentOnIssue(owner, repo string, issueNumber int, comment string) error {
	url := fmt.Sprintf("https://api.github.com/repos/%s/%s/issues/%d/comments", owner, repo, issueNumber)

	payload := map[string]string{
		"body": comment,
	}

	jsonData, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("failed to marshal payload: %v", err)
	}

	req, err := http.NewRequest("POST", url, strings.NewReader(string(jsonData)))
	if err != nil {
		return fmt.Errorf("failed to create request: %v", err)
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := g.client.Do(req)
	if err != nil {
		return fmt.Errorf("failed to comment on issue: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusCreated {
		body, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("GitHub API error: %s - %s", resp.Status, string(body))
	}

	return nil
}

// CreatePullRequest creates a new pull request in the repository
func (g *GitHubConnector) CreatePullRequest(owner, repo, title, body, head, base string) (*GitHubPullRequest, error) {
	url := fmt.Sprintf("https://api.github.com/repos/%s/%s/pulls", owner, repo)

	payload := map[string]string{
		"title": title,
		"body":  body,
		"head":  head,
		"base":  base,
	}

	jsonData, err := json.Marshal(payload)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal payload: %v", err)
	}

	req, err := http.NewRequest("POST", url, strings.NewReader(string(jsonData)))
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %v", err)
	}

	resp, err := g.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to create pull request: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusCreated {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("GitHub API error: %s - %s", resp.Status, string(body))
	}

	var pr GitHubPullRequest
	if err := json.NewDecoder(resp.Body).Decode(&pr); err != nil {
		return nil, fmt.Errorf("failed to decode response: %v", err)
	}

	return &pr, nil
}

// AddLabelToIssue adds a label to an issue
func (g *GitHubConnector) AddLabelToIssue(owner, repo string, issueNumber int, label string) error {
	url := fmt.Sprintf("https://api.github.com/repos/%s/%s/issues/%d/labels", owner, repo, issueNumber)

	payload := map[string][]string{
		"labels": {label},
	}

	jsonData, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("failed to marshal payload: %v", err)
	}

    req, err := http.NewRequest("POST", url, strings.NewReader(string(jsonData)))
    if err != nil {
        return fmt.Errorf("failed to create request: %v", err)
    }
    // GitHub REST v3 requires this Accept header for some endpoints
    req.Header.Set("Accept", "application/vnd.github+json")
    req.Header.Set("Content-Type", "application/json")

	resp, err := g.client.Do(req)
	if err != nil {
		return fmt.Errorf("failed to add label: %v", err)
	}
	defer resp.Body.Close()

    if resp.StatusCode != http.StatusOK {
        body, _ := io.ReadAll(resp.Body)
        return fmt.Errorf("GitHub API error: %s - %s", resp.Status, string(body))
    }

	return nil
}

// Action parameters
type GitHubActionParams struct {
	Owner string `json:"owner"`
	Repo  string `json:"repo"`
}

// Reaction parameters
type GitHubCreateIssueParams struct {
	Owner string `json:"owner"`
	Repo  string `json:"repo"`
	Title string `json:"title"`
	Body  string `json:"body"`
}

type GitHubCommentParams struct {
	Owner       string `json:"owner"`
	Repo        string `json:"repo"`
	IssueNumber int    `json:"issue_number"`
	Comment     string `json:"comment"`
}

type GitHubCreatePRParams struct {
	Owner string `json:"owner"`
	Repo  string `json:"repo"`
	Title string `json:"title"`
	Body  string `json:"body"`
	Head  string `json:"head"`
	Base  string `json:"base"`
}

type GitHubAddLabelParams struct {
	Owner       string `json:"owner"`
	Repo        string `json:"repo"`
	IssueNumber int    `json:"issue_number"`
	Label       string `json:"label"`
}

type GitHubCommitActionParams struct {
	Owner  string `json:"owner"`
	Repo   string `json:"repo"`
	Branch string `json:"branch"`
}

// ExecuteGitHubAction executes a GitHub action
func ExecuteGitHubAction(actionName string, params map[string]interface{}, userID string, token *oauth2.Token) (bool, error) {
	connector := NewGitHubConnector(token)

	owner, ok := params["owner"].(string)
	if !ok || owner == "" {
		return false, fmt.Errorf("owner is required")
	}

	repo, ok := params["repo"].(string)
	if !ok || repo == "" {
		return false, fmt.Errorf("repo is required")
	}

	// Get the last check time (default to 1 minute ago)
	since := time.Now().Add(-1 * time.Minute)
	if lastCheck, ok := params["last_check"].(time.Time); ok {
		since = lastCheck
	}

	switch actionName {
	case "new_issue":
		issue, err := connector.CheckNewIssue(owner, repo, since)
		if err != nil {
			return false, fmt.Errorf("failed to check new issue: %v", err)
		}
		return issue != nil, nil

	case "new_pull_request":
		pr, err := connector.CheckNewPullRequest(owner, repo, since)
		if err != nil {
			return false, fmt.Errorf("failed to check new pull request: %v", err)
		}
		return pr != nil, nil

	case "new_star":
		star, err := connector.CheckNewStar(owner, repo, since)
		if err != nil {
			return false, fmt.Errorf("failed to check new star: %v", err)
		}
		return star != nil, nil

	case "new_commit":
		branch, ok := params["branch"].(string)
		if !ok || branch == "" {
			branch = "main" // Default to main branch
		}
		commit, err := connector.CheckNewCommit(owner, repo, branch, since)
		if err != nil {
			return false, fmt.Errorf("failed to check new commit: %v", err)
		}
		return commit != nil, nil

	default:
		return false, fmt.Errorf("unknown action: %s", actionName)
	}
}

// ExecuteGitHubReaction executes a GitHub reaction
func ExecuteGitHubReaction(reactionName string, params map[string]interface{}, userID string, token *oauth2.Token) error {
	connector := NewGitHubConnector(token)

	owner, ok := params["owner"].(string)
	if !ok || owner == "" {
		return fmt.Errorf("owner is required")
	}

	repo, ok := params["repo"].(string)
	if !ok || repo == "" {
		return fmt.Errorf("repo is required")
	}

	switch reactionName {
	case "create_issue":
		title, ok := params["title"].(string)
		if !ok || title == "" {
			return fmt.Errorf("title is required")
		}

		body, _ := params["body"].(string)

		_, err := connector.CreateIssue(owner, repo, title, body)
		if err != nil {
			return fmt.Errorf("failed to create issue: %v", err)
		}
		return nil

	case "comment_on_issue":
		issueNumber, ok := params["issue_number"].(float64)
		if !ok {
			return fmt.Errorf("issue_number is required")
		}

		comment, ok := params["comment"].(string)
		if !ok || comment == "" {
			return fmt.Errorf("comment is required")
		}

		err := connector.CommentOnIssue(owner, repo, int(issueNumber), comment)
		if err != nil {
			return fmt.Errorf("failed to comment on issue: %v", err)
		}
		return nil

	case "create_pull_request":
		title, ok := params["title"].(string)
		if !ok || title == "" {
			return fmt.Errorf("title is required")
		}

		head, ok := params["head"].(string)
		if !ok || head == "" {
			return fmt.Errorf("head branch is required")
		}

		base, ok := params["base"].(string)
		if !ok || base == "" {
			base = "main" // Default to main branch
		}

		body, _ := params["body"].(string)

		_, err := connector.CreatePullRequest(owner, repo, title, body, head, base)
		if err != nil {
			return fmt.Errorf("failed to create pull request: %v", err)
		}
		return nil

	case "add_label_to_issue":
		issueNumber, ok := params["issue_number"].(float64)
		if !ok {
			return fmt.Errorf("issue_number is required")
		}

		label, ok := params["label"].(string)
		if !ok || label == "" {
			return fmt.Errorf("label is required")
		}

		err := connector.AddLabelToIssue(owner, repo, int(issueNumber), label)
		if err != nil {
			return fmt.Errorf("failed to add label to issue: %v", err)
		}
		return nil

	default:
		return fmt.Errorf("unknown reaction: %s", reactionName)
	}
}
