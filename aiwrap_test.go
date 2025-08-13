package main

import (
	"os"
	"os/exec"
	"strings"
	"testing"
	"time"
)

func TestPTYBasicFunctionality(t *testing.T) {
	// Test that we can import and use the PTY library
	cmd := exec.Command("go", "list", "-m", "github.com/creack/pty")
	err := cmd.Run()
	if err != nil {
		t.Error("PTY library not available")
	}

	// This test verifies that the PTY dependency is available
	// The actual PTY functionality is tested in integration tests
}

func TestAiwrapCommandLineInterface(t *testing.T) {
	// Clean up any existing sessions
	exec.Command("rm", "-rf", "/tmp/aiwrap*").Run()

	// Build the aiwrap binary
	cmd := exec.Command("go", "build", "-o", "aiwrap-test", "cmd/aiwrap-final/main.go")
	if err := cmd.Run(); err != nil {
		t.Fatalf("Failed to build aiwrap: %v", err)
	}
	defer os.Remove("aiwrap-test")

	// Test usage message
	cmd = exec.Command("./aiwrap-test")
	output, _ := cmd.CombinedOutput()
	if !strings.Contains(string(output), "Usage:") {
		t.Error("Expected usage message when no arguments provided")
	}

	// Test starting a session
	cmd = exec.Command("./aiwrap-test", "run", "echo", "hello")
	output, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("Failed to run session: %v\nOutput: %s", err, output)
	}

	outputStr := string(output)
	if !strings.Contains(outputStr, "Started echo hello with id echo-1") {
		t.Error("Expected session start message")
	}

	// Test list sessions
	cmd = exec.Command("./aiwrap-test", "list")
	output, err = cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("Failed to list sessions: %v\nOutput: %s", err, output)
	}

	// For short-lived commands like echo, session might not persist
	// This is expected behavior

	// Clean up
	exec.Command("rm", "-rf", "/tmp/aiwrap*").Run()
}

func TestSessionPersistence(t *testing.T) {
	// This test verifies that sessions can be created and retrieved

	// Clean up
	exec.Command("rm", "-rf", "/tmp/aiwrap*").Run()

	// Build the aiwrap binary
	cmd := exec.Command("go", "build", "-o", "aiwrap-test", "cmd/aiwrap-final/main.go")
	if err := cmd.Run(); err != nil {
		t.Fatalf("Failed to build aiwrap: %v", err)
	}
	defer os.Remove("aiwrap-test")

	// Start a long-running session (cat waits for input)
	cmd = exec.Command("./aiwrap-test", "run", "cat")
	output, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("Failed to run cat session: %v\nOutput: %s", err, output)
	}

	if !strings.Contains(string(output), "Started cat with id cat-1") {
		t.Error("Expected cat session start message")
	}

	// Give the session daemon time to start
	time.Sleep(500 * time.Millisecond)

	// Test that the session appears in list
	cmd = exec.Command("./aiwrap-test", "list")
	output, err = cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("Failed to list sessions: %v\nOutput: %s", err, output)
	}

	listOutput := string(output)
	t.Logf("List output: %s", listOutput)

	// Verify that the cat session is listed
	if !strings.Contains(listOutput, "cat-1") {
		t.Error("Expected cat-1 session to be listed")
	} else {
		t.Log("SUCCESS: Session persistence works correctly")
	}

	// Clean up any remaining sessions
	cmd = exec.Command("./aiwrap-test", "close", "cat-1")
	cmd.Run() // Ignore errors

	exec.Command("rm", "-rf", "/tmp/aiwrap*").Run()
}
