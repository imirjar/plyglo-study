package service

import (
	"context"
	"fmt"
	"strings"

	models "github.com/imirjar/polyglo-study/internal/domain"
)

func (s *Service) ReadLessons(ctx context.Context, courseID string) ([]models.Lesson, error) {
	return s.Storage.SelectLessons(ctx, courseID)
}

func (s *Service) ReadLesson(ctx context.Context, lessonID string) (models.Lesson, error) {
	lesson, err := s.Storage.SelectLesson(ctx, lessonID)
	if err != nil {
		return models.Lesson{}, wrapNotFound(err, "lesson", lessonID)
	}
	return lesson, nil
}

func (s *Service) CreateLesson(ctx context.Context, lesson models.Lesson) (models.Lesson, error) {
	if err := validateLesson(lesson); err != nil {
		return models.Lesson{}, err
	}
	return s.Storage.InsertLesson(ctx, lesson)
}

func (s *Service) UpdateLesson(ctx context.Context, lesson models.Lesson) (models.Lesson, error) {
	if err := validateLesson(lesson); err != nil {
		return models.Lesson{}, err
	}
	updated, err := s.Storage.UpdateLesson(ctx, lesson)
	if err != nil {
		return models.Lesson{}, wrapNotFound(err, "lesson", lesson.ID)
	}
	return updated, nil
}

func (s *Service) DeleteLesson(ctx context.Context, lessonID string) error {
	if err := s.Storage.DeleteLesson(ctx, lessonID); err != nil {
		return wrapNotFound(err, "lesson", lessonID)
	}
	return nil
}

func validateLesson(lesson models.Lesson) error {
	if strings.TrimSpace(lesson.Course) == "" {
		return fmt.Errorf("%w: course_id is required", ErrInvalidInput)
	}
	if strings.TrimSpace(lesson.Title) == "" {
		return fmt.Errorf("%w: title is required", ErrInvalidInput)
	}
	return nil
}
