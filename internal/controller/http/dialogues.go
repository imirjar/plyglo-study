package controller

import (
	"encoding/json"
	"net/http"

	"github.com/gorilla/mux"
	models "github.com/imirjar/polyglo-study/internal/domain"
)

// DialoguesHandler handles requests to the dialogues collection.
// @Summary Manage dialogues collection
// @Description GET - returns dialogues (filtered by lesson_id), POST - creates a new dialogue
// @Tags dialogues
// @Accept json
// @Produce json
// @Param lesson_id query string false "Lesson ID to filter dialogues"
// @Param dialogue body models.Dialogue false "New dialogue data (for POST)"
// @Success 200 {array} models.Dialogue "List of dialogues"
// @Success 201 {object} models.Dialogue "Created dialogue"
// @Failure 400 {object} ErrorResponse "Invalid request format"
// @Failure 500 {object} ErrorResponse "Internal server error"
// @Router /dialogues [get]
// @Router /dialogues [post]
func (srv *HttpServer) DialoguesHandler() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case "GET":
			lessonID := r.URL.Query().Get("lesson_id")
			if lessonID == "" {
				lessonID = r.URL.Query().Get("lesson")
			}

			dialogues, err := srv.Service.ReadDialogues(r.Context(), lessonID)
			if err != nil {
				writeServiceError(w, err)
				return
			}

			w.Header().Set("Content-Type", "application/json; charset=utf-8")
			w.WriteHeader(http.StatusOK)
			if err = json.NewEncoder(w).Encode(dialogues); err != nil {
				http.Error(w, err.Error(), http.StatusInternalServerError)
				return
			}
		case "POST":
			var dialogue models.Dialogue

			if err := json.NewDecoder(r.Body).Decode(&dialogue); err != nil {
				http.Error(w, "Invalid JSON format: "+err.Error(), http.StatusBadRequest)
				return
			}
			defer r.Body.Close()

			created, err := srv.Service.CreateDialogue(r.Context(), dialogue)
			if err != nil {
				writeServiceError(w, err)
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

// DialogueHandler handles requests to a specific dialogue.
// @Summary Manage dialogue by ID
// @Description GET - returns dialogue by ID, PUT - updates dialogue, DELETE - removes dialogue
// @Tags dialogues
// @Accept json
// @Produce json
// @Param dialogue_id path string true "Dialogue ID"
// @Param dialogue body models.Dialogue false "Updated dialogue data (for PUT)"
// @Success 200 {object} models.Dialogue "Dialogue information"
// @Success 201 {object} models.Dialogue "Updated dialogue"
// @Success 204 "Dialogue successfully deleted"
// @Failure 400 {object} ErrorResponse "Invalid request format"
// @Failure 404 {object} ErrorResponse "Dialogue not found"
// @Failure 500 {object} ErrorResponse "Internal server error"
// @Router /dialogues/{dialogue_id} [get]
// @Router /dialogues/{dialogue_id} [put]
// @Router /dialogues/{dialogue_id} [delete]
func (srv *HttpServer) DialogueHandler() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		dialogueID := mux.Vars(r)["dialogue_id"]

		switch r.Method {
		case "GET":
			dialogue, err := srv.Service.ReadDialogue(r.Context(), dialogueID)
			if err != nil {
				writeServiceError(w, err)
				return
			}

			w.Header().Set("Content-Type", "application/json; charset=utf-8")
			w.WriteHeader(http.StatusOK)
			if err = json.NewEncoder(w).Encode(dialogue); err != nil {
				http.Error(w, err.Error(), http.StatusInternalServerError)
				return
			}
		case "PUT":
			var dialogue models.Dialogue

			if err := json.NewDecoder(r.Body).Decode(&dialogue); err != nil {
				http.Error(w, "Invalid JSON format: "+err.Error(), http.StatusBadRequest)
				return
			}
			defer r.Body.Close()
			dialogue.ID = dialogueID

			updated, err := srv.Service.UpdateDialogue(r.Context(), dialogue)
			if err != nil {
				writeServiceError(w, err)
				return
			}

			w.Header().Set("Content-Type", "application/json; charset=utf-8")
			w.WriteHeader(http.StatusCreated)
			if err = json.NewEncoder(w).Encode(updated); err != nil {
				http.Error(w, err.Error(), http.StatusInternalServerError)
				return
			}
		case "DELETE":
			if err := srv.Service.DeleteDialogue(r.Context(), dialogueID); err != nil {
				writeServiceError(w, err)
				return
			}

			w.WriteHeader(http.StatusNoContent)
		default:
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		}
	}
}
