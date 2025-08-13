#!/bin/bash

# Export the API key
export ANTHROPIC_API_KEY=$(grep ANTHROPIC_API_KEY /SECRETS | cut -d= -f2)

# Create the prompt for the AI agent
PROMPT="You are an expert C programmer and debugger. I have a C program called 'demo' compiled with debug symbols in the current directory.

Your task is to demonstrate using 'unreadline' to control GDB for debugging this program. You should:

1. Use 'go run ../cmd/unreadline/main.go run gdb ./demo' to start a GDB session
2. Set a breakpoint at the main function
3. Run the program 
4. Step through the code and examine variables
5. Set breakpoints in the factorial and fibonacci functions
6. Demonstrate examining arrays, local variables, and function calls
7. Show how to print variable values at different points
8. Use 'go run ../cmd/unreadline/main.go put' to send GDB commands
9. Use 'go run ../cmd/unreadline/main.go get' to read GDB output
10. Show the power of incremental output reading

Make sure to demonstrate multiple GDB commands like: break, run, step, next, print, info locals, backtrace, etc.

Explain what you're doing at each step to showcase how unreadline makes it easy for AI agents to control interactive debugging sessions.

Remember: 
- Use 'go run ../cmd/unreadline/main.go put "command"' to send commands
- Use 'go run ../cmd/unreadline/main.go get' to read new output
- The 'get' command only shows NEW output since the last get call
- You can examine the C source code in demo.c if needed"

# Run sketch with the prompt
echo "Starting AI-driven GDB demo..."
echo "Working directory: $(pwd)"
echo "Available files: $(ls -la)"
echo ""

# Change to the gdb-demo directory and run sketch
cd "$(dirname "$0")"
/bin/sketch -unsafe -skaband-addr= -one-shot -prompt "$PROMPT"
