package daemon

import (
	"aiwrap/internal/session"
	"encoding/json"
	"fmt"
	"net"
	"os"
	"strings"
	"syscall"
	"time"
)

const (
	socketPath = "/tmp/aiwrap.sock"
	pidPath    = "/tmp/aiwrap.pid"
)

// Request represents a client request to the daemon
type Request struct {
	Command string   `json:"command"`
	Args    []string `json:"args"`
}

// Response represents a daemon response to the client
type Response struct {
	Success bool   `json:"success"`
	Message string `json:"message"`
	Data    string `json:"data"`
}

// Daemon manages aiwrap sessions
type Daemon struct {
	manager  *session.Manager
	listener net.Listener
}

// NewDaemon creates a new daemon instance
func NewDaemon() *Daemon {
	return &Daemon{
		manager: session.NewManager(),
	}
}

// Start starts the daemon
func (d *Daemon) Start() error {
	// Remove existing socket if it exists
	os.Remove(socketPath)

	// Create Unix socket
	listener, err := net.Listen("unix", socketPath)
	if err != nil {
		return fmt.Errorf("failed to create socket: %v", err)
	}
	d.listener = listener

	// Write PID file
	if err := d.writePidFile(); err != nil {
		return fmt.Errorf("failed to write PID file: %v", err)
	}

	// Remove debug prints - they interfere with background execution
	// fmt.Printf("Daemon started, listening on %s\n", socketPath)

	// Handle requests
	for {
		conn, err := listener.Accept()
		if err != nil {
			// fmt.Printf("Accept error: %v\n", err)
			continue
		}

		// fmt.Printf("Got connection\n")
		go d.handleConnection(conn)
	}
}

func (d *Daemon) writePidFile() error {
	pid := os.Getpid()
	return os.WriteFile(pidPath, []byte(fmt.Sprintf("%d", pid)), 0644)
}

func (d *Daemon) handleConnection(conn net.Conn) {
	defer func() {
		if r := recover(); r != nil {
			fmt.Fprintf(os.Stderr, "Connection handler panic: %v\n", r)
		}
		conn.Close()
	}()

	decoder := json.NewDecoder(conn)
	encoder := json.NewEncoder(conn)

	var req Request
	if err := decoder.Decode(&req); err != nil {
		encoder.Encode(Response{Success: false, Message: fmt.Sprintf("Invalid request: %v", err)})
		return
	}

	resp := d.handleRequest(req)
	encoder.Encode(resp)
}

func (d *Daemon) handleRequest(req Request) Response {
	defer func() {
		if r := recover(); r != nil {
			fmt.Fprintf(os.Stderr, "Request handler panic for %s: %v\n", req.Command, r)
		}
	}()

	switch req.Command {
	case "run":
		return d.handleRun(req.Args)
	case "write":
		return d.handleWrite(req.Args)
	case "read":
		return d.handleRead(req.Args)
	case "close":
		return d.handleClose(req.Args)
	case "list":
		return d.handleList()
	case "shutdown":
		d.shutdown()
		return Response{Success: true, Message: "Daemon shutting down"}
	default:
		return Response{Success: false, Message: fmt.Sprintf("Unknown command: %s", req.Command)}
	}
}

func (d *Daemon) handleRun(args []string) Response {
	if len(args) == 0 {
		return Response{Success: false, Message: "No command specified"}
	}

	sess, err := d.manager.CreateSession(args)
	if err != nil {
		return Response{Success: false, Message: fmt.Sprintf("Error starting session: %v", err)}
	}

	// Verify session was created
	_, exists := d.manager.GetSession(sess.ID)
	if !exists {
		return Response{Success: false, Message: fmt.Sprintf("Session %s was created but immediately lost", sess.ID)}
	}

	// Wait a moment for initial output
	time.Sleep(200 * time.Millisecond)

	output := sess.ReadLatest()
	data := fmt.Sprintf("Started %s with id %s.\n", args[0], sess.ID) +
		fmt.Sprintf("To interact, run \"aiwrap write %s <stmt>\".\n", sess.ID) +
		fmt.Sprintf("To see latest output, \"aiwrap read %s\".\n", sess.ID) +
		fmt.Sprintf("To close, \"aiwrap close %s\"\n", sess.ID) +
		fmt.Sprintf("To inspect a history of output, see %s\n", sess.OutputPath) +
		fmt.Sprintf("To see all aiwrap sessions, \"aiwrap list\"\n\n")

	if output != "" {
		data += fmt.Sprintf("Latest output:\n```\n%s```\n", output)
	}

	return Response{Success: true, Data: data}
}

func (d *Daemon) handleWrite(args []string) Response {
	if len(args) < 2 {
		return Response{Success: false, Message: "write requires session-id and input"}
	}

	sessionID := args[0]
	input := args[1]
	for i := 2; i < len(args); i++ {
		input += " " + args[i]
	}

	sess, exists := d.manager.GetSession(sessionID)
	if !exists {
		return Response{Success: false, Message: fmt.Sprintf("session %s not found", sessionID)}
	}

	err := sess.Write(input)
	if err != nil {
		return Response{Success: false, Message: fmt.Sprintf("Error writing to session: %v", err)}
	}

	// Wait a moment for response
	time.Sleep(200 * time.Millisecond)

	// Show the output
	output := sess.ReadLatest()
	if output != "" {
		return Response{Success: true, Data: fmt.Sprintf("```\n%s```\n", output)}
	}

	return Response{Success: true, Data: "No output"}
}

func (d *Daemon) handleRead(args []string) Response {
	if len(args) < 1 {
		return Response{Success: false, Message: "read requires session-id"}
	}

	sessionID := args[0]
	sess, exists := d.manager.GetSession(sessionID)
	if !exists {
		return Response{Success: false, Message: fmt.Sprintf("session %s not found", sessionID)}
	}

	output := sess.ReadLatest()
	if output != "" {
		return Response{Success: true, Data: fmt.Sprintf("Latest output from %s:\n```\n%s```\n", sessionID, output)}
	}

	return Response{Success: true, Data: fmt.Sprintf("No output from session %s", sessionID)}
}

func (d *Daemon) handleClose(args []string) Response {
	if len(args) < 1 {
		return Response{Success: false, Message: "close requires session-id"}
	}

	sessionID := args[0]
	err := d.manager.CloseSession(sessionID)
	if err != nil {
		return Response{Success: false, Message: fmt.Sprintf("Error closing session: %v", err)}
	}

	return Response{Success: true, Data: fmt.Sprintf("Closed session %s", sessionID)}
}

func (d *Daemon) handleList() Response {
	sessions := d.manager.ListSessions()

	if len(sessions) == 0 {
		return Response{Success: true, Data: "No active sessions"}
	}

	data := "Active sessions:\n"
	for id, sess := range sessions {
		data += fmt.Sprintf("  %s: %s (created %v, last activity %v)\n",
			id,
			strings.Join(sess.Command, " "),
			sess.CreatedAt.Format("15:04:05"),
			sess.LastActivity.Format("15:04:05"))
	}

	return Response{Success: true, Data: data}
}

func (d *Daemon) shutdown() {
	// Close all sessions
	for id := range d.manager.ListSessions() {
		d.manager.CloseSession(id)
	}

	// Close listener
	if d.listener != nil {
		d.listener.Close()
	}

	// Remove socket and PID files
	os.Remove(socketPath)
	os.Remove(pidPath)

	// Exit
	os.Exit(0)
}

// Client functions

// SendRequest sends a request to the daemon
func SendRequest(command string, args []string) (*Response, error) {
	conn, err := net.Dial("unix", socketPath)
	if err != nil {
		return nil, fmt.Errorf("failed to connect to daemon: %v", err)
	}
	defer conn.Close()

	req := Request{Command: command, Args: args}
	encoder := json.NewEncoder(conn)
	if err := encoder.Encode(req); err != nil {
		return nil, fmt.Errorf("failed to encode request: %v", err)
	}

	decoder := json.NewDecoder(conn)
	var resp Response
	if err := decoder.Decode(&resp); err != nil {
		return nil, fmt.Errorf("failed to decode response: %v", err)
	}

	return &resp, nil
}

// IsDaemonRunning checks if the daemon is running
func IsDaemonRunning() bool {
	// Check if PID file exists
	pidData, err := os.ReadFile(pidPath)
	if err != nil {
		return false
	}

	// Check if process is still running
	var pid int
	if _, err := fmt.Sscanf(string(pidData), "%d", &pid); err != nil {
		return false
	}

	process, err := os.FindProcess(pid)
	if err != nil {
		return false
	}

	// Send signal 0 to check if process exists
	return process.Signal(syscall.Signal(0)) == nil
}

// StartDaemonBackground starts the daemon in background
func StartDaemonBackground() error {
	if IsDaemonRunning() {
		return nil // Already running
	}

	// Fork and start daemon
	execPath, err := os.Executable()
	if err != nil {
		return fmt.Errorf("failed to get executable path: %v", err)
	}

	// Start daemon as a separate process
	attr := &os.ProcAttr{
		Files: []*os.File{nil, nil, nil}, // stdin, stdout, stderr = nil (detached)
	}

	process, err := os.StartProcess(execPath, []string{execPath, "--daemon"}, attr)
	if err != nil {
		return fmt.Errorf("failed to start daemon: %v", err)
	}

	// Release the process so it can run independently
	process.Release()
	return nil
}
