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

type MockService struct {
	mock.Mock
}

func (m *MockService) ReadCourses(ctx context.Context) ([]models.Course, error) {
	args := m.Called(ctx)
	return args.Get(0).([]models.Course), args.Error(1)
}

func (m *MockService) CreateCourse(ctx context.Context, course models.Course) (models.Course, error) {
	args := m.Called(ctx, course)
	return args.Get(0).(models.Course), args.Error(1)
}

func (m *MockService) UpdateCourse(ctx context.Context, course models.Course) (models.Course, error) {
	args := m.Called(ctx, course)
	return args.Get(0).(models.Course), args.Error(1)
}

func (m *MockService) ReadCourse(ctx context.Context, id string) (models.Course, error) {
	args := m.Called(ctx, id)
	return args.Get(0).(models.Course), args.Error(1)
}

func (m *MockService) DeleteCourse(ctx context.Context, id string) error {
	args := m.Called(ctx, id)
	return args.Error(0)
}

func (m *MockService) ReadLessons(ctx context.Context, courseID string) ([]models.Lesson, error) {
	args := m.Called(ctx, courseID)
	return args.Get(0).([]models.Lesson), args.Error(1)
}

func (m *MockService) CreateLesson(ctx context.Context, lesson models.Lesson) (models.Lesson, error) {
	args := m.Called(ctx, lesson)
	return args.Get(0).(models.Lesson), args.Error(1)
}

func (m *MockService) UpdateLesson(ctx context.Context, lesson models.Lesson) (models.Lesson, error) {
	args := m.Called(ctx, lesson)
	return args.Get(0).(models.Lesson), args.Error(1)
}

func (m *MockService) ReadLesson(ctx context.Context, id string) (models.Lesson, error) {
	args := m.Called(ctx, id)
	return args.Get(0).(models.Lesson), args.Error(1)
}

func (m *MockService) DeleteLesson(ctx context.Context, id string) error {
	args := m.Called(ctx, id)
	return args.Error(0)
}

func (m *MockService) ReadDialogues(ctx context.Context, lessonID string) ([]models.Dialogue, error) {
	args := m.Called(ctx, lessonID)
	return args.Get(0).([]models.Dialogue), args.Error(1)
}

func (m *MockService) CreateDialogue(ctx context.Context, dialogue models.Dialogue) (models.Dialogue, error) {
	args := m.Called(ctx, dialogue)
	return args.Get(0).(models.Dialogue), args.Error(1)
}

func (m *MockService) UpdateDialogue(ctx context.Context, dialogue models.Dialogue) (models.Dialogue, error) {
	args := m.Called(ctx, dialogue)
	return args.Get(0).(models.Dialogue), args.Error(1)
}

func (m *MockService) ReadDialogue(ctx context.Context, id string) (models.Dialogue, error) {
	args := m.Called(ctx, id)
	return args.Get(0).(models.Dialogue), args.Error(1)
}

func (m *MockService) DeleteDialogue(ctx context.Context, id string) error {
	args := m.Called(ctx, id)
	return args.Error(0)
}

func (m *MockService) ReadExercises(ctx context.Context, lessonID string) ([]models.Exercise, error) {
	args := m.Called(ctx, lessonID)
	return args.Get(0).([]models.Exercise), args.Error(1)
}

func (m *MockService) CreateExercise(ctx context.Context, exercise models.Exercise) (models.Exercise, error) {
	args := m.Called(ctx, exercise)
	return args.Get(0).(models.Exercise), args.Error(1)
}

func (m *MockService) UpdateExercise(ctx context.Context, exercise models.Exercise) (models.Exercise, error) {
	args := m.Called(ctx, exercise)
	return args.Get(0).(models.Exercise), args.Error(1)
}

func (m *MockService) ReadExercise(ctx context.Context, id string) (models.Exercise, error) {
	args := m.Called(ctx, id)
	return args.Get(0).(models.Exercise), args.Error(1)
}

func (m *MockService) DeleteExercise(ctx context.Context, id string) error {
	args := m.Called(ctx, id)
	return args.Error(0)
}

func (m *MockService) CheckExercise(ctx context.Context, id string, answers []string) (models.ExerciseCheckResponse, error) {
	args := m.Called(ctx, id, answers)
	return args.Get(0).(models.ExerciseCheckResponse), args.Error(1)
}

func (m *MockService) Health(ctx context.Context) error {
	args := m.Called(ctx)
	return args.Error(0)
}

func TestCoursesHandler_GET(t *testing.T) {
	mockService := new(MockService)
	srv := &HttpServer{Service: mockService}

	expected := []models.Course{{ID: "1", Name: "English"}}
	mockService.On("ReadCourses", mock.Anything).Return(expected, nil)

	req := httptest.NewRequest("GET", "/courses", nil)
	w := httptest.NewRecorder()
	srv.CoursesHandler().ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
	var response []models.Course
	assert.NoError(t, json.NewDecoder(w.Body).Decode(&response))
	assert.Equal(t, expected, response)
	mockService.AssertExpectations(t)
}

func TestCoursesHandler_GET_ServiceError(t *testing.T) {
	mockService := new(MockService)
	srv := &HttpServer{Service: mockService}
	mockService.On("ReadCourses", mock.Anything).Return([]models.Course{}, assert.AnError)

	req := httptest.NewRequest("GET", "/courses", nil)
	w := httptest.NewRecorder()
	srv.CoursesHandler().ServeHTTP(w, req)

	assert.Equal(t, http.StatusInternalServerError, w.Code)
}

func TestLessonsHandler_GET(t *testing.T) {
	mockService := new(MockService)
	srv := &HttpServer{Service: mockService}

	expected := []models.Lesson{
		{ID: "lesson-1", Title: "Lesson 1", Description: "Intro", Course: "course-1"},
	}
	mockService.On("ReadLessons", mock.Anything, "course-1").Return(expected, nil)

	req := httptest.NewRequest("GET", "/lessons?course_id=course-1", nil)
	w := httptest.NewRecorder()
	srv.LessonsHandler().ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
	var response []models.Lesson
	assert.NoError(t, json.NewDecoder(w.Body).Decode(&response))
	assert.Equal(t, expected, response)
	mockService.AssertExpectations(t)
}

func TestLessonsHandler_GET_NoFilter(t *testing.T) {
	mockService := new(MockService)
	srv := &HttpServer{Service: mockService}

	expected := []models.Lesson{{ID: "lesson-1", Title: "Lesson 1"}}
	mockService.On("ReadLessons", mock.Anything, "").Return(expected, nil)

	req := httptest.NewRequest("GET", "/lessons", nil)
	w := httptest.NewRecorder()
	srv.LessonsHandler().ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
	mockService.AssertExpectations(t)
}

func TestLessonsHandler_POST(t *testing.T) {
	mockService := new(MockService)
	srv := &HttpServer{Service: mockService}

	input := models.Lesson{Title: "New Lesson", Course: "course-1"}
	created := models.Lesson{ID: "lesson-2", Title: "New Lesson", Course: "course-1"}
	mockService.On("CreateLesson", mock.Anything, input).Return(created, nil)

	body, _ := json.Marshal(input)
	req := httptest.NewRequest("POST", "/lessons", bytes.NewReader(body))
	w := httptest.NewRecorder()
	srv.LessonsHandler().ServeHTTP(w, req)

	assert.Equal(t, http.StatusCreated, w.Code)
	var response models.Lesson
	assert.NoError(t, json.NewDecoder(w.Body).Decode(&response))
	assert.Equal(t, created, response)
	mockService.AssertExpectations(t)
}

func TestLessonHandler_GET_WithContent(t *testing.T) {
	mockService := new(MockService)
	srv := &HttpServer{Service: mockService}

	expected := models.Lesson{
		ID:    "lesson-1",
		Title: "Lesson 1",
		Dialogs: []models.Dialogue{
			{ID: "dialogue-1", Lesson: "lesson-1", Text: "Hello", ImageSVG: "<svg/>", Position: 1},
		},
		Exercises: []models.Exercise{
			{ID: "exercise-1", Lesson: "lesson-1", Data: []string{"I ___ Lira.", "am", "is"}, Position: 1},
		},
	}
	mockService.On("ReadLesson", mock.Anything, "lesson-1").Return(expected, nil)

	req := httptest.NewRequest("GET", "/lessons/lesson-1", nil)
	req = mux.SetURLVars(req, map[string]string{"lesson_id": "lesson-1"})
	w := httptest.NewRecorder()
	srv.LessonHandler().ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
	var response models.Lesson
	assert.NoError(t, json.NewDecoder(w.Body).Decode(&response))
	assert.Equal(t, expected, response)
	mockService.AssertExpectations(t)
}

func TestLessonHandler_GET_NotFound(t *testing.T) {
	mockService := new(MockService)
	srv := &HttpServer{Service: mockService}

	mockService.On("ReadLesson", mock.Anything, "missing").
		Return(models.Lesson{}, servicepkg.ErrNotFound)

	req := httptest.NewRequest("GET", "/lessons/missing", nil)
	req = mux.SetURLVars(req, map[string]string{"lesson_id": "missing"})
	w := httptest.NewRecorder()
	srv.LessonHandler().ServeHTTP(w, req)

	assert.Equal(t, http.StatusNotFound, w.Code)
}

func TestLessonHandler_PUT(t *testing.T) {
	mockService := new(MockService)
	srv := &HttpServer{Service: mockService}

	input := models.Lesson{Title: "Updated Lesson", Course: "course-1"}
	expected := models.Lesson{ID: "lesson-1", Title: "Updated Lesson", Course: "course-1"}
	mockService.On("UpdateLesson", mock.Anything, expected).Return(expected, nil)

	body, _ := json.Marshal(input)
	req := httptest.NewRequest("PUT", "/lessons/lesson-1", bytes.NewReader(body))
	req = mux.SetURLVars(req, map[string]string{"lesson_id": "lesson-1"})
	w := httptest.NewRecorder()
	srv.LessonHandler().ServeHTTP(w, req)

	assert.Equal(t, http.StatusCreated, w.Code)
	mockService.AssertExpectations(t)
}

func TestLessonHandler_DELETE(t *testing.T) {
	mockService := new(MockService)
	srv := &HttpServer{Service: mockService}

	mockService.On("DeleteLesson", mock.Anything, "lesson-1").Return(nil)

	req := httptest.NewRequest("DELETE", "/lessons/lesson-1", nil)
	req = mux.SetURLVars(req, map[string]string{"lesson_id": "lesson-1"})
	w := httptest.NewRecorder()
	srv.LessonHandler().ServeHTTP(w, req)

	assert.Equal(t, http.StatusNoContent, w.Code)
	mockService.AssertExpectations(t)
}

func TestDialoguesHandler_GET(t *testing.T) {
	mockService := new(MockService)
	srv := &HttpServer{Service: mockService}

	expected := []models.Dialogue{
		{ID: "dialogue-1", Lesson: "lesson-1", Text: "Hello", Position: 1},
	}
	mockService.On("ReadDialogues", mock.Anything, "lesson-1").Return(expected, nil)

	req := httptest.NewRequest("GET", "/dialogues?lesson_id=lesson-1", nil)
	w := httptest.NewRecorder()
	srv.DialoguesHandler().ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
	var response []models.Dialogue
	assert.NoError(t, json.NewDecoder(w.Body).Decode(&response))
	assert.Equal(t, expected, response)
	mockService.AssertExpectations(t)
}

func TestDialoguesHandler_POST(t *testing.T) {
	mockService := new(MockService)
	srv := &HttpServer{Service: mockService}

	input := models.Dialogue{Lesson: "lesson-1", Text: "Hello", ImageSVG: "<svg/>"}
	created := models.Dialogue{ID: "dialogue-2", Lesson: "lesson-1", Text: "Hello", ImageSVG: "<svg/>"}
	mockService.On("CreateDialogue", mock.Anything, input).Return(created, nil)

	body, _ := json.Marshal(input)
	req := httptest.NewRequest("POST", "/dialogues", bytes.NewReader(body))
	w := httptest.NewRecorder()
	srv.DialoguesHandler().ServeHTTP(w, req)

	assert.Equal(t, http.StatusCreated, w.Code)
	var response models.Dialogue
	assert.NoError(t, json.NewDecoder(w.Body).Decode(&response))
	assert.Equal(t, created, response)
	mockService.AssertExpectations(t)
}

func TestDialogueHandler_GET(t *testing.T) {
	mockService := new(MockService)
	srv := &HttpServer{Service: mockService}

	expected := models.Dialogue{ID: "dialogue-1", Lesson: "lesson-1", Text: "Hello"}
	mockService.On("ReadDialogue", mock.Anything, "dialogue-1").Return(expected, nil)

	req := httptest.NewRequest("GET", "/dialogues/dialogue-1", nil)
	req = mux.SetURLVars(req, map[string]string{"dialogue_id": "dialogue-1"})
	w := httptest.NewRecorder()
	srv.DialogueHandler().ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
	var response models.Dialogue
	assert.NoError(t, json.NewDecoder(w.Body).Decode(&response))
	assert.Equal(t, expected, response)
	mockService.AssertExpectations(t)
}

func TestDialogueHandler_PUT(t *testing.T) {
	mockService := new(MockService)
	srv := &HttpServer{Service: mockService}

	input := models.Dialogue{Lesson: "lesson-1", Text: "Updated"}
	expected := models.Dialogue{ID: "dialogue-1", Lesson: "lesson-1", Text: "Updated"}
	mockService.On("UpdateDialogue", mock.Anything, expected).Return(expected, nil)

	body, _ := json.Marshal(input)
	req := httptest.NewRequest("PUT", "/dialogues/dialogue-1", bytes.NewReader(body))
	req = mux.SetURLVars(req, map[string]string{"dialogue_id": "dialogue-1"})
	w := httptest.NewRecorder()
	srv.DialogueHandler().ServeHTTP(w, req)

	assert.Equal(t, http.StatusCreated, w.Code)
	mockService.AssertExpectations(t)
}

func TestDialogueHandler_DELETE(t *testing.T) {
	mockService := new(MockService)
	srv := &HttpServer{Service: mockService}

	mockService.On("DeleteDialogue", mock.Anything, "dialogue-1").Return(nil)

	req := httptest.NewRequest("DELETE", "/dialogues/dialogue-1", nil)
	req = mux.SetURLVars(req, map[string]string{"dialogue_id": "dialogue-1"})
	w := httptest.NewRecorder()
	srv.DialogueHandler().ServeHTTP(w, req)

	assert.Equal(t, http.StatusNoContent, w.Code)
	mockService.AssertExpectations(t)
}
