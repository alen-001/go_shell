## Go Shell
A simple POSIX compliant shell written in Go capable of interpreting and executing
shell commands like `cd`, `pwd`, `echo` etc.

## Installation
clone the repo:
```bash
git clone
```
install dependencies:
```bash 
go mod download
```
run the program:
```bash
go run ./app
```


## Checklist
- [x] Implement basic shell functionality the REPL loop
- [x] Implement builtin commands like `cd`, `pwd`, `echo`
- [x] Implement external command execution
- [x] Handle auto-completion of commands and file paths
- [ ] Handle command arguments and flags
