# Stability Team Technical Test

This repository contains a simple Task Manager API built with Go and Fiber.
Your task is to improve the stability and correctness of this system.

## Setup

Install dependencies:
go mod tidy

Run the server:
go run main.go

Server will run at:
http://localhost:3000

## Available Endpoints

GET /tasks  
GET /tasks/:id  
POST /tasks  
DELETE /tasks/:id

## Your Tasks

1. Run the project
2. Identify issues or bugs
3. Fix the issues
4. Add one improvement to the project

Examples of improvements:
- input validation
- better error handling
- improved API responses
- code refactoring

## Technical Test Report

This section outlines the issues identified, the fixes applied, and the improvements implemented in this project.

### 1. Issues Identified & Fixed

#### A. Concurrency Data Race (Stability)
* **Issue**: The global task list (`store.Tasks`) was read and modified concurrently across multiple HTTP request goroutines without any synchronization. This leads to data races, memory corruption, and application panics.
* **Fix**: Added a `sync.RWMutex` to `store/task_store.go`. Read operations (`GetAllTasks`, `GetTaskByID`) now acquire a Read Lock (`mu.RLock()`), and write operations (`AddTask`, `DeleteTask`) acquire a Write Lock (`mu.Lock()`). We also copy the task slice/elements before returning them to guarantee concurrency safety.

#### B. Loop Variable Reference Bug (Correctness)
* **Issue**: In `store.GetTaskByID`, the code returned `&t`, where `t` was the range loop variable. In Go, returning the address of the loop iterator variable is a bug because the pointer points to a local, reusable variable rather than the actual element in the slice.
* **Fix**: Modified the search to safely copy the matched task structure and return a pointer to that copy (`taskCopy := Tasks[i]; return &taskCopy`).

#### C. Slice Deletion Loop Mutation Bug (Correctness)
* **Issue**: In `store.DeleteTask`, the range loop attempted to modify the slice (`Tasks = append(Tasks[:i], Tasks[i+1:]...)`) while iterating over it without exiting the loop. This can cause index out-of-bounds errors or cause elements to be skipped.
* **Fix**: Adjusted the deletion logic to find the index of the task first, perform the slicing modification, and exit the function (`return true`) immediately. The function now returns a boolean indicating whether the deletion was successful.

#### D. REST API Best Practices & Status Codes
* **Issue**:
  - GET `/tasks/:id` returned `200 OK` with an error message in the JSON body when a task did not exist.
  - DELETE `/tasks/:id` always returned `200 OK` even if no task was deleted.
  - Path parameter parsing errors (if someone sent `/tasks/abc`) were ignored.
* **Fix**:
  - Implemented proper REST status codes: `404 Not Found` for missing tasks, `400 Bad Request` for invalid IDs or request bodies, and `201 Created` for successful task creation.
  - Properly handled errors returned by `strconv.Atoi` and returned `400 Bad Request`.

### 2. Improvements Added

#### A. Input Validation
* Added title validation in `POST /tasks`. The handler trims whitespace and checks if the title is empty. If it is, it returns `400 Bad Request` with a helpful JSON error.

#### B. Auto-increment ID Generation
* When creating a task, the server automatically computes and assigns a unique incremental ID (`maxID + 1`) to prevent ID collisions and ensure the client does not have to manage IDs.

#### C. Automated Test Coverage
* **Unit Tests (`store/task_store_test.go`)**: Tests basic CRUD operations on the store layer and includes a concurrent test spawning 50 goroutines to verify thread safety.
* **Integration Tests (`handlers/task_handler_test.go`)**: Uses Fiber's built-in `app.Test` framework to verify HTTP status codes, payloads, invalid inputs, and error states.

---

## Running the Project & Tests

### To Run the Server
```bash
go run main.go
```

### To Run the Tests
```bash
go test -v ./...
```