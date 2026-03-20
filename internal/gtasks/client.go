package gtasks

import (
	"context"
	"fmt"
	"net/http"

	"google.golang.org/api/option"
	"google.golang.org/api/tasks/v1"
)

type Client struct {
	service    *tasks.Service
	taskListID string
}

func NewClient(
	ctx context.Context,
	httpClient *http.Client,
	taskListID string,
) (*Client, error) {
	service, err := tasks.NewService(ctx, option.WithHTTPClient(httpClient))
	if err != nil {
		return nil, fmt.Errorf("failed to create tasks service: %w", err)
	}

	return &Client{
		service:    service,
		taskListID: taskListID,
	}, nil
}

// ListTasks retrieves all tasks from the task list
func (c *Client) ListTasks(ctx context.Context) ([]*tasks.Task, error) {
	var allTasks []*tasks.Task
	pageToken := ""

	for {
		call := c.service.Tasks.List(c.taskListID)
		call.ShowCompleted(true)
		call.ShowHidden(true)
		if pageToken != "" {
			call.PageToken(pageToken)
		}

		resp, err := call.Do()
		if err != nil {
			return nil, fmt.Errorf("failed to list tasks: %w", err)
		}

		allTasks = append(allTasks, resp.Items...)

		if resp.NextPageToken == "" {
			break
		}
		pageToken = resp.NextPageToken
	}

	return allTasks, nil
}

// GetTask retrieves a single task by ID
func (c *Client) GetTask(ctx context.Context, taskID string) (*tasks.Task, error) {
	task, err := c.service.Tasks.Get(c.taskListID, taskID).Do()
	if err != nil {
		return nil, fmt.Errorf("failed to get task: %w", err)
	}
	return task, nil
}

// CreateTask creates a new task
func (c *Client) CreateTask(
	ctx context.Context,
	task *tasks.Task,
) (*tasks.Task, error) {
	created, err := c.service.Tasks.Insert(c.taskListID, task).Do()
	if err != nil {
		return nil, fmt.Errorf("failed to create task: %w", err)
	}
	return created, nil
}

// UpdateTask updates an existing task
func (c *Client) UpdateTask(
	ctx context.Context,
	task *tasks.Task,
) (*tasks.Task, error) {
	updated, err := c.service.Tasks.Update(
		c.taskListID,
		task.Id,
		task,
	).Do()
	if err != nil {
		return nil, fmt.Errorf("failed to update task: %w", err)
	}
	return updated, nil
}

// DeleteTask deletes a task
func (c *Client) DeleteTask(ctx context.Context, taskID string) error {
	err := c.service.Tasks.Delete(c.taskListID, taskID).Do()
	if err != nil {
		return fmt.Errorf("failed to delete task: %w", err)
	}
	return nil
}

// ListTaskLists retrieves all task lists
func (c *Client) ListTaskLists(ctx context.Context) ([]*tasks.TaskList, error) {
	resp, err := c.service.Tasklists.List().Do()
	if err != nil {
		return nil, fmt.Errorf("failed to list task lists: %w", err)
	}
	return resp.Items, nil
}
