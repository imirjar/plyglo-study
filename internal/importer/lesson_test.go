package importer

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	models "github.com/imirjar/polyglo-study/internal/domain"
)

func sampleSpec() LessonSpec {
	return LessonSpec{
		LessonID: "english-beginner/01/01",
		Title:    "Урок 1.1",
		Exercises: []Exercise{
			{
				ID:     "ex-1",
				Type:   "single_choice",
				Prompt: "I ___ Lira.",
				Options: []Option{
					{ID: "a", Text: "am"},
					{ID: "b", Text: "is"},
				},
				Correct:     []string{"a"},
				Explanation: "С I используется am.",
			},
			{
				ID:     "ex-2",
				Type:   "multiple_choice",
				Prompt: "Выберите правильные предложения.",
				Options: []Option{
					{ID: "a", Text: "I am a student."},
					{ID: "b", Text: "I is a student."},
					{ID: "c", Text: "We are friends."},
				},
				Correct: []string{"a", "c"},
			},
		},
	}
}

func TestBuildSplitsContentAndSolutions(t *testing.T) {
	spec := sampleSpec()

	content, solutions, err := spec.Build()
	if err != nil {
		t.Fatalf("build: %v", err)
	}

	if strings.Contains(string(content), "correct") {
		t.Fatalf("content leaks correct answers: %s", content)
	}
	if !strings.Contains(string(content), `"options"`) {
		t.Fatalf("content has no options: %s", content)
	}

	var parsed models.ExerciseSolutions
	if err := json.Unmarshal(solutions, &parsed); err != nil {
		t.Fatalf("unmarshal solutions: %v", err)
	}

	if len(parsed) != 2 {
		t.Fatalf("got %d solutions, want 2", len(parsed))
	}
	if parsed["ex-1"].Correct[0] != "a" {
		t.Fatalf("unexpected ex-1 solution: %#v", parsed["ex-1"])
	}
	if len(parsed["ex-2"].Correct) != 2 {
		t.Fatalf("unexpected ex-2 solution: %#v", parsed["ex-2"])
	}
}

func TestLoadAndValidateYAML(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "lesson.yaml")

	body := `lesson_id: english-beginner/01/01
title: "Урок 1.1"
exercises:
  - id: ex-1
    type: single_choice
    prompt: "I ___ Lira."
    options:
      - id: a
        text: "am"
      - id: b
        text: "is"
    correct: [a]
`
	if err := os.WriteFile(path, []byte(body), 0o600); err != nil {
		t.Fatalf("write yaml: %v", err)
	}

	spec, err := Load(path)
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	if len(spec.Exercises) != 1 {
		t.Fatalf("got %d exercises, want 1", len(spec.Exercises))
	}
}

func TestValidateRejectsBrokenSpecs(t *testing.T) {
	tests := []struct {
		name string
		spec LessonSpec
	}{
		{
			name: "empty title",
			spec: LessonSpec{Exercises: sampleSpec().Exercises},
		},
		{
			name: "no exercises",
			spec: LessonSpec{Title: "Урок"},
		},
		{
			name: "duplicate exercise id",
			spec: LessonSpec{Title: "Урок", Exercises: []Exercise{
				{ID: "ex-1", Type: "single_choice", Prompt: "p", Options: []Option{{ID: "a", Text: "a"}}, Correct: []string{"a"}},
				{ID: "ex-1", Type: "single_choice", Prompt: "p", Options: []Option{{ID: "a", Text: "a"}}, Correct: []string{"a"}},
			}},
		},
		{
			name: "unsupported type",
			spec: LessonSpec{Title: "Урок", Exercises: []Exercise{
				{ID: "ex-1", Type: "free_text", Prompt: "p", Options: []Option{{ID: "a", Text: "a"}}, Correct: []string{"a"}},
			}},
		},
		{
			name: "unknown correct option",
			spec: LessonSpec{Title: "Урок", Exercises: []Exercise{
				{ID: "ex-1", Type: "single_choice", Prompt: "p", Options: []Option{{ID: "a", Text: "a"}}, Correct: []string{"b"}},
			}},
		},
		{
			name: "single choice with two correct options",
			spec: LessonSpec{Title: "Урок", Exercises: []Exercise{
				{
					ID:      "ex-1",
					Type:    "single_choice",
					Prompt:  "p",
					Options: []Option{{ID: "a", Text: "a"}, {ID: "b", Text: "b"}},
					Correct: []string{"a", "b"},
				},
			}},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if err := tt.spec.Validate(); err == nil {
				t.Fatal("expected validation error")
			}
		})
	}
}
