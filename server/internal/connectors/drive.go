package connectors

import (
	"context"
	"fmt"
	"io"
	"log"
	"strings"
	"time"

	"golang.org/x/oauth2"
	"golang.org/x/oauth2/google"
	"google.golang.org/api/drive/v3"
	"google.golang.org/api/option"
)

type DriveConnector struct {
	service *drive.Service
}

func NewDriveConnector(token *oauth2.Token) (*DriveConnector, error) {
	ctx := context.Background()
	
	config := &oauth2.Config{
		ClientID:     "YOUR_GOOGLE_CLIENT_ID",
		ClientSecret: "YOUR_GOOGLE_CLIENT_SECRET",
		RedirectURL:  "http://localhost:8082/auth/google/callback",
		Scopes: []string{
			drive.DriveScope,
			drive.DriveFileScope,
		},
		Endpoint: google.Endpoint,
	}

	tokenSource := config.TokenSource(ctx, token)

	service, err := drive.NewService(ctx, option.WithTokenSource(tokenSource))
	if err != nil {
		return nil, fmt.Errorf("failed to create Drive service: %v", err)
	}

	return &DriveConnector{
		service: service,
	}, nil
}

type DriveFile struct {
	ID          string    `json:"id"`
	Name        string    `json:"name"`
	MimeType    string    `json:"mime_type"`
	Size        int64     `json:"size"`
	CreatedTime time.Time `json:"created_time"`
	ModifiedTime time.Time `json:"modified_time"`
	WebViewLink string    `json:"web_view_link"`
	Owners      []string  `json:"owners"`
	Shared      bool      `json:"shared"`
}

func (d *DriveConnector) CheckNewFile(lastFileID string) (*DriveFile, error) {
	query := "trashed=false"
	if lastFileID != "" {
		query += fmt.Sprintf(" and modifiedTime > '%s'", time.Now().Add(-24*time.Hour).Format(time.RFC3339))
	}

	files, err := d.service.Files.List().
		Q(query).
		OrderBy("modifiedTime desc").
		PageSize(10).
		Fields("files(id,name,mimeType,size,createdTime,modifiedTime,webViewLink,owners,shared)").
		Do()

	if err != nil {
		return nil, fmt.Errorf("failed to list files: %v", err)
	}

	if len(files.Files) == 0 {
		return nil, nil
	}

	for _, file := range files.Files {
		if file.Id != lastFileID {
			return d.parseFile(file), nil
		}
	}

	return nil, nil
}

func (d *DriveConnector) CheckSharedFile(lastFileID string) (*DriveFile, error) {
	query := "trashed=false and shared=true"
	if lastFileID != "" {
		query += fmt.Sprintf(" and modifiedTime > '%s'", time.Now().Add(-24*time.Hour).Format(time.RFC3339))
	}

	files, err := d.service.Files.List().
		Q(query).
		OrderBy("modifiedTime desc").
		PageSize(10).
		Fields("files(id,name,mimeType,size,createdTime,modifiedTime,webViewLink,owners,shared)").
		Do()

	if err != nil {
		return nil, fmt.Errorf("failed to list shared files: %v", err)
	}

	if len(files.Files) == 0 {
		return nil, nil
	}

	for _, file := range files.Files {
		if file.Id != lastFileID {
			return d.parseFile(file), nil
		}
	}

	return nil, nil
}

func (d *DriveConnector) parseFile(file *drive.File) *DriveFile {
	driveFile := &DriveFile{
		ID:          file.Id,
		Name:        file.Name,
		MimeType:    file.MimeType,
		Size:        file.Size,
		WebViewLink: file.WebViewLink,
		Shared:      file.Shared,
	}

	if file.CreatedTime != "" {
		if t, err := time.Parse(time.RFC3339, file.CreatedTime); err == nil {
			driveFile.CreatedTime = t
		}
	}

	if file.ModifiedTime != "" {
		if t, err := time.Parse(time.RFC3339, file.ModifiedTime); err == nil {
			driveFile.ModifiedTime = t
		}
	}

	for _, owner := range file.Owners {
		driveFile.Owners = append(driveFile.Owners, owner.EmailAddress)
	}

	return driveFile
}

func (d *DriveConnector) UploadFile(name, mimeType string, content io.Reader) (*DriveFile, error) {
	file := &drive.File{
		Name: name,
	}

	_, err := d.service.Files.Create(file).
		Media(content).
		Fields("id,name,mimeType,size,createdTime,modifiedTime,webViewLink,owners,shared").
		Do()

	if err != nil {
		return nil, fmt.Errorf("failed to upload file: %v", err)
	}

	uploadedFile, err := d.service.Files.Get(file.Id).
		Fields("id,name,mimeType,size,createdTime,modifiedTime,webViewLink,owners,shared").
		Do()

	if err != nil {
		return nil, fmt.Errorf("failed to get uploaded file: %v", err)
	}

	log.Printf("Uploaded file to Drive: %s", name)
	return d.parseFile(uploadedFile), nil
}

func (d *DriveConnector) CreateFolder(name string) (*DriveFile, error) {
	file := &drive.File{
		Name:     name,
		MimeType: "application/vnd.google-apps.folder",
	}

	createdFile, err := d.service.Files.Create(file).
		Fields("id,name,mimeType,size,createdTime,modifiedTime,webViewLink,owners,shared").
		Do()

	if err != nil {
		return nil, fmt.Errorf("failed to create folder: %v", err)
	}

	log.Printf("Created folder in Drive: %s", name)
	return d.parseFile(createdFile), nil
}

func (d *DriveConnector) ShareFile(fileID, email, role string) error {
	permission := &drive.Permission{
		Type:         "user",
		Role:         role,
		EmailAddress: email,
	}

	_, err := d.service.Permissions.Create(fileID, permission).Do()
	if err != nil {
		return fmt.Errorf("failed to share file: %v", err)
	}

	log.Printf("Shared file %s with %s as %s", fileID, email, role)
	return nil
}

func (d *DriveConnector) DownloadFile(fileID string) (io.Reader, error) {
	resp, err := d.service.Files.Get(fileID).Download()
	if err != nil {
		return nil, fmt.Errorf("failed to download file: %v", err)
	}

	return resp.Body, nil
}

func (d *DriveConnector) DeleteFile(fileID string) error {
	err := d.service.Files.Delete(fileID).Do()
	if err != nil {
		return fmt.Errorf("failed to delete file: %v", err)
	}

	log.Printf("Deleted file %s", fileID)
	return nil
}

func (d *DriveConnector) MoveFile(fileID, newParentID string) error {
	file, err := d.service.Files.Get(fileID).Fields("parents").Do()
	if err != nil {
		return fmt.Errorf("failed to get file: %v", err)
	}

	var previousParents string
	if len(file.Parents) > 0 {
		previousParents = file.Parents[0]
	}

	_, err = d.service.Files.Update(fileID, nil).
		AddParents(newParentID).
		RemoveParents(previousParents).
		Do()

	if err != nil {
		return fmt.Errorf("failed to move file: %v", err)
	}

	log.Printf("Moved file %s to folder %s", fileID, newParentID)
	return nil
}

func (d *DriveConnector) RenameFile(fileID, newName string) error {
	file := &drive.File{
		Name: newName,
	}

	_, err := d.service.Files.Update(fileID, file).Do()
	if err != nil {
		return fmt.Errorf("failed to rename file: %v", err)
	}

	log.Printf("Renamed file %s to %s", fileID, newName)
	return nil
}

type DriveActionParams struct {
	LastFileID string `json:"last_file_id,omitempty"`
}

type DriveReactionParams struct {
	Name        string `json:"name"`
	MimeType    string `json:"mime_type"`
	Content     string `json:"content"`
	FileID      string `json:"file_id"`
	Email       string `json:"email"`
	Role        string `json:"role"`
}

func ExecuteDriveAction(actionName string, params map[string]interface{}, token *oauth2.Token) (bool, error) {
	connector, err := NewDriveConnector(token)
	if err != nil {
		return false, fmt.Errorf("failed to create Drive connector: %v", err)
	}

	lastFileID, _ := params["last_file_id"].(string)

	switch actionName {
	case "new_file":
		file, err := connector.CheckNewFile(lastFileID)
		if err != nil {
			return false, err
		}
		return file != nil, nil

	case "file_shared":
		file, err := connector.CheckSharedFile(lastFileID)
		if err != nil {
			return false, err
		}
		return file != nil, nil

	default:
		return false, fmt.Errorf("unknown Drive action: %s", actionName)
	}
}

func ExecuteDriveReaction(reactionName string, params map[string]interface{}, token *oauth2.Token) error {
	connector, err := NewDriveConnector(token)
	if err != nil {
		return fmt.Errorf("failed to create Drive connector: %v", err)
	}

	switch reactionName {
	case "upload_file":
		name, ok := params["name"].(string)
		if !ok {
			return fmt.Errorf("name parameter required")
		}

		mimeType, _ := params["mime_type"].(string)
		if mimeType == "" {
			mimeType = "text/plain"
		}

		content, ok := params["content"].(string)
		if !ok {
			return fmt.Errorf("content parameter required")
		}

		reader := strings.NewReader(content)
		_, err := connector.UploadFile(name, mimeType, reader)
		return err

	case "create_folder":
		name, ok := params["name"].(string)
		if !ok {
			return fmt.Errorf("name parameter required")
		}

		_, err := connector.CreateFolder(name)
		return err

	case "share_file":
		fileID, ok := params["file_id"].(string)
		if !ok {
			return fmt.Errorf("file_id parameter required")
		}

		email, ok := params["email"].(string)
		if !ok {
			return fmt.Errorf("email parameter required")
		}

		role, ok := params["role"].(string)
		if !ok {
			role = "reader"
		}

		return connector.ShareFile(fileID, email, role)

	case "delete_file":
		fileID, ok := params["file_id"].(string)
		if !ok {
			return fmt.Errorf("file_id parameter required")
		}

		return connector.DeleteFile(fileID)

	case "move_file":
		fileID, ok := params["file_id"].(string)
		if !ok {
			return fmt.Errorf("file_id parameter required")
		}

		newParentID, ok := params["new_parent_id"].(string)
		if !ok {
			return fmt.Errorf("new_parent_id parameter required")
		}

		return connector.MoveFile(fileID, newParentID)

	case "rename_file":
		fileID, ok := params["file_id"].(string)
		if !ok {
			return fmt.Errorf("file_id parameter required")
		}

		newName, ok := params["new_name"].(string)
		if !ok {
			return fmt.Errorf("new_name parameter required")
		}

		return connector.RenameFile(fileID, newName)

	default:
		return fmt.Errorf("unknown Drive reaction: %s", reactionName)
	}
}
