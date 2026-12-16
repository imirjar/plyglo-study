package models

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestLessonJSONHidesSolutions(t *testing.T) {
	lesson := Lesson{
		ID:        "lesson-1",
		Content:   json.RawMessage(`{"exercises":[]}`),
		Solutions: json.RawMessage(`{"ex-1":{"type":"single_choice","correct":["a"]}}`),
	}

	data, err := json.Marshal(lesson)
	if err != nil {
		t.Fatalf("marshal lesson: %v", err)
	}

	if strings.Contains(string(data), "solutions") {
		t.Fatalf("solutions leaked into response: %s", data)
	}
	if !strings.Contains(string(data), "content") {
		t.Fatalf("content missing from response: %s", data)
	}
}

func TestLessonJSONAcceptsSolutions(t *testing.T) {
	var lesson Lesson

	data := []byte(`{
		"id": "lesson-1",
		"content": {"exercises": []},
		"solutions": {"ex-1": {"type": "single_choice", "correct": ["a"]}}
	}`)

	if err := json.Unmarshal(data, &lesson); err != nil {
		t.Fatalf("unmarshal lesson: %v", err)
	}

	if len(lesson.Solutions) == 0 {
		t.Fatal("solutions were not unmarshalled")
	}
	if !strings.Contains(string(lesson.Solutions), `"correct"`) {
		t.Fatalf("unexpected solutions: %s", lesson.Solutions)
	}
}
