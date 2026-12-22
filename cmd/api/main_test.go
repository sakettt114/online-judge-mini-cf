package main

import (
	"context"
	"encoding/json"
	"github.com/jackc/pgx/v5"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestHealth(t *testing.T) {

	request := httptest.NewRequest("GET", "/health", nil)
	response := httptest.NewRecorder()
	newRouter(nil, nil, nil, nil).ServeHTTP(response, request)

	if response.Code != http.StatusOK {
		t.Errorf("Expected 200, got %d", response.Code)
	}

	if response.Body.String() != "ok" {
		t.Errorf("Expected ok, got %s", response.Body.String())
	}
}

func TestProblemNotFound(t *testing.T) {

	lookupProblem := func(_ context.Context, _ int) (Problem, error) {
		return Problem{}, pgx.ErrNoRows
	}

	request := httptest.NewRequest("GET", "/api/v1/problems/99", nil)
	response := httptest.NewRecorder()
	newRouter(lookupProblem, nil, nil, nil).ServeHTTP(response, request)

	if response.Code != http.StatusNotFound {
		t.Errorf("Expected 404, got %d", response.Code)
	}

	var body map[string]string

	if err := json.NewDecoder(response.Body).Decode(&body); err != nil {
		t.Fatalf("decode response: %v", err)
	}

	if body["error"] != "problem not found" {
		t.Errorf("error = %q, want problem not found", body["error"])
	}

}

func TestInvalidLimit(t *testing.T) {

	request := httptest.NewRequest("GET", "/api/v1/problems?limit=ab", nil)
	response := httptest.NewRecorder()
	newRouter(nil, nil, nil, nil).ServeHTTP(response, request)

	if response.Code != http.StatusBadRequest {
		t.Errorf("Expected 400, got %d", response.Code)
	}

	var body map[string]string

	if err := json.NewDecoder(response.Body).Decode(&body); err != nil {
		t.Fatalf("decode response: %v", err)
	}

	if body["error"] != "invalid limit" {
		t.Errorf("error = %q, invalid limit", body["error"])
	}
}
