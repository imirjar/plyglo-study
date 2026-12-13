package service

import (
	"errors"
	"reflect"
	"testing"

	models "github.com/imirjar/polyglo-study/internal/domain"
)

func TestCheckExercises(t *testing.T) {
	solutions := models.ExerciseSolutions{
		"ex-1": {Type: "single_choice", Correct: []string{"a"}},
		"ex-2": {Type: "multiple_choice", Correct: []string{"a", "c"}},
		"ex-3": {Type: "true_false", Correct: []string{"true"}},
	}

	tests := []struct {
		name    string
		answers map[string][]string
		want    []models.ExerciseCheckResult
		wantErr bool
	}{
		{
			name:    "single choice correct",
			answers: map[string][]string{"ex-1": {"a"}},
			want: []models.ExerciseCheckResult{
				{ExerciseID: "ex-1", Correct: true, Selected: []string{"a"}},
			},
		},
		{
			name:    "single choice wrong",
			answers: map[string][]string{"ex-1": {"b"}},
			want: []models.ExerciseCheckResult{
				{ExerciseID: "ex-1", Correct: false, Selected: []string{"b"}},
			},
		},
		{
			name:    "single choice with several selections",
			answers: map[string][]string{"ex-1": {"a", "b"}},
			want: []models.ExerciseCheckResult{
				{ExerciseID: "ex-1", Correct: false, Selected: []string{"a", "b"}},
			},
		},
		{
			name:    "multiple choice order independent",
			answers: map[string][]string{"ex-2": {"c", "a"}},
			want: []models.ExerciseCheckResult{
				{ExerciseID: "ex-2", Correct: true, Selected: []string{"a", "c"}},
			},
		},
		{
			name:    "multiple choice partial",
			answers: map[string][]string{"ex-2": {"a"}},
			want: []models.ExerciseCheckResult{
				{ExerciseID: "ex-2", Correct: false, Selected: []string{"a"}},
			},
		},
		{
			name:    "multiple choice duplicates are ignored",
			answers: map[string][]string{"ex-2": {"a", "a", "c"}},
			want: []models.ExerciseCheckResult{
				{ExerciseID: "ex-2", Correct: true, Selected: []string{"a", "c"}},
			},
		},
		{
			name:    "true false correct",
			answers: map[string][]string{"ex-3": {"true"}},
			want: []models.ExerciseCheckResult{
				{ExerciseID: "ex-3", Correct: true, Selected: []string{"true"}},
			},
		},
		{
			name:    "empty answers",
			answers: map[string][]string{},
			want:    []models.ExerciseCheckResult{},
		},
		{
			name:    "unknown exercise",
			answers: map[string][]string{"unknown": {"a"}},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := CheckExercises(solutions, tt.answers)
			if tt.wantErr {
				if !errors.Is(err, ErrInvalidAnswers) {
					t.Fatalf("expected ErrInvalidAnswers, got %v", err)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if !reflect.DeepEqual(got, tt.want) {
				t.Fatalf("got %#v, want %#v", got, tt.want)
			}
		})
	}
}

func TestCheckExercisesUnsupportedType(t *testing.T) {
	solutions := models.ExerciseSolutions{
		"ex-1": {Type: "free_text", Correct: []string{"anything"}},
	}

	_, err := CheckExercises(solutions, map[string][]string{"ex-1": {"anything"}})
	if !errors.Is(err, ErrInvalidAnswers) {
		t.Fatalf("expected ErrInvalidAnswers, got %v", err)
	}
}
