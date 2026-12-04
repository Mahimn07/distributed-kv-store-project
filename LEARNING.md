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
- The user reports that the Day 1 files were committed and pushed to GitHub.

## What we implemented
- A minimal Go entry point in `main.go`.
- An in-memory `Store` with `Put`, `Get`, `Delete`, and `Count` methods in `store.go`.
- Seven focused unit tests in `store_test.go`, including empty and non-empty map counts.

## Why we chose this design
- Begin with the smallest runnable Go program so we can confirm the language setup before adding the Store.
- Use Go's built-in map because it directly supports looking up values by key.
- Use a constructor to create the map before any `Put` call writes to it.
- Use Go's standard library and avoid extra dependencies at this stage.

## What limitations this design has
- The Store only exists in the running process's memory; it has no persistence or network access.
- The Store has no persistence or network access; concurrency protection is covered in Milestone 2 below.

## Tests and experiments
- `go run .` printed `Distributed key-value store project` in the user's PowerShell window.
- `go test ./...` passed after the Count implementation and tests. The user reported the rerun succeeded.

## Interview questions
- Why does `Get` return both a value and a boolean?
- What happens to this Store's data when the process exits?
- Why would the Store need synchronization if multiple goroutines used it?

## Things I still don't understand
- Add any questions that remain after reviewing this milestone.
- Teaching preference: explain from scratch, patiently, one concept at a time, using simple examples before implementation details.

## My own explanation

# Milestone 2 — Safe Concurrent Store

## Concepts learned
- A goroutine is a task that can run concurrently with other tasks in the same Go program.
- Concurrent unsynchronized map access is unsafe; a race may cause incorrect behavior or a Go runtime panic.
- A mutex provides mutual exclusion: only one goroutine at a time can enter the protected section.
- `defer` runs a function when the current function returns; it is used here to ensure the mutex is unlocked.
- A `WaitGroup` lets a test wait until all started goroutines finish.

## What we implemented
- Added a `sync.Mutex` to `Store` and locked `Put`, `Get`, `Delete`, and `Count` while they access the map.
- Added a concurrent test that starts 50 goroutines, has each write and read a distinct key, waits for them, and checks the final count.

## Why we chose this design
- A single mutex is the simplest way to make all map access safe while learning mutual exclusion.
- The lock is held only while a method accesses the map, not during unrelated work.

## Alternatives
- A `sync.RWMutex` can allow multiple readers at once while still excluding writers, but adds a second locking mode.
- A channel-based owner goroutine could serialize access too, but would add more concepts than this milestone needs.

## Important failure cases
- Any map access that bypasses the mutex can reintroduce a data race.
- Holding a mutex and never unlocking it can block every later Store operation; `defer` reduces this risk.
- The mutex protects one Store instance in this process; it does not provide persistence or coordination between processes.

## Tests/experiments
- `go test ./...` passed after adding the mutex and concurrent test: `ok github.com/Mahimn07/distributed-kv-store-project 1.565s`.
- `go test -race ./...` could not build because the local `C:\MinGW\bin\gcc.exe` failed with a Windows DLL relocation error. This is a toolchain/environment failure; the race-detector result remains unverified.

## Interview questions
- What is a data race, and why is a Go map unsafe for simultaneous writes?
- Why must `Get` and `Count` also lock the map?
- What tradeoff does a single `Mutex` make compared with an `RWMutex`?

## Things I still don't understand
- Add any questions that remain after reviewing this milestone.

## My own explanation

