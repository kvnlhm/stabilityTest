package store

import (
	"sync"

	"stability-test-task-api/models"
)

var (
	mu    sync.RWMutex
	Tasks = []models.Task{
		{ID: 1, Title: "Learn Go", Done: false},
		{ID: 2, Title: "Build API", Done: false},
	}
)

func GetAllTasks() []models.Task {
	mu.RLock()
	defer mu.RUnlock()
	
	// Return a copy to prevent external data races on the slice
	tasksCopy := make([]models.Task, len(Tasks))
	copy(tasksCopy, Tasks)
	return tasksCopy
}

func GetTaskByID(id int) *models.Task {
	mu.RLock()
	defer mu.RUnlock()
	
	for i := range Tasks {
		if Tasks[i].ID == id {
			// Return a copy to prevent concurrent modification and data races
			taskCopy := Tasks[i]
			return &taskCopy
		}
	}
	return nil
}

func AddTask(task *models.Task) {
	mu.Lock()
	defer mu.Unlock()
	
	maxID := 0
	for _, t := range Tasks {
		if t.ID > maxID {
			maxID = t.ID
		}
	}
	task.ID = maxID + 1
	Tasks = append(Tasks, *task)
}

func DeleteTask(id int) bool {
	mu.Lock()
	defer mu.Unlock()
	
	for i := range Tasks {
		if Tasks[i].ID == id {
			Tasks = append(Tasks[:i], Tasks[i+1:]...)
			return true
		}
	}
	return false
}
