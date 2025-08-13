# unreadline

`unreadline` makes readline-style programs accessible to automation by wrapping them with a clean, stateful interface.

## Implementation

Implemented in Go using PTY (pseudo-terminal) for realistic terminal interaction.

## Usage

```bash
# Start a session (uses "default" name)
unreadline run python3

# Send input to the session  
unreadline put "2+2"

# Get new output since last get
unreadline get

# List all active sessions
unreadline list

# Close the session
unreadline close

# Use named sessions for multiple programs
unreadline run -name mypy python3
unreadline put -name mypy "print('hello')"
unreadline get -name mypy
unreadline close -name mypy
```

## Example

```bash
$ unreadline run python3
🚀 Started python3
📝 Session: default
📂 Output log: /tmp/unreadline-default-1234567890.txt

💡 How to use:
   unreadline put <input>    # Send input to the program
   unreadline get           # Get new output
   unreadline close         # Terminate session

📋 unreadline keeps session state in /tmp/unreadline-sessions/
📋 'get' only shows NEW output since your last 'get' call

📤 Initial output:
Python 3.12.3 (main, Jun 18 2025, 17:59:45) [GCC 13.3.0] on linux
Type "help", "copyright", "credits" or "license" for more information.
>>>

$ unreadline put "2+2"
📤 Sent to default: 2+2

$ unreadline get
📥 New output from default:
2+2
4
>>>

$ unreadline get
📭 No new output from default
```

## Key Features

- **Default session management**: Uses "default" session name unless `-name` specified
- **Session conflict prevention**: Only one session per name allowed
- **Incremental output**: `get` shows only NEW output since last call
- **Clean interface**: `put`/`get` commands instead of `write`/`read`
- **Rich feedback**: Emoji-enhanced output with clear usage instructions
- **State persistence**: Sessions survive across command invocations
- **PTY-based**: Programs think they're talking to a real terminal

## Architecture

The implementation uses:
- PTY allocation for realistic terminal interaction
- Background session daemons with FIFO communication
- File-based session state tracking with read position
- Process lifecycle management with cleanup

## Files

- `cmd/unreadline/main.go` - Main CLI application
- `cmd/aiwrap*/main.go` - Previous implementation versions
- `internal/session/session.go` - Session management (legacy)
- `internal/daemon/daemon.go` - Daemon communication (legacy)
- `internal/filestore/filestore.go` - File-based persistence (legacy)
- `unreadline_test.go` - Test suite for new interface
- `unreadline_demo.py` - Comprehensive demo

## Build

```bash
go build -o unreadline cmd/unreadline/main.go
```

## Tests

```bash
# Run Go tests
go test -v -run TestUnreadline

# Run interactive demo
python3 unreadline_demo.py
```
