# unreadline

`unreadline` makes readline-style programs (e.g., REPLs and debuggers) accessible to programming agents

Perfect for AI agents, scripts, and automation tools that need to interact with interactive 
programs like REPLs, debuggers, shells, and command-line tools.

## Quick Start

```bash
$ go get github.com/philz/unreadline/cmd/unreadline 

$ unreadline run python3
[TODO: insert stuff here]
$ unreadline put "2 + 2"
$ unreadline get
2 + 2
4
>>>
$ unreadline get  
$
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