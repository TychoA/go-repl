# go-repl

[![License: MIT](https://img.shields.io/badge/License-MIT-blue.svg)](LICENSE)

An interactive Go REPL for the terminal. Run Go code line by line without setting up a file or opening a browser — like Python's REPL, but for Go.

Powered by Copilot CLI.

## Install

**From source** (requires Go 1.21+):

```bash
go install github.com/tatsma/go-repl@latest
```

Or clone and build locally:

```bash
git clone https://github.com/tatsma/go-repl
cd go-repl
go build -o go-repl .
```

## Run

```bash
go-repl
```

```bash
go-repl version   # print version
go-repl --help    # show usage
```

## Features

### Evaluate Go expressions instantly

```
>> import "fmt"
>> fmt.Println("hello, world")
hello, world
```

### Variables persist across lines

```
>> import "container/ring"
>> r := ring.New(5)
>> r.Value = "first"
>> import "fmt"
>> fmt.Println(r.Value)
first
```

### Define functions with block mode

End a line with `{` to enter block mode. Lines are indented with `..` per nesting level. The block is submitted when braces balance back to zero.

```
>> func greet(name string) string {
>> .. return "Hello, " + name
>> }
>> import "fmt"
>> fmt.Println(greet("Go"))
Hello, Go
```

### Nested blocks are supported

```
>> func abs(n int) int {
>> .. if n < 0 {
>> .... return -n
>> .. }
>> .. return n
>> }
```

### Compiler errors shown inline

Bad input surfaces as REPL output — your session state is not affected.

```
>> oops
# command-line-arguments
1:1: undefined: oops
```

### Keyboard shortcuts

| Key | Action |
|-----|--------|
| `↑` / `↓` | Navigate input history |
| `Esc` (in block mode) | Cancel the current block |
| `Ctrl+C` | Exit |

### Built-in commands

| Command | Description |
|---------|-------------|
| `:reset` | Clear all session state |
| `:help` | Show available commands |
| `:quit` / `:q` | Exit go-repl |
