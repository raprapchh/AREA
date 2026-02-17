package connectors

import (
    "bytes"
    "encoding/json"
    "fmt"
    "io"
    "net/http"
    "net/url"
    "strings"
    "time"

    "golang.org/x/oauth2"
)

type GitLabConnector struct {
    client  *http.Client
    apiBase string
}

func NewGitLabConnector(token *oauth2.Token, apiBase string) *GitLabConnector {
    base := strings.TrimRight(apiBase, "/")
    if base == "" { base = "https://gitlab.com/api/v4" }
    return &GitLabConnector{
        client:  oauth2.NewClient(nil, oauth2.StaticTokenSource(token)),
        apiBase: base,
    }
}

func ExecuteGitLabReaction(reactionName string, params map[string]interface{}, token *oauth2.Token, apiBase string) error {
    c := NewGitLabConnector(token, apiBase)
    switch reactionName {
    case "create_issue":
        project, _ := params["project_id"].(string)
        title, _ := params["title"].(string)
        desc, _ := params["description"].(string)
        if strings.TrimSpace(project) == "" { return fmt.Errorf("project_id is required") }
        if strings.TrimSpace(title) == "" { return fmt.Errorf("title is required") }
        return c.createIssue(project, title, desc)
    case "comment_issue":
        project, _ := params["project_id"].(string)
        issueIID, _ := params["issue_iid"].(string)
        note, _ := params["note"].(string)
        if project == "" || issueIID == "" || note == "" { return fmt.Errorf("project_id, issue_iid and note are required") }
        return c.commentIssue(project, issueIID, note)
    default:
        return fmt.Errorf("unknown GitLab reaction: %s", reactionName)
    }
}

func ExecuteGitLabAction(actionName string, params map[string]interface{}, token *oauth2.Token, apiBase string, lastChecked *time.Time) (bool, error) {
    c := NewGitLabConnector(token, apiBase)
    switch actionName {
    case "issue_assigned":
        project, _ := params["project_id"].(string)
        since := time.Now().Add(-5 * time.Minute)
        if lastChecked != nil { since = *lastChecked }
        return c.checkIssueAssigned(project, since)
    default:
        return false, fmt.Errorf("unknown GitLab action: %s", actionName)
    }
}

func (c *GitLabConnector) createIssue(project, title, desc string) error {
    u := fmt.Sprintf("%s/projects/%s/issues", c.apiBase, url.PathEscape(project))
    data := url.Values{}
    data.Set("title", title)
    if strings.TrimSpace(desc) != "" { data.Set("description", desc) }
    req, err := http.NewRequest("POST", u, strings.NewReader(data.Encode()))
    if err != nil { return err }
    req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
    resp, err := c.client.Do(req)
    if err != nil { return err }
    defer resp.Body.Close()
    if resp.StatusCode/100 != 2 {
        b, _ := io.ReadAll(resp.Body)
        return fmt.Errorf("gitlab create issue error: %s - %s", resp.Status, string(b))
    }
    return nil
}

func (c *GitLabConnector) commentIssue(project, issueIID, note string) error {
    u := fmt.Sprintf("%s/projects/%s/issues/%s/notes", c.apiBase, url.PathEscape(project), url.PathEscape(issueIID))
    payload := map[string]string{"body": note}
    body, _ := json.Marshal(payload)
    req, err := http.NewRequest("POST", u, bytes.NewReader(body))
    if err != nil { return err }
    req.Header.Set("Content-Type", "application/json")
    resp, err := c.client.Do(req)
    if err != nil { return err }
    defer resp.Body.Close()
    if resp.StatusCode/100 != 2 {
        b, _ := io.ReadAll(resp.Body)
        return fmt.Errorf("gitlab comment issue error: %s - %s", resp.Status, string(b))
    }
    return nil
}

func (c *GitLabConnector) checkIssueAssigned(project string, since time.Time) (bool, error) {
    v := url.Values{}
    v.Set("scope", "assigned_to_me")
    v.Set("order_by", "created_at")
    v.Set("updated_after", since.UTC().Format(time.RFC3339))
    var u string
    if strings.TrimSpace(project) != "" {
        u = fmt.Sprintf("%s/projects/%s/issues?%s", c.apiBase, url.PathEscape(project), v.Encode())
    } else {
        u = fmt.Sprintf("%s/issues?%s", c.apiBase, v.Encode())
    }
    req, err := http.NewRequest("GET", u, nil)
    if err != nil { return false, err }
    resp, err := c.client.Do(req)
    if err != nil { return false, err }
    defer resp.Body.Close()
    if resp.StatusCode/100 != 2 {
        b, _ := io.ReadAll(resp.Body)
        return false, fmt.Errorf("gitlab list issues error: %s - %s", resp.Status, string(b))
    }
    var arr []map[string]any
    if err := json.NewDecoder(resp.Body).Decode(&arr); err != nil { return false, err }
    return len(arr) > 0, nil
}


