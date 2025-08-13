#!/bin/bash

# Quick demo of unreadline with GDB
echo "=== Unreadline GDB Demo ==="
echo

# Clean up any existing sessions
echo "Cleaning up any existing sessions..."
go run ../cmd/unreadline/main.go close 2>/dev/null
rm -rf /tmp/unreadline*

echo "Starting GDB session..."
# Start GDB session
go run ../cmd/unreadline/main.go run gdb ./demo

echo
echo "Setting breakpoint at main..."
# Set breakpoint
go run ../cmd/unreadline/main.go put "break main"
go run ../cmd/unreadline/main.go get

echo
echo "Running the program..."
# Run program
go run ../cmd/unreadline/main.go put "run"
go run ../cmd/unreadline/main.go get

echo
echo "Stepping through code..."
# Step
go run ../cmd/unreadline/main.go put "step"
go run ../cmd/unreadline/main.go get

echo
echo "Printing variable 'num'..."
# Print variable
go run ../cmd/unreadline/main.go put "print num"
go run ../cmd/unreadline/main.go get

echo
echo "Demonstrating incremental output (should show 'No new output')..."
# Show incremental output works
go run ../cmd/unreadline/main.go get

echo
echo "Setting breakpoint in factorial function..."
# Set breakpoint in function
go run ../cmd/unreadline/main.go put "break factorial"
go run ../cmd/unreadline/main.go get

echo
echo "Continuing to factorial function..."
# Continue to factorial
go run ../cmd/unreadline/main.go put "continue"
go run ../cmd/unreadline/main.go get

echo
echo "Examining function parameter..."
# Check parameter
go run ../cmd/unreadline/main.go put "print n"
go run ../cmd/unreadline/main.go get

echo
echo "Showing call stack..."
# Backtrace
go run ../cmd/unreadline/main.go put "backtrace"
go run ../cmd/unreadline/main.go get

echo
echo "Closing GDB session..."
# Quit GDB
go run ../cmd/unreadline/main.go put "quit"
go run ../cmd/unreadline/main.go close

echo
echo "=== Demo Complete ==="
echo "This demonstrates:"
echo "✓ Stateful GDB session management"
echo "✓ Incremental output reading (only new output shown)"
echo "✓ Full debugging capabilities through unreadline"
echo "✓ Perfect interface for AI agents and automation"
