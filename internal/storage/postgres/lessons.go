package postgres

import (
	"context"
	"errors"
	"fmt"

	models "github.com/imirjar/polyglo-study/internal/domain"
	"github.com/jackc/pgx/v5"
)

func (s *Storage) SelectLessons(ctx context.Context, chapterID string) ([]models.Lesson, error) {
	var rows pgx.Rows
	var err error

	query := `
		SELECT
			l.id,
			COALESCE(l.chapter_id, '') AS chapter_id,
			l.title,
			COALESCE(l.text, '') AS text,
			l."position",
			l.updated
		FROM
			courses.lessons l
	`

	if chapterID != "" {
		query += ` WHERE l.chapter_id = $1`
	}

	query += ` ORDER BY l."position" ASC`

	if chapterID != "" {
		rows, err = s.psql.Query(ctx, query, chapterID)
	} else {
		rows, err = s.psql.Query(ctx, query)
	}
	if err != nil {
		return nil, fmt.Errorf("query lessons: %w", err)
	}
	defer rows.Close()

	var lessons []models.Lesson
	for rows.Next() {
		var lesson models.Lesson

		if err := rows.Scan(
			&lesson.ID,
			&lesson.Chapter,
			&lesson.Title,
			&lesson.Text,
			&lesson.Position,
			&lesson.Updated,
		); err != nil {
			return nil, fmt.Errorf("scan lesson: %w", err)
		}

		lessons = append(lessons, lesson)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate lessons: %w", err)
	}

	return lessons, nil
}

func (s *Storage) SelectLesson(ctx context.Context, lessonID string) (models.Lesson, error) {
	query := `
		SELECT
			l.id,
			COALESCE(l.chapter_id, '') AS chapter_id,
			l.title,
			COALESCE(l.text, '') AS text,
			l."position",
			l.updated
		FROM
			courses.lessons l
		WHERE
			l.id = $1
	`

	var lesson models.Lesson
	err := s.psql.QueryRow(ctx, query, lessonID).Scan(
		&lesson.ID,
		&lesson.Chapter,
		&lesson.Title,
		&lesson.Text,
		&lesson.Position,
		&lesson.Updated,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return models.Lesson{}, fmt.Errorf("lesson with id %s not found: %w", lessonID, pgx.ErrNoRows)
		}
		return models.Lesson{}, fmt.Errorf("select lesson: %w", err)
	}

	return lesson, nil
}

func (s *Storage) InsertLesson(ctx context.Context, lesson models.Lesson) (models.Lesson, error) {
	query := `
		INSERT INTO courses.lessons (
			id, chapter_id, title, text, "position"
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
			COALESCE(chapter_id, '') AS chapter_id,
			title,
			COALESCE(text, '') AS text,
			"position",
			updated
	`

	var createdLesson models.Lesson
	err := s.psql.QueryRow(
		ctx,
		query,
		lesson.ID,
		lesson.Chapter,
		lesson.Title,
		lesson.Text,
		lesson.Position,
	).Scan(
		&createdLesson.ID,
		&createdLesson.Chapter,
		&createdLesson.Title,
		&createdLesson.Text,
		&createdLesson.Position,
		&createdLesson.Updated,
	)
	if err != nil {
		return models.Lesson{}, fmt.Errorf("insert lesson: %w", err)
	}

	return createdLesson, nil
}

func (s *Storage) UpdateLesson(ctx context.Context, lesson models.Lesson) (models.Lesson, error) {
	query := `
		UPDATE courses.lessons
		SET chapter_id = NULLIF($1::text, ''),
			title = $2,
			text = $3,
			"position" = $4,
			updated = CURRENT_TIMESTAMP
		WHERE id = $5
		RETURNING
			id,
			COALESCE(chapter_id, '') AS chapter_id,
			title,
			COALESCE(text, '') AS text,
			"position",
			updated
	`

	var updatedLesson models.Lesson
	err := s.psql.QueryRow(
		ctx,
		query,
		lesson.Chapter,
		lesson.Title,
		lesson.Text,
		lesson.Position,
		lesson.ID,
	).Scan(
		&updatedLesson.ID,
		&updatedLesson.Chapter,
		&updatedLesson.Title,
		&updatedLesson.Text,
		&updatedLesson.Position,
		&updatedLesson.Updated,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return models.Lesson{}, fmt.Errorf("lesson with id %s not found: %w", lesson.ID, pgx.ErrNoRows)
		}
		return models.Lesson{}, fmt.Errorf("update lesson: %w", err)
	}

	return updatedLesson, nil
}

func (s *Storage) DeleteLesson(ctx context.Context, lessonID string) error {
	result, err := s.psql.Exec(ctx, `DELETE FROM courses.lessons WHERE id = $1`, lessonID)
	if err != nil {
		return fmt.Errorf("delete lesson: %w", err)
	}

	if result.RowsAffected() == 0 {
		return pgx.ErrNoRows
	}

	return nil
}
