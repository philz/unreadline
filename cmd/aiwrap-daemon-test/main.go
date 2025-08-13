package main

import (
	"aiwrap/internal/session"
	"encoding/json"
	"fmt"
	"net"
	"os"
	"time"
)

type Request struct {
	Command string   `json:"command"`
	Args    []string `json:"args"`
}

type Response struct {
	Success bool   `json:"success"`
	Message string `json:"message"`
	Data    string `json:"data"`
}

func main() {
	if len(os.Args) > 1 && os.Args[1] == "daemon" {
		startDaemon()
	} else {
		clientCommand()
	}
}

func startDaemon() {
	manager := session.NewManager()

	// Remove existing socket
	os.Remove("/tmp/test-daemon.sock")

	listener, err := net.Listen("unix", "/tmp/test-daemon.sock")
	if err != nil {
		fmt.Printf("Failed to listen: %v\n", err)
		return
	}
	defer listener.Close()
	defer os.Remove("/tmp/test-daemon.sock")

	fmt.Println("Daemon started")

	for {
		conn, err := listener.Accept()
		if err != nil {
			fmt.Printf("Accept error: %v\n", err)
			continue
		}

		go handleConnection(conn, manager)
	}
}

func handleConnection(conn net.Conn, manager *session.Manager) {
	defer conn.Close()

	decoder := json.NewDecoder(conn)
	encoder := json.NewEncoder(conn)

	var req Request
	if err := decoder.Decode(&req); err != nil {
		encoder.Encode(Response{Success: false, Message: fmt.Sprintf("Decode error: %v", err)})
		return
	}

	fmt.Printf("Got request: %s %v\n", req.Command, req.Args)

	switch req.Command {
	case "run":
		if len(req.Args) == 0 {
			encoder.Encode(Response{Success: false, Message: "No command specified"})
			return
		}

		sess, err := manager.CreateSession(req.Args)
		if err != nil {
			encoder.Encode(Response{Success: false, Message: fmt.Sprintf("Session creation failed: %v", err)})
			return
		}

		time.Sleep(200 * time.Millisecond)
		output := sess.ReadLatest()

		response := fmt.Sprintf("Started %s with id %s\n", req.Args[0], sess.ID)
		if output != "" {
			response += fmt.Sprintf("Initial output:\n```\n%s```\n", output)
		}

		encoder.Encode(Response{Success: true, Data: response})

	case "list":
		sessions := manager.ListSessions()
		if len(sessions) == 0 {
			encoder.Encode(Response{Success: true, Data: "No active sessions"})
		} else {
			data := "Active sessions:\n"
			for id, sess := range sessions {
				data += fmt.Sprintf("  %s: %s\n", id, sess.Command)
			}
			encoder.Encode(Response{Success: true, Data: data})
		}

	case "write":
		if len(req.Args) < 2 {
			encoder.Encode(Response{Success: false, Message: "write requires session-id and input"})
			return
		}

		sessionID := req.Args[0]
		input := req.Args[1]
		for i := 2; i < len(req.Args); i++ {
			input += " " + req.Args[i]
		}

		sess, exists := manager.GetSession(sessionID)
		if !exists {
			encoder.Encode(Response{Success: false, Message: fmt.Sprintf("Session %s not found", sessionID)})
			return
		}

		if err := sess.Write(input); err != nil {
			encoder.Encode(Response{Success: false, Message: fmt.Sprintf("Write failed: %v", err)})
			return
		}

		time.Sleep(200 * time.Millisecond)
		output := sess.ReadLatest()
		encoder.Encode(Response{Success: true, Data: fmt.Sprintf("```\n%s```\n", output)})

	default:
		encoder.Encode(Response{Success: false, Message: fmt.Sprintf("Unknown command: %s", req.Command)})
	}
}

func clientCommand() {
	if len(os.Args) < 2 {
		fmt.Println("Usage: aiwrap-daemon-test <command> [args]")
		os.Exit(1)
	}

	conn, err := net.Dial("unix", "/tmp/test-daemon.sock")
	if err != nil {
		fmt.Printf("Failed to connect to daemon: %v\n", err)
		os.Exit(1)
	}
	defer conn.Close()

	req := Request{
		Command: os.Args[1],
		Args:    os.Args[2:],
	}

	encoder := json.NewEncoder(conn)
	if err := encoder.Encode(req); err != nil {
		fmt.Printf("Failed to send request: %v\n", err)
		os.Exit(1)
	}

	decoder := json.NewDecoder(conn)
	var resp Response
	if err := decoder.Decode(&resp); err != nil {
		fmt.Printf("Failed to decode response: %v\n", err)
		os.Exit(1)
	}

	if !resp.Success {
		fmt.Printf("Error: %s\n", resp.Message)
		os.Exit(1)
	}

	if resp.Data != "" {
		fmt.Print(resp.Data)
	}
}
