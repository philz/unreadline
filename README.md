# unreadline

`unreadline` makes readline-style programs (e.g., REPLs and debuggers) accessible to programming agents

Perfect for AI agents, scripts, and automation tools that need to interact with interactive 
programs like REPLs, debuggers, shells, and command-line tools.

## Quick Start

```bash
# Clone and run
git clone git@github.com:philz/unreadline.git
cd unreadline

$ go run cmd/unreadline/main.go run python3
Started python3 (session: default)
Python 3.12.3 (main, Jun 18 2025, 17:59:45) [GCC 13.3.0] on linux
Type "help", "copyright", "credits" or "license" for more information.
>>>
**Perfect for:**
- 🤖 AI agents that need to debug with GDB, explore with Python REPLs
- 📜 Scripts automating interactive command-line tools  
- 🔧 DevOps workflows with database CLIs, system shells
- 🧪 Testing frameworks that need to control interactive programs
# In another terminal:
$ go run cmd/unreadline/main.go put "2 + 2"
$ go run cmd/unreadline/main.go get
2 + 2
4
>>>
$ go run cmd/unreadline/main.go get
# (no output - only shows new output since last get)
```

## Another Demo

See the GDB demo in [`gdb-demo/`](gdb-demo/) where an AI agent uses unreadline to:
- Compile a C program
- Start GDB debugging session
- Set breakpoints and examine variables
- Step through code execution


## Development

### Testing

```bash
# Run test suite
go test -v

# Interactive demo
python3 unreadline_demo.py
```


## License

MIT License - see LICENSE file.