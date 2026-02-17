package connectors

import (
    "bytes"
    "context"
    "encoding/json"
    "fmt"
    "io"
    "net/http"
    "net/url"
    "time"

    "golang.org/x/oauth2"
)

type XConnector struct {
    client  *http.Client
    apiBase string
}

func NewXConnector(token *oauth2.Token, apiBase string) *XConnector {
    httpClient := oauth2.NewClient(context.Background(), oauth2.StaticTokenSource(token))
    return &XConnector{client: httpClient, apiBase: apiBase}
}

type xUser struct {
    ID       string `json:"id"`
    Name     string `json:"name"`
    Username string `json:"username"`
}

func (x *XConnector) getMe() (*xUser, error) {
    req, err := http.NewRequest("GET", x.apiBase+"/users/me", nil)
    if err != nil { return nil, err }
    resp, err := x.client.Do(req)
    if err != nil { return nil, err }
    defer resp.Body.Close()
    if resp.StatusCode != http.StatusOK {
        b, _ := io.ReadAll(resp.Body)
        return nil, fmt.Errorf("X getMe error: %s - %s", resp.Status, string(b))
    }
    var out struct{ Data xUser `json:"data"` }
    if err := json.NewDecoder(resp.Body).Decode(&out); err != nil { return nil, err }
    return &out.Data, nil
}

type xTweet struct {
    ID        string    `json:"id"`
    Text      string    `json:"text"`
    AuthorID  string    `json:"author_id"`
    CreatedAt time.Time `json:"created_at"`
}

func (x *XConnector) hasNewMention(since *time.Time) (bool, error) {
    me, err := x.getMe()
    if err != nil { return false, err }
    u, _ := url.Parse(x.apiBase + "/users/" + me.ID + "/mentions")
    q := u.Query()
    q.Set("max_results", "5")
    q.Set("tweet.fields", "created_at,author_id")
    if since != nil && !since.IsZero() {
        q.Set("start_time", since.UTC().Format(time.RFC3339))
    }
    u.RawQuery = q.Encode()
    req, err := http.NewRequest("GET", u.String(), nil)
    if err != nil { return false, err }
    resp, err := x.client.Do(req)
    if err != nil { return false, err }
    defer resp.Body.Close()
    if resp.StatusCode != http.StatusOK {
        b, _ := io.ReadAll(resp.Body)
        return false, fmt.Errorf("X mentions error: %s - %s", resp.Status, string(b))
    }
    var out struct{ Data []xTweet `json:"data"` }
    if err := json.NewDecoder(resp.Body).Decode(&out); err != nil { return false, err }
    if len(out.Data) == 0 { return false, nil }
    if since == nil || since.IsZero() { return true, nil }
    for _, t := range out.Data {
        if t.CreatedAt.After(*since) { return true, nil }
    }
    return false, nil
}

func (x *XConnector) postTweet(text string) error {
    payload := map[string]string{"text": text}
    body, _ := json.Marshal(payload)
    req, err := http.NewRequest("POST", x.apiBase+"/tweets", bytes.NewReader(body))
    if err != nil { return err }
    req.Header.Set("Content-Type", "application/json")
    resp, err := x.client.Do(req)
    if err != nil { return err }
    defer resp.Body.Close()
    if resp.StatusCode != http.StatusCreated {
        b, _ := io.ReadAll(resp.Body)
        return fmt.Errorf("X post tweet error: %s - %s", resp.Status, string(b))
    }
    return nil
}

func ExecuteXAction(actionName string, params map[string]interface{}, token *oauth2.Token, apiBase string, lastCheck *time.Time) (bool, error) {
    connector := NewXConnector(token, apiBase)
    switch actionName {
    case "new_mention":
        return connector.hasNewMention(lastCheck)
    case "new_event":
        return connector.hasNewMention(lastCheck)
    default:
        return false, fmt.Errorf("unknown X action: %s", actionName)
    }
}

func ExecuteXReaction(reactionName string, params map[string]interface{}, token *oauth2.Token, apiBase string) error {
    connector := NewXConnector(token, apiBase)
    switch reactionName {
    case "post_tweet":
        text, _ := params["text"].(string)
        if text == "" { return fmt.Errorf("text parameter required") }
        return connector.postTweet(text)
    case "send_message": // backward compatibility with older seed
        text, _ := params["message"].(string)
        if text == "" { return fmt.Errorf("message parameter required") }
        return connector.postTweet(text)
    default:
        return fmt.Errorf("unknown X reaction: %s", reactionName)
    }
}


