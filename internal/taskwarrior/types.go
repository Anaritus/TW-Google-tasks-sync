package taskwarrior

import (
	"encoding/json"
	"time"
)

// TaskwarriorTime handles the custom timestamp format used by Taskwarrior
type TaskwarriorTime struct {
	time.Time
}

// UnmarshalJSON implements json.Unmarshaler for TaskwarriorTime
func (t *TaskwarriorTime) UnmarshalJSON(data []byte) error {
	var s string
	if err := json.Unmarshal(data, &s); err != nil {
		return err
	}

	if s == "" {
		return nil
	}

	// Taskwarrior uses format: 20260411T210000Z
	parsed, err := time.Parse("20060102T150405Z", s)
	if err != nil {
		return err
	}

	t.Time = parsed
	return nil
}

// MarshalJSON implements json.Marshaler for TaskwarriorTime
func (t TaskwarriorTime) MarshalJSON() ([]byte, error) {
	if t.Time.IsZero() {
		return []byte("null"), nil
	}
	return json.Marshal(t.Time.Format("20060102T150405Z"))
}

type Task struct {
	ID          int              `json:"id,omitempty"`
	UUID        string           `json:"uuid"`
	Description string           `json:"description"`
	Status      string           `json:"status"`
	Due         *TaskwarriorTime `json:"due,omitempty"`
	Entry       TaskwarriorTime  `json:"entry"`
	Modified    TaskwarriorTime  `json:"modified"`
	End         *TaskwarriorTime `json:"end,omitempty"`
	Project     string           `json:"project,omitempty"`
	Tags        []string         `json:"tags,omitempty"`
	Priority    string           `json:"priority,omitempty"`
	Annotations []Annotation     `json:"annotations,omitempty"`
	Recur       string           `json:"recur,omitempty"`
	Parent      string           `json:"parent,omitempty"`
	Mask        string           `json:"mask,omitempty"`
	Urgency     float64          `json:"urgency,omitempty"`
}

type Annotation struct {
	Entry       TaskwarriorTime `json:"entry"`
	Description string          `json:"description"`
}

// IsRecurring returns true if this is a recurring task
func (t *Task) IsRecurring() bool {
	return t.Recur != "" || t.Parent != ""
}

// IsRecurringParent returns true if this is the parent template
func (t *Task) IsRecurringParent() bool {
	return t.Recur != "" && t.Status == "recurring"
}

// IsRecurringInstance returns true if this is an instance
func (t *Task) IsRecurringInstance() bool {
	return t.Parent != ""
}

// ShouldSync returns true if this task should be synced
// (skip recurring parent templates, only sync instances)
func (t *Task) ShouldSync() bool {
	if t.IsRecurringParent() {
		return false
	}
	return true
}
