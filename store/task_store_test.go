package store

import (
	"fmt"
	"sync"
	"testing"

	"stability-test-task-api/models"
)

func TestStoreOperations(t *testing.T) {
	// Reset Tasks for testing
	Tasks = []models.Task{
		{ID: 1, Title: "Learn Go", Done: false},
		{ID: 2, Title: "Build API", Done: false},
	}

	// 1. Test GetAllTasks
	tasks := GetAllTasks()
	if len(tasks) != 2 {
		t.Errorf("Expected 2 tasks, got %d", len(tasks))
	}

	// 2. Test GetTaskByID
	task := GetTaskByID(1)
	if task == nil {
		t.Fatal("Expected task with ID 1, got nil")
	}
	if task.Title != "Learn Go" {
		t.Errorf("Expected title 'Learn Go', got '%s'", task.Title)
	}

	nonExistent := GetTaskByID(999)
	if nonExistent != nil {
		t.Errorf("Expected nil for ID 999, got %+v", nonExistent)
	}

	// 3. Test AddTask (Auto-increment)
	newTask := models.Task{Title: "Write Tests", Done: false}
	AddTask(&newTask)
	if newTask.ID != 3 {
		t.Errorf("Expected auto-incremented ID to be 3, got %d", newTask.ID)
	}

	tasks = GetAllTasks()
	if len(tasks) != 3 {
		t.Errorf("Expected 3 tasks after addition, got %d", len(tasks))
	}

	// 4. Test DeleteTask
	deleted := DeleteTask(2)
	if !deleted {
		t.Error("Expected DeleteTask to return true for existing ID 2")
	}

	tasks = GetAllTasks()
	if len(tasks) != 2 {
		t.Errorf("Expected 2 tasks after deletion, got %d", len(tasks))
	}

	deletedNonExistent := DeleteTask(999)
	if deletedNonExistent {
		t.Error("Expected DeleteTask to return false for non-existent ID 999")
	}
}

func TestStoreConcurrency(t *testing.T) {
	// Reset Tasks for testing
	Tasks = []models.Task{}

	var wg sync.WaitGroup
	numGoroutines := 50
	tasksPerGoroutine := 10

	// Concurrent Additions
	for i := 0; i < numGoroutines; i++ {
		wg.Add(1)
		go func(gNum int) {
			defer wg.Done()
			for j := 0; j < tasksPerGoroutine; j++ {
				task := models.Task{
					Title: fmt.Sprintf("Task %d-%d", gNum, j),
					Done:  false,
				}
				AddTask(&task)
			}
		}(i)
	}
	wg.Wait()

	// Verify total count
	allTasks := GetAllTasks()
	expectedCount := numGoroutines * tasksPerGoroutine
	if len(allTasks) != expectedCount {
		t.Errorf("Expected %d tasks, got %d", expectedCount, len(allTasks))
	}

	// Concurrent Reads, Updates, and Deletes
	for i := 0; i < numGoroutines; i++ {
		wg.Add(3)
		
		// Concurrently Read
		go func() {
			defer wg.Done()
			_ = GetAllTasks()
		}()

		// Concurrently GetByID
		go func(gNum int) {
			defer wg.Done()
			_ = GetTaskByID(gNum + 1)
		}(i)

		// Concurrently Delete
		go func(gNum int) {
			defer wg.Done()
			_ = DeleteTask(gNum + 1)
		}(i)
	}
	wg.Wait()
}
