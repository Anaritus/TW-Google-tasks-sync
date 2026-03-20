package gtasks

import (
	"fmt"
	"strings"
	"time"

	"github.com/yourusername/taskwarrior-google-sync/internal/taskwarrior"
	"google.golang.org/api/tasks/v1"
)

// ToGoogleTask converts a Taskwarrior task to a Google Task
func ToGoogleTask(tw *taskwarrior.Task) *tasks.Task {
	gt := &tasks.Task{
		Title: tw.Description,
	}

	// Set due date if present (RFC 3339 format)
	if tw.Due != nil && !tw.Due.Time.IsZero() {
		gt.Due = tw.Due.Time.Format(time.RFC3339)
	}

	// Set status and completion time
	if tw.Status == "completed" {
		gt.Status = "completed"
		if tw.End != nil && !tw.End.Time.IsZero() {
			completed := tw.End.Time.Format(time.RFC3339)
			gt.Completed = &completed
		}
	} else {
		gt.Status = "needsAction"
	}

	// Build notes field with metadata
	notes := buildNotesFromTaskwarrior(tw)
	if notes != "" {
		gt.Notes = notes
	}

	return gt
}

// FromGoogleTask converts a Google Task to a Taskwarrior task
func FromGoogleTask(gt *tasks.Task) (*taskwarrior.Task, error) {
	tw := &taskwarrior.Task{
		Description: gt.Title,
		Entry:       taskwarrior.TaskwarriorTime{Time: time.Now()},
	}

	// Parse due date
	if gt.Due != "" {
		due, err := time.Parse(time.RFC3339, gt.Due)
		if err == nil {
			tw.Due = &taskwarrior.TaskwarriorTime{Time: due}
		}
	}

	// Set status
	if gt.Status == "completed" {
		tw.Status = "completed"
		if gt.Completed != nil && *gt.Completed != "" {
			completed, err := time.Parse(time.RFC3339, *gt.Completed)
			if err == nil {
				tw.End = &taskwarrior.TaskwarriorTime{Time: completed}
			}
		}
	} else {
		tw.Status = "pending"
	}

	// Parse metadata from notes
	if gt.Notes != "" {
		parseNotesIntoTaskwarrior(gt.Notes, tw)
	}

	return tw, nil
}

// UpdateGoogleTaskFromTaskwarrior updates a Google Task with TW data
func UpdateGoogleTaskFromTaskwarrior(gt *tasks.Task, tw *taskwarrior.Task) {
	gt.Title = tw.Description

	if tw.Due != nil && !tw.Due.Time.IsZero() {
		gt.Due = tw.Due.Time.Format(time.RFC3339)
	} else {
		gt.Due = ""
	}

	if tw.Status == "completed" {
		gt.Status = "completed"
		if tw.End != nil && !tw.End.Time.IsZero() {
			completed := tw.End.Time.Format(time.RFC3339)
			gt.Completed = &completed
		}
	} else {
		gt.Status = "needsAction"
		gt.Completed = nil
	}

	notes := buildNotesFromTaskwarrior(tw)
	gt.Notes = notes
}

func buildNotesFromTaskwarrior(tw *taskwarrior.Task) string {
	var parts []string

	// Store UUID
	parts = append(parts, fmt.Sprintf("tw-uuid:%s", tw.UUID))

	// Store project
	if tw.Project != "" {
		parts = append(parts, fmt.Sprintf("project:%s", tw.Project))
	}

	// Store tags
	if len(tw.Tags) > 0 {
		parts = append(parts, fmt.Sprintf("tags:%s", strings.Join(tw.Tags, ",")))
	}

	// Store priority
	if tw.Priority != "" {
		parts = append(parts, fmt.Sprintf("priority:%s", tw.Priority))
	}

	// Store recurrence info if present
	if tw.Recur != "" {
		parts = append(parts, fmt.Sprintf("recur:%s", tw.Recur))
	}
	if tw.Parent != "" {
		parts = append(parts, fmt.Sprintf("parent:%s", tw.Parent))
	}

	// Store annotations
	if len(tw.Annotations) > 0 {
		parts = append(parts, "---")
		for _, ann := range tw.Annotations {
			parts = append(
				parts,
				fmt.Sprintf(
					"[%s] %s",
					ann.Entry.Time.Format("2006-01-02 15:04"),
					ann.Description,
				),
			)
		}
	}

	return strings.Join(parts, "\n")
}

func parseNotesIntoTaskwarrior(notes string, tw *taskwarrior.Task) {
	lines := strings.Split(notes, "\n")
	inAnnotations := false

	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}

		if line == "---" {
			inAnnotations = true
			continue
		}

		if inAnnotations {
			// Parse annotation: [2006-01-02 15:04] description
			if strings.HasPrefix(line, "[") {
				if idx := strings.Index(line, "]"); idx > 0 {
					timeStr := line[1:idx]
					desc := strings.TrimSpace(line[idx+1:])
					if t, err := time.Parse("2006-01-02 15:04", timeStr); err == nil {
						tw.Annotations = append(tw.Annotations, taskwarrior.Annotation{
							Entry:       taskwarrior.TaskwarriorTime{Time: t},
							Description: desc,
						})
					}
				}
			}
			continue
		}

		// Parse metadata key:value
		parts := strings.SplitN(line, ":", 2)
		if len(parts) != 2 {
			continue
		}

		key := strings.TrimSpace(parts[0])
		value := strings.TrimSpace(parts[1])

		switch key {
		case "tw-uuid":
			tw.UUID = value
		case "project":
			tw.Project = value
		case "tags":
			if value != "" {
				tw.Tags = strings.Split(value, ",")
			}
		case "priority":
			tw.Priority = value
		case "recur":
			tw.Recur = value
		case "parent":
			tw.Parent = value
		}
	}
}

// ExtractTaskwarriorUUID extracts the TW UUID from Google Task notes
func ExtractTaskwarriorUUID(gt *tasks.Task) string {
	if gt.Notes == "" {
		return ""
	}

	lines := strings.Split(gt.Notes, "\n")
	for _, line := range lines {
		if strings.HasPrefix(line, "tw-uuid:") {
			return strings.TrimSpace(strings.TrimPrefix(line, "tw-uuid:"))
		}
	}
	return ""
}
