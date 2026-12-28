package models

import (
	"encoding/json"
	"time"
)

// Exercise belongs to a lesson.
// Data is what clients see: data[0] is the prompt, the rest are options.
// Answers are stored privately and never serialized to API clients.
type Exercise struct {
	ID       string    `json:"id"`
	Lesson   string    `json:"lesson_id,omitempty"`
	Data     []string  `json:"data"`
	Answers  []string  `json:"-"`
	Position int       `json:"position,omitempty"`
	Updated  time.Time `json:"updated"`

	// AnswersProvided показывает, что в запросе было поле answers.
	// Нужно, чтобы PUT без answers не затирал сохранённые ответы.
	AnswersProvided bool `json:"-"`
}

// UnmarshalJSON accepts answers from trusted write requests while the
// json:"-" tag keeps them out of every JSON response.
func (e *Exercise) UnmarshalJSON(data []byte) error {
	type exerciseAlias Exercise

	aux := struct {
		*exerciseAlias
		Answers *[]string `json:"answers"`
	}{
		exerciseAlias: (*exerciseAlias)(e),
	}

	if err := json.Unmarshal(data, &aux); err != nil {
		return err
	}

	if aux.Answers != nil {
		e.Answers = *aux.Answers
		e.AnswersProvided = true
	}

	return nil
}

// ExerciseCheckRequest is the body for POST /exercises/{exercise_id}/check.
type ExerciseCheckRequest struct {
	Answers []string `json:"answers"`
}

// ExerciseCheckResponse is returned by POST /exercises/{exercise_id}/check.
type ExerciseCheckResponse struct {
	ExerciseID string `json:"exercise_id"`
	Correct    bool   `json:"correct"`
}
