# Distributed In-Memory Key-Value Store (Go)

A distributed, in-memory key-value storage system built from scratch using **Go**, exploring the core concepts behind databases, Redis-like systems, distributed systems, concurrency and operating systems.

The project aims to progressively evolve a simple key-value store into a fault-tolerant distributed storage system with partitioning, replication and consistency mechanisms.

## Overview

A key-value store is a storage system that stores data as pairs of keys and values.

For example:

```text
"name"  → "Mahimn"
"city"  → "Gwalior"
"role"  → "Developer"
```

The goal of this project is to understand how real-world storage systems work internally by implementing their fundamental components step by step.

Rather than using an existing database, the storage engine is being developed from scratch.

## Tech Stack

- **Language:** Go (Golang)
- **Concurrency:** Goroutines, Mutexes, RWMutex
- **Testing:** Go testing package
- **Version Control:** Git & GitHub

Additional technologies will be introduced as the project evolves.

## Current Features

- In-memory key-value storage using Go maps.
- `Put()` – Insert or update a key-value pair.
- `Get()` – Retrieve a value using its key.
- `Delete()` – Remove a key-value pair.
- `Count()` – Return the total number of stored entries.
- Thread-safe operations using `sync.Mutex`.
- Concurrent access using goroutines.
- Synchronization using `sync.WaitGroup`.
- Unit tests for CRUD operations and concurrent access.

## Project Architecture

```text
             Client / Application
                      |
                      v
                Store API
                      |
                sync.Mutex
                      |
                      v
              In-Memory Map
              (Key → Value)
```

The current implementation uses a mutex to protect shared map access and prevent unsynchronized concurrent operations.

## Project Roadmap

The project is being developed incrementally through the following milestones.

| Milestone | Feature | Status |
|---|---|---|
| 1 | Basic in-memory key-value store | Completed |
| 2 | Concurrent-safe storage using mutexes and goroutines | Completed |
| 3 | HTTP/TCP API and client interaction | Planned |
| 4 | Data persistence and recovery | Planned |
| 5 | Multi-node architecture | Planned |
| 6 | Data partitioning and consistent hashing | Planned |
| 7 | Replication across nodes | Planned |
| 8 | Quorum-based reads and writes | Planned |
| 9 | Failure detection and recovery | Planned |
| 10 | Observability, logging and metrics | Planned |

## Core Concepts Explored

This project focuses on practical implementation of important computer science and system design concepts.

### Operating Systems
- Concurrency and parallelism
- Goroutines and synchronization
- Critical sections
- Mutex and RWMutex
- Race conditions and deadlocks

### Database Systems
- Key-value storage
- CRUD operations
- Concurrent access control
- Atomic operations
- Consistency and transaction-related concepts

### Distributed Systems
- Distributed architecture
- Consistent hashing
- Data partitioning (sharding)
- Replication
- Quorum-based consistency
- Fault tolerance
- CAP theorem
- Gossip protocols
- Hinted handoff
- Merkle trees

## Running the Project

### Prerequisites

- Go installed on your system.
- Git installed on your system.

### Clone the repository

```bash
git clone <YOUR_REPOSITORY_URL>
cd <PROJECT_DIRECTORY>
```

### Run the tests

```bash
go test ./...
```

### Run tests with the race detector

```bash
go test -race ./...
```

The race detector requires a supported compiler and tool