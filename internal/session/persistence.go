package session

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"syscall"
)

// SessionInfo represents serializable session metadata
type SessionInfo struct {
	ID           string   `json:"id"`
	Command      []string `json:"command"`
	PID          int      `json:"pid"`
	OutputPath   string   `json:"output_path"`
	CreatedAt    string   `json:"created_at"`
	LastActivity string   `json:"last_activity"`
}

const sessionDir = "/tmp/aiwrap-sessions"

// SaveSession persists session metadata
func (m *Manager) SaveSession(session *Session) error {
	// Ensure session directory exists
	if err := os.MkdirAll(sessionDir, 0755); err != nil {
		return fmt.Errorf("failed to create session directory: %v", err)
	}

	info := SessionInfo{
		ID:           session.ID,
		Command:      session.Command,
		PID:          session.Process.Pid,
		OutputPath:   session.OutputPath,
		CreatedAt:    session.CreatedAt.Format("2006-01-02T15:04:05Z07:00"),
		LastActivity: session.LastActivity.Format("2006-01-02T15:04:05Z07:00"),
	}

	data, err := json.Marshal(info)
	if err != nil {
		return fmt.Errorf("failed to marshal session info: %v", err)
	}

	sessionFile := filepath.Join(sessionDir, session.ID+".json")
	return os.WriteFile(sessionFile, data, 0644)
}

// LoadSessions restores sessions from persistent storage
func (m *Manager) LoadSessions() error {
	// Check if session directory exists
	if _, err := os.Stat(sessionDir); os.IsNotExist(err) {
		return nil // No sessions to load
	}

	entries, err := os.ReadDir(sessionDir)
	if err != nil {
		return fmt.Errorf("failed to read session directory: %v", err)
	}

	for _, entry := range entries {
		if !entry.IsDir() && filepath.Ext(entry.Name()) == ".json" {
			if err := m.loadSession(entry.Name()); err != nil {
				// Log error but continue loading other sessions
				fmt.Fprintf(os.Stderr, "Warning: failed to load session %s: %v\n", entry.Name(), err)
			}
		}
	}

	return nil
}

func (m *Manager) loadSession(filename string) error {
	sessionFile := filepath.Join(sessionDir, filename)
	data, err := os.ReadFile(sessionFile)
	if err != nil {
		return fmt.Errorf("failed to read session file: %v", err)
	}

	var info SessionInfo
	if err := json.Unmarshal(data, &info); err != nil {
		return fmt.Errorf("failed to unmarshal session info: %v", err)
	}

	// Check if process is still running
	process, err := os.FindProcess(info.PID)
	if err != nil {
		// Process not found, remove stale session file
		os.Remove(sessionFile)
		return fmt.Errorf("process not found: %v", err)
	}

	// Check if process is still alive by sending signal 0
	if err := process.Signal(syscall.Signal(0)); err != nil {
		// Process is dead, remove stale session file
		os.Remove(sessionFile)
		return fmt.Errorf("process is dead: %v", err)
	}

	// Try to reconnect to the process (this is tricky with PTY)
	// For now, we'll consider sessions as non-recoverable across restarts
	// But we'll keep the session file for reference

	return fmt.Errorf("session recovery not implemented yet")
}

// RemoveSession removes session metadata from persistent storage
func (m *Manager) RemoveSession(sessionID string) {
	sessionFile := filepath.Join(sessionDir, sessionID+".json")
	os.Remove(sessionFile)
}
