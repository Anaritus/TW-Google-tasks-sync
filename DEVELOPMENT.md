# Development Guide

## Project Structure

```
taskwarrior-google-sync/
├── cmd/tw-gsync/          # Main CLI application
│   └── main.go            # Entry point with all subcommands
├── internal/
│   ├── auth/              # OAuth 2.0 authentication
│   │   └── oauth.go       # Token management and authorization flow
│   ├── config/            # Configuration management
│   │   └── config.go      # YAML config parsing and defaults
│   ├── gtasks/            # Google Tasks API client
│   │   ├── client.go      # API wrapper for CRUD operations
│   │   └── mapper.go      # TW ↔ GT field conversion
│   ├── storage/           # Persistence layer
│   │   └── db.go          # SQLite sync state tracking
│   ├── sync/              # Synchronization engine
│   │   └── engine.go      # Bidirectional sync logic
│   └── taskwarrior/       # Taskwarrior interface
│       ├── client.go      # CLI wrapper for task commands
│       └── types.go       # Task data structures
├── config/
│   └── config.yaml.example
├── README.md
├── QUICKSTART.md
└── DEVELOPMENT.md (this file)
```

## Architecture

### Data Flow

```
Taskwarrior ←→ Sync Engine ←→ Google Tasks
                    ↓
                SQLite DB (sync state)
```

### Sync Algorithm

1. **Fetch** tasks from both systems
2. **Build** UUID/ID lookup maps
3. **For each Taskwarrior task:**
   - If no Google Task exists → Create
   - If Google Task exists → Compare modification times
   - If both modified → Resolve conflict
4. **For each Google Task:**
   - If no TW UUID in notes → Import (new from Google)
   - If TW UUID exists but task deleted in TW → Delete from Google

### Conflict Resolution

Three strategies (configurable):

- **`last_write_wins`**: Compare `modified` timestamps
- **`google_wins`**: Always use Google Tasks version
- **`taskwarrior_wins`**: Always use Taskwarrior version

### Field Mapping

Metadata is embedded in Google Tasks `notes` field:

```
tw-uuid:abc123-def456-...
project:work
tags:important,urgent
priority:H
---
[2026-03-20 10:30] First annotation
[2026-03-20 11:00] Second annotation
```

This ensures:
- UUID survives manual edits
- Round-trip conversion is lossless
- Metadata visible to users (transparency)

## Building

```bash
# Build
make build

# Install to /usr/local/bin
sudo make install

# Clean build artifacts
make clean

# Format code
make fmt

# Vet code
make vet

# Run tests
make test
```

## Testing

### Manual Testing

1. **Create test tasks:**
   ```bash
   task add "Test 1" due:tomorrow +remind
   task add "Test 2" project:work +remind
   ```

2. **Run sync:**
   ```bash
   ./build/tw-gsync sync --verbose
   ```

3. **Verify in Google Tasks:**
   - Visit https://tasks.google.com/
   - Check tasks appear

4. **Test reverse sync:**
   - Create task in Google Tasks
   - Run sync again
   - Verify in `task list`

### Unit Tests (TODO)

```go
// Example test structure
func TestToGoogleTask(t *testing.T) {
    tw := &taskwarrior.Task{
        UUID:        "test-uuid",
        Description: "Test task",
        Status:      "pending",
    }
    
    gt := gtasks.ToGoogleTask(tw)
    
    if gt.Title != "Test task" {
        t.Errorf("Expected 'Test task', got '%s'", gt.Title)
    }
}
```

## Adding Features

### Adding a New Subcommand

1. Add handler in `cmd/tw-gsync/main.go`:
   ```go
   case "newcommand":
       cmdNewCommand()
   ```

2. Implement the function:
   ```go
   func cmdNewCommand() {
       // Implementation
   }
   ```

3. Update `printUsage()` to document it

### Adding a New Config Option

1. Update `internal/config/config.go`:
   ```go
   type SyncConfig struct {
       NewOption string `yaml:"new_option"`
   }
   ```

2. Update `DefaultConfig()` with default value

3. Use in sync engine or client

### Adding a New Field Mapping

1. Update `internal/taskwarrior/types.go` if needed
2. Modify `ToGoogleTask()` and `FromGoogleTask()` in mapper
3. Update `buildNotesFromTaskwarrior()` if storing in notes
4. Update `parseNotesIntoTaskwarrior()` for reverse mapping

## Debugging

### Enable Verbose Logging

```bash
tw-gsync sync --verbose
```

### Inspect Sync State

```bash
sqlite3 ~/.config/tw-gsync/sync.db
```

```sql
SELECT * FROM sync_state;
SELECT * FROM sync_metadata;
```

### Reset Everything

```bash
tw-gsync reset
rm ~/.config/tw-gsync/token.json
rm ~/.config/tw-gsync/config.yaml
```

## Common Issues During Development

### Import Cycles

If you get import cycle errors:
- Keep packages independent
- Use interfaces to break cycles
- Move shared types to a common package

### OAuth Token Expiry

Tokens refresh automatically via `oauth2` library. If issues persist:
```bash
rm ~/.config/tw-gsync/token.json
tw-gsync init
```

### SQLite Locked

If database is locked:
```bash
pkill tw-gsync
rm ~/.config/tw-gsync/sync.db
```

## Code Style

- Use `gofmt` for formatting (enforced by `make fmt`)
- Keep functions under 100 lines
- Add comments for exported functions
- Use meaningful variable names
- Error messages should be lowercase, no punctuation

## Dependencies

- **gopkg.in/yaml.v3**: YAML parsing
- **golang.org/x/oauth2**: OAuth 2.0 flow
- **google.golang.org/api/tasks/v1**: Google Tasks API
- **github.com/mattn/go-sqlite3**: SQLite driver

## Future Enhancements

Potential improvements (PRs welcome!):

- [ ] Dry-run mode implementation
- [ ] Unit tests for all packages
- [ ] Integration tests with mock API
- [ ] Support for multiple task lists
- [ ] Task dependencies (TW → GT links)
- [ ] Attachments support
- [ ] Batch operations for better performance
- [ ] Webhooks for real-time sync
- [ ] Desktop notification on conflicts
- [ ] GUI configuration tool
- [ ] Docker container
- [ ] Homebrew formula
- [ ] AUR package

## Performance Considerations

- **API Rate Limits**: Google Tasks API has quotas (50k requests/day)
- **Batch Operations**: Consider batching updates
- **Incremental Sync**: Track last sync time to avoid re-syncing everything
- **Database Indexing**: Already indexed on `tw_uuid` and `gt_id`

## Security

- **Token Storage**: OAuth tokens stored in `~/.config/tw-gsync/token.json` (0600 permissions)
- **Config Storage**: Config in `~/.config/tw-gsync/config.yaml` (0600 permissions)
- **No Secrets in Repo**: `.gitignore` excludes sensitive files
- **OAuth Flow**: Uses localhost redirect (port 8080)

## Release Process

1. Update version in `cmd/tw-gsync/main.go`
2. Update `CHANGELOG.md`
3. Tag release: `git tag v0.2.0`
4. Build binaries: `make build`
5. Create GitHub release with binaries

## Contributing

1. Fork the repository
2. Create a feature branch
3. Make your changes
4. Run `make fmt && make vet`
5. Test thoroughly
6. Submit a pull request

## License

MIT License - see LICENSE file
