package connectors

import (
    "bytes"
    "encoding/json"
    "fmt"
    "io"
    "net/http"
    "net/url"
    "sort"
    "strings"
    "time"

    "golang.org/x/oauth2"
)

type TrelloConnector struct {
    client  *http.Client
    apiBase string
    key     string
    token   string
}

func NewTrelloConnector(token *oauth2.Token, apiBase string, key string) *TrelloConnector {
    base := strings.TrimRight(apiBase, "/")
    if base == "" {
        base = "https://api.trello.com/1"
    }
    return &TrelloConnector{
        client:  &http.Client{Timeout: 15 * time.Second},
        apiBase: base,
        key:     key,
        token:   token.AccessToken,
    }
}

func (t *TrelloConnector) withAuth(u string) string {
    sep := "?"
    if strings.Contains(u, "?") { sep = "&" }
    return u + sep + "key=" + url.QueryEscape(t.key) + "&token=" + url.QueryEscape(t.token)
}

func ExecuteTrelloAction(actionName string, params map[string]interface{}, token *oauth2.Token, apiBase string, key string, lastChecked *time.Time) (bool, error) {
    conn := NewTrelloConnector(token, apiBase, key)
    switch actionName {
    case "card_created":
        boardID, _ := params["board_id"].(string)
        listID, _ := params["list_id"].(string)
        if strings.TrimSpace(boardID) == "" {
            return false, fmt.Errorf("board_id is required")
        }
        since := time.Now().Add(-5 * time.Minute)
        if lastChecked != nil {
            since = *lastChecked
        }
        lastID, _ := params["last_card_id"].(string)
        ignorePrefix, _ := params["ignore_prefix"].(string)
        if strings.TrimSpace(ignorePrefix) == "" { ignorePrefix = "[AREA]" }
        created, newestID, err := conn.checkNewCard(boardID, listID, since, lastID, ignorePrefix)
        if err != nil { return false, err }
        if created && newestID != "" && params != nil {
            params["last_card_id"] = newestID
        }
        return created, nil
    default:
        return false, fmt.Errorf("unknown Trello action: %s", actionName)
    }
}

func ExecuteTrelloReaction(reactionName string, params map[string]interface{}, token *oauth2.Token, apiBase string, key string) error {
    conn := NewTrelloConnector(token, apiBase, key)
    switch reactionName {
    case "create_card":
        listID, _ := params["list_id"].(string)
        boardID, _ := params["board_id"].(string)
        listName, _ := params["list_name"].(string)
        name, _ := params["name"].(string)
        prefix, _ := params["prefix"].(string)
        if strings.TrimSpace(prefix) == "" { prefix = "[AREA] " }
        if !strings.HasPrefix(name, prefix) { name = prefix + name }
        desc, _ := params["desc"].(string)
        if strings.TrimSpace(listID) == "" {
            if strings.TrimSpace(boardID) == "" {
                return fmt.Errorf("board_id is required when list_id is not provided")
            }
            lists, err := conn.getBoardLists(boardID)
            if err != nil { return err }
            if len(lists) == 0 { return fmt.Errorf("no lists found on board %s", boardID) }
            if strings.TrimSpace(listName) != "" {
                low := strings.ToLower(strings.TrimSpace(listName))
                for _, l := range lists {
                    if strings.ToLower(l.Name) == low { listID = l.ID; break }
                }
            }
            if strings.TrimSpace(listID) == "" {
                // choose first open list, newest first
                sort.Slice(lists, func(i, j int) bool { return lists[i].Pos < lists[j].Pos })
                for _, l := range lists {
                    if !l.Closed { listID = l.ID; break }
                }
                if strings.TrimSpace(listID) == "" { listID = lists[0].ID }
            }
        }
        if strings.TrimSpace(name) == "" { return fmt.Errorf("name is required") }
        return conn.createCard(listID, name, desc)
    case "add_comment":
        cardID, _ := params["card_id"].(string)
        text, _ := params["text"].(string)
        if strings.TrimSpace(cardID) == "" { return fmt.Errorf("card_id is required") }
        if strings.TrimSpace(text) == "" { return fmt.Errorf("text is required") }
        return conn.addComment(cardID, text)
    default:
        return fmt.Errorf("unknown Trello reaction: %s", reactionName)
    }
}

func (t *TrelloConnector) checkNewCard(boardID string, listID string, since time.Time, lastID string, ignorePrefix string) (bool, string, error) {
    u := fmt.Sprintf("%s/boards/%s/cards", t.apiBase, url.PathEscape(boardID))
    q := url.Values{}
    q.Set("fields", "id,dateLastActivity,idList,name")
    q.Set("since", since.UTC().Format(time.RFC3339))
    if strings.TrimSpace(listID) != "" {
        q.Set("idList", listID)
    }
    req, err := http.NewRequest("GET", t.withAuth(u+"?"+q.Encode()), nil)
    if err != nil { return false, "", err }
    resp, err := t.client.Do(req)
    if err != nil { return false, "", err }
    defer resp.Body.Close()
    if resp.StatusCode != http.StatusOK {
        b, _ := io.ReadAll(resp.Body)
        return false, "", fmt.Errorf("trello cards error: %s - %s", resp.Status, string(b))
    }
    var out []struct {
        ID                string    `json:"id"`
        DateLastActivity  time.Time `json:"dateLastActivity"`
        IDList            string    `json:"idList"`
        Name              string    `json:"name"`
    }
    if err := json.NewDecoder(resp.Body).Decode(&out); err != nil { return false, "", err }
    for _, c := range out {
        if c.DateLastActivity.After(since) {
            if listID == "" || c.IDList == listID {
                if lastID != "" && c.ID == lastID { continue }
                if strings.TrimSpace(ignorePrefix) != "" && strings.HasPrefix(c.Name, ignorePrefix) { continue }
                return true, c.ID, nil
            }
        }
    }
    return false, "", nil
}

func (t *TrelloConnector) createCard(listID, name, desc string) error {
    endpoint := fmt.Sprintf("%s/cards", t.apiBase)
    form := url.Values{}
    form.Set("idList", listID)
    form.Set("name", name)
    if strings.TrimSpace(desc) != "" { form.Set("desc", desc) }
    req, err := http.NewRequest("POST", t.withAuth(endpoint), strings.NewReader(form.Encode()))
    if err != nil { return err }
    req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
    resp, err := t.client.Do(req)
    if err != nil { return err }
    defer resp.Body.Close()
    if resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusCreated {
        b, _ := io.ReadAll(resp.Body)
        return fmt.Errorf("trello create card error: %s - %s", resp.Status, string(b))
    }
    return nil
}

func (t *TrelloConnector) addComment(cardID, text string) error {
    endpoint := fmt.Sprintf("%s/cards/%s/actions/comments", t.apiBase, url.PathEscape(cardID))
    payload := map[string]string{"text": text}
    body, _ := json.Marshal(payload)
    req, err := http.NewRequest("POST", t.withAuth(endpoint), bytes.NewReader(body))
    if err != nil { return err }
    req.Header.Set("Content-Type", "application/json")
    resp, err := t.client.Do(req)
    if err != nil { return err }
    defer resp.Body.Close()
    if resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusCreated {
        b, _ := io.ReadAll(resp.Body)
        return fmt.Errorf("trello add comment error: %s - %s", resp.Status, string(b))
    }
    return nil
}

type trelloList struct {
    ID     string  `json:"id"`
    Name   string  `json:"name"`
    Closed bool    `json:"closed"`
    Pos    float64 `json:"pos"`
}

func (t *TrelloConnector) getBoardLists(boardID string) ([]trelloList, error) {
    u := fmt.Sprintf("%s/boards/%s/lists", t.apiBase, url.PathEscape(boardID))
    q := url.Values{}
    q.Set("cards", "none")
    q.Set("filter", "open")
    req, err := http.NewRequest("GET", t.withAuth(u+"?"+q.Encode()), nil)
    if err != nil { return nil, err }
    resp, err := t.client.Do(req)
    if err != nil { return nil, err }
    defer resp.Body.Close()
    if resp.StatusCode != http.StatusOK {
        b, _ := io.ReadAll(resp.Body)
        return nil, fmt.Errorf("trello lists error: %s - %s", resp.Status, string(b))
    }
    var out []trelloList
    if err := json.NewDecoder(resp.Body).Decode(&out); err != nil { return nil, err }
    return out, nil
}
