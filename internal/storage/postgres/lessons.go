package postgres

import (
	"context"
	"errors"
	"fmt"

	models "github.com/imirjar/polyglo-study/internal/domain"
	"github.com/jackc/pgx/v5"
)

func (s *Storage) SelectLessons(ctx context.Context, courseID string) ([]models.Lesson, error) {
	var rows pgx.Rows
	var err error

	query := `
		SELECT
			l.id,
			l.course_id,
			l.title,
			l.description,
			l."position",
			l.updated
		FROM
			courses.lessons l
	`

	if courseID != "" {
		query += ` WHERE l.course_id = $1`
	}

	query += ` ORDER BY l."position" ASC, l.id ASC`

	if courseID != "" {
		rows, err = s.psql.Query(ctx, query, courseID)
	} else {
		rows, err = s.psql.Query(ctx, query)
	}
	if err != nil {
		return nil, fmt.Errorf("query lessons: %w", err)
	}
	defer rows.Close()

	lessons := make([]models.Lesson, 0)
	for rows.Next() {
		var lesson models.Lesson

		if err := rows.Scan(
			&lesson.ID,
			&lesson.Course,
			&lesson.Title,
			&lesson.Description,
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
			l.course_id,
			l.title,
			l.description,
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
		&lesson.Course,
		&lesson.Title,
		&lesson.Description,
		&lesson.Position,
		&lesson.Updated,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return models.Lesson{}, fmt.Errorf("lesson with id %s not found: %w", lessonID, pgx.ErrNoRows)
		}
		return models.Lesson{}, fmt.Errorf("select lesson: %w", err)
	}

	dialogues, err := s.SelectDialogues(ctx, lessonID)
	if err != nil {
		return models.Lesson{}, fmt.Errorf("select lesson dialogues: %w", err)
	}
	exercises, err := s.SelectExercises(ctx, lessonID)
	if err != nil {
		return models.Lesson{}, fmt.Errorf("select lesson exercises: %w", err)
	}

	lesson.Dialogs = dialogues
	lesson.Exercises = exercises

	return lesson, nil
}

func (s *Storage) InsertLesson(ctx context.Context, lesson models.Lesson) (models.Lesson, error) {
	query := `
		INSERT INTO courses.lessons (id, course_id, title, description, "position")
		VALUES (
			COALESCE(NULLIF($1::text, ''), gen_random_uuid()::text),
			$2,
			$3,
			$4,
			$5
		)
		RETURNING id, course_id, title, description, "position", updated
	`

	var created models.Lesson
	err := s.psql.QueryRow(
		ctx,
		query,
		lesson.ID,
		lesson.Course,
		lesson.Title,
		lesson.Description,
		lesson.Position,
	).Scan(
		&created.ID,
		&created.Course,
		&created.Title,
		&created.Description,
		&created.Position,
		&created.Updated,
	)
	if err != nil {
		return models.Lesson{}, fmt.Errorf("insert lesson: %w", err)
	}

	return created, nil
}

func (s *Storage) UpdateLesson(ctx context.Context, lesson models.Lesson) (models.Lesson, error) {
	query := `
		UPDATE courses.lessons
		SET course_id = $1,
			title = $2,
			description = $3,
			"position" = $4,
			updated = CURRENT_TIMESTAMP
		WHERE id = $5
		RETURNING id, course_id, title, description, "position", updated
	`

	var updated models.Lesson
	err := s.psql.QueryRow(
		ctx,
		query,
		lesson.Course,
		lesson.Title,
		lesson.Description,
		lesson.Position,
		lesson.ID,
	).Scan(
		&updated.ID,
		&updated.Course,
		&updated.Title,
		&updated.Description,
		&updated.Position,
		&updated.Updated,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return models.Lesson{}, fmt.Errorf("lesson with id %s not found: %w", lesson.ID, pgx.ErrNoRows)
		}
		return models.Lesson{}, fmt.Errorf("update lesson: %w", err)
	}

	return updated, nil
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
