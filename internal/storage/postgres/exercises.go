package postgres

import (
	"context"
	"errors"
	"fmt"

	models "github.com/imirjar/polyglo-study/internal/domain"
	"github.com/jackc/pgx/v5"
)

func (s *Storage) SelectExercises(ctx context.Context, lessonID string) ([]models.Exercise, error) {
	var rows pgx.Rows
	var err error

	query := `
		SELECT
			e.id,
			COALESCE(e.lesson_id, '') AS lesson_id,
			e.data,
			e."position",
			e.updated
		FROM
			courses.exercises e
	`

	if lessonID != "" {
		query += ` WHERE e.lesson_id = $1`
	}

	query += ` ORDER BY e."position" ASC`

	if lessonID != "" {
		rows, err = s.psql.Query(ctx, query, lessonID)
	} else {
		rows, err = s.psql.Query(ctx, query)
	}
	if err != nil {
		return nil, fmt.Errorf("query exercises: %w", err)
	}
	defer rows.Close()

	exercises := make([]models.Exercise, 0)
	for rows.Next() {
		var exercise models.Exercise

		if err := rows.Scan(
			&exercise.ID,
			&exercise.Lesson,
			&exercise.Data,
			&exercise.Position,
			&exercise.Updated,
		); err != nil {
			return nil, fmt.Errorf("scan exercise: %w", err)
		}

		exercises = append(exercises, exercise)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate exercises: %w", err)
	}

	return exercises, nil
}

func (s *Storage) SelectExercise(ctx context.Context, exerciseID string) (models.Exercise, error) {
	query := `
		SELECT
			e.id,
			COALESCE(e.lesson_id, '') AS lesson_id,
			e.data,
			e."position",
			e.updated
		FROM
			courses.exercises e
		WHERE
			e.id = $1
	`

	var exercise models.Exercise
	err := s.psql.QueryRow(ctx, query, exerciseID).Scan(
		&exercise.ID,
		&exercise.Lesson,
		&exercise.Data,
		&exercise.Position,
		&exercise.Updated,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return models.Exercise{}, fmt.Errorf("exercise with id %s not found: %w", exerciseID, pgx.ErrNoRows)
		}
		return models.Exercise{}, fmt.Errorf("select exercise: %w", err)
	}

	return exercise, nil
}

func (s *Storage) SelectExerciseWithAnswers(ctx context.Context, exerciseID string) (models.Exercise, error) {
	query := `
		SELECT
			e.id,
			COALESCE(e.lesson_id, '') AS lesson_id,
			e.data,
			e.answers,
			e."position",
			e.updated
		FROM
			courses.exercises e
		WHERE
			e.id = $1
	`

	var exercise models.Exercise
	err := s.psql.QueryRow(ctx, query, exerciseID).Scan(
		&exercise.ID,
		&exercise.Lesson,
		&exercise.Data,
		&exercise.Answers,
		&exercise.Position,
		&exercise.Updated,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return models.Exercise{}, fmt.Errorf("exercise with id %s not found: %w", exerciseID, pgx.ErrNoRows)
		}
		return models.Exercise{}, fmt.Errorf("select exercise: %w", err)
	}

	return exercise, nil
}

func (s *Storage) InsertExercise(ctx context.Context, exercise models.Exercise) (models.Exercise, error) {
	query := `
		INSERT INTO courses.exercises (
			id, lesson_id, "position", data, answers
		)
		VALUES (
			COALESCE(NULLIF($1::text, ''), gen_random_uuid()::text),
			$2,
			$3,
			$4,
			$5
		)
		RETURNING
			id,
			COALESCE(lesson_id, '') AS lesson_id,
			data,
			answers,
			"position",
			updated
	`

	var created models.Exercise
	err := s.psql.QueryRow(
		ctx,
		query,
		exercise.ID,
		exercise.Lesson,
		exercise.Position,
		exercise.Data,
		exercise.Answers,
	).Scan(
		&created.ID,
		&created.Lesson,
		&created.Data,
		&created.Answers,
		&created.Position,
		&created.Updated,
	)
	if err != nil {
		return models.Exercise{}, fmt.Errorf("insert exercise: %w", err)
	}

	return created, nil
}

func (s *Storage) UpdateExercise(ctx context.Context, exercise models.Exercise) (models.Exercise, error) {
	query := `
		UPDATE courses.exercises
		SET lesson_id = $1,
			"position" = $2,
			data = $3,
			answers = $4,
			updated = CURRENT_TIMESTAMP
		WHERE id = $5
		RETURNING
			id,
			COALESCE(lesson_id, '') AS lesson_id,
			data,
			answers,
			"position",
			updated
	`

	var updated models.Exercise
	err := s.psql.QueryRow(
		ctx,
		query,
		exercise.Lesson,
		exercise.Position,
		exercise.Data,
		exercise.Answers,
		exercise.ID,
	).Scan(
		&updated.ID,
		&updated.Lesson,
		&updated.Data,
		&updated.Answers,
		&updated.Position,
		&updated.Updated,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return models.Exercise{}, fmt.Errorf("exercise with id %s not found: %w", exercise.ID, pgx.ErrNoRows)
		}
		return models.Exercise{}, fmt.Errorf("update exercise: %w", err)
	}

	return updated, nil
}

func (s *Storage) DeleteExercise(ctx context.Context, exerciseID string) error {
	result, err := s.psql.Exec(ctx, `DELETE FROM courses.exercises WHERE id = $1`, exerciseID)
	if err != nil {
		return fmt.Errorf("delete exercise: %w", err)
	}

	if result.RowsAffected() == 0 {
		return pgx.ErrNoRows
	}

	return nil
}
