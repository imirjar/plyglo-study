package service

import (
	"context"
	"errors"
	"fmt"
	"sort"
	"strings"

	models "github.com/imirjar/polyglo-study/internal/domain"
	"github.com/jackc/pgx/v5"
)

func (s *Service) ReadExercises(ctx context.Context, lessonID string) ([]models.Exercise, error) {
	return s.Storage.SelectExercises(ctx, lessonID)
}

func (s *Service) ReadExercise(ctx context.Context, exerciseID string) (models.Exercise, error) {
	exercise, err := s.Storage.SelectExercise(ctx, exerciseID)
	if err != nil {
		return models.Exercise{}, wrapNotFound(err, "exercise", exerciseID)
	}
	return exercise, nil
}

func (s *Service) CreateExercise(ctx context.Context, exercise models.Exercise) (models.Exercise, error) {
	if err := validateExercise(exercise); err != nil {
		return models.Exercise{}, err
	}
	normalizeExercise(&exercise)
	return s.Storage.InsertExercise(ctx, exercise)
}

func (s *Service) UpdateExercise(ctx context.Context, exercise models.Exercise) (models.Exercise, error) {
	if err := validateExercise(exercise); err != nil {
		return models.Exercise{}, err
	}
	if !exercise.AnswersProvided {
		existing, err := s.Storage.SelectExerciseWithAnswers(ctx, exercise.ID)
		if err != nil {
			return models.Exercise{}, wrapNotFound(err, "exercise", exercise.ID)
		}
		exercise.Answers = existing.Answers
	}
	normalizeExercise(&exercise)
	updated, err := s.Storage.UpdateExercise(ctx, exercise)
	if err != nil {
		return models.Exercise{}, wrapNotFound(err, "exercise", exercise.ID)
	}
	return updated, nil
}

func (s *Service) DeleteExercise(ctx context.Context, exerciseID string) error {
	if err := s.Storage.DeleteExercise(ctx, exerciseID); err != nil {
		return wrapNotFound(err, "exercise", exerciseID)
	}
	return nil
}

// CheckExercise verifies submitted answers against the stored exercise answers.
func (s *Service) CheckExercise(ctx context.Context, exerciseID string, answers []string) (models.ExerciseCheckResponse, error) {
	exercise, err := s.Storage.SelectExerciseWithAnswers(ctx, exerciseID)
	if err != nil {
		return models.ExerciseCheckResponse{}, wrapNotFound(err, "exercise", exerciseID)
	}

	return models.ExerciseCheckResponse{
		ExerciseID: exercise.ID,
		Correct:    CheckExerciseAnswers(exercise, answers),
	}, nil
}

// CheckExerciseAnswers compares selected options with exercise answers as sets.
func CheckExerciseAnswers(exercise models.Exercise, selected []string) bool {
	correct := normalizeSet(exercise.Answers)
	if len(correct) == 0 {
		return false
	}

	got := normalizeSet(selected)
	if len(got) != len(correct) {
		return false
	}

	for i := range correct {
		if got[i] != correct[i] {
			return false
		}
	}

	return true
}

func normalizeSet(values []string) []string {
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

func normalizeExercise(exercise *models.Exercise) {
	if exercise.Data == nil {
		exercise.Data = []string{}
	}
	if exercise.Answers == nil {
		exercise.Answers = []string{}
	}
}

func validateExercise(exercise models.Exercise) error {
	if strings.TrimSpace(exercise.Lesson) == "" {
		return fmt.Errorf("%w: lesson_id is required", ErrInvalidInput)
	}
	if len(exercise.Data) == 0 {
		return fmt.Errorf("%w: data is required", ErrInvalidInput)
	}
	return nil
}

func wrapNotFound(err error, entity, id string) error {
	if err == nil {
		return nil
	}
	if errors.Is(err, pgx.ErrNoRows) {
		return fmt.Errorf("%w: %s %s", ErrNotFound, entity, id)
	}
	return err
}
