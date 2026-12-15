package controller

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/gorilla/mux"
	models "github.com/imirjar/polyglo-study/internal/domain"
	servicepkg "github.com/imirjar/polyglo-study/internal/service"
)

// LessonCheckHandler checks selected option IDs for a lesson's exercises.
// Correct answers stay on the server and are never returned by this handler.
//
// @Summary Check lesson exercises
// @Description Checks selected option IDs for a lesson's exercises. Correct answers are not returned.
// @Tags lessons
// @Accept json
// @Produce json
// @Param lesson_id path string true "Lesson ID"
// @Param request body models.LessonCheckRequest true "Selected option IDs by exercise"
// @Success 200 {object} models.LessonCheckResponse
// @Failure 400 {object} ErrorResponse "Invalid request format"
// @Failure 500 {object} ErrorResponse "Internal server error"
// @Router /lessons/{lesson_id}/check [post]
func (srv *HttpServer) LessonCheckHandler() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		lessonID := mux.Vars(r)["lesson_id"]

		var req models.LessonCheckRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, "Invalid JSON format: "+err.Error(), http.StatusBadRequest)
			return
		}
		defer r.Body.Close()

		if req.Answers == nil {
			req.Answers = map[string][]string{}
		}

		results, err := srv.Service.CheckLesson(r.Context(), lessonID, req.Answers)
		if err != nil {
			if errors.Is(err, servicepkg.ErrInvalidAnswers) {
				http.Error(w, err.Error(), http.StatusBadRequest)
				return
			}
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		w.WriteHeader(http.StatusOK)
		if err := json.NewEncoder(w).Encode(models.LessonCheckResponse{Results: results}); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
		}
	}
}
