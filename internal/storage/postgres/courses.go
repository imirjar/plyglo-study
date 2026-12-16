package postgres

import (
	"context"
	"errors"
	"fmt"

	models "github.com/imirjar/polyglo-study/internal/domain"
	"github.com/jackc/pgx/v5"
)

func (s *Storage) SelectCourses(ctx context.Context) ([]models.Course, error) {
	query := `
		SELECT
			c.id,
			c.name,
			c.description,
			c.updated,
			c.logo_path,
			c.is_published
		FROM
			courses.courses c
		ORDER BY
			c.name;
	`

	rows, err := s.psql.Query(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("query courses: %w", err)
	}
	defer rows.Close()

	var courses []models.Course
	for rows.Next() {
		var course models.Course

		if err := rows.Scan(
			&course.ID,
			&course.Name,
			&course.Description,
			&course.Updated,
			&course.LogoPath,
			&course.IsPublished,
		); err != nil {
			return nil, fmt.Errorf("scan course: %w", err)
		}

		courses = append(courses, course)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate courses: %w", err)
	}

	return courses, nil
}

func (s *Storage) SelectCourse(ctx context.Context, courseID string) (models.Course, error) {
	query := `
		SELECT
			c.id,
			c.name,
			c.description,
			c.updated,
			c.logo_path,
			c.is_published
		FROM
			courses.courses c
		WHERE
			c.id = $1
	`

	var course models.Course
	err := s.psql.QueryRow(ctx, query, courseID).Scan(
		&course.ID,
		&course.Name,
		&course.Description,
		&course.Updated,
		&course.LogoPath,
		&course.IsPublished,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return models.Course{}, fmt.Errorf("course with id %s not found: %w", courseID, pgx.ErrNoRows)
		}
		return models.Course{}, fmt.Errorf("select course: %w", err)
	}

	return course, nil
}

func (s *Storage) InsertCourse(ctx context.Context, course models.Course) (models.Course, error) {
	query := `
		INSERT INTO courses.courses (id, name, description, logo_path)
		VALUES (
			COALESCE(NULLIF($1::text, ''), gen_random_uuid()::text),
			$2,
			$3,
			$4
		)
		RETURNING id, name, description, updated, logo_path, is_published
	`

	var createdCourse models.Course
	err := s.psql.QueryRow(
		ctx,
		query,
		course.ID,
		course.Name,
		course.Description,
		course.LogoPath,
	).Scan(
		&createdCourse.ID,
		&createdCourse.Name,
		&createdCourse.Description,
		&createdCourse.Updated,
		&createdCourse.LogoPath,
		&createdCourse.IsPublished,
	)
	if err != nil {
		return models.Course{}, fmt.Errorf("insert course: %w", err)
	}

	return createdCourse, nil
}

func (s *Storage) UpdateCourse(ctx context.Context, course models.Course) (models.Course, error) {
	query := `
		UPDATE courses.courses
		SET name = $1,
			description = $2,
			logo_path = $3,
			is_published = $4,
			updated = CURRENT_TIMESTAMP
		WHERE id = $5
		RETURNING id, name, description, updated, logo_path, is_published
	`

	var updatedCourse models.Course
	err := s.psql.QueryRow(
		ctx,
		query,
		course.Name,
		course.Description,
		course.LogoPath,
		course.IsPublished,
		course.ID,
	).Scan(
		&updatedCourse.ID,
		&updatedCourse.Name,
		&updatedCourse.Description,
		&updatedCourse.Updated,
		&updatedCourse.LogoPath,
		&updatedCourse.IsPublished,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return models.Course{}, fmt.Errorf("course with id %s not found", course.ID)
		}
		return models.Course{}, fmt.Errorf("update course: %w", err)
	}

	return updatedCourse, nil
}

func (s *Storage) DeleteCourse(ctx context.Context, courseID string) error {
	result, err := s.psql.Exec(ctx, `DELETE FROM courses.courses WHERE id = $1`, courseID)
	if err != nil {
		return fmt.Errorf("delete course: %w", err)
	}

	if result.RowsAffected() == 0 {
		return pgx.ErrNoRows
	}

	return nil
}
