package service

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"sort"
	"strings"

	models "github.com/imirjar/polyglo-study/internal/domain"
)

// ErrInvalidAnswers means the client sent unknown exercises or an unsupported
// exercise type.
var ErrInvalidAnswers = errors.New("invalid lesson answers")

func (s *Service) CheckLesson(ctx context.Context, lessonID string, answers map[string][]string) ([]models.ExerciseCheckResult, error) {
	lesson, err := s.Storage.SelectLesson(ctx, lessonID)
	if err != nil {
		return nil, err
	}

	var solutions models.ExerciseSolutions
	if len(lesson.Solutions) > 0 {
		if err := json.Unmarshal(lesson.Solutions, &solutions); err != nil {
			return nil, fmt.Errorf("parse lesson solutions: %w", err)
		}
	}

	return CheckExercises(solutions, answers)
}

// CheckExercises compares selected option IDs with the stored solutions.
// Supported types: single_choice, multiple_choice, true_false.
func CheckExercises(solutions models.ExerciseSolutions, answers map[string][]string) ([]models.ExerciseCheckResult, error) {
	ids := make([]string, 0, len(answers))
	for id := range answers {
		ids = append(ids, id)
	}
	sort.Strings(ids)

	results := make([]models.ExerciseCheckResult, 0, len(ids))
	for _, id := range ids {
		solution, ok := solutions[id]
		if !ok {
			return nil, fmt.Errorf("%w: unknown exercise %q", ErrInvalidAnswers, id)
		}

		selected := normalizeSelections(answers[id])
		correct := false

		switch solution.Type {
		case "single_choice", "true_false":
			correctOptions := normalizeSelections(solution.Correct)
			correct = len(selected) == 1 &&
				len(correctOptions) == 1 &&
				selected[0] == correctOptions[0]
		case "multiple_choice":
			correct = sameSet(selected, solution.Correct)
		default:
			return nil, fmt.Errorf("%w: unsupported exercise type %q", ErrInvalidAnswers, solution.Type)
		}

		results = append(results, models.ExerciseCheckResult{
			ExerciseID: id,
			Correct:    correct,
			Selected:   selected,
		})
	}

	return results, nil
}

func normalizeSelections(values []string) []string {
	seen := make(map[string]struct{}, len(values))
	result := make([]string, 0, len(values))

	for _, value := range values {
		value = strings.TrimSpace(value)
		if value == "" {
			continue
		}
		if _, ok := seen[value]; ok {
			continue
		}
		seen[value] = struct{}{}
		result = append(result, value)
	}

	sort.Strings(result)
	return result
}

func sameSet(a, b []string) bool {
	left := normalizeSelections(a)
	right := normalizeSelections(b)

	if len(left) != len(right) {
		return false
	}

	for i := range left {
		if left[i] != right[i] {
			return false
		}
	}

	return true
}
