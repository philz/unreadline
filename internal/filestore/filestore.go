package filestore

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"syscall"
	"time"
)

// SessionData represents session metadata for persistence
type SessionData struct {
	ID           string    `json:"id"`
	Command      []string  `json:"command"`
	PID          int       `json:"pid"`
	OutputPath   string    `json:"output_path"`
	CreatedAt    time.Time `json:"created_at"`
	LastActivity time.Time `json:"last_activity"`
}

const storeDir = "/tmp/aiwrap-sessions"

// SaveSession saves session data to a file
func SaveSession(session *SessionData) error {
	if err := os.MkdirAll(storeDir, 0755); err != nil {
		return fmt.Errorf("failed to create store directory: %v", err)
	}

	data, err := json.Marshal(session)
	if err != nil {
		return fmt.Errorf("failed to marshal session: %v", err)
	}

	path := filepath.Join(storeDir, session.ID+".json")
	return os.WriteFile(path, data, 0644)
}

// LoadSession loads session data from a file
func LoadSession(sessionID string) (*SessionData, error) {
	path := filepath.Join(storeDir, sessionID+".json")
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("failed to read session file: %v", err)
	}

	var session SessionData
	if err := json.Unmarshal(data, &session); err != nil {
		return nil, fmt.Errorf("failed to unmarshal session: %v", err)
	}

	// Verify process is still running
	if !isProcessAlive(session.PID) {
		// Process is dead, remove stale session
		os.Remove(path)
		return nil, fmt.Errorf("process %d is no longer running", session.PID)
	}

	return &session, nil
}

// ListSessions returns all active sessions
func ListSessions() ([]*SessionData, error) {
	if _, err := os.Stat(storeDir); os.IsNotExist(err) {
		return nil, nil
	}

	entries, err := os.ReadDir(storeDir)
	if err != nil {
		return nil, fmt.Errorf("failed to read store directory: %v", err)
	}

	var sessions []*SessionData
	for _, entry := range entries {
		if !entry.IsDir() && filepath.Ext(entry.Name()) == ".json" {
			sessionID := entry.Name()[:len(entry.Name())-5] // Remove .json
			if session, err := LoadSession(sessionID); err == nil {
				sessions = append(sessions, session)
			}
			// Ignore errors (stale sessions will be cleaned up)
		}
	}

	return sessions, nil
}

// RemoveSession removes a session file
func RemoveSession(sessionID string) error {
	path := filepath.Join(storeDir, sessionID+".json")
	return os.Remove(path)
}

// isProcessAlive checks if a process is still running
func isProcessAlive(pid int) bool {
	process, err := os.FindProcess(pid)
	if err != nil {
		return false
	}
	return process.Signal(syscall.Signal(0)) == nil
}
