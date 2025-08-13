# GDB Demo with Unreadline

This directory demonstrates using `unreadline` to control GDB for debugging C programs - perfect for AI agents that need to debug code.

## Files

- `demo.c` - Simple C program with functions, recursion, and arrays
- `demo` - Compiled executable (with debug symbols)
- `Makefile` - Build configuration
- `demo.html` - Complete interactive debugging session demo
- `quick_demo.sh` - Automated demo script
- `run_demo.sh` - Script to run AI agent demo (requires ANTHROPIC_API_KEY)

## Quick Demo

```bash
# Compile the demo program
make clean && make

# Run the interactive demo
./quick_demo.sh
```

## What This Demonstrates

### 🧠 **AI-Friendly Debugging**
- AI agents can control GDB through simple `put`/`get` commands
- No complex terminal parsing needed
- Stateful sessions persist across commands

### 📊 **Incremental Output**
- `get` shows only NEW output since last call
- Perfect for automation - no repeated text parsing
- Clean interface for programmatic use

### 🔧 **Full GDB Features**
- Set breakpoints in functions
- Step through code execution
- Examine variables and arrays
- Analyze call stacks
- Handle recursive functions

## Example Session

```bash
# Start GDB debugging session
go run ../cmd/unreadline/main.go run gdb ./demo

# Set breakpoint and run
go run ../cmd/unreadline/main.go put "break main"
go run ../cmd/unreadline/main.go get  # Shows: Breakpoint 1 at 0x1189...

go run ../cmd/unreadline/main.go put "run"
go run ../cmd/unreadline/main.go get  # Shows: Breakpoint 1, main() at demo.c:18

# Examine variables
go run ../cmd/unreadline/main.go put "step"
go run ../cmd/unreadline/main.go put "print num"
go run ../cmd/unreadline/main.go get  # Shows: $1 = 5

# Incremental output demo
go run ../cmd/unreadline/main.go get  # Shows: No new output from default

# Set breakpoint in function
go run ../cmd/unreadline/main.go put "break factorial"
go run ../cmd/unreadline/main.go put "continue"
go run ../cmd/unreadline/main.go get  # Shows: Breakpoint 2, factorial (n=5)

# Examine function parameters
go run ../cmd/unreadline/main.go put "print n"
go run ../cmd/unreadline/main.go get  # Shows: $2 = 5

# Show call stack
go run ../cmd/unreadline/main.go put "backtrace"
go run ../cmd/unreadline/main.go get  # Shows: #0 factorial (n=5) #1 main()
```

## The Demo Program

The `demo.c` program includes:
- **Recursive functions** (factorial, fibonacci)
- **Arrays** and loops
- **Multiple variables** to examine
- **Function calls** to step through

Perfect for demonstrating various GDB debugging scenarios.

## Why This Matters

Traditional GDB automation is complex:
- Terminal escape sequences
- Complex output parsing
- State management issues
- Difficult session handling

With `unreadline`:
- ✅ Simple `put`/`get` commands
- ✅ Only new output shown
- ✅ Persistent sessions
- ✅ Perfect for AI agents

## View the Complete Demo

Open `demo.html` in a browser to see a complete debugging session with:
- Step-by-step GDB commands
- Syntax-highlighted output
- Detailed explanations
- Interactive debugging flow

This showcases how AI agents can use `unreadline` to perform sophisticated debugging tasks through clean, stateful interfaces.
