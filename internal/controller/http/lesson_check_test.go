package controller

import (
	"bytes"
	"context"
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

func (m *MockService) CheckLesson(ctx context.Context, lessonID string, answers map[string][]string) ([]models.ExerciseCheckResult, error) {
	args := m.Called(ctx, lessonID, answers)
	return args.Get(0).([]models.ExerciseCheckResult), args.Error(1)
}

func TestLessonCheckHandler_POST(t *testing.T) {
	mockService := new(MockService)
	srv := &HttpServer{Service: mockService}

	answers := map[string][]string{"ex-1": {"a"}}
	expected := []models.ExerciseCheckResult{
		{ExerciseID: "ex-1", Correct: true, Selected: []string{"a"}},
	}

	mockService.On("CheckLesson", mock.Anything, "1", answers).Return(expected, nil)

	body, _ := json.Marshal(models.LessonCheckRequest{Answers: answers})
	req := httptest.NewRequest("POST", "/lessons/1/check", bytes.NewReader(body))
	req = mux.SetURLVars(req, map[string]string{"lesson_id": "1"})
	w := httptest.NewRecorder()

	srv.LessonCheckHandler().ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)

	var response models.LessonCheckResponse
	err := json.NewDecoder(w.Body).Decode(&response)
	assert.NoError(t, err)
	assert.Equal(t, expected, response.Results)

	mockService.AssertExpectations(t)
}

func TestLessonCheckHandler_InvalidAnswers(t *testing.T) {
	mockService := new(MockService)
	srv := &HttpServer{Service: mockService}

	answers := map[string][]string{"unknown": {"a"}}
	mockService.On("CheckLesson", mock.Anything, "1", answers).
		Return([]models.ExerciseCheckResult(nil), servicepkg.ErrInvalidAnswers)

	body, _ := json.Marshal(models.LessonCheckRequest{Answers: answers})
	req := httptest.NewRequest("POST", "/lessons/1/check", bytes.NewReader(body))
	req = mux.SetURLVars(req, map[string]string{"lesson_id": "1"})
	w := httptest.NewRecorder()

	srv.LessonCheckHandler().ServeHTTP(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)
	mockService.AssertExpectations(t)
}
