# aiwrap

`aiwrap` is a tool that wraps readline-esque programs such that an AI agent can interact with them.

## Implementation

Implemented in Go using PTY (pseudo-terminal) for process management.

## Usage

```bash
# Start a new session
aiwrap run python3

# Send input to a session
aiwrap write python3-1 "2+2"

# Read latest output from a session
aiwrap read python3-1

# List all active sessions
aiwrap list

# Close a session
aiwrap close python3-1
```

## Example

```bash
$ aiwrap run python3
Started python3 with id python3-1.
To interact, run "aiwrap write python3-1 <stmt>".
To see latest output, "aiwrap read python3-1".
To close, "aiwrap close python3-1"
To inspect a history of output, see /tmp/aiwrap-python3-1-<random>.txt
To see all aiwrap sessions, "aiwrap list"

Latest output:
```
Python 3.13.5 (main, Jun 11 2025, 15:36:57) [Clang 17.0.0 (clang-1700.0.13.3)] on darwin
Type "help", "copyright", "credits" or "license" for more information.
>>>
```

$ aiwrap write python3-1 "2+2"
```
4
>>>
```
```

## Architecture

The implementation uses:
- PTY allocation for realistic terminal interaction
- Background session management with process tracking
- File-based output logging for session history
- Session persistence across command invocations

## Files

- `cmd/aiwrap/main.go` - Main CLI application with daemon architecture
- `cmd/aiwrap-simple/main.go` - Simplified file-based version
- `cmd/aiwrap-final/main.go` - FIFO-based version with background daemons
- `internal/session/session.go` - Session management
- `internal/daemon/daemon.go` - Daemon communication
- `internal/filestore/filestore.go` - File-based persistence
- `test_complete.py` - Integration tests
- `test_pty.go` - PTY functionality test

## Build

```bash
go build -o aiwrap cmd/aiwrap/main.go
```

## Tests

```bash
# Test PTY functionality
go run test_pty.go

# Run integration tests
python3 test_complete.py
```
