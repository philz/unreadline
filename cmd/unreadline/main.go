package main

import (
	"bufio"
	"flag"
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

// SessionInfo represents session metadata for persistence
type SessionInfo struct {
	Name         string
	Command      []string
	PID          int
	OutputPath   string
	InputFIFO    string
	ReadPosition int64 // Track how much output has been read
	CreatedAt    string
}

func main() {
	if len(os.Args) < 2 {
		printUsage()
		os.Exit(1)
	}

	// Parse global flags
	var sessionName string
	var flagSet *flag.FlagSet

	command := os.Args[1]

	switch command {
	case "run":
		flagSet = flag.NewFlagSet("run", flag.ExitOnError)
		flagSet.StringVar(&sessionName, "name", "default", "session name")
		flagSet.Parse(os.Args[2:])
		handleRun(sessionName, flagSet.Args())
	case "put":
		flagSet = flag.NewFlagSet("put", flag.ExitOnError)
		flagSet.StringVar(&sessionName, "name", "default", "session name")
		flagSet.Parse(os.Args[2:])
		handlePut(sessionName, flagSet.Args())
	case "get":
		flagSet = flag.NewFlagSet("get", flag.ExitOnError)
		flagSet.StringVar(&sessionName, "name", "default", "session name")
		flagSet.Parse(os.Args[2:])
		handleGet(sessionName)
	case "close":
		flagSet = flag.NewFlagSet("close", flag.ExitOnError)
		flagSet.StringVar(&sessionName, "name", "default", "session name")
		flagSet.Parse(os.Args[2:])
		handleClose(sessionName)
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
	fmt.Println("unreadline - Make readline-style programs accessible to automation")
	fmt.Println("")
	fmt.Println("USAGE:")
	fmt.Println("  unreadline run [-name SESSION] <command> [args...]  Start a new session")
	fmt.Println("  unreadline put [-name SESSION] <input>              Send input to session")
	fmt.Println("  unreadline get [-name SESSION]                      Get new output from session")
	fmt.Println("  unreadline close [-name SESSION]                    Close a session")
	fmt.Println("  unreadline list                                      List all active sessions")
	fmt.Println("")
	fmt.Println("NOTES:")
	fmt.Println("  - Default session name is 'default'")
	fmt.Println("  - Only one session per name allowed")
	fmt.Println("  - 'get' shows only new output since last 'get' call")
	fmt.Printf("  - Session state stored in %s/\n", getSessionDir())
	fmt.Printf("  - Output logged to %s/unreadline-<session>-*.txt\n", getTempPrefix())
	fmt.Println("  - Set UNREADLINE_TMPDIR to override temp directory location")
}

func handleRun(sessionName string, args []string) {
	if len(args) == 0 {
		fmt.Fprintf(os.Stderr, "Error: no command specified\n")
		os.Exit(1)
	}

	// Check if session already exists
	if _, err := loadSessionInfo(sessionName); err == nil {
		fmt.Fprintf(os.Stderr, "Error: session '%s' already exists\n", sessionName)
		fmt.Fprintf(os.Stderr, "Use 'unreadline close -name %s' to close it first\n", sessionName)
		os.Exit(1)
	}

	// Create output file
	outputFile, err := os.CreateTemp("/tmp", fmt.Sprintf("unreadline-%s-*.txt", sessionName))
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error creating output file: %v\n", err)
		os.Exit(1)
	}
	outputPath := outputFile.Name()
	outputFile.Close()

	// Create input FIFO
	inputFIFO := fmt.Sprintf("/tmp/unreadline-%s-input.fifo", sessionName)
	if err := syscall.Mkfifo(inputFIFO, 0600); err != nil {
		fmt.Fprintf(os.Stderr, "Error creating input FIFO: %v\n", err)
		os.Exit(1)
	}

	// Start session daemon in background
	execPath, _ := os.Executable()
	daemonArgs := append([]string{execPath, "--session-daemon", sessionName, outputPath, inputFIFO}, args...)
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
		Name:         sessionName,
		Command:      args,
		PID:          cmd.Process.Pid,
		OutputPath:   outputPath,
		InputFIFO:    inputFIFO,
		ReadPosition: 0,
		CreatedAt:    time.Now().Format("15:04:05"),
	}

	if err := saveSessionInfo(sessionInfo); err != nil {
		fmt.Fprintf(os.Stderr, "Warning: failed to save session info: %v\n", err)
	}

	// Read initial output
	initialOutput := readNewOutput(sessionName)

	// Print nice startup message
	fmt.Printf("🚀 Started %s\n", strings.Join(args, " "))
	fmt.Printf("📝 Session: %s\n", sessionName)
	fmt.Printf("📂 Output log: %s\n", outputPath)
	fmt.Println()
	fmt.Println("💡 How to use:")
	if sessionName == "default" {
		fmt.Println("   unreadline put <input>    # Send input to the program")
		fmt.Println("   unreadline get           # Get new output")
		fmt.Println("   unreadline close         # Terminate session")
	} else {
		fmt.Printf("   unreadline put -name %s <input>   # Send input\n", sessionName)
		fmt.Printf("   unreadline get -name %s          # Get new output\n", sessionName)
		fmt.Printf("   unreadline close -name %s        # Terminate session\n", sessionName)
	}
	fmt.Println()
	fmt.Printf("📋 unreadline keeps session state in %s/\n", getSessionDir())
	fmt.Println("📋 'get' only shows NEW output since your last 'get' call")

	if initialOutput != "" {
		fmt.Println()
		fmt.Println("📤 Initial output:")
		fmt.Printf("%s", initialOutput)
		if !strings.HasSuffix(initialOutput, "\n") {
			fmt.Println()
		}
	}
}

func handlePut(sessionName string, args []string) {
	if len(args) == 0 {
		fmt.Fprintf(os.Stderr, "Error: no input specified\n")
		os.Exit(1)
	}

	input := strings.Join(args, " ")

	sessionInfo, err := loadSessionInfo(sessionName)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: session '%s' not found: %v\n", sessionName, err)
		os.Exit(1)
	}

	// Write to input FIFO
	fifo, err := os.OpenFile(sessionInfo.InputFIFO, os.O_WRONLY, 0600)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: cannot write to session '%s': %v\n", sessionName, err)
		os.Exit(1)
	}
	defer fifo.Close()

	_, err = fifo.WriteString(input + "\n")
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error writing to session: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("📤 Sent to %s: %s\n", sessionName, input)
}

func handleGet(sessionName string) {
	_, err := loadSessionInfo(sessionName)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: session '%s' not found: %v\n", sessionName, err)
		os.Exit(1)
	}

	// Read only new output since last get
	newOutput := readNewOutput(sessionName)
	if newOutput != "" {
		fmt.Printf("📥 New output from %s:\n", sessionName)
		fmt.Printf("%s", newOutput)
		if !strings.HasSuffix(newOutput, "\n") {
			fmt.Println()
		}
	} else {
		fmt.Printf("📭 No new output from %s\n", sessionName)
	}
}

func handleClose(sessionName string) {
	sessionInfo, err := loadSessionInfo(sessionName)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: session '%s' not found: %v\n", sessionName, err)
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
	removeSessionInfo(sessionName)

	fmt.Printf("✅ Closed session '%s'\n", sessionName)
}

func handleList() {
	sessions := listActiveSessions()
	if len(sessions) == 0 {
		fmt.Println("📭 No active sessions")
		return
	}

	fmt.Println("📋 Active sessions:")
	for _, session := range sessions {
		fmt.Printf("   %s: %s (started %s)\n",
			session.Name,
			strings.Join(session.Command, " "),
			session.CreatedAt)
	}
}

// readNewOutput reads only the new output since the last read
func readNewOutput(sessionName string) string {
	sessionInfo, err := loadSessionInfo(sessionName)
	if err != nil {
		return ""
	}

	// Read entire file
	data, err := os.ReadFile(sessionInfo.OutputPath)
	if err != nil {
		return ""
	}

	// Get only new data since last read position
	if int64(len(data)) <= sessionInfo.ReadPosition {
		return "" // No new data
	}

	newData := string(data[sessionInfo.ReadPosition:])

	// Update read position
	sessionInfo.ReadPosition = int64(len(data))
	saveSessionInfo(*sessionInfo)

	return newData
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

	sessionName := args[0]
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
	removeSessionInfo(sessionName)
}

// Session persistence functions

func saveSessionInfo(info SessionInfo) error {
	os.MkdirAll("/tmp/unreadline-sessions", 0755)
	path := filepath.Join("/tmp/unreadline-sessions", info.Name)
	file, err := os.Create(path)
	if err != nil {
		return err
	}
	defer file.Close()

	fmt.Fprintf(file, "%s\n", strings.Join(info.Command, "\t"))
	fmt.Fprintf(file, "%d\n", info.PID)
	fmt.Fprintf(file, "%s\n", info.OutputPath)
	fmt.Fprintf(file, "%s\n", info.InputFIFO)
	fmt.Fprintf(file, "%d\n", info.ReadPosition)
	fmt.Fprintf(file, "%s\n", info.CreatedAt)

	return nil
}

func loadSessionInfo(sessionName string) (*SessionInfo, error) {
	path := filepath.Join(getSessionDir(), sessionName)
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

	if len(lines) < 6 {
		return nil, fmt.Errorf("invalid session file")
	}

	pid, _ := strconv.Atoi(lines[1])
	readPosition, _ := strconv.ParseInt(lines[4], 10, 64)

	// Check if process is still alive
	if !isProcessAlive(pid) {
		os.Remove(path)
		return nil, fmt.Errorf("process no longer running")
	}

	return &SessionInfo{
		Name:         sessionName,
		Command:      strings.Split(lines[0], "\t"),
		PID:          pid,
		OutputPath:   lines[2],
		InputFIFO:    lines[3],
		ReadPosition: readPosition,
		CreatedAt:    lines[5],
	}, nil
}

func removeSessionInfo(sessionName string) {
	path := filepath.Join(getSessionDir(), sessionName)
	os.Remove(path)
}

func listActiveSessions() []SessionInfo {
	dir := getSessionDir()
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

// getSessionDir returns the session directory, supporting multi-user setups
func getSessionDir() string {
	// Check for environment variable override
	if dir := os.Getenv("UNREADLINE_TMPDIR"); dir != "" {
		return filepath.Join(dir, "sessions")
	}

	// Default to user-specific directory
	uid := os.Getuid()
	return fmt.Sprintf("/tmp/unreadline-%d", uid)
}

// getTempPrefix returns the temp file prefix for this user
func getTempPrefix() string {
	// Check for environment variable override
	if dir := os.Getenv("UNREADLINE_TMPDIR"); dir != "" {
		return dir
	}

	// Default to /tmp
	return "/tmp"
}
