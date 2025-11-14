## Go Shell
A simple POSIX compliant shell written in Go capable of interpreting and executing
shell commands like `cd`, `pwd`, `echo` etc.

## Installation
clone the repo:
```bash
git clone https://github.com/alen-001/go_shell.git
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
- [X] Handle command arguments and flags
- [ ] Implement piping and redirection
- [ ] Add support for environment variables
- [ ] Implement command history and persistence
- [ ] Implement scripting capabilities

## Contributing
Feel free to fork the repository and submit pull requests. Any contributions, issues, or feature requests are welcome!
