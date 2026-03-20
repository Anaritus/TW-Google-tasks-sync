# Quick Start Guide

Get up and running with tw-gsync in 5 minutes!

## Step 1: Install

```bash
cd ~/projects/taskwarrior-google-sync
make build
sudo make install
```

## Step 2: Get Google OAuth Credentials

1. Go to https://console.cloud.google.com/
2. Create a new project (or select existing)
3. Click "Enable APIs and Services"
4. Search for "Google Tasks API" and enable it
5. Go to "Credentials" → "Create Credentials" → "OAuth client ID"
6. Choose "Desktop app"
7. Copy your **Client ID** and **Client Secret**

## Step 3: Initialize

```bash
tw-gsync init
```

Enter your Client ID and Client Secret when prompted.

A browser will open - sign in with your Google account and authorize the app.

## Step 4: Configure Filter (Optional)

Edit `~/.config/tw-gsync/config.yaml`:

```yaml
taskwarrior:
  filter:
    - "+remind"  # Only sync tasks with +remind tag
```

## Step 5: Create Test Tasks

```bash
# Create a test task in Taskwarrior with the remind tag
task add "Test sync to Google" due:tomorrow +remind

# Verify it was created
task list +remind
```

## Step 6: Sync!

```bash
tw-gsync sync
```

You should see:

```
Starting synchronization...
Filter: [+remind]
Conflict strategy: last_write_wins

Creating new Google Task for TW task: Test sync to Google

✓ Synchronization complete!
  Created in Google Tasks:    1
  Updated in Google Tasks:    0
  Created in Taskwarrior:     0
  Updated in Taskwarrior:     0
  Deleted:                    0
  Conflicts resolved:         0
```

## Step 7: Verify in Google Tasks

Go to https://tasks.google.com/ and you should see your task!

## Step 8: Test Bidirectional Sync

1. In Google Tasks web interface, create a new task
2. Run `tw-gsync sync` again
3. Check Taskwarrior: `task list +remind`
4. Your new task should appear!

## Step 9: Set Up Automatic Sync (Optional)

### Using Cron

```bash
crontab -e
```

Add:

```cron
*/15 * * * * /usr/local/bin/tw-gsync sync >> ~/.local/share/tw-gsync/sync.log 2>&1
```

This syncs every 15 minutes.

## Common Issues

### "not authenticated" error

```bash
tw-gsync init
```

### Tasks not syncing

Make sure they have the filter tag:

```bash
task list +remind
```

### Check what's being synced

```bash
tw-gsync status
```

## Next Steps

- Read the full [README.md](README.md) for advanced features
- Customize conflict resolution in config
- Set up recurring tasks
- Configure multiple filters

Enjoy seamless task management! 🎉
