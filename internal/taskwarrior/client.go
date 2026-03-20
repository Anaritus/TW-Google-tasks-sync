package taskwarrior

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"strings"
)

type Client struct {
	taskBin      string
	dataLocation string
	filter       []string
}

func NewClient(taskBin, dataLocation string, filter []string) *Client {
	return &Client{
		taskBin:      taskBin,
		dataLocation: dataLocation,
		filter:       filter,
	}
}

// prepareCmd creates a command with the correct environment
func (c *Client) prepareCmd(args ...string) *exec.Cmd {
	cmd := exec.Command(c.taskBin, args...)
	if c.dataLocation != "" {
		cmd.Env = append(os.Environ(), fmt.Sprintf("TASKDATA=%s", c.dataLocation))
	}
	return cmd
}

// Export retrieves all tasks matching the configured filter
func (c *Client) Export() ([]*Task, error) {
	args := []string{"rc.json.array=on"}
	args = append(args, c.filter...)
	args = append(args, "export")

	cmd := c.prepareCmd(args...)
	output, err := cmd.Output()
	if err != nil {
		if exitErr, ok := err.(*exec.ExitError); ok {
			return nil, fmt.Errorf(
				"taskwarrior export failed: %w\nstderr: %s",
				err,
				string(exitErr.Stderr),
			)
		}
		return nil, fmt.Errorf("taskwarrior export failed: %w", err)
	}

	var tasks []*Task
	if len(output) == 0 || string(output) == "[]\n" {
		return tasks, nil
	}

	if err := json.Unmarshal(output, &tasks); err != nil {
		return nil, fmt.Errorf("failed to parse task export: %w", err)
	}

	return tasks, nil
}

// Import adds or modifies tasks via task import
func (c *Client) Import(tasks []*Task) error {
	if len(tasks) == 0 {
		return nil
	}

	data, err := json.Marshal(tasks)
	if err != nil {
		return fmt.Errorf("failed to marshal tasks: %w", err)
	}

	cmd := c.prepareCmd("import")
	cmd.Stdin = bytes.NewReader(data)

	output, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf(
			"taskwarrior import failed: %w\noutput: %s",
			err,
			string(output),
		)
	}

	return nil
}

// Modify updates a task by UUID
func (c *Client) Modify(uuid string, modifications map[string]string) error {
	args := []string{uuid, "modify"}
	for key, value := range modifications {
		args = append(args, fmt.Sprintf("%s:%s", key, value))
	}

	cmd := c.prepareCmd(args...)
	output, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf(
			"taskwarrior modify failed: %w\noutput: %s",
			err,
			string(output),
		)
	}

	return nil
}

// Complete marks a task as done
func (c *Client) Complete(uuid string) error {
	cmd := c.prepareCmd(uuid, "done")
	output, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf(
			"taskwarrior done failed: %w\noutput: %s",
			err,
			string(output),
		)
	}

	return nil
}

// Delete deletes a task by UUID
func (c *Client) Delete(uuid string) error {
	cmd := c.prepareCmd(uuid, "delete", "rc.confirmation=off")
	output, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf(
			"taskwarrior delete failed: %w\noutput: %s",
			err,
			string(output),
		)
	}

	return nil
}

// GetByUUID retrieves a single task by UUID
func (c *Client) GetByUUID(uuid string) (*Task, error) {
	cmd := c.prepareCmd("rc.json.array=on", uuid, "export")
	output, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("taskwarrior export failed: %w", err)
	}

	var tasks []*Task
	if err := json.Unmarshal(output, &tasks); err != nil {
		return nil, fmt.Errorf("failed to parse task export: %w", err)
	}

	if len(tasks) == 0 {
		return nil, fmt.Errorf("task not found: %s", uuid)
	}

	return tasks[0], nil
}

// AddTask adds a new task with the specified fields
func (c *Client) AddTask(description string, fields map[string]string) error {
	args := []string{"add", description}

	// Add filter tags to ensure it matches our filter
	for _, filterTag := range c.filter {
		if strings.HasPrefix(filterTag, "+") {
			args = append(args, filterTag)
		}
	}

	for key, value := range fields {
		args = append(args, fmt.Sprintf("%s:%s", key, value))
	}

	cmd := c.prepareCmd(args...)
	output, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf(
			"taskwarrior add failed: %w\noutput: %s",
			err,
			string(output),
		)
	}

	return nil
}
