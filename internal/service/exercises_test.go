package service

import (
	"testing"

	models "github.com/imirjar/polyglo-study/internal/domain"
)

func TestCheckExerciseAnswers(t *testing.T) {
	exercise := models.Exercise{
		Data:    []string{"I ___ Lira.", "am", "is", "are"},
		Answers: []string{"am"},
	}
	multiple := models.Exercise{
		Data:    []string{"Choose", "a", "b", "c"},
		Answers: []string{"a", "c"},
	}

	tests := []struct {
		name     string
		exercise models.Exercise
		selected []string
		want     bool
	}{
		{name: "single correct", exercise: exercise, selected: []string{"am"}, want: true},
		{name: "single wrong", exercise: exercise, selected: []string{"is"}, want: false},
		{name: "single several selected", exercise: exercise, selected: []string{"am", "is"}, want: false},
		{name: "trim spaces", exercise: exercise, selected: []string{" am "}, want: true},
		{name: "multiple order independent", exercise: multiple, selected: []string{"c", "a"}, want: true},
		{name: "multiple partial", exercise: multiple, selected: []string{"a"}, want: false},
		{name: "multiple duplicates ignored", exercise: multiple, selected: []string{"a", "a", "c"}, want: true},
		{name: "empty selected", exercise: exercise, selected: nil, want: false},
		{name: "empty answers", exercise: models.Exercise{Data: []string{"x"}}, selected: []string{"x"}, want: false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := CheckExerciseAnswers(tt.exercise, tt.selected); got != tt.want {
				t.Fatalf("got %v, want %v", got, tt.want)
			}
		})
	}
}
