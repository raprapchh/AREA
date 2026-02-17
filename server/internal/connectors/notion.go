package connectors

import (
    "bytes"
    "encoding/json"
    "fmt"
    "io"
    "net/http"
    "strings"
    "time"

    "golang.org/x/oauth2"
)

type NotionConnector struct {
    client  *http.Client
    apiBase string
    version string
}

func NewNotionConnector(token *oauth2.Token, apiBase, version string) *NotionConnector {
    httpClient := oauth2.NewClient(nil, oauth2.StaticTokenSource(token))
    return &NotionConnector{client: httpClient, apiBase: apiBase, version: version}
}

// new_page_in_database action
func (n *NotionConnector) HasNewPageInDatabase(databaseID string, since *time.Time) (bool, error) {
    if databaseID == "" { return false, fmt.Errorf("database_id required") }
    body := map[string]any{}
    if since != nil && !since.IsZero() {
        body["filter"] = map[string]any{
            "timestamp": "created_time",
            "created_time": map[string]string{
                "on_or_after": since.UTC().Format(time.RFC3339),
            },
        }
    }
    payload, _ := json.Marshal(body)
    url := fmt.Sprintf("%s/databases/%s/query", n.apiBase, databaseID)
    req, err := http.NewRequest("POST", url, bytes.NewReader(payload))
    if err != nil { return false, err }
    req.Header.Set("Content-Type", "application/json")
    req.Header.Set("Notion-Version", n.version)
    resp, err := n.client.Do(req)
    if err != nil { return false, err }
    defer resp.Body.Close()
    if resp.StatusCode != http.StatusOK {
        b, _ := io.ReadAll(resp.Body)
        return false, fmt.Errorf("notion query error: %s - %s", resp.Status, string(b))
    }
    var out struct { Results []struct { CreatedTime time.Time `json:"created_time"` } `json:"results"` }
    if err := json.NewDecoder(resp.Body).Decode(&out); err != nil { return false, err }
    if len(out.Results) == 0 { return false, nil }
    if since == nil || since.IsZero() { return true, nil }
    for _, r := range out.Results {
        if r.CreatedTime.After(*since) { return true, nil }
    }
    return false, nil
}

func (n *NotionConnector) HasUpdatedPageInDatabase(databaseID string, since *time.Time) (bool, error) {
    if databaseID == "" { return false, fmt.Errorf("database_id required") }
    body := map[string]any{}
    if since != nil && !since.IsZero() {
        body["filter"] = map[string]any{
            "timestamp": "last_edited_time",
            "last_edited_time": map[string]string{
                "on_or_after": since.UTC().Format(time.RFC3339),
            },
        }
    }
    payload, _ := json.Marshal(body)
    url := fmt.Sprintf("%s/databases/%s/query", n.apiBase, databaseID)
    req, err := http.NewRequest("POST", url, bytes.NewReader(payload))
    if err != nil { return false, err }
    req.Header.Set("Content-Type", "application/json")
    req.Header.Set("Notion-Version", n.version)
    resp, err := n.client.Do(req)
    if err != nil { return false, err }
    defer resp.Body.Close()
    if resp.StatusCode != http.StatusOK {
        b, _ := io.ReadAll(resp.Body)
        return false, fmt.Errorf("notion query (updated) error: %s - %s", resp.Status, string(b))
    }
    var out struct { Results []struct { LastEditedTime time.Time `json:"last_edited_time"` } `json:"results"` }
    if err := json.NewDecoder(resp.Body).Decode(&out); err != nil { return false, err }
    if len(out.Results) == 0 { return false, nil }
    if since == nil || since.IsZero() { return true, nil }
    for _, r := range out.Results {
        if r.LastEditedTime.After(*since) { return true, nil }
    }
    return false, nil
}

func (n *NotionConnector) CreatePage(databaseID, titleProperty, title, content string) error {
    if databaseID == "" { return fmt.Errorf("database_id required") }
    if titleProperty == "" {
        if tp, err := n.getDatabaseTitlePropertyName(databaseID); err == nil && tp != "" {
            titleProperty = tp
        } else {
            titleProperty = "Name"
        }
    }
    props := map[string]any{
        titleProperty: map[string]any{
            "title": []map[string]any{{"text": map[string]any{"content": title}}},
        },
    }
    request := map[string]any{
        "parent": map[string]string{"database_id": databaseID},
        "properties": props,
    }
    if content != "" {
        request["children"] = []map[string]any{
            {"object":"block","type":"paragraph","paragraph": map[string]any{"rich_text": []map[string]any{{"type":"text","text": map[string]any{"content": content}}}}},
        }
    }
    payload, _ := json.Marshal(request)
    req, err := http.NewRequest("POST", n.apiBase+"/pages", bytes.NewReader(payload))
    if err != nil { return err }
    req.Header.Set("Content-Type", "application/json")
    req.Header.Set("Notion-Version", n.version)
    resp, err := n.client.Do(req)
    if err != nil { return err }
    defer resp.Body.Close()
    if resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusCreated {
        b, _ := io.ReadAll(resp.Body)
        return fmt.Errorf("notion create page error: %s - %s", resp.Status, string(b))
    }
    return nil
}

func (n *NotionConnector) getDatabaseTitlePropertyName(databaseID string) (string, error) {
    req, err := http.NewRequest("GET", fmt.Sprintf("%s/databases/%s", n.apiBase, databaseID), nil)
    if err != nil { return "", err }
    req.Header.Set("Notion-Version", n.version)
    resp, err := n.client.Do(req)
    if err != nil { return "", err }
    defer resp.Body.Close()
    if resp.StatusCode != http.StatusOK {
        b, _ := io.ReadAll(resp.Body)
        return "", fmt.Errorf("notion get database error: %s - %s", resp.Status, string(b))
    }
    var out struct{ Properties map[string]json.RawMessage `json:"properties"` }
    if err := json.NewDecoder(resp.Body).Decode(&out); err != nil { return "", err }
    for name, raw := range out.Properties {
        var pm map[string]any
        if err := json.Unmarshal(raw, &pm); err == nil {
            if _, ok := pm["title"]; ok {
                return name, nil
            }
        }
    }
    return "", nil
}

func (n *NotionConnector) UpdatePageProperty(pageID, propertyName, value string) error {
    if pageID == "" { return fmt.Errorf("page_id required") }
    if propertyName == "" { return fmt.Errorf("property_name required") }
    var propValue map[string]any
    if propertyName == "Name" {
        propValue = map[string]any{"title": []map[string]any{{"text": map[string]any{"content": value}}}}
    } else {
        propValue = map[string]any{"rich_text": []map[string]any{{"type":"text","text": map[string]any{"content": value}}}}
    }
    body := map[string]any{
        "properties": map[string]any{propertyName: propValue},
    }
    payload, _ := json.Marshal(body)
    req, err := http.NewRequest("PATCH", fmt.Sprintf("%s/pages/%s", n.apiBase, pageID), bytes.NewReader(payload))
    if err != nil { return err }
    req.Header.Set("Content-Type", "application/json")
    req.Header.Set("Notion-Version", n.version)
    resp, err := n.client.Do(req)
    if err != nil { return err }
    defer resp.Body.Close()
    if resp.StatusCode != http.StatusOK {
        b, _ := io.ReadAll(resp.Body)
        return fmt.Errorf("notion update page error: %s - %s", resp.Status, string(b))
    }
    return nil
}

func (n *NotionConnector) AppendParagraphBlock(pageID, content string) error {
    if pageID == "" { return fmt.Errorf("page_id required") }
    child := map[string]any{
        "object": "block",
        "type":   "paragraph",
        "paragraph": map[string]any{
            "rich_text": []map[string]any{{"type":"text","text": map[string]any{"content": content}}},
        },
    }
    body := map[string]any{"children": []any{child}}
    payload, _ := json.Marshal(body)
    req, err := http.NewRequest("PATCH", fmt.Sprintf("%s/blocks/%s/children", n.apiBase, pageID), bytes.NewReader(payload))
    if err != nil { return err }
    req.Header.Set("Content-Type", "application/json")
    req.Header.Set("Notion-Version", n.version)
    resp, err := n.client.Do(req)
    if err != nil { return err }
    defer resp.Body.Close()
    if resp.StatusCode != http.StatusOK {
        b, _ := io.ReadAll(resp.Body)
        return fmt.Errorf("notion append block error: %s - %s", resp.Status, string(b))
    }
    return nil
}

func (n *NotionConnector) AppendHeadingBlock(pageID, content string) error {
    if pageID == "" { return fmt.Errorf("page_id required") }
    child := map[string]any{
        "object": "block",
        "type":   "heading_2",
        "heading_2": map[string]any{
            "rich_text": []map[string]any{{"type":"text","text": map[string]any{"content": content}}},
        },
    }
    body := map[string]any{"children": []any{child}}
    payload, _ := json.Marshal(body)
    req, err := http.NewRequest("PATCH", fmt.Sprintf("%s/blocks/%s/children", n.apiBase, pageID), bytes.NewReader(payload))
    if err != nil { return err }
    req.Header.Set("Content-Type", "application/json")
    req.Header.Set("Notion-Version", n.version)
    resp, err := n.client.Do(req)
    if err != nil { return err }
    defer resp.Body.Close()
    if resp.StatusCode != http.StatusOK {
        b, _ := io.ReadAll(resp.Body)
        return fmt.Errorf("notion append heading error: %s - %s", resp.Status, string(b))
    }
    return nil
}

func (n *NotionConnector) AppendTodoBlock(pageID, content string, checked bool) error {
    if pageID == "" { return fmt.Errorf("page_id required") }
    child := map[string]any{
        "object": "block",
        "type":   "to_do",
        "to_do": map[string]any{
            "rich_text": []map[string]any{{"type":"text","text": map[string]any{"content": content}}},
            "checked": checked,
        },
    }
    body := map[string]any{"children": []any{child}}
    payload, _ := json.Marshal(body)
    req, err := http.NewRequest("PATCH", fmt.Sprintf("%s/blocks/%s/children", n.apiBase, pageID), bytes.NewReader(payload))
    if err != nil { return err }
    req.Header.Set("Content-Type", "application/json")
    req.Header.Set("Notion-Version", n.version)
    resp, err := n.client.Do(req)
    if err != nil { return err }
    defer resp.Body.Close()
    if resp.StatusCode != http.StatusOK {
        b, _ := io.ReadAll(resp.Body)
        return fmt.Errorf("notion append todo error: %s - %s", resp.Status, string(b))
    }
    return nil
}

func (n *NotionConnector) SetPageTitle(pageID, title string) error {
    if pageID == "" { return fmt.Errorf("page_id required") }
    if strings.TrimSpace(title) == "" { return fmt.Errorf("title required") }
    body := map[string]any{
        "properties": map[string]any{
            "title": map[string]any{
                "title": []map[string]any{{"type":"text","text": map[string]any{"content": title}}},
            },
        },
    }
    payload, _ := json.Marshal(body)
    req, err := http.NewRequest("PATCH", fmt.Sprintf("%s/pages/%s", n.apiBase, pageID), bytes.NewReader(payload))
    if err != nil { return err }
    req.Header.Set("Content-Type", "application/json")
    req.Header.Set("Notion-Version", n.version)
    resp, err := n.client.Do(req)
    if err != nil { return err }
    defer resp.Body.Close()
    if resp.StatusCode != http.StatusOK {
        b, _ := io.ReadAll(resp.Body)
        return fmt.Errorf("notion set page title error: %s - %s", resp.Status, string(b))
    }
    return nil
}

func (n *NotionConnector) HasPageUpdated(pageID string, since *time.Time) (bool, error) {
    if pageID == "" { return false, fmt.Errorf("page_id required") }
    req, err := http.NewRequest("GET", fmt.Sprintf("%s/pages/%s", n.apiBase, pageID), nil)
    if err != nil { return false, err }
    req.Header.Set("Notion-Version", n.version)
    resp, err := n.client.Do(req)
    if err != nil { return false, err }
    defer resp.Body.Close()
    if resp.StatusCode != http.StatusOK {
        b, _ := io.ReadAll(resp.Body)
        return false, fmt.Errorf("notion get page error: %s - %s", resp.Status, string(b))
    }
    var out struct{ LastEditedTime time.Time `json:"last_edited_time"` }
    if err := json.NewDecoder(resp.Body).Decode(&out); err != nil { return false, err }
    if since == nil || since.IsZero() { return true, nil }
    return out.LastEditedTime.After(*since), nil
}

func ExecuteNotionAction(actionName string, params map[string]interface{}, token *oauth2.Token, apiBase, version string, lastCheck *time.Time) (bool, error) {
    c := NewNotionConnector(token, apiBase, version)
    switch actionName {
    case "new_page_in_database":
        dbid, _ := params["database_id"].(string)
        return c.HasNewPageInDatabase(dbid, lastCheck)
    case "page_updated_in_database":
        dbid, _ := params["database_id"].(string)
        return c.HasUpdatedPageInDatabase(dbid, lastCheck)
    case "page_updated":
        pid, _ := params["page_id"].(string)
        return c.HasPageUpdated(pid, lastCheck)
    default:
        return false, fmt.Errorf("unknown Notion action: %s", actionName)
    }
}

func ExecuteNotionReaction(reactionName string, params map[string]interface{}, token *oauth2.Token, apiBase, version string) error {
    c := NewNotionConnector(token, apiBase, version)
    switch reactionName {
    case "create_page":
        dbid, _ := params["database_id"].(string)
        title, _ := params["title"].(string)
        titleProp, _ := params["title_property"].(string)
        content, _ := params["content"].(string)
        if dbid == "" { return fmt.Errorf("database_id required") }
        if title == "" { return fmt.Errorf("title required") }
        return c.CreatePage(dbid, titleProp, title, content)
    case "update_page_property":
        pageID, _ := params["page_id"].(string)
        prop, _ := params["property_name"].(string)
        value, _ := params["value"].(string)
        if pageID == "" || prop == "" { return fmt.Errorf("page_id and property_name required") }
        return c.UpdatePageProperty(pageID, prop, value)
    case "append_paragraph_block":
        pageID, _ := params["page_id"].(string)
        content, _ := params["content"].(string)
        if pageID == "" || content == "" { return fmt.Errorf("page_id and content required") }
        return c.AppendParagraphBlock(pageID, content)
    case "append_heading_block":
        pageID, _ := params["page_id"].(string)
        content, _ := params["content"].(string)
        if pageID == "" || content == "" { return fmt.Errorf("page_id and content required") }
        return c.AppendHeadingBlock(pageID, content)
    case "set_page_title":
        pageID, _ := params["page_id"].(string)
        title, _ := params["title"].(string)
        return c.SetPageTitle(pageID, title)
    default:
        return fmt.Errorf("unknown Notion reaction: %s", reactionName)
    }
}


