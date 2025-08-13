package main

import (
	"aiwrap/internal/filestore"
	"fmt"
	"io"
	"os"
	"os/exec"
	"strings"
	"syscall"
	"time"

	"github.com/creack/pty"
)

func main() {
	if len(os.Args) < 2 {
		printUsage()
		os.Exit(1)
	}

	command := os.Args[1]

	switch command {
	case "run":
		handleRun(os.Args[2:])
	case "write":
		handleWrite(os.Args[2:])
	case "read":
		handleRead(os.Args[2:])
	case "close":
		handleClose(os.Args[2:])
	case "list":
		handleList()
	default:
		fmt.Fprintf(os.Stderr, "Unknown command: %s\n", command)
		printUsage()
		os.Exit(1)
	}
}

func printUsage() {
	fmt.Println("Usage:")
	fmt.Println("  aiwrap run <command> [args...]    - Start a new session")
	fmt.Println("  aiwrap write <session-id> <input> - Send input to session")
	fmt.Println("  aiwrap read <session-id>           - Read latest output from session")
	fmt.Println("  aiwrap close <session-id>          - Close a session")
	fmt.Println("  aiwrap list                        - List all active sessions")
}

func handleRun(args []string) {
	if len(args) == 0 {
		fmt.Fprintf(os.Stderr, "Error: no command specified\n")
		os.Exit(1)
	}

	// Generate session ID
	sessions, _ := filestore.ListSessions()
	cmdName := args[0]
	count := 1
	for _, session := range sessions {
		if session.Command[0] == cmdName {
			count++
		}
	}
	sessionID := fmt.Sprintf("%s-%d", cmdName, count)

	// Create output file
	outputFile, err := os.CreateTemp("/tmp", fmt.Sprintf("aiwrap-%s-*.txt", sessionID))
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error creating output file: %v\n", err)
		os.Exit(1)
	}

	// Start command with PTY
	cmd := exec.Command(args[0], args[1:]...)
	pttyFile, err := pty.Start(cmd)
	if err != nil {
		outputFile.Close()
		os.Remove(outputFile.Name())
		fmt.Fprintf(os.Stderr, "Error starting command: %v\n", err)
		os.Exit(1)
	}

	// Save session data
	sessionData := &filestore.SessionData{
		ID:           sessionID,
		Command:      args,
		PID:          cmd.Process.Pid,
		OutputPath:   outputFile.Name(),
		CreatedAt:    time.Now(),
		LastActivity: time.Now(),
	}

	if err := filestore.SaveSession(sessionData); err != nil {
		fmt.Fprintf(os.Stderr, "Error saving session: %v\n", err)
		os.Exit(1)
	}

	// Start background process to capture output
	go func() {
		buffer := make([]byte, 4096)
		for {
			n, err := pttyFile.Read(buffer)
			if err != nil {
				if err == io.EOF {
					break
				}
				continue
			}
			if n > 0 {
				outputFile.Write(buffer[:n])
				outputFile.Sync()

				// Update last activity
				sessionData.LastActivity = time.Now()
				filestore.SaveSession(sessionData)
			}
		}
		outputFile.Close()
		pttyFile.Close()

		// Remove session when process exits
		cmd.Wait()
		filestore.RemoveSession(sessionID)
	}()

	// Wait for initial output
	time.Sleep(200 * time.Millisecond)

	// Read initial output
	outputFile.Sync()
	output := readFileContents(outputFile.Name())

	fmt.Printf("Started %s with id %s.\n", strings.Join(args, " "), sessionID)
	fmt.Printf("To interact, run \"aiwrap write %s <stmt>\".\n", sessionID)
	fmt.Printf("To see latest output, \"aiwrap read %s\".\n", sessionID)
	fmt.Printf("To close, \"aiwrap close %s\"\n", sessionID)
	fmt.Printf("To inspect a history of output, see %s\n", outputFile.Name())
	fmt.Printf("To see all aiwrap sessions, \"aiwrap list\"\n\n")

	if output != "" {
		fmt.Printf("Latest output:\n```\n%s```\n", output)
	}
}

func handleWrite(args []string) {
	if len(args) < 2 {
		fmt.Fprintf(os.Stderr, "Error: write requires session-id and input\n")
		os.Exit(1)
	}

	sessionID := args[0]
	_ = strings.Join(args[1:], " ") // input - not used yet

	sessionData, err := filestore.LoadSession(sessionID)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: session %s not found: %v\n", sessionID, err)
		os.Exit(1)
	}

	// Find the process and open its PTY
	process, err := os.FindProcess(sessionData.PID)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: process %d not found\n", sessionData.PID)
		os.Exit(1)
	}

	// This is tricky - we need to reconnect to the PTY
	// For now, let's use a simpler approach with a named pipe or signal
	// But since we can't easily reconnect to the PTY, let's write to stdin
	fmt.Fprintf(os.Stderr, "Error: cannot write to session (PTY reconnection not implemented)\n")
	fmt.Fprintf(os.Stderr, "Process PID: %d is running but cannot interact with it\n", process.Pid)
	os.Exit(1)
}

func handleRead(args []string) {
	if len(args) < 1 {
		fmt.Fprintf(os.Stderr, "Error: read requires session-id\n")
		os.Exit(1)
	}

	sessionID := args[0]
	sessionData, err := filestore.LoadSession(sessionID)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: session %s not found: %v\n", sessionID, err)
		os.Exit(1)
	}

	output := readFileContents(sessionData.OutputPath)
	if output != "" {
		fmt.Printf("Latest output from %s:\n```\n%s```\n", sessionID, output)
	} else {
		fmt.Printf("No output from session %s\n", sessionID)
	}
}

func handleClose(args []string) {
	if len(args) < 1 {
		fmt.Fprintf(os.Stderr, "Error: close requires session-id\n")
		os.Exit(1)
	}

	sessionID := args[0]
	sessionData, err := filestore.LoadSession(sessionID)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: session %s not found: %v\n", sessionID, err)
		os.Exit(1)
	}

	// Kill the process
	process, err := os.FindProcess(sessionData.PID)
	if err == nil {
		process.Signal(syscall.SIGTERM)
		time.Sleep(1 * time.Second)
		process.Signal(syscall.SIGKILL)
	}

	// Remove session
	filestore.RemoveSession(sessionID)

	// Clean up output file
	os.Remove(sessionData.OutputPath)

	fmt.Printf("Closed session %s\n", sessionID)
}

func handleList() {
	sessions, err := filestore.ListSessions()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error listing sessions: %v\n", err)
		os.Exit(1)
	}

	if len(sessions) == 0 {
		fmt.Println("No active sessions")
		return
	}

	fmt.Println("Active sessions:")
	for _, session := range sessions {
		fmt.Printf("  %s: %s (created %s, last activity %s)\n",
			session.ID,
			strings.Join(session.Command, " "),
			session.CreatedAt.Format("15:04:05"),
			session.LastActivity.Format("15:04:05"))
	}
}

func readFileContents(path string) string {
	data, err := os.ReadFile(path)
	if err != nil {
		return ""
	}
	return string(data)
}
