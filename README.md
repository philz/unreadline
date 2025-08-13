# unreadline

`unreadline` makes readline-style programs accessible to automation by wrapping them with a clean, 
stateful interface.

Perfect for AI agents, scripts, and automation tools that need to interact with interactive 
programs like REPLs, debuggers, shells, and command-line tools.

## Quick Start

```bash
# Clone and run
git clone git@github.com:philz/unreadline.git
cd unreadline

# Start a Python session
go run cmd/unreadline/main.go run python3

# In another terminal:
go run cmd/unreadline/main.go put "2 + 2"
go run cmd/unreadline/main.go get
# Output: 2 + 2\n4\n>>>

go run cmd/unreadline/main.go get  
# Output: No new output (incremental!)
```

## Key Features

- **🎯 Default sessions**: Just `run python3` - no need for session IDs
- **📊 Incremental output**: `get` shows only NEW output since your last call
- **🚫 Conflict prevention**: Can't accidentally start duplicate sessions
- **🏷️ Named sessions**: Use `-name` for multiple programs simultaneously
- **💾 Stateful**: Sessions persist across command invocations
- **🖥️ Real PTY**: Programs think they're talking to a real terminal

## Usage Examples

### Basic Python REPL
```bash
# Start Python
go run cmd/unreadline/main.go run python3

# Send commands
go run cmd/unreadline/main.go put "import math"
go run cmd/unreadline/main.go put "math.pi"
go run cmd/unreadline/main.go get
# Shows: import math\nmath.pi\n3.141592653589793\n>>>

# Check for more output
go run cmd/unreadline/main.go get
# Shows: No new output from default

# Clean up
go run cmd/unreadline/main.go close
```

### Multiple Named Sessions
```bash
# Start multiple programs
go run cmd/unreadline/main.go run -name py python3
go run cmd/unreadline/main.go run -name node node
go run cmd/unreadline/main.go run -name gdb gdb ./myprogram

# Interact with each
go run cmd/unreadline/main.go put -name py "print('Hello from Python')"
go run cmd/unreadline/main.go put -name node "console.log('Hello from Node')"
go run cmd/unreadline/main.go put -name gdb "break main"

# Get output from each
go run cmd/unreadline/main.go get -name py
go run cmd/unreadline/main.go get -name node  
go run cmd/unreadline/main.go get -name gdb

# List all sessions
go run cmd/unreadline/main.go list
```

### Debugging with GDB
```bash
# Start GDB session
go run cmd/unreadline/main.go run gdb ./myprogram

# Set breakpoint
go run cmd/unreadline/main.go put "break main"
go run cmd/unreadline/main.go get

# Start program
go run cmd/unreadline/main.go put "run"
go run cmd/unreadline/main.go get

# Step through
go run cmd/unreadline/main.go put "step"
go run cmd/unreadline/main.go get
```

## Commands

| Command | Description | Example |
|---------|-------------|---------|
| `run [-name SESSION] <command>` | Start new session | `go run cmd/unreadline/main.go run python3` |
| `put [-name SESSION] <input>` | Send input | `go run cmd/unreadline/main.go put "2+2"` |
| `get [-name SESSION]` | Get new output | `go run cmd/unreadline/main.go get` |
| `close [-name SESSION]` | Close session | `go run cmd/unreadline/main.go close` |
| `list` | List all sessions | `go run cmd/unreadline/main.go list` |

## Why "unreadline"?

Readline-style programs are designed for human interaction - they assume you're typing at a keyboard and reading with your eyes. This makes them hard to automate.

`unreadline` "un-does" readline's assumptions:
- **Stateful**: Remembers what you've already read
- **Incremental**: Only shows new output
- **Scriptable**: Clean put/get interface
- **Persistent**: Sessions survive between commands

Perfect for AI agents that need to:
- Debug programs with GDB
- Explore data with Python/R REPLs  
- Manage systems with interactive shells
- Control databases with CLI tools

## Demo

See the GDB demo in [`gdb-demo/`](gdb-demo/) where an AI agent uses unreadline to:
- Compile a C program
- Start GDB debugging session
- Set breakpoints and examine variables
- Step through code execution

## How It Works

1. **PTY allocation**: Each session gets a real pseudo-terminal
2. **Background daemon**: Keeps the session alive between commands
3. **Read tracking**: Remembers how much output you've seen
4. **FIFO communication**: Clean inter-process communication
5. **File persistence**: Session state survives across invocations

## Installation

```bash
git clone git@github.com:philz/unreadline.git
cd unreadline
go build -o unreadline cmd/unreadline/main.go
./unreadline run python3
```

Or use directly:
```bash
go run cmd/unreadline/main.go run python3
```

## Testing

```bash
# Run test suite
go test -v

# Interactive demo
python3 unreadline_demo.py
```

## State Management

- **Sessions**: `/tmp/unreadline-sessions/`
- **Output logs**: `/tmp/unreadline-<session>-*.txt`
- **Communication**: `/tmp/unreadline-<session>-input.fifo`

Sessions automatically clean up when the underlying program exits.

## Requirements

- Go 1.19+
- Unix-like system (Linux, macOS)
- Programs you want to wrap (python3, gdb, etc.)

## License

MIT License - see LICENSE file.

---

*"Making the unreadable readable, one REPL at a time."* 🚀
