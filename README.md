# Task Queue API

A production-grade concurrent task processing system built in Go. This API provides REST endpoints to submit tasks and manages their processing through a worker pool that handles multiple tasks in parallel.

## Features

- **REST API** - Create, read, update, delete, and list tasks via HTTP
- **Worker Pool** - 5 concurrent workers process tasks in the background
- **Non-blocking** - Submit tasks and get immediate HTTP responses while processing happens in parallel
- **Task Types** - Support for different task types: email, image, report, compute
- **Task Tracking** - Monitor task status: pending → processing → completed/failed
- **Statistics** - Real-time metrics on active workers, queued tasks, and completion rates
- **Graceful Shutdown** - Press Ctrl+C to stop the server; workers finish current tasks before exiting
- **Thread-safe** - Uses channels and mutexes to prevent race conditions

## Architecture

```
HTTP Client
    ↓
REST Handler
    ↓
Task Storage (In-Memory)
    ↓
Task Queue (Buffered Channel)
    ↓
┌─────────┬─────────┬─────────┬─────────┬─────────┐
│Worker 1 │Worker 2 │Worker 3 │Worker 4 │Worker 5 │
│Processing in Parallel                          │
└─────────┴─────────┴─────────┴─────────┴─────────┘
    ↓
Task Processor (Simulates work)
    ↓
Storage (Update task status)
```

## Prerequisites

- Go 1.21 or higher
- No external dependencies (uses Go standard library)

## Installation

```bash
# Clone or navigate to the project
cd task-queue-api

# Initialize Go module (if not already done)
go mod init github.com/rella-raffick/task-queue-api

# Build the project
go build -o task-queue-api cmd/server/main.go
```

## Running the Server

```bash
# Run the server
./task-queue-api

# Or directly with Go
go run cmd/server/main.go
```

You should see:
```
Starting worker pool with 5 workers
Worker 0 started
Worker 1 started
Worker 2 started
Worker 3 started
Worker 4 started
Worker pool started
Server starting on :8080
```

## API Endpoints

### Health Check
```bash
GET /health
```

Returns: `OK`

### Create Task
```bash
POST /api/v1/tasks
Content-Type: application/json

{
  "type": "email",
  "payload": "user@example.com"
}
```

**Response (201 Created):**
```json
{
  "id": "1732287654000000000",
  "type": "email",
  "payload": "user@example.com",
  "status": "pending",
  "created_at": "2024-11-22T10:30:54Z"
}
```

### Get Task
```bash
GET /api/v1/tasks/{id}
```

**Response:**
```json
{
  "id": "1732287654000000000",
  "type": "email",
  "payload": "user@example.com",
  "status": "completed",
  "created_at": "2024-11-22T10:30:54Z",
  "started_at": "2024-11-22T10:30:55Z",
  "completed_at": "2024-11-22T10:30:56Z"
}
```

### List Tasks
```bash
GET /api/v1/tasks?limit=10&offset=0
```

**Response:**
```json
{
  "tasks": [...],
  "limit": 10,
  "offset": 0,
  "total": 3
}
```

### Get Tasks by Status
```bash
GET /api/v1/tasks/status/{status}
```

Valid statuses: `pending`, `processing`, `completed`, `failed`

**Response:**
```json
[
  {
    "id": "1732287654000000000",
    "type": "email",
    "status": "completed",
    ...
  }
]
```

### Update Task
```bash
PUT /api/v1/tasks/{id}
Content-Type: application/json

{
  "id": "1732287654000000000",
  "type": "email",
  "payload": "updated@example.com",
  "status": "pending"
}
```

### Delete Task
```bash
DELETE /api/v1/tasks/{id}
```

Returns: 204 No Content

### Get Statistics
```bash
GET /api/v1/stats
```

**Response:**
```json
{
  "active_workers": 5,
  "queued_tasks": 2,
  "completed_tasks": 47,
  "failed_tasks": 1
}
```

## Testing with curl

### Create a task
```bash
curl -X POST http://localhost:8080/api/v1/tasks \
  -H "Content-Type: application/json" \
  -d '{"type":"email","payload":"test@example.com"}'
```

### Get task by ID (replace ID with actual task ID)
```bash
curl http://localhost:8080/api/v1/tasks/1732287654000000000
```

### List all tasks
```bash
curl http://localhost:8080/api/v1/tasks
```

### Check worker statistics
```bash
curl http://localhost:8080/api/v1/stats
```

### Delete a task
```bash
curl -X DELETE http://localhost:8080/api/v1/tasks/1732287654000000000
```

### Load test (submit 50 tasks rapidly)
```bash
for i in {1..50}; do
  curl -s -X POST http://localhost:8080/api/v1/tasks \
    -H "Content-Type: application/json" \
    -d "{\"type\":\"email\",\"payload\":\"test-$i@example.com\"}" > /dev/null &
done
wait

# Check stats
curl http://localhost:8080/api/v1/stats
```

## Task Types and Processing Times

Different task types simulate different workloads:

| Type | Processing Time | Simulates |
|------|-----------------|-----------|
| email | 1-3 seconds | Sending emails |
| image | 2-5 seconds | Image processing/resizing |
| report | 5-10 seconds | Report generation |
| compute | ~1 second (CPU-intensive) | Heavy computation |

## Graceful Shutdown

Press `Ctrl+C` to stop the server gracefully:

```bash
^C
Shutdown signal received, gracefully shutting down...
Worker 0: task 1732287654000000000 completed
Worker 1: task 1732287654000000002 completed
...
Worker pool stopped
Server stopped
```

The server will:
1. Stop accepting new HTTP requests
2. Let in-flight requests complete
3. Signal all workers to stop
4. Wait for workers to finish their current tasks (up to 30 seconds)
5. Exit cleanly

## Project Structure

```
task-queue-api/
├── cmd/
│   └── server/
│       └── main.go              # Server entry point
├── internal/
│   ├── handler/
│   │   └── task_handler.go      # HTTP request handlers
│   ├── models/
│   │   └── task.go              # Task data model
│   ├── storage/
│   │   ├── interface.go         # Storage interface
│   │   └── memory.go            # In-memory storage implementation
│   └── worker/
│       ├── pool.go              # Worker pool manager
│       └── processor.go         # Task processing logic
├── go.mod                        # Go module definition
└── README.md                     # This file
```

## How It Works

### 1. Task Submission
When a client submits a task via POST `/api/v1/tasks`:
- Task is created with `status: pending`
- Task is saved to in-memory storage
- Task is submitted to the worker pool's task queue
- HTTP response is returned immediately (client doesn't wait)

### 2. Background Processing
Workers process tasks concurrently:
- Each worker waits for tasks in the queue
- When a task arrives, worker updates it to `status: processing`
- Worker calls the processor to execute the task
- Task is updated to `status: completed` or `status: failed`
- Worker returns to waiting for the next task

### 3. Task Lifecycle
```
pending → processing → completed
                    ↘ failed
```

### 4. Concurrency
- **5 Workers** process tasks in parallel
- **Buffered Channel** queues up to 100 tasks
- **Mutex** protects shared statistics
- **WaitGroup** coordinates graceful shutdown
- **Context** enables cancellation

## Key Technologies Used

- **Goroutines** - Lightweight concurrent execution
- **Channels** - Safe communication between goroutines
- **Select** - Multiplexing channel operations
- **Context** - Cancellation and timeout management
- **sync.Mutex** - Protecting shared state
- **sync.WaitGroup** - Coordinating goroutine lifecycle
- **net/http** - HTTP server and client
- **encoding/json** - JSON serialization

## Testing

### Run with Race Detector
```bash
go run -race cmd/server/main.go
```

This detects race conditions in concurrent code. If no output appears after sending requests, your code is race-free!

### Concurrent Request Testing
```bash
# Open terminal 1
./task-queue-api

# Open terminal 2
# Send 100 concurrent requests
for i in {1..100}; do
  curl -s -X POST http://localhost:8080/api/v1/tasks \
    -H "Content-Type: application/json" \
    -d "{\"type\":\"email\",\"payload\":\"concurrent-$i@example.com\"}" &
done
wait

# Check final stats
curl http://localhost:8080/api/v1/stats
```

## Limitations

- **In-Memory Storage** - Tasks are lost when server restarts
- **Single Instance** - No clustering or distribution
- **Simulated Processing** - Processor uses `time.Sleep()` to simulate work, not real processing
- **No Persistence** - No database integration

## Future Improvements

- Database integration (PostgreSQL, MongoDB)
- Task persistence and recovery
- Distributed worker pool across multiple instances
- Real task processing logic
- Rate limiting
- Task priority levels
- Retry logic for failed tasks
- Webhook callbacks for task completion
- Real task processing (not simulated)
- Metrics/observability (Prometheus)
- API authentication and authorization

## Author
Rella Raffick 
Built as a learning project for Go concurrency patterns. <3
