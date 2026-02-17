package connectors

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

type TodoistConnector struct {
	client    *http.Client
	apiBase   string
	apiToken  string
}

func NewTodoistConnector(apiToken string) *TodoistConnector {
	return &TodoistConnector{
		client:   &http.Client{Timeout: 15 * time.Second},
		apiBase:  "https://api.todoist.com/rest/v2",
		apiToken: apiToken,
	}
}

func (t *TodoistConnector) withAuth(req *http.Request) {
	req.Header.Set("Authorization", "Bearer "+t.apiToken)
}

type TodoistTask struct {
	ID          string    `json:"id"`
	Content     string    `json:"content"`
	Description string    `json:"description"`
	IsCompleted bool      `json:"is_completed"`
	Due         *TodoistDue `json:"due,omitempty"`
	Priority    int       `json:"priority"`
	ProjectID   string    `json:"project_id"`
	Labels      []string  `json:"labels"`
	CreatedAt   string    `json:"created_at"`
	CompletedAt *string   `json:"completed_at,omitempty"`
}

type TodoistDue struct {
	Date        string `json:"date"`
	Recurring   bool   `json:"recurring"`
	Datetime    *string `json:"datetime,omitempty"`
	String      string `json:"string"`
	Timezone    *string `json:"timezone,omitempty"`
}

type TodoistProject struct {
	ID    string `json:"id"`
	Name  string `json:"name"`
	Color string `json:"color"`
}

func (t *TodoistConnector) GetTasks(projectID string) ([]TodoistTask, error) {
	url := t.apiBase + "/tasks"
	if projectID != "" {
		url += "?project_id=" + projectID
	}
	
	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return nil, err
	}
	t.withAuth(req)
	
	resp, err := t.client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	
	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("todoist get tasks error: %s - %s", resp.Status, string(body))
	}
	
	var tasks []TodoistTask
	if err := json.NewDecoder(resp.Body).Decode(&tasks); err != nil {
		return nil, err
	}
	
	return tasks, nil
}

func (t *TodoistConnector) GetProjects() ([]TodoistProject, error) {
	url := t.apiBase + "/projects"
	
	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return nil, err
	}
	t.withAuth(req)
	
	resp, err := t.client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	
	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("todoist get projects error: %s - %s", resp.Status, string(body))
	}
	
	var projects []TodoistProject
	if err := json.NewDecoder(resp.Body).Decode(&projects); err != nil {
		return nil, err
	}
	
	return projects, nil
}

func (t *TodoistConnector) CheckNewTask(projectID string, lastTaskID string) (*TodoistTask, error) {
	tasks, err := t.GetTasks(projectID)
	if err != nil {
		return nil, err
	}
	
	if len(tasks) == 0 {
		return nil, nil
	}
	
	for _, task := range tasks {
		if !task.IsCompleted && task.ID != lastTaskID {
			createdAt, err := time.Parse(time.RFC3339, task.CreatedAt)
			if err != nil {
				continue
			}
			if time.Since(createdAt) < 5*time.Minute {
				return &task, nil
			}
		}
	}
	
	return nil, nil
}

func (t *TodoistConnector) CheckCompletedTask(projectID string, lastTaskID string) (*TodoistTask, error) {
	tasks, err := t.GetTasks(projectID)
	if err != nil {
		return nil, err
	}
	
	for _, task := range tasks {
		if task.IsCompleted && task.ID != lastTaskID {
			if task.CompletedAt != nil {
				completedAt, err := time.Parse(time.RFC3339, *task.CompletedAt)
				if err == nil && time.Since(completedAt) < 5*time.Minute {
					return &task, nil
				}
			}
		}
	}
	
	return nil, nil
}

func (t *TodoistConnector) CheckTaskDueSoon(projectID string, lastTaskID string) (*TodoistTask, error) {
	tasks, err := t.GetTasks(projectID)
	if err != nil {
		return nil, err
	}
	
	now := time.Now()
	in24Hours := now.Add(24 * time.Hour)
	
	for _, task := range tasks {
		if !task.IsCompleted && task.ID != lastTaskID && task.Due != nil {
			dueDate, err := time.Parse("2006-01-02", task.Due.Date)
			if err != nil {
				continue
			}
			if dueDate.After(now) && dueDate.Before(in24Hours) {
				return &task, nil
			}
		}
	}
	
	return nil, nil
}

func (t *TodoistConnector) CheckTaskOverdue(projectID string, lastTaskID string) (*TodoistTask, error) {
	tasks, err := t.GetTasks(projectID)
	if err != nil {
		return nil, err
	}
	
	now := time.Now()
	
	for _, task := range tasks {
		if !task.IsCompleted && task.ID != lastTaskID && task.Due != nil {
			dueDate, err := time.Parse("2006-01-02", task.Due.Date)
			if err != nil {
				continue
			}
			if dueDate.Before(now) {
				return &task, nil
			}
		}
	}
	
	return nil, nil
}

func (t *TodoistConnector) CheckProjectCreated(lastProjectID string) (*TodoistProject, error) {
	projects, err := t.GetProjects()
	if err != nil {
		return nil, err
	}
	
	if len(projects) == 0 {
		return nil, nil
	}
	
	if lastProjectID == "" {
		return nil, nil
	}
	
	for _, project := range projects {
		if project.ID != lastProjectID {
			return &project, nil
		}
	}
	
	return nil, nil
}

func (t *TodoistConnector) CreateTask(content, description, projectID string, dueDate string, priority int, labels []string) (*TodoistTask, error) {
	url := t.apiBase + "/tasks"
	
	payload := map[string]interface{}{
		"content": content,
	}
	
	if description != "" {
		payload["description"] = description
	}
	if projectID != "" {
		payload["project_id"] = projectID
	}
	if dueDate != "" {
		payload["due_date"] = dueDate
	}
	if priority > 0 {
		payload["priority"] = priority
	}
	if len(labels) > 0 {
		payload["labels"] = labels
	}
	
	body, err := json.Marshal(payload)
	if err != nil {
		return nil, err
	}
	
	req, err := http.NewRequest("POST", url, bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	t.withAuth(req)
	req.Header.Set("Content-Type", "application/json")
	
	resp, err := t.client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	
	if resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusCreated {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("todoist create task error: %s - %s", resp.Status, string(body))
	}
	
	var task TodoistTask
	if err := json.NewDecoder(resp.Body).Decode(&task); err != nil {
		return nil, err
	}
	
	return &task, nil
}

func (t *TodoistConnector) CompleteTask(taskID string) error {
	url := t.apiBase + "/tasks/" + taskID + "/close"
	
	req, err := http.NewRequest("POST", url, nil)
	if err != nil {
		return err
	}
	t.withAuth(req)
	
	resp, err := t.client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	
	if resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusNoContent {
		body, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("todoist complete task error: %s - %s", resp.Status, string(body))
	}
	
	return nil
}

func (t *TodoistConnector) UpdateTask(taskID, content, description, dueDate string, priority int, labels []string) error {
	url := t.apiBase + "/tasks/" + taskID
	
	payload := make(map[string]interface{})
	
	if content != "" {
		payload["content"] = content
	}
	if description != "" {
		payload["description"] = description
	}
	if dueDate != "" {
		payload["due_date"] = dueDate
	}
	if priority > 0 {
		payload["priority"] = priority
	}
	if labels != nil {
		payload["labels"] = labels
	}
	
	body, err := json.Marshal(payload)
	if err != nil {
		return err
	}
	
	req, err := http.NewRequest("POST", url, bytes.NewReader(body))
	if err != nil {
		return err
	}
	t.withAuth(req)
	req.Header.Set("Content-Type", "application/json")
	
	resp, err := t.client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	
	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("todoist update task error: %s - %s", resp.Status, string(body))
	}
	
	return nil
}

func (t *TodoistConnector) DeleteTask(taskID string) error {
	url := t.apiBase + "/tasks/" + taskID
	
	req, err := http.NewRequest("DELETE", url, nil)
	if err != nil {
		return err
	}
	t.withAuth(req)
	
	resp, err := t.client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	
	if resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusNoContent {
		body, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("todoist delete task error: %s - %s", resp.Status, string(body))
	}
	
	return nil
}

func (t *TodoistConnector) CreateProject(name, color string) (*TodoistProject, error) {
	url := t.apiBase + "/projects"
	
	payload := map[string]interface{}{
		"name": name,
	}
	if color != "" {
		payload["color"] = color
	}
	
	body, err := json.Marshal(payload)
	if err != nil {
		return nil, err
	}
	
	req, err := http.NewRequest("POST", url, bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	t.withAuth(req)
	req.Header.Set("Content-Type", "application/json")
	
	resp, err := t.client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	
	if resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusCreated {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("todoist create project error: %s - %s", resp.Status, string(body))
	}
	
	var project TodoistProject
	if err := json.NewDecoder(resp.Body).Decode(&project); err != nil {
		return nil, err
	}
	
	return &project, nil
}

func (t *TodoistConnector) AddComment(content, taskID string) error {
	url := t.apiBase + "/comments"
	
	payload := map[string]interface{}{
		"content": content,
		"task_id": taskID,
	}
	
	body, err := json.Marshal(payload)
	if err != nil {
		return err
	}
	
	req, err := http.NewRequest("POST", url, bytes.NewReader(body))
	if err != nil {
		return err
	}
	t.withAuth(req)
	req.Header.Set("Content-Type", "application/json")
	
	resp, err := t.client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	
	if resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusCreated {
		body, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("todoist add comment error: %s - %s", resp.Status, string(body))
	}
	
	return nil
}

func ExecuteTodoistAction(actionName string, params map[string]interface{}, apiToken string, lastChecked *time.Time) (bool, error) {
	connector := NewTodoistConnector(apiToken)
	
	projectID, _ := params["project_id"].(string)
	lastTaskID, _ := params["last_task_id"].(string)
	lastProjectID, _ := params["last_project_id"].(string)
	
	switch actionName {
	case "task_created":
		task, err := connector.CheckNewTask(projectID, lastTaskID)
		if err != nil {
			return false, err
		}
		if task != nil && params != nil {
			params["last_task_id"] = task.ID
		}
		return task != nil, nil
		
	case "task_due_soon":
		task, err := connector.CheckTaskDueSoon(projectID, lastTaskID)
		if err != nil {
			return false, err
		}
		if task != nil && params != nil {
			params["last_task_id"] = task.ID
		}
		return task != nil, nil
		
	case "task_overdue":
		task, err := connector.CheckTaskOverdue(projectID, lastTaskID)
		if err != nil {
			return false, err
		}
		if task != nil && params != nil {
			params["last_task_id"] = task.ID
		}
		return task != nil, nil
		
	case "project_created":
		project, err := connector.CheckProjectCreated(lastProjectID)
		if err != nil {
			return false, err
		}
		if params != nil {
			if project != nil {
				params["last_project_id"] = project.ID
			} else if lastProjectID == "" {
				projects, err := connector.GetProjects()
				if err == nil && len(projects) > 0 {
					params["last_project_id"] = projects[0].ID
				}
			}
		}
		return project != nil, nil
		
	default:
		return false, fmt.Errorf("unknown Todoist action: %s", actionName)
	}
}

func ExecuteTodoistReaction(reactionName string, params map[string]interface{}, apiToken string) error {
	connector := NewTodoistConnector(apiToken)
	
	switch reactionName {
	case "create_task":
		content, ok := params["content"].(string)
		if !ok || content == "" {
			return fmt.Errorf("content parameter required")
		}
		
		description, _ := params["description"].(string)
		projectID, _ := params["project_id"].(string)
		dueDate, _ := params["due_date"].(string)
		priority := 0
		if p, ok := params["priority"].(float64); ok {
			priority = int(p)
		}
		var labels []string
		if l, ok := params["labels"].([]interface{}); ok {
			for _, label := range l {
				if str, ok := label.(string); ok {
					labels = append(labels, str)
				}
			}
		}
		
		_, err := connector.CreateTask(content, description, projectID, dueDate, priority, labels)
		return err
		
	case "complete_task":
		taskID, ok := params["task_id"].(string)
		if !ok || taskID == "" {
			return fmt.Errorf("task_id parameter required")
		}
		return connector.CompleteTask(taskID)
		
	case "update_task":
		taskID, ok := params["task_id"].(string)
		if !ok || taskID == "" {
			return fmt.Errorf("task_id parameter required")
		}
		
		content, _ := params["content"].(string)
		description, _ := params["description"].(string)
		dueDate, _ := params["due_date"].(string)
		priority := 0
		if p, ok := params["priority"].(float64); ok {
			priority = int(p)
		}
		var labels []string
		if l, ok := params["labels"].([]interface{}); ok {
			for _, label := range l {
				if str, ok := label.(string); ok {
					labels = append(labels, str)
				}
			}
		}
		
		return connector.UpdateTask(taskID, content, description, dueDate, priority, labels)
		
	case "delete_task":
		taskID, ok := params["task_id"].(string)
		if !ok || taskID == "" {
			return fmt.Errorf("task_id parameter required")
		}
		return connector.DeleteTask(taskID)
		
	case "create_project":
		name, ok := params["name"].(string)
		if !ok || name == "" {
			return fmt.Errorf("name parameter required")
		}
		color, _ := params["color"].(string)
		_, err := connector.CreateProject(name, color)
		return err
		
	case "add_comment":
		content, ok := params["content"].(string)
		if !ok || content == "" {
			return fmt.Errorf("content parameter required")
		}
		taskID, ok := params["task_id"].(string)
		if !ok || taskID == "" {
			return fmt.Errorf("task_id parameter required")
		}
		return connector.AddComment(content, taskID)
		
	default:
		return fmt.Errorf("unknown Todoist reaction: %s", reactionName)
	}
}

