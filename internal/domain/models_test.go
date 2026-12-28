package models

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestExerciseJSONHidesAnswers(t *testing.T) {
	exercise := Exercise{
		ID:      "ex-1",
		Lesson:  "lesson-1",
		Data:    []string{"I ___ Lira.", "am", "is", "are"},
		Answers: []string{"secret-answer"},
	}

	data, err := json.Marshal(exercise)
	if err != nil {
		t.Fatalf("marshal exercise: %v", err)
	}

	if strings.Contains(string(data), "answers") || strings.Contains(string(data), `"secret-answer"`) {
		t.Fatalf("answers leaked into response: %s", data)
	}
	if !strings.Contains(string(data), `"data"`) {
		t.Fatalf("data missing from response: %s", data)
	}
}

func TestExerciseJSONAcceptsAnswers(t *testing.T) {
	var exercise Exercise

	data := []byte(`{
		"id": "ex-1",
		"lesson_id": "lesson-1",
		"data": ["I ___ Lira.", "am", "is", "are"],
		"answers": ["am"]
	}`)

	if err := json.Unmarshal(data, &exercise); err != nil {
		t.Fatalf("unmarshal exercise: %v", err)
	}

	if len(exercise.Answers) != 1 || exercise.Answers[0] != "am" {
		t.Fatalf("unexpected answers: %#v", exercise.Answers)
	}
	if !exercise.AnswersProvided {
		t.Fatalf("expected AnswersProvided to be true")
	}
	if len(exercise.Data) != 4 {
		t.Fatalf("unexpected data: %#v", exercise.Data)
	}
}

func TestExerciseJSONWithoutAnswersKeepsFlagFalse(t *testing.T) {
	var exercise Exercise

	if err := json.Unmarshal([]byte(`{"lesson_id":"l","data":["q","a"]}`), &exercise); err != nil {
		t.Fatalf("unmarshal exercise: %v", err)
	}

	if exercise.AnswersProvided {
		t.Fatalf("expected AnswersProvided to be false")
	}
}
