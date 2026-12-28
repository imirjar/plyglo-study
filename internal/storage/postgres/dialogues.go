package postgres

import (
	"context"
	"errors"
	"fmt"

	models "github.com/imirjar/polyglo-study/internal/domain"
	"github.com/jackc/pgx/v5"
)

func (s *Storage) SelectDialogues(ctx context.Context, lessonID string) ([]models.Dialogue, error) {
	var rows pgx.Rows
	var err error

	query := `
		SELECT
			d.id,
			COALESCE(d.lesson_id, '') AS lesson_id,
			COALESCE(d.text, '') AS text,
			COALESCE(d.image_svg, '') AS image_svg,
			d."position",
			d.updated
		FROM
			courses.dialogues d
	`

	if lessonID != "" {
		query += ` WHERE d.lesson_id = $1`
	}

	query += ` ORDER BY d."position" ASC, d.id ASC`

	if lessonID != "" {
		rows, err = s.psql.Query(ctx, query, lessonID)
	} else {
		rows, err = s.psql.Query(ctx, query)
	}
	if err != nil {
		return nil, fmt.Errorf("query dialogues: %w", err)
	}
	defer rows.Close()

	dialogues := make([]models.Dialogue, 0)
	for rows.Next() {
		var dialogue models.Dialogue

		if err := rows.Scan(
			&dialogue.ID,
			&dialogue.Lesson,
			&dialogue.Text,
			&dialogue.ImageSVG,
			&dialogue.Position,
			&dialogue.Updated,
		); err != nil {
			return nil, fmt.Errorf("scan dialogue: %w", err)
		}

		dialogues = append(dialogues, dialogue)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate dialogues: %w", err)
	}

	return dialogues, nil
}

func (s *Storage) SelectDialogue(ctx context.Context, dialogueID string) (models.Dialogue, error) {
	query := `
		SELECT
			d.id,
			COALESCE(d.lesson_id, '') AS lesson_id,
			COALESCE(d.text, '') AS text,
			COALESCE(d.image_svg, '') AS image_svg,
			d."position",
			d.updated
		FROM
			courses.dialogues d
		WHERE
			d.id = $1
	`

	var dialogue models.Dialogue
	err := s.psql.QueryRow(ctx, query, dialogueID).Scan(
		&dialogue.ID,
		&dialogue.Lesson,
		&dialogue.Text,
		&dialogue.ImageSVG,
		&dialogue.Position,
		&dialogue.Updated,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return models.Dialogue{}, fmt.Errorf("dialogue with id %s not found: %w", dialogueID, pgx.ErrNoRows)
		}
		return models.Dialogue{}, fmt.Errorf("select dialogue: %w", err)
	}

	return dialogue, nil
}

func (s *Storage) InsertDialogue(ctx context.Context, dialogue models.Dialogue) (models.Dialogue, error) {
	query := `
		INSERT INTO courses.dialogues (
			id, lesson_id, text, image_svg, "position"
		)
		VALUES (
			COALESCE(NULLIF($1::text, ''), gen_random_uuid()::text),
			NULLIF($2::text, ''),
			$3,
			$4,
			$5
		)
		RETURNING
			id,
			COALESCE(lesson_id, '') AS lesson_id,
			COALESCE(text, '') AS text,
			COALESCE(image_svg, '') AS image_svg,
			"position",
			updated
	`

	var created models.Dialogue
	err := s.psql.QueryRow(
		ctx,
		query,
		dialogue.ID,
		dialogue.Lesson,
		dialogue.Text,
		dialogue.ImageSVG,
		dialogue.Position,
	).Scan(
		&created.ID,
		&created.Lesson,
		&created.Text,
		&created.ImageSVG,
		&created.Position,
		&created.Updated,
	)
	if err != nil {
		return models.Dialogue{}, fmt.Errorf("insert dialogue: %w", err)
	}

	return created, nil
}

func (s *Storage) UpdateDialogue(ctx context.Context, dialogue models.Dialogue) (models.Dialogue, error) {
	query := `
		UPDATE courses.dialogues
		SET lesson_id = NULLIF($1::text, ''),
			text = $2,
			image_svg = $3,
			"position" = $4,
			updated = CURRENT_TIMESTAMP
		WHERE id = $5
		RETURNING
			id,
			COALESCE(lesson_id, '') AS lesson_id,
			COALESCE(text, '') AS text,
			COALESCE(image_svg, '') AS image_svg,
			"position",
			updated
	`

	var updated models.Dialogue
	err := s.psql.QueryRow(
		ctx,
		query,
		dialogue.Lesson,
		dialogue.Text,
		dialogue.ImageSVG,
		dialogue.Position,
		dialogue.ID,
	).Scan(
		&updated.ID,
		&updated.Lesson,
		&updated.Text,
		&updated.ImageSVG,
		&updated.Position,
		&updated.Updated,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return models.Dialogue{}, fmt.Errorf("dialogue with id %s not found: %w", dialogue.ID, pgx.ErrNoRows)
		}
		return models.Dialogue{}, fmt.Errorf("update dialogue: %w", err)
	}

	return updated, nil
}

func (s *Storage) DeleteDialogue(ctx context.Context, dialogueID string) error {
	result, err := s.psql.Exec(ctx, `DELETE FROM courses.dialogues WHERE id = $1`, dialogueID)
	if err != nil {
		return fmt.Errorf("delete dialogue: %w", err)
	}

	if result.RowsAffected() == 0 {
		return pgx.ErrNoRows
	}

	return nil
}
