package connectors

import (
	"context"
	"fmt"
	"log"
	"time"

	"golang.org/x/oauth2"
	"golang.org/x/oauth2/google"
	"google.golang.org/api/option"
	"google.golang.org/api/tasks/v1"
)

type TasksConnector struct {
	service *tasks.Service
}

func NewTasksConnector(token *oauth2.Token) (*TasksConnector, error) {
	ctx := context.Background()
	
	config := &oauth2.Config{
		ClientID:     "YOUR_GOOGLE_CLIENT_ID",
		ClientSecret: "YOUR_GOOGLE_CLIENT_SECRET",
		RedirectURL:  "http://localhost:8082/auth/google/callback",
		Scopes: []string{
			tasks.TasksScope,
		},
		Endpoint: google.Endpoint,
	}

	tokenSource := config.TokenSource(ctx, token)

	service, err := tasks.NewService(ctx, option.WithTokenSource(tokenSource))
	if err != nil {
		return nil, fmt.Errorf("failed to create Tasks service: %v", err)
	}

	return &TasksConnector{
		service: service,
	}, nil
}

func (c *TasksConnector) Service() *tasks.Service {
	return c.service
}

type Task struct {
	ID          string    `json:"id"`
	Title       string    `json:"title"`
	Notes       string    `json:"notes"`
	Status      string    `json:"status"`
	Due         time.Time `json:"due,omitempty"`
	Completed   time.Time `json:"completed,omitempty"`
	TaskListID  string    `json:"task_list_id"`
}

func (c *TasksConnector) CheckNewTask(lastTaskID string) (*Task, error) {
	taskLists, err := c.service.Tasklists.List().Do()
	if err != nil {
		return nil, fmt.Errorf("failed to list task lists: %v", err)
	}

	if len(taskLists.Items) == 0 {
		return nil, nil
	}

	taskListID := taskLists.Items[0].Id
	tasksList, err := c.service.Tasks.List(taskListID).ShowCompleted(false).Do()
	if err != nil {
		return nil, fmt.Errorf("failed to list tasks: %v", err)
	}

	if len(tasksList.Items) == 0 {
		return nil, nil
	}

	latestTask := tasksList.Items[0]
	if latestTask.Id != lastTaskID {
		return c.parseTask(latestTask, taskListID), nil
	}

	return nil, nil
}

func (c *TasksConnector) CheckCompletedTask(lastTaskID string) (*Task, error) {
	taskLists, err := c.service.Tasklists.List().Do()
	if err != nil {
		return nil, fmt.Errorf("failed to list task lists: %v", err)
	}

	if len(taskLists.Items) == 0 {
		return nil, nil
	}

	taskListID := taskLists.Items[0].Id
	tasksList, err := c.service.Tasks.List(taskListID).ShowCompleted(true).Do()
	if err != nil {
		return nil, fmt.Errorf("failed to list tasks: %v", err)
	}

	for _, task := range tasksList.Items {
		if task.Status == "completed" && task.Id != lastTaskID {
			if task.Completed != nil && *task.Completed != "" {
				completed, err := time.Parse(time.RFC3339, *task.Completed)
				if err == nil && time.Since(completed) < 5*time.Minute {
					return c.parseTask(task, taskListID), nil
				}
			}
		}
	}

	return nil, nil
}

func (c *TasksConnector) CheckTaskDueSoon(lastTaskID string) (*Task, error) {
	taskLists, err := c.service.Tasklists.List().Do()
	if err != nil {
		return nil, fmt.Errorf("failed to list task lists: %v", err)
	}

	if len(taskLists.Items) == 0 {
		return nil, nil
	}

	taskListID := taskLists.Items[0].Id
	tasksList, err := c.service.Tasks.List(taskListID).ShowCompleted(false).Do()
	if err != nil {
		return nil, fmt.Errorf("failed to list tasks: %v", err)
	}

	now := time.Now()
	in24Hours := now.Add(24 * time.Hour)

	for _, task := range tasksList.Items {
		if task.Due != "" && task.Id != lastTaskID {
			due, err := time.Parse(time.RFC3339, task.Due)
			if err == nil && due.After(now) && due.Before(in24Hours) {
				return c.parseTask(task, taskListID), nil
			}
		}
	}

	return nil, nil
}

func (c *TasksConnector) parseTask(task *tasks.Task, taskListID string) *Task {
	t := &Task{
		ID:         task.Id,
		Title:      task.Title,
		Notes:      task.Notes,
		Status:     task.Status,
		TaskListID: taskListID,
	}

	if task.Due != "" {
		if due, err := time.Parse(time.RFC3339, task.Due); err == nil {
			t.Due = due
		}
	}

	if task.Completed != nil && *task.Completed != "" {
		if completed, err := time.Parse(time.RFC3339, *task.Completed); err == nil {
			t.Completed = completed
		}
	}

	return t
}

func (c *TasksConnector) CreateTask(title, notes string, due time.Time) error {
	taskLists, err := c.service.Tasklists.List().Do()
	if err != nil {
		return fmt.Errorf("failed to list task lists: %v", err)
	}

	if len(taskLists.Items) == 0 {
		return fmt.Errorf("no task lists found")
	}

	taskListID := taskLists.Items[0].Id

	task := &tasks.Task{
		Title: title,
		Notes: notes,
	}

	if !due.IsZero() {
		task.Due = due.Format(time.RFC3339)
	}

	_, err = c.service.Tasks.Insert(taskListID, task).Do()
	if err != nil {
		return fmt.Errorf("failed to create task: %v", err)
	}

	log.Printf("Created task: %s", title)
	return nil
}

func (c *TasksConnector) CompleteTask(taskListID, taskID string) error {
	task, err := c.service.Tasks.Get(taskListID, taskID).Do()
	if err != nil {
		return fmt.Errorf("failed to get task: %v", err)
	}

	completedTime := time.Now().Format(time.RFC3339)
	task.Status = "completed"
	task.Completed = &completedTime

	_, err = c.service.Tasks.Update(taskListID, taskID, task).Do()
	if err != nil {
		return fmt.Errorf("failed to complete task: %v", err)
	}

	log.Printf("Completed task: %s", taskID)
	return nil
}

func (c *TasksConnector) UpdateTask(taskListID, taskID, title, notes string) error {
	task, err := c.service.Tasks.Get(taskListID, taskID).Do()
	if err != nil {
		return fmt.Errorf("failed to get task: %v", err)
	}

	if title != "" {
		task.Title = title
	}
	if notes != "" {
		task.Notes = notes
	}

	_, err = c.service.Tasks.Update(taskListID, taskID, task).Do()
	if err != nil {
		return fmt.Errorf("failed to update task: %v", err)
	}

	log.Printf("Updated task: %s", taskID)
	return nil
}

func (c *TasksConnector) DeleteTask(taskListID, taskID string) error {
	err := c.service.Tasks.Delete(taskListID, taskID).Do()
	if err != nil {
		return fmt.Errorf("failed to delete task: %v", err)
	}

	log.Printf("Deleted task: %s", taskID)
	return nil
}

func ExecuteTasksAction(actionName string, params map[string]interface{}, token *oauth2.Token) (bool, error) {
	connector, err := NewTasksConnector(token)
	if err != nil {
		return false, fmt.Errorf("failed to create Tasks connector: %v", err)
	}

	lastTaskID, _ := params["last_task_id"].(string)

	switch actionName {
	case "task_created":
		task, err := connector.CheckNewTask(lastTaskID)
		if err != nil {
			return false, err
		}
		if task != nil {
			if params != nil {
				params["last_task_id"] = task.ID
			}
			return true, nil
		}
		return false, nil

	case "task_completed":
		task, err := connector.CheckCompletedTask(lastTaskID)
		if err != nil {
			return false, err
		}
		if task != nil {
			if params != nil {
				params["last_task_id"] = task.ID
			}
			return true, nil
		}
		return false, nil

	case "task_due_soon":
		task, err := connector.CheckTaskDueSoon(lastTaskID)
		if err != nil {
			return false, err
		}
		if task != nil {
			if params != nil {
				params["last_task_id"] = task.ID
			}
			return true, nil
		}
		return false, nil

	default:
		return false, fmt.Errorf("unknown Tasks action: %s", actionName)
	}
}

func ExecuteTasksReaction(reactionName string, params map[string]interface{}, token *oauth2.Token) error {
	connector, err := NewTasksConnector(token)
	if err != nil {
		return fmt.Errorf("failed to create Tasks connector: %v", err)
	}

	switch reactionName {
	case "create_task":
		title, ok := params["title"].(string)
		if !ok || title == "" {
			return fmt.Errorf("title parameter required")
		}

		notes, _ := params["notes"].(string)
		
		var due time.Time
		if dueStr, ok := params["due"].(string); ok && dueStr != "" {
			parsedDue, err := time.Parse(time.RFC3339, dueStr)
			if err != nil {
				return fmt.Errorf("invalid due date format: %v", err)
			}
			due = parsedDue
		}

		return connector.CreateTask(title, notes, due)

	case "complete_task":
		taskListID, ok := params["task_list_id"].(string)
		if !ok || taskListID == "" {
			return fmt.Errorf("task_list_id parameter required")
		}

		taskID, ok := params["task_id"].(string)
		if !ok || taskID == "" {
			return fmt.Errorf("task_id parameter required")
		}

		return connector.CompleteTask(taskListID, taskID)

	case "update_task":
		taskListID, ok := params["task_list_id"].(string)
		if !ok || taskListID == "" {
			return fmt.Errorf("task_list_id parameter required")
		}

		taskID, ok := params["task_id"].(string)
		if !ok || taskID == "" {
			return fmt.Errorf("task_id parameter required")
		}

		title, _ := params["title"].(string)
		notes, _ := params["notes"].(string)

		return connector.UpdateTask(taskListID, taskID, title, notes)

	case "delete_task":
		taskListID, ok := params["task_list_id"].(string)
		if !ok || taskListID == "" {
			return fmt.Errorf("task_list_id parameter required")
		}

		taskID, ok := params["task_id"].(string)
		if !ok || taskID == "" {
			return fmt.Errorf("task_id parameter required")
		}

		return connector.DeleteTask(taskListID, taskID)

	default:
		return fmt.Errorf("unknown Tasks reaction: %s", reactionName)
	}
}

