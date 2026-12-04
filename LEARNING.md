# Day 1 — Go + In-Memory Key-Value Store

## Concepts learned
- A key-value store connects a key (the lookup name) to a value (the saved information).
- An in-memory store keeps data in the running program's RAM; this first version loses data when the program exits.
- A Go map provides key-based lookup. `map[string]string` means string keys and string values.
- A struct groups related data. Store methods provide the `Put`, `Get`, and `Delete` operations.
- `Get` returns both a value and a boolean so callers can distinguish a missing key from a key whose value is an empty string.
- Go is the language selected for the project. `go mod init` creates the module file that names a Go project.
- `go run .` builds and runs the Go program in the current folder.
- A Git remote named `origin` stores the address of the GitHub repository.

## Project setup
- Created the Go module `github.com/Mahimn07/distributed-kv-store-project`.
- Added a minimal `main.go` program that prints a message.
- Ran `go run .` in PowerShell and saw the expected output.

## Git/GitHub concepts
- Initialized Git in the project folder and renamed the branch to `main`.
- Added the GitHub repository URL as the `origin` remote.
- The remote is configured locally; the project has not been committed or pushed yet.

## What we implemented
- A minimal Go entry point in `main.go`.
- An in-memory `Store` with `Put`, `Get`, `Delete`, and `count` methods in `store.go`.
- Seven focused unit tests in `store_test.go`, including empty and non-empty map counts.

## Why we chose this design
- Begin with the smallest runnable Go program so we can confirm the language setup before adding the Store.
- Use Go's built-in map because it directly supports looking up values by key.
- Use a constructor to create the map before any `Put` call writes to it.
- Use Go's standard library and avoid extra dependencies at this stage.

## What limitations this design has
- The Store only exists in the running process's memory; it has no persistence or network access.
- This version has no synchronization for concurrent goroutines.
- All seven tests passed in the user's terminal (`go test ./...`). Command shells launched by Codex cannot find Go in their PATH, even though the user's own terminal can.
- No files have been pushed to GitHub.

## Tests and experiments
- `go run .` printed `Distributed key-value store project` in the user's PowerShell window.
- `go test ./...` passed in the user's PowerShell: `ok github.com/Mahimn07/distributed-kv-store-project 1.517s`.
- `go test ./...` passed in the user's terminal after adding the count method and tests. The user reported the rerun succeeded.
- Codex-launched PowerShell and Command Prompt processes cannot find `go`; this is separate from the user's terminal, which can run Go successfully.

## Interview questions
- Why does `Get` return both a value and a boolean?
- What happens to this Store's data when the process exits?
- Why would the Store need synchronization if multiple goroutines used it?

## Things I still don't understand
- Add any questions that remain after reviewing this milestone.
- Teaching preference: explain from scratch, patiently, one concept at a time, using simple examples before implementation details.

## My own explanation

