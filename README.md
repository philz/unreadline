# unreadline

`unreadline` makes readline-style programs (e.g., REPLs and debuggers) accessible to programming agents.

It is very similar to [empty](https://github.com/ierton/empty) by Sergey Mironov,
and with some elbow grease, you can use `socat` with

```
socat pty,link=./pty,raw,echo=0 exec:"python3",pty,raw,echo=0 &
```

## Quick Start

```bash
$ go run github.com/philz/unreadline/cmd/unreadline run python3
Started python3 (session: default)
Python 3.12.3 (main, Jun 18 2025, 17:59:45) [GCC 13.3.0] on linux
Type "help", "copyright", "credits" or "license" for more information.
>>>
$ go run cmd/unreadline/main.go put "2 + 2"
$ go run cmd/unreadline/main.go get
2 + 2
4
>>>
$ go run cmd/unreadline/main.go get
# (no output - only shows new output since last get)
```

## Development

### Testing

```bash
# Run test suite
go test -v

# Interactive demo
python3 unreadline_demo.py
```

## Vibe coding?

This was written with the assistance of the [Sketch Coding Assitant](https://sketch.dev).

## License

MIT License - see LICENSE file.
