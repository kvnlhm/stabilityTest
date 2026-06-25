package handlers

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"stability-test-task-api/models"
	"stability-test-task-api/store"

	"github.com/gofiber/fiber/v2"
)

func setupTestApp() *fiber.App {
	app := fiber.New()
	app.Get("/tasks", GetTasks)
	app.Get("/tasks/:id", GetTask)
	app.Post("/tasks", CreateTask)
	app.Delete("/tasks/:id", DeleteTask)
	return app
}

func TestGetTasks(t *testing.T) {
	store.Tasks = []models.Task{
		{ID: 1, Title: "Test Task 1", Done: false},
		{ID: 2, Title: "Test Task 2", Done: true},
	}

	app := setupTestApp()
	req := httptest.NewRequest("GET", "/tasks", nil)
	resp, err := app.Test(req)
	if err != nil {
		t.Fatal(err)
	}

	if resp.StatusCode != http.StatusOK {
		t.Errorf("Expected status 200, got %d", resp.StatusCode)
	}

	var returnedTasks []models.Task
	body, _ := io.ReadAll(resp.Body)
	if err := json.Unmarshal(body, &returnedTasks); err != nil {
		t.Fatal(err)
	}

	if len(returnedTasks) != 2 {
		t.Errorf("Expected 2 tasks, got %d", len(returnedTasks))
	}
}

func TestGetTaskByID(t *testing.T) {
	store.Tasks = []models.Task{
		{ID: 1, Title: "Test Task 1", Done: false},
	}

	app := setupTestApp()

	// 1. Success case
	req := httptest.NewRequest("GET", "/tasks/1", nil)
	resp, _ := app.Test(req)
	if resp.StatusCode != http.StatusOK {
		t.Errorf("Expected status 200, got %d", resp.StatusCode)
	}

	var task models.Task
	body, _ := io.ReadAll(resp.Body)
	json.Unmarshal(body, &task)
	if task.Title != "Test Task 1" {
		t.Errorf("Expected title 'Test Task 1', got '%s'", task.Title)
	}

	// 2. Not Found case
	reqNotFound := httptest.NewRequest("GET", "/tasks/999", nil)
	respNotFound, _ := app.Test(reqNotFound)
	if respNotFound.StatusCode != http.StatusNotFound {
		t.Errorf("Expected status 404, got %d", respNotFound.StatusCode)
	}

	// 3. Bad Request case
	reqBad := httptest.NewRequest("GET", "/tasks/abc", nil)
	respBad, _ := app.Test(reqBad)
	if respBad.StatusCode != http.StatusBadRequest {
		t.Errorf("Expected status 400, got %d", respBad.StatusCode)
	}
}

func TestCreateTask(t *testing.T) {
	store.Tasks = []models.Task{}

	app := setupTestApp()

	// 1. Success case
	payload := []byte(`{"title":"New Created Task"}`)
	req := httptest.NewRequest("POST", "/tasks", bytes.NewBuffer(payload))
	req.Header.Set("Content-Type", "application/json")
	resp, _ := app.Test(req)
	if resp.StatusCode != http.StatusCreated {
		t.Errorf("Expected status 201, got %d", resp.StatusCode)
	}

	var task models.Task
	body, _ := io.ReadAll(resp.Body)
	json.Unmarshal(body, &task)
	if task.ID != 1 {
		t.Errorf("Expected generated ID to be 1, got %d", task.ID)
	}
	if task.Title != "New Created Task" {
		t.Errorf("Expected title 'New Created Task', got '%s'", task.Title)
	}

	// 2. Validation Failure (Empty Title)
	payloadEmpty := []byte(`{"title":"   "}`)
	reqEmpty := httptest.NewRequest("POST", "/tasks", bytes.NewBuffer(payloadEmpty))
	reqEmpty.Header.Set("Content-Type", "application/json")
	respEmpty, _ := app.Test(reqEmpty)
	if respEmpty.StatusCode != http.StatusBadRequest {
		t.Errorf("Expected status 400, got %d", respEmpty.StatusCode)
	}

	// 3. Bad JSON Body
	payloadBad := []byte(`{"title":`)
	reqBad := httptest.NewRequest("POST", "/tasks", bytes.NewBuffer(payloadBad))
	reqBad.Header.Set("Content-Type", "application/json")
	respBad, _ := app.Test(reqBad)
	if respBad.StatusCode != http.StatusBadRequest {
		t.Errorf("Expected status 400, got %d", respBad.StatusCode)
	}
}

func TestDeleteTask(t *testing.T) {
	store.Tasks = []models.Task{
		{ID: 1, Title: "Test Task 1", Done: false},
	}

	app := setupTestApp()

	// 1. Success case
	req := httptest.NewRequest("DELETE", "/tasks/1", nil)
	resp, _ := app.Test(req)
	if resp.StatusCode != http.StatusOK {
		t.Errorf("Expected status 200, got %d", resp.StatusCode)
	}

	// 2. Not Found case
	reqNotFound := httptest.NewRequest("DELETE", "/tasks/1", nil) // already deleted
	respNotFound, _ := app.Test(reqNotFound)
	if respNotFound.StatusCode != http.StatusNotFound {
		t.Errorf("Expected status 404, got %d", respNotFound.StatusCode)
	}

	// 3. Bad Request case
	reqBad := httptest.NewRequest("DELETE", "/tasks/abc", nil)
	respBad, _ := app.Test(reqBad)
	if respBad.StatusCode != http.StatusBadRequest {
		t.Errorf("Expected status 400, got %d", respBad.StatusCode)
	}
}
