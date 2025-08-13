package session

import (
	"fmt"
	"io"
	"os"
	"os/exec"
	"sync"
	"syscall"
	"time"

	"github.com/creack/pty"
)

// Session represents an active aiwrap session
type Session struct {
	ID           string
	Command      []string
	PTY          *os.File
	Process      *os.Process
	OutputFile   *os.File
	OutputPath   string
	Buffer       []byte
	Mutex        sync.RWMutex
	CreatedAt    time.Time
	LastActivity time.Time
}

// Manager handles all active sessions
type Manager struct {
	sessions map[string]*Session
	mutex    sync.RWMutex
	counters map[string]int
}

// NewManager creates a new session manager
func NewManager() *Manager {
	return &Manager{
		sessions: make(map[string]*Session),
		counters: make(map[string]int),
	}
}

// generateSessionID creates a unique session ID based on command name
func (m *Manager) generateSessionID(cmdName string) string {
	m.mutex.Lock()
	defer m.mutex.Unlock()

	m.counters[cmdName]++
	return fmt.Sprintf("%s-%d", cmdName, m.counters[cmdName])
}

// CreateSession starts a new session with the given command
func (m *Manager) CreateSession(command []string) (*Session, error) {
	if len(command) == 0 {
		return nil, fmt.Errorf("command cannot be empty")
	}

	cmdName := command[0]
	sessionID := m.generateSessionID(cmdName)

	// Create output file
	outputFile, err := os.CreateTemp("/tmp", fmt.Sprintf("aiwrap-%s-*.txt", sessionID))
	if err != nil {
		return nil, fmt.Errorf("failed to create output file: %v", err)
	}

	// Create command
	cmd := exec.Command(command[0], command[1:]...)

	// Start with pty
	pttyFile, err := pty.Start(cmd)
	if err != nil {
		outputFile.Close()
		os.Remove(outputFile.Name())
		return nil, fmt.Errorf("failed to start command with pty: %v", err)
	}

	session := &Session{
		ID:           sessionID,
		Command:      command,
		PTY:          pttyFile,
		Process:      cmd.Process,
		OutputFile:   outputFile,
		OutputPath:   outputFile.Name(),
		Buffer:       make([]byte, 0),
		CreatedAt:    time.Now(),
		LastActivity: time.Now(),
	}

	// Start background goroutine to read output
	go session.readOutput()

	m.mutex.Lock()
	m.sessions[sessionID] = session
	m.mutex.Unlock()

	return session, nil
}

// GetSession retrieves a session by ID
func (m *Manager) GetSession(sessionID string) (*Session, bool) {
	m.mutex.RLock()
	defer m.mutex.RUnlock()

	session, exists := m.sessions[sessionID]
	return session, exists
}

// ListSessions returns all active sessions
func (m *Manager) ListSessions() map[string]*Session {
	m.mutex.RLock()
	defer m.mutex.RUnlock()

	result := make(map[string]*Session)
	for id, session := range m.sessions {
		result[id] = session
	}
	return result
}

// CloseSession terminates and removes a session
func (m *Manager) CloseSession(sessionID string) error {
	m.mutex.Lock()
	defer m.mutex.Unlock()

	session, exists := m.sessions[sessionID]
	if !exists {
		return fmt.Errorf("session %s not found", sessionID)
	}

	// Close the session
	err := session.Close()
	delete(m.sessions, sessionID)
	return err
}

// Write sends input to the session
func (s *Session) Write(input string) error {
	s.Mutex.Lock()
	defer s.Mutex.Unlock()

	s.LastActivity = time.Now()

	// Add newline if not present
	if len(input) > 0 && input[len(input)-1] != '\n' {
		input += "\n"
	}

	_, err := s.PTY.WriteString(input)
	return err
}

// ReadLatest returns the latest output from the session
func (s *Session) ReadLatest() string {
	s.Mutex.RLock()
	defer s.Mutex.RUnlock()

	return string(s.Buffer)
}

// Close terminates the session
func (s *Session) Close() error {
	var errs []error

	// Kill the process
	if s.Process != nil {
		if err := s.Process.Signal(syscall.SIGTERM); err != nil {
			errs = append(errs, err)
		}

		// Wait for process to exit, or kill it
		done := make(chan error, 1)
		go func() {
			_, err := s.Process.Wait()
			done <- err
		}()

		select {
		case <-done:
		case <-time.After(2 * time.Second):
			if err := s.Process.Kill(); err != nil {
				errs = append(errs, err)
			}
		}
	}

	// Close PTY
	if s.PTY != nil {
		if err := s.PTY.Close(); err != nil {
			errs = append(errs, err)
		}
	}

	// Close output file
	if s.OutputFile != nil {
		if err := s.OutputFile.Close(); err != nil {
			errs = append(errs, err)
		}
	}

	if len(errs) > 0 {
		return fmt.Errorf("errors closing session: %v", errs)
	}
	return nil
}

// readOutput continuously reads output from PTY in background
func (s *Session) readOutput() {
	defer func() {
		if r := recover(); r != nil {
			// Log panic but don't crash the whole program
			fmt.Fprintf(os.Stderr, "Session %s readOutput panic: %v\n", s.ID, r)
		}
	}()

	buffer := make([]byte, 4096)

	for {
		n, err := s.PTY.Read(buffer)
		if err != nil {
			if err == io.EOF {
				fmt.Fprintf(os.Stderr, "Session %s: PTY EOF\n", s.ID)
				break
			}
			// Log other errors but continue
			fmt.Fprintf(os.Stderr, "Session %s: PTY read error: %v\n", s.ID, err)
			continue
		}

		if n > 0 {
			data := buffer[:n]

			s.Mutex.Lock()
			s.Buffer = append(s.Buffer, data...)
			s.LastActivity = time.Now()
			s.Mutex.Unlock()

			// Write to output file
			if s.OutputFile != nil {
				s.OutputFile.Write(data)
				s.OutputFile.Sync()
			}
		}
	}

	fmt.Fprintf(os.Stderr, "Session %s: readOutput exiting\n", s.ID)
}
