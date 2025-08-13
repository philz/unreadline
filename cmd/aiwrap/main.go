package main

import (
	"aiwrap/internal/daemon"
	"fmt"
	"os"
	"time"
)

func main() {
	if len(os.Args) >= 2 && os.Args[1] == "--daemon" {
		// Start daemon mode
		d := daemon.NewDaemon()
		if err := d.Start(); err != nil {
			fmt.Fprintf(os.Stderr, "Error starting daemon: %v\n", err)
			os.Exit(1)
		}
		return
	}

	if len(os.Args) < 2 {
		printUsage()
		os.Exit(1)
	}

	// Ensure daemon is running
	if !daemon.IsDaemonRunning() {
		if err := daemon.StartDaemonBackground(); err != nil {
			fmt.Fprintf(os.Stderr, "Error starting daemon: %v\n", err)
			os.Exit(1)
		}
		// Wait a bit for daemon to start
		time.Sleep(100 * time.Millisecond)
	}

	command := os.Args[1]
	args := os.Args[2:]

	// Send request to daemon
	resp, err := daemon.SendRequest(command, args)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error communicating with daemon: %v\n", err)
		os.Exit(1)
	}

	if !resp.Success {
		fmt.Fprintf(os.Stderr, "Error: %s\n", resp.Message)
		os.Exit(1)
	}

	if resp.Data != "" {
		fmt.Print(resp.Data)
	}
	if resp.Message != "" {
		fmt.Println(resp.Message)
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
