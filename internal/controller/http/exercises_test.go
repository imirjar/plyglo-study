package controller

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gorilla/mux"
	models "github.com/imirjar/polyglo-study/internal/domain"
	servicepkg "github.com/imirjar/polyglo-study/internal/service"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

func TestExercisesHandler_GET(t *testing.T) {
	mockService := new(MockService)
	srv := &HttpServer{Service: mockService}

	expected := []models.Exercise{
		{ID: "ex-1", Lesson: "lesson-1", Position: 1, Data: []string{"I ___ Lira.", "am", "is"}},
	}
	mockService.On("ReadExercises", mock.Anything, "lesson-1").Return(expected, nil)

	req := httptest.NewRequest("GET", "/exercises?lesson=lesson-1", nil)
	w := httptest.NewRecorder()

	srv.ExercisesHandler().ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)

	var response []models.Exercise
	assert.NoError(t, json.NewDecoder(w.Body).Decode(&response))
	assert.Equal(t, expected, response)
	mockService.AssertExpectations(t)
}

func TestExerciseHandler_GET(t *testing.T) {
	mockService := new(MockService)
	srv := &HttpServer{Service: mockService}

	expected := models.Exercise{ID: "ex-1", Lesson: "lesson-1", Data: []string{"prompt", "a"}}
	mockService.On("ReadExercise", mock.Anything, "ex-1").Return(expected, nil)

	req := httptest.NewRequest("GET", "/exercises/ex-1", nil)
	req = mux.SetURLVars(req, map[string]string{"exercise_id": "ex-1"})
	w := httptest.NewRecorder()

	srv.ExerciseHandler().ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
	var response models.Exercise
	assert.NoError(t, json.NewDecoder(w.Body).Decode(&response))
	assert.Equal(t, expected, response)
	mockService.AssertExpectations(t)
}

func TestExerciseHandler_GET_NotFound(t *testing.T) {
	mockService := new(MockService)
	srv := &HttpServer{Service: mockService}

	mockService.On("ReadExercise", mock.Anything, "missing").
		Return(models.Exercise{}, servicepkg.ErrNotFound)

	req := httptest.NewRequest("GET", "/exercises/missing", nil)
	req = mux.SetURLVars(req, map[string]string{"exercise_id": "missing"})
	w := httptest.NewRecorder()

	srv.ExerciseHandler().ServeHTTP(w, req)

	assert.Equal(t, http.StatusNotFound, w.Code)
	mockService.AssertExpectations(t)
}

func TestExerciseCheckHandler_POST(t *testing.T) {
	mockService := new(MockService)
	srv := &HttpServer{Service: mockService}

	expected := models.ExerciseCheckResponse{ExerciseID: "ex-1", Correct: true}
	mockService.On("CheckExercise", mock.Anything, "ex-1", []string{"am"}).Return(expected, nil)

	body, _ := json.Marshal(models.ExerciseCheckRequest{Answers: []string{"am"}})
	req := httptest.NewRequest("POST", "/exercises/ex-1/check", bytes.NewReader(body))
	req = mux.SetURLVars(req, map[string]string{"exercise_id": "ex-1"})
	w := httptest.NewRecorder()

	srv.ExerciseCheckHandler().ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
	var response models.ExerciseCheckResponse
	assert.NoError(t, json.NewDecoder(w.Body).Decode(&response))
	assert.Equal(t, expected, response)
	mockService.AssertExpectations(t)
}
