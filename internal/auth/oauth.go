package auth

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"path/filepath"

	"golang.org/x/oauth2"
	"golang.org/x/oauth2/google"
	"google.golang.org/api/tasks/v1"
)

type Manager struct {
	config    *oauth2.Config
	tokenPath string
}

func NewManager(clientID, clientSecret, tokenPath string) *Manager {
	return &Manager{
		config: &oauth2.Config{
			ClientID:     clientID,
			ClientSecret: clientSecret,
			Endpoint:     google.Endpoint,
			RedirectURL:  "http://localhost:8080/oauth2callback",
			Scopes:       []string{tasks.TasksScope},
		},
		tokenPath: tokenPath,
	}
}

// GetClient returns an authenticated HTTP client
func (m *Manager) GetClient(ctx context.Context) (*http.Client, error) {
	token, err := m.loadToken()
	if err != nil {
		return nil, fmt.Errorf("failed to load token: %w", err)
	}

	return m.config.Client(ctx, token), nil
}

// Authorize performs the OAuth flow and saves the token
func (m *Manager) Authorize(ctx context.Context) error {
	authURL := m.config.AuthCodeURL("state-token", oauth2.AccessTypeOffline)
	fmt.Printf("Visit this URL to authorize:\n%s\n\n", authURL)

	// Start local server to receive callback
	codeChan := make(chan string)
	errChan := make(chan error)

	server := &http.Server{Addr: ":8080"}
	http.HandleFunc("/oauth2callback", func(w http.ResponseWriter, r *http.Request) {
		code := r.URL.Query().Get("code")
		if code == "" {
			errChan <- fmt.Errorf("no code in callback")
			return
		}
		fmt.Fprintf(w, "Authorization successful! You can close this window.")
		codeChan <- code
	})

	go func() {
		if err := server.ListenAndServe(); err != http.ErrServerClosed {
			errChan <- err
		}
	}()

	var code string
	select {
	case code = <-codeChan:
	case err := <-errChan:
		return err
	case <-ctx.Done():
		return ctx.Err()
	}

	server.Shutdown(ctx)

	// Exchange code for token
	token, err := m.config.Exchange(ctx, code)
	if err != nil {
		return fmt.Errorf("failed to exchange code for token: %w", err)
	}

	return m.saveToken(token)
}

func (m *Manager) loadToken() (*oauth2.Token, error) {
	data, err := os.ReadFile(m.tokenPath)
	if err != nil {
		return nil, err
	}

	var token oauth2.Token
	if err := json.Unmarshal(data, &token); err != nil {
		return nil, err
	}

	return &token, nil
}

func (m *Manager) saveToken(token *oauth2.Token) error {
	if err := os.MkdirAll(filepath.Dir(m.tokenPath), 0700); err != nil {
		return err
	}

	data, err := json.Marshal(token)
	if err != nil {
		return err
	}

	return os.WriteFile(m.tokenPath, data, 0600)
}

// HasToken returns true if a token file exists
func (m *Manager) HasToken() bool {
	_, err := os.Stat(m.tokenPath)
	return err == nil
}

// TokenPath returns the path where tokens are stored
func TokenPath() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(
		home,
		".config",
		"tw-gsync",
		"token.json",
	), nil
}
