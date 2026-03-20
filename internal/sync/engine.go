package sync

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/yourusername/taskwarrior-google-sync/internal/gtasks"
	"github.com/yourusername/taskwarrior-google-sync/internal/storage"
	"github.com/yourusername/taskwarrior-google-sync/internal/taskwarrior"
	"google.golang.org/api/tasks/v1"
)

type Engine struct {
	twClient *taskwarrior.Client
	gtClient *gtasks.Client
	db       *storage.DB
	strategy ConflictStrategy
}

type ConflictStrategy string

const (
	LastWriteWins   ConflictStrategy = "last_write_wins"
	GoogleWins      ConflictStrategy = "google_wins"
	TaskwarriorWins ConflictStrategy = "taskwarrior_wins"
)

type SyncStats struct {
	TwToGtCreated int
	TwToGtUpdated int
	GtToTwCreated int
	GtToTwUpdated int
	Deleted       int
	Conflicts     int
	Errors        []error
}

func NewEngine(
	twClient *taskwarrior.Client,
	gtClient *gtasks.Client,
	db *storage.DB,
	strategy ConflictStrategy,
) *Engine {
	return &Engine{
		twClient: twClient,
		gtClient: gtClient,
		db:       db,
		strategy: strategy,
	}
}

// Sync performs bidirectional synchronization
func (e *Engine) Sync(ctx context.Context) (*SyncStats, error) {
	stats := &SyncStats{}

	// Fetch all tasks from both systems
	twTasks, err := e.twClient.Export()
	if err != nil {
		return nil, fmt.Errorf("failed to export taskwarrior tasks: %w", err)
	}

	gtTasks, err := e.gtClient.ListTasks(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to list google tasks: %w", err)
	}

	// Build lookup maps
	twByUUID := make(map[string]*taskwarrior.Task)
	for _, task := range twTasks {
		if task.ShouldSync() {
			twByUUID[task.UUID] = task
		}
	}

	gtByID := make(map[string]*tasks.Task)
	gtByTwUUID := make(map[string]*tasks.Task)
	for _, task := range gtTasks {
		gtByID[task.Id] = task
		if uuid := gtasks.ExtractTaskwarriorUUID(task); uuid != "" {
			gtByTwUUID[uuid] = task
		}
	}

	// Process Taskwarrior tasks
	for uuid, twTask := range twByUUID {
		if err := e.syncTaskwarriorTask(
			ctx,
			twTask,
			gtByTwUUID[uuid],
			stats,
		); err != nil {
			stats.Errors = append(
				stats.Errors,
				fmt.Errorf("failed to sync TW task %s: %w", uuid, err),
			)
		}
	}

	// Process Google Tasks that don't have TW UUID (new from Google)
	for gtID, gtTask := range gtByID {
		twUUID := gtasks.ExtractTaskwarriorUUID(gtTask)
		if twUUID == "" {
			// New task created in Google
			if err := e.importFromGoogle(ctx, gtTask, stats); err != nil {
				stats.Errors = append(
					stats.Errors,
					fmt.Errorf("failed to import GT task %s: %w", gtID, err),
				)
			}
		} else if _, exists := twByUUID[twUUID]; !exists {
			// Task was deleted in Taskwarrior
			if err := e.handleDeletedTaskwarriorTask(
				ctx,
				gtTask,
				stats,
			); err != nil {
				stats.Errors = append(
					stats.Errors,
					fmt.Errorf("failed to handle deleted task: %w", err),
				)
			}
		}
	}

	return stats, nil
}

func (e *Engine) syncTaskwarriorTask(
	ctx context.Context,
	twTask *taskwarrior.Task,
	gtTask *tasks.Task,
	stats *SyncStats,
) error {
	state, err := e.db.GetByTaskwarriorUUID(twTask.UUID)
	if err != nil {
		return err
	}

	if gtTask == nil {
		// Task doesn't exist in Google, create it
		return e.createInGoogle(ctx, twTask, stats)
	}

	// Task exists in both systems, check for updates
	return e.syncExistingTask(ctx, twTask, gtTask, state, stats)
}

func (e *Engine) createInGoogle(
	ctx context.Context,
	twTask *taskwarrior.Task,
	stats *SyncStats,
) error {
	log.Printf("Creating new Google Task for TW task: %s", twTask.Description)

	gtTask := gtasks.ToGoogleTask(twTask)
	created, err := e.gtClient.CreateTask(ctx, gtTask)
	if err != nil {
		return err
	}

	// Save sync state
	state := &storage.SyncState{
		TwUUID:           twTask.UUID,
		GtID:             created.Id,
		LastSyncTwMod:    twTask.Modified.Time,
		LastSyncGtUpdate: parseGoogleTime(created.Updated),
		Etag:             created.Etag,
	}
	if err := e.db.Save(state); err != nil {
		return err
	}

	stats.TwToGtCreated++
	return nil
}

func (e *Engine) syncExistingTask(
	ctx context.Context,
	twTask *taskwarrior.Task,
	gtTask *tasks.Task,
	state *storage.SyncState,
	stats *SyncStats,
) error {
	gtUpdated := parseGoogleTime(gtTask.Updated)

	twModified := !twTask.Modified.Time.Equal(state.LastSyncTwMod)
	gtModified := !gtUpdated.Equal(state.LastSyncGtUpdate)

	if !twModified && !gtModified {
		// Nothing changed
		return nil
	}

	if twModified && !gtModified {
		// Only TW changed, update Google
		return e.updateGoogle(ctx, twTask, gtTask, stats)
	}

	if !twModified && gtModified {
		// Only Google changed, update TW
		return e.updateTaskwarrior(ctx, twTask, gtTask, stats)
	}

	// Both changed - conflict!
	return e.handleConflict(ctx, twTask, gtTask, state, stats)
}

func (e *Engine) updateGoogle(
	ctx context.Context,
	twTask *taskwarrior.Task,
	gtTask *tasks.Task,
	stats *SyncStats,
) error {
	log.Printf("Updating Google Task: %s", twTask.Description)

	gtasks.UpdateGoogleTaskFromTaskwarrior(gtTask, twTask)
	updated, err := e.gtClient.UpdateTask(ctx, gtTask)
	if err != nil {
		return err
	}

	state := &storage.SyncState{
		TwUUID:           twTask.UUID,
		GtID:             gtTask.Id,
		LastSyncTwMod:    twTask.Modified.Time,
		LastSyncGtUpdate: parseGoogleTime(updated.Updated),
		Etag:             updated.Etag,
	}
	if err := e.db.Save(state); err != nil {
		return err
	}

	stats.TwToGtUpdated++
	return nil
}

func (e *Engine) updateTaskwarrior(
	ctx context.Context,
	twTask *taskwarrior.Task,
	gtTask *tasks.Task,
	stats *SyncStats,
) error {
	log.Printf("Updating Taskwarrior task: %s", gtTask.Title)

	// Parse updated task from Google
	updated, err := gtasks.FromGoogleTask(gtTask)
	if err != nil {
		return err
	}

	// Build modification map
	mods := make(map[string]string)

	if updated.Description != twTask.Description {
		mods["description"] = updated.Description
	}

	if updated.Due != nil && (twTask.Due == nil || !updated.Due.Time.Equal(twTask.Due.Time)) {
		mods["due"] = updated.Due.Time.Format("20060102T150405Z")
	} else if updated.Due == nil && twTask.Due != nil {
		mods["due"] = ""
	}

	// Handle completion status
	if updated.Status == "completed" && twTask.Status != "completed" {
		if err := e.twClient.Complete(twTask.UUID); err != nil {
			return err
		}
	} else if len(mods) > 0 {
		if err := e.twClient.Modify(twTask.UUID, mods); err != nil {
			return err
		}
	}

	// Update sync state
	state := &storage.SyncState{
		TwUUID:           twTask.UUID,
		GtID:             gtTask.Id,
		LastSyncTwMod:    time.Now(),
		LastSyncGtUpdate: parseGoogleTime(gtTask.Updated),
		Etag:             gtTask.Etag,
	}
	if err := e.db.Save(state); err != nil {
		return err
	}

	stats.GtToTwUpdated++
	return nil
}

func (e *Engine) handleConflict(
	ctx context.Context,
	twTask *taskwarrior.Task,
	gtTask *tasks.Task,
	state *storage.SyncState,
	stats *SyncStats,
) error {
	log.Printf("CONFLICT detected for task: %s", twTask.Description)
	stats.Conflicts++

	gtUpdated := parseGoogleTime(gtTask.Updated)

	var winner string
	switch e.strategy {
	case GoogleWins:
		winner = "google"
	case TaskwarriorWins:
		winner = "taskwarrior"
	case LastWriteWins:
		if twTask.Modified.After(gtUpdated) {
			winner = "taskwarrior"
		} else {
			winner = "google"
		}
	}

	log.Printf("Conflict resolution: %s wins", winner)

	if winner == "google" {
		return e.updateTaskwarrior(ctx, twTask, gtTask, stats)
	}
	return e.updateGoogle(ctx, twTask, gtTask, stats)
}

func (e *Engine) importFromGoogle(
	ctx context.Context,
	gtTask *tasks.Task,
	stats *SyncStats,
) error {
	log.Printf("Importing new task from Google: %s", gtTask.Title)

	twTask, err := gtasks.FromGoogleTask(gtTask)
	if err != nil {
		return err
	}

	// Add task to taskwarrior
	fields := make(map[string]string)
	if twTask.Due != nil {
		fields["due"] = twTask.Due.Format("20060102T150405Z")
	}
	if twTask.Project != "" {
		fields["project"] = twTask.Project
	}
	if twTask.Priority != "" {
		fields["priority"] = twTask.Priority
	}

	if err := e.twClient.AddTask(twTask.Description, fields); err != nil {
		return err
	}

	// Re-fetch to get UUID
	tasks, err := e.twClient.Export()
	if err != nil {
		return err
	}

	// Find the newly created task by description and timestamp
	var newTask *taskwarrior.Task
	for _, t := range tasks {
		if t.Description == twTask.Description &&
			time.Since(t.Entry.Time) < 5*time.Second {
			newTask = t
			break
		}
	}

	if newTask == nil {
		return fmt.Errorf("failed to find newly created task")
	}

	// Update Google Task with TW UUID
	gtasks.UpdateGoogleTaskFromTaskwarrior(gtTask, newTask)
	updated, err := e.gtClient.UpdateTask(ctx, gtTask)
	if err != nil {
		return err
	}

	// Save sync state
	state := &storage.SyncState{
		TwUUID:           newTask.UUID,
		GtID:             gtTask.Id,
		LastSyncTwMod:    newTask.Modified.Time,
		LastSyncGtUpdate: parseGoogleTime(updated.Updated),
		Etag:             updated.Etag,
	}
	if err := e.db.Save(state); err != nil {
		return err
	}

	stats.GtToTwCreated++
	return nil
}

func (e *Engine) handleDeletedTaskwarriorTask(
	ctx context.Context,
	gtTask *tasks.Task,
	stats *SyncStats,
) error {
	log.Printf("Deleting Google Task (deleted in TW): %s", gtTask.Title)

	if err := e.gtClient.DeleteTask(ctx, gtTask.Id); err != nil {
		return err
	}

	if err := e.db.DeleteByGoogleTaskID(gtTask.Id); err != nil {
		return err
	}

	stats.Deleted++
	return nil
}

func parseGoogleTime(timeStr string) time.Time {
	t, err := time.Parse(time.RFC3339, timeStr)
	if err != nil {
		return time.Time{}
	}
	return t
}
