package connectors

import (
    "bytes"
    "encoding/json"
    "fmt"
    "io"
    "net/http"
    "sort"
    "strings"
    "time"

    "golang.org/x/oauth2"
)

type DropboxConnector struct {
    client *http.Client
    token  *oauth2.Token
}

func NewDropboxConnector(token *oauth2.Token) *DropboxConnector {
    // Dropbox uses simple Bearer token auth; oauth2 client is fine
    return &DropboxConnector{
        client: oauth2.NewClient(nil, oauth2.StaticTokenSource(token)),
        token:  token,
    }
}

type dropboxListFolderReq struct {
    Path      string `json:"path"`
    Recursive bool   `json:"recursive"`
    Limit     uint64 `json:"limit,omitempty"`
}

type dropboxFileMetadata struct {
    Tag           string    `json:".tag"`
    Name          string    `json:"name"`
    PathLower     string    `json:"path_lower"`
    Id            string    `json:"id"`
    ClientModified time.Time `json:"client_modified"`
    ServerModified time.Time `json:"server_modified"`
    Size          int64     `json:"size"`
}

type dropboxListFolderResp struct {
    Entries []dropboxFileMetadata `json:"entries"`
    Cursor  string                `json:"cursor"`
    HasMore bool                  `json:"has_more"`
}

func ExecuteDropboxAction(actionName string, params map[string]interface{}, token *oauth2.Token) (bool, error) {
    conn := NewDropboxConnector(token)

    switch actionName {
    case "new_file_uploaded":
        path := ""
        if p, ok := params["path"].(string); ok {
            path = p
        }
        since := time.Now().Add(-1 * time.Hour)
        if v, ok := params["last_check"].(time.Time); ok {
            since = v
        }
        files, err := conn.listFiles(path, true, 200)
        if err != nil {
            return false, err
        }
        sort.Slice(files, func(i, j int) bool { return files[i].ServerModified.After(files[j].ServerModified) })
        for _, f := range files {
            if f.Tag == "file" && f.ServerModified.After(since) {
                return true, nil
            }
        }
        return false, nil

    default:
        return false, fmt.Errorf("unknown Dropbox action: %s", actionName)
    }
}

func (d *DropboxConnector) listFiles(path string, recursive bool, limit uint64) ([]dropboxFileMetadata, error) {
    reqBody := dropboxListFolderReq{Path: path, Recursive: recursive, Limit: limit}
    payload, _ := json.Marshal(reqBody)
    req, err := http.NewRequest("POST", "https://api.dropboxapi.com/2/files/list_folder", bytes.NewReader(payload))
    if err != nil { return nil, err }
    req.Header.Set("Content-Type", "application/json")
    resp, err := d.client.Do(req)
    if err != nil { return nil, err }
    defer resp.Body.Close()
    if resp.StatusCode != http.StatusOK {
        b, _ := io.ReadAll(resp.Body)
        return nil, fmt.Errorf("dropbox list_folder error: %s - %s", resp.Status, string(b))
    }
    var data dropboxListFolderResp
    if err := json.NewDecoder(resp.Body).Decode(&data); err != nil { return nil, err }
    return data.Entries, nil
}

func ExecuteDropboxReaction(reactionName string, params map[string]interface{}, token *oauth2.Token) error {
    conn := NewDropboxConnector(token)

    switch reactionName {
    case "upload_to_dropbox":
        fileName, ok := params["file_name"].(string)
        if !ok || strings.TrimSpace(fileName) == "" { return fmt.Errorf("file_name is required") }
        content, ok := params["content"].(string)
        if !ok { return fmt.Errorf("content is required") }
        path := "/"
        if p, ok := params["path"].(string); ok && p != "" { path = p }
        full := path
        if !strings.HasSuffix(full, "/") { full += "/" }
        full += fileName
        return conn.upload(full, "overwrite", strings.NewReader(content))

    case "create_shared_link":
        path, ok := params["path"].(string)
        if !ok || strings.TrimSpace(path) == "" { return fmt.Errorf("path is required") }
        _, err := conn.createSharedLink(path)
        return err

    case "create_folder":
        folderPath, ok := params["folder_path"].(string)
        if !ok || strings.TrimSpace(folderPath) == "" { return fmt.Errorf("folder_path is required") }
        return conn.createFolder(folderPath)

    default:
        return fmt.Errorf("unknown Dropbox reaction: %s", reactionName)
    }
}

func (d *DropboxConnector) upload(path string, mode string, body io.Reader) error {
    req, err := http.NewRequest("POST", "https://content.dropboxapi.com/2/files/upload", body)
    if err != nil { return err }
    req.Header.Set("Content-Type", "application/octet-stream")
    arg := map[string]any{"path": path, "mode": mode, "mute": true, "strict_conflict": false}
    argJSON, _ := json.Marshal(arg)
    req.Header.Set("Dropbox-API-Arg", string(argJSON))
    resp, err := d.client.Do(req)
    if err != nil { return err }
    defer resp.Body.Close()
    if resp.StatusCode != http.StatusOK {
        b, _ := io.ReadAll(resp.Body)
        return fmt.Errorf("dropbox upload error: %s - %s", resp.Status, string(b))
    }
    return nil
}

func (d *DropboxConnector) createSharedLink(path string) (string, error) {
    payload := map[string]any{"path": path}
    jsonData, _ := json.Marshal(payload)
    req, err := http.NewRequest("POST", "https://api.dropboxapi.com/2/sharing/create_shared_link_with_settings", bytes.NewReader(jsonData))
    if err != nil { return "", err }
    req.Header.Set("Content-Type", "application/json")
    resp, err := d.client.Do(req)
    if err != nil { return "", err }
    defer resp.Body.Close()
    if resp.StatusCode != http.StatusOK {
        b, _ := io.ReadAll(resp.Body)
        return "", fmt.Errorf("dropbox create_shared_link error: %s - %s", resp.Status, string(b))
    }
    var out struct{ Url string `json:"url"` }
    if err := json.NewDecoder(resp.Body).Decode(&out); err != nil { return "", err }
    return out.Url, nil
}

func (d *DropboxConnector) createFolder(path string) error {
    payload := map[string]any{"path": path, "autorename": false}
    jsonData, _ := json.Marshal(payload)
    req, err := http.NewRequest("POST", "https://api.dropboxapi.com/2/files/create_folder_v2", bytes.NewReader(jsonData))
    if err != nil { return err }
    req.Header.Set("Content-Type", "application/json")
    resp, err := d.client.Do(req)
    if err != nil { return err }
    defer resp.Body.Close()
    if resp.StatusCode != http.StatusOK {
        b, _ := io.ReadAll(resp.Body)
        return fmt.Errorf("dropbox create_folder error: %s - %s", resp.Status, string(b))
    }
    return nil
}




