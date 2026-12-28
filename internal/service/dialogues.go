package service

import (
	"context"
	"fmt"
	"strings"

	models "github.com/imirjar/polyglo-study/internal/domain"
)

func (s *Service) ReadDialogues(ctx context.Context, lessonID string) ([]models.Dialogue, error) {
	return s.Storage.SelectDialogues(ctx, lessonID)
}

func (s *Service) ReadDialogue(ctx context.Context, dialogueID string) (models.Dialogue, error) {
	dialogue, err := s.Storage.SelectDialogue(ctx, dialogueID)
	if err != nil {
		return models.Dialogue{}, wrapNotFound(err, "dialogue", dialogueID)
	}
	return dialogue, nil
}

func (s *Service) CreateDialogue(ctx context.Context, dialogue models.Dialogue) (models.Dialogue, error) {
	if err := validateDialogue(dialogue); err != nil {
		return models.Dialogue{}, err
	}
	return s.Storage.InsertDialogue(ctx, dialogue)
}

func (s *Service) UpdateDialogue(ctx context.Context, dialogue models.Dialogue) (models.Dialogue, error) {
	if err := validateDialogue(dialogue); err != nil {
		return models.Dialogue{}, err
	}
	updated, err := s.Storage.UpdateDialogue(ctx, dialogue)
	if err != nil {
		return models.Dialogue{}, wrapNotFound(err, "dialogue", dialogue.ID)
	}
	return updated, nil
}

func (s *Service) DeleteDialogue(ctx context.Context, dialogueID string) error {
	if err := s.Storage.DeleteDialogue(ctx, dialogueID); err != nil {
		return wrapNotFound(err, "dialogue", dialogueID)
	}
	return nil
}

func validateDialogue(dialogue models.Dialogue) error {
	if strings.TrimSpace(dialogue.Lesson) == "" {
		return fmt.Errorf("%w: lesson_id is required", ErrInvalidInput)
	}
	if strings.TrimSpace(dialogue.Text) == "" {
		return fmt.Errorf("%w: text is required", ErrInvalidInput)
	}
	return nil
}
