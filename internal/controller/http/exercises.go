package controller

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/gorilla/mux"
	models "github.com/imirjar/polyglo-study/internal/domain"
	servicepkg "github.com/imirjar/polyglo-study/internal/service"
)

// ExercisesHandler handles requests to the exercises collection.
// @Summary Manage exercises collection
// @Description GET - returns list of exercises (optionally filtered by lesson_id), POST - creates a new exercise
// @Tags exercises
// @Accept json
// @Produce json
// @Param lesson_id query string false "Lesson ID to filter exercises"
// @Param exercise body models.Exercise false "New exercise data (for POST)"
// @Success 200 {array} models.Exercise "List of exercises"
// @Success 201 {object} models.Exercise "Created exercise"
// @Failure 400 {object} ErrorResponse "Invalid request format"
// @Failure 500 {object} ErrorResponse "Internal server error"
// @Router /exercises [get]
// @Router /exercises [post]
func (srv *HttpServer) ExercisesHandler() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case "GET":
			queryParams := r.URL.Query()
			lessonID := queryParams.Get("lesson_id")
			if lessonID == "" {
				lessonID = queryParams.Get("lesson")
			}

			exercises, err := srv.Service.ReadExercises(r.Context(), lessonID)
			if err != nil {
				writeExerciseError(w, err)
				return
			}

			w.Header().Set("Content-Type", "application/json; charset=utf-8")
			w.WriteHeader(http.StatusOK)
			if err = json.NewEncoder(w).Encode(exercises); err != nil {
				http.Error(w, err.Error(), http.StatusInternalServerError)
				return
			}
		case "POST":
			var exercise models.Exercise

			if err := json.NewDecoder(r.Body).Decode(&exercise); err != nil {
				http.Error(w, "Invalid JSON format: "+err.Error(), http.StatusBadRequest)
				return
			}
			defer r.Body.Close()

			created, err := srv.Service.CreateExercise(r.Context(), exercise)
			if err != nil {
				writeExerciseError(w, err)
				return
			}

			w.Header().Set("Content-Type", "application/json; charset=utf-8")
			w.WriteHeader(http.StatusCreated)
			if err = json.NewEncoder(w).Encode(created); err != nil {
				http.Error(w, err.Error(), http.StatusInternalServerError)
				return
			}
		default:
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		}
	}
}

// ExerciseHandler handles requests to a specific exercise.
// @Summary Manage exercise by ID
// @Description GET - returns exercise by ID, PUT - updates exercise, DELETE - removes exercise
// @Tags exercises
// @Accept json
// @Produce json
// @Param exercise_id path string true "Exercise ID"
// @Param exercise body models.Exercise false "Updated exercise data (for PUT)"
// @Success 200 {object} models.Exercise "Exercise information"
// @Success 201 {object} models.Exercise "Updated exercise"
// @Success 204 "Exercise successfully deleted"
// @Failure 400 {object} ErrorResponse "Invalid request format"
// @Failure 404 {object} ErrorResponse "Exercise not found"
// @Failure 500 {object} ErrorResponse "Internal server error"
// @Router /exercises/{exercise_id} [get]
// @Router /exercises/{exercise_id} [put]
// @Router /exercises/{exercise_id} [delete]
func (srv *HttpServer) ExerciseHandler() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		exerciseID := mux.Vars(r)["exercise_id"]

		switch r.Method {
		case "GET":
			exercise, err := srv.Service.ReadExercise(r.Context(), exerciseID)
			if err != nil {
				writeExerciseError(w, err)
				return
			}

			w.Header().Set("Content-Type", "application/json; charset=utf-8")
			w.WriteHeader(http.StatusOK)
			if err = json.NewEncoder(w).Encode(exercise); err != nil {
				http.Error(w, err.Error(), http.StatusInternalServerError)
				return
			}
		case "PUT":
			var exercise models.Exercise

			if err := json.NewDecoder(r.Body).Decode(&exercise); err != nil {
				http.Error(w, "Invalid JSON format: "+err.Error(), http.StatusBadRequest)
				return
			}
			defer r.Body.Close()
			exercise.ID = exerciseID

			updated, err := srv.Service.UpdateExercise(r.Context(), exercise)
			if err != nil {
				writeExerciseError(w, err)
				return
			}

			w.Header().Set("Content-Type", "application/json; charset=utf-8")
			w.WriteHeader(http.StatusCreated)
			if err = json.NewEncoder(w).Encode(updated); err != nil {
				http.Error(w, err.Error(), http.StatusInternalServerError)
				return
			}
		case "DELETE":
			if err := srv.Service.DeleteExercise(r.Context(), exerciseID); err != nil {
				writeExerciseError(w, err)
				return
			}

			w.WriteHeader(http.StatusNoContent)
		default:
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		}
	}
}

// ExerciseCheckHandler checks submitted answers for a single exercise.
// Correct answers stay on the server and are never returned by this handler.
//
// @Summary Check exercise
// @Description Checks submitted answers for a single exercise. Correct answers are not returned.
// @Tags exercises
// @Accept json
// @Produce json
// @Param exercise_id path string true "Exercise ID"
// @Param request body models.ExerciseCheckRequest true "Submitted answers"
// @Success 200 {object} models.ExerciseCheckResponse
// @Failure 400 {object} ErrorResponse "Invalid request format"
// @Failure 404 {object} ErrorResponse "Exercise not found"
// @Failure 500 {object} ErrorResponse "Internal server error"
// @Router /exercises/{exercise_id}/check [post]
func (srv *HttpServer) ExerciseCheckHandler() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		exerciseID := mux.Vars(r)["exercise_id"]

		var req models.ExerciseCheckRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, "Invalid JSON format: "+err.Error(), http.StatusBadRequest)
			return
		}
		defer r.Body.Close()

		response, err := srv.Service.CheckExercise(r.Context(), exerciseID, req.Answers)
		if err != nil {
			writeExerciseError(w, err)
			return
		}

		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		w.WriteHeader(http.StatusOK)
		if err := json.NewEncoder(w).Encode(response); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
		}
	}
}

func writeExerciseError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, servicepkg.ErrNotFound):
		http.Error(w, err.Error(), http.StatusNotFound)
	case errors.Is(err, servicepkg.ErrInvalidInput):
		http.Error(w, err.Error(), http.StatusBadRequest)
	default:
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}
