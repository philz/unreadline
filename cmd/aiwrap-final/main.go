package main

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"time"

	"github.com/creack/pty"
)

type SessionInfo struct {
	ID         string
	Command    []string
	PID        int
	OutputPath string
	InputFIFO  string
	CreatedAt  string
}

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
	case "--session-daemon":
		// This is called internally to run the session daemon
		runSessionDaemon(os.Args[2:])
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
	sessions := listActiveSessions()
	cmdName := args[0]
	count := 1
	for _, session := range sessions {
		if len(session.Command) > 0 && session.Command[0] == cmdName {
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
	outputPath := outputFile.Name()
	outputFile.Close()

	// Create input FIFO
	inputFIFO := fmt.Sprintf("/tmp/aiwrap-%s-input.fifo", sessionID)
	if err := syscall.Mkfifo(inputFIFO, 0600); err != nil {
		fmt.Fprintf(os.Stderr, "Error creating input FIFO: %v\n", err)
		os.Exit(1)
	}

	// Start session daemon in background
	execPath, _ := os.Executable()
	daemonArgs := append([]string{execPath, "--session-daemon", sessionID, outputPath, inputFIFO}, args...)
	cmd := exec.Command(daemonArgs[0], daemonArgs[1:]...)
	cmd.Stdin = nil
	cmd.Stdout = nil
	cmd.Stderr = nil

	if err := cmd.Start(); err != nil {
		fmt.Fprintf(os.Stderr, "Error starting session daemon: %v\n", err)
		os.Exit(1)
	}

	// Save session info
	sessionInfo := SessionInfo{
		ID:         sessionID,
		Command:    args,
		PID:        cmd.Process.Pid,
		OutputPath: outputPath,
		InputFIFO:  inputFIFO,
		CreatedAt:  time.Now().Format("15:04:05"),
	}

	if err := saveSessionInfo(sessionInfo); err != nil {
		fmt.Fprintf(os.Stderr, "Warning: failed to save session info: %v\n", err)
	}

	// Wait a moment for initial output
	time.Sleep(300 * time.Millisecond)

	// Read initial output
	output := readFileContents(outputPath)

	fmt.Printf("Started %s with id %s.\n", strings.Join(args, " "), sessionID)
	fmt.Printf("To interact, run \"aiwrap write %s <stmt>\".\n", sessionID)
	fmt.Printf("To see latest output, \"aiwrap read %s\".\n", sessionID)
	fmt.Printf("To close, \"aiwrap close %s\"\n", sessionID)
	fmt.Printf("To inspect a history of output, see %s\n", outputPath)
	fmt.Printf("To see all aiwrap sessions, \"aiwrap list\"\n\n")

	if output != "" {
		fmt.Printf("Latest output:\n```\n%s```\n", output)
	}
}

func runSessionDaemon(args []string) {
	defer func() {
		if r := recover(); r != nil {
			fmt.Fprintf(os.Stderr, "Session daemon panic: %v\n", r)
		}
	}()

	if len(args) < 3 {
		fmt.Fprintf(os.Stderr, "Invalid session daemon args\n")
		os.Exit(1)
	}

	sessionID := args[0]
	outputPath := args[1]
	inputFIFO := args[2]
	cmdArgs := args[3:]

	// Start command with PTY
	cmd := exec.Command(cmdArgs[0], cmdArgs[1:]...)
	pttyFile, err := pty.Start(cmd)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error starting command: %v\n", err)
		os.Exit(1)
	}
	defer pttyFile.Close()

	// Open output file
	outputFile, err := os.OpenFile(outputPath, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, 0600)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error opening output file: %v\n", err)
		os.Exit(1)
	}
	defer outputFile.Close()

	// Start goroutine to read PTY output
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
			}
		}
	}()

	// Start goroutine to read from input FIFO
	go func() {
		for {
			// Open FIFO for reading (blocks until writer connects)
			fifo, err := os.OpenFile(inputFIFO, os.O_RDONLY, 0600)
			if err != nil {
				continue
			}

			scanner := bufio.NewScanner(fifo)
			for scanner.Scan() {
				line := scanner.Text()
				if line == "__CLOSE__" {
					fifo.Close()
					return
				}
				pttyFile.WriteString(line + "\n")
			}
			fifo.Close()
		}
	}()

	// Wait for process to exit
	cmd.Wait()

	// Clean up
	os.Remove(inputFIFO)
	removeSessionInfo(sessionID)
}

func handleWrite(args []string) {
	if len(args) < 2 {
		fmt.Fprintf(os.Stderr, "Error: write requires session-id and input\n")
		os.Exit(1)
	}

	sessionID := args[0]
	input := strings.Join(args[1:], " ")

	sessionInfo, err := loadSessionInfo(sessionID)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: session %s not found: %v\n", sessionID, err)
		os.Exit(1)
	}

	// Write to input FIFO
	fifo, err := os.OpenFile(sessionInfo.InputFIFO, os.O_WRONLY, 0600)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: cannot write to session %s: %v\n", sessionID, err)
		os.Exit(1)
	}
	defer fifo.Close()

	_, err = fifo.WriteString(input + "\n")
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error writing to session: %v\n", err)
		os.Exit(1)
	}

	// Wait for response
	time.Sleep(200 * time.Millisecond)

	// Read and display output
	output := readFileContents(sessionInfo.OutputPath)
	if output != "" {
		// Try to show just the new part
		lines := strings.Split(output, "\n")
		// Show last few lines that might contain the response
		start := len(lines) - 10
		if start < 0 {
			start = 0
		}
		relevantOutput := strings.Join(lines[start:], "\n")
		fmt.Printf("```\n%s```\n", relevantOutput)
	}
}

func handleRead(args []string) {
	if len(args) < 1 {
		fmt.Fprintf(os.Stderr, "Error: read requires session-id\n")
		os.Exit(1)
	}

	sessionID := args[0]
	sessionInfo, err := loadSessionInfo(sessionID)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: session %s not found: %v\n", sessionID, err)
		os.Exit(1)
	}

	output := readFileContents(sessionInfo.OutputPath)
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
	sessionInfo, err := loadSessionInfo(sessionID)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: session %s not found: %v\n", sessionID, err)
		os.Exit(1)
	}

	// Send close signal to daemon
	fifo, err := os.OpenFile(sessionInfo.InputFIFO, os.O_WRONLY, 0600)
	if err == nil {
		fifo.WriteString("__CLOSE__\n")
		fifo.Close()
	}

	// Kill the daemon process if still running
	if process, err := os.FindProcess(sessionInfo.PID); err == nil {
		process.Signal(syscall.SIGTERM)
		time.Sleep(1 * time.Second)
		process.Signal(syscall.SIGKILL)
	}

	// Clean up files
	os.Remove(sessionInfo.OutputPath)
	os.Remove(sessionInfo.InputFIFO)
	removeSessionInfo(sessionID)

	fmt.Printf("Closed session %s\n", sessionID)
}

func handleList() {
	sessions := listActiveSessions()
	if len(sessions) == 0 {
		fmt.Println("No active sessions")
		return
	}

	fmt.Println("Active sessions:")
	for _, session := range sessions {
		fmt.Printf("  %s: %s (created %s)\n",
			session.ID,
			strings.Join(session.Command, " "),
			session.CreatedAt)
	}
}

// Session persistence functions

func saveSessionInfo(info SessionInfo) error {
	os.MkdirAll("/tmp/aiwrap-sessions", 0755)
	path := filepath.Join("/tmp/aiwrap-sessions", info.ID)
	file, err := os.Create(path)
	if err != nil {
		return err
	}
	defer file.Close()

	fmt.Fprintf(file, "%s\n", strings.Join(info.Command, "\t"))
	fmt.Fprintf(file, "%d\n", info.PID)
	fmt.Fprintf(file, "%s\n", info.OutputPath)
	fmt.Fprintf(file, "%s\n", info.InputFIFO)
	fmt.Fprintf(file, "%s\n", info.CreatedAt)

	return nil
}

func loadSessionInfo(sessionID string) (*SessionInfo, error) {
	path := filepath.Join("/tmp/aiwrap-sessions", sessionID)
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	lines := make([]string, 0)
	for scanner.Scan() {
		lines = append(lines, scanner.Text())
	}

	if len(lines) < 5 {
		return nil, fmt.Errorf("invalid session file")
	}

	pid, _ := strconv.Atoi(lines[1])

	// Check if process is still alive
	if !isProcessAlive(pid) {
		os.Remove(path)
		return nil, fmt.Errorf("process no longer running")
	}

	return &SessionInfo{
		ID:         sessionID,
		Command:    strings.Split(lines[0], "\t"),
		PID:        pid,
		OutputPath: lines[2],
		InputFIFO:  lines[3],
		CreatedAt:  lines[4],
	}, nil
}

func removeSessionInfo(sessionID string) {
	path := filepath.Join("/tmp/aiwrap-sessions", sessionID)
	os.Remove(path)
}

func listActiveSessions() []SessionInfo {
	dir := "/tmp/aiwrap-sessions"
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil
	}

	var sessions []SessionInfo
	for _, entry := range entries {
		if !entry.IsDir() {
			if info, err := loadSessionInfo(entry.Name()); err == nil {
				sessions = append(sessions, *info)
			}
		}
	}
	return sessions
}

func isProcessAlive(pid int) bool {
	process, err := os.FindProcess(pid)
	if err != nil {
		return false
	}
	return process.Signal(syscall.Signal(0)) == nil
}

func readFileContents(path string) string {
	data, err := os.ReadFile(path)
	if err != nil {
		return ""
	}
	return string(data)
}
