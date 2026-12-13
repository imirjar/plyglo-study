package postgres

import (
	"context"
	"errors"
	"fmt"

	models "github.com/imirjar/polyglo-study/internal/domain"
	"github.com/jackc/pgx/v5"
)

func (s *Storage) SelectChapters(ctx context.Context, courseID string) ([]models.Chapter, error) {
	var rows pgx.Rows
	var err error

	query := `
		SELECT
			c.id,
			c.name,
			c.description,
			c.course_id,
			c."position",
			c.updated
		FROM
			courses.chapters c
	`

	if courseID != "" {
		query += ` WHERE c.course_id = $1`
	}

	query += ` ORDER BY c."position" ASC`

	if courseID != "" {
		rows, err = s.psql.Query(ctx, query, courseID)
	} else {
		rows, err = s.psql.Query(ctx, query)
	}
	if err != nil {
		return nil, fmt.Errorf("query chapters: %w", err)
	}
	defer rows.Close()

	var chapters []models.Chapter
	for rows.Next() {
		var chapter models.Chapter

		if err := rows.Scan(
			&chapter.ID,
			&chapter.Name,
			&chapter.Description,
			&chapter.Course,
			&chapter.Position,
			&chapter.Updated,
		); err != nil {
			return nil, fmt.Errorf("scan chapter: %w", err)
		}

		chapters = append(chapters, chapter)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate chapters: %w", err)
	}

	return chapters, nil
}

func (s *Storage) SelectChapter(ctx context.Context, chapterID string) (models.Chapter, error) {
	query := `
		SELECT
			c.id,
			c.name,
			c.description,
			c.course_id,
			c."position",
			c.updated
		FROM
			courses.chapters c
		WHERE
			c.id = $1
	`

	var chapter models.Chapter
	err := s.psql.QueryRow(ctx, query, chapterID).Scan(
		&chapter.ID,
		&chapter.Name,
		&chapter.Description,
		&chapter.Course,
		&chapter.Position,
		&chapter.Updated,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return models.Chapter{}, fmt.Errorf("chapter with id %s not found: %w", chapterID, pgx.ErrNoRows)
		}
		return models.Chapter{}, fmt.Errorf("select chapter: %w", err)
	}

	return chapter, nil
}

func (s *Storage) InsertChapter(ctx context.Context, chapter models.Chapter) (models.Chapter, error) {
	query := `
		INSERT INTO courses.chapters (id, course_id, name, description, "position")
		VALUES (
			COALESCE(NULLIF($1::text, ''), gen_random_uuid()::text),
			$2,
			$3,
			$4,
			$5
		)
		RETURNING id, name, description, course_id, "position", updated
	`

	var createdChapter models.Chapter
	err := s.psql.QueryRow(
		ctx,
		query,
		chapter.ID,
		chapter.Course,
		chapter.Name,
		chapter.Description,
		chapter.Position,
	).Scan(
		&createdChapter.ID,
		&createdChapter.Name,
		&createdChapter.Description,
		&createdChapter.Course,
		&createdChapter.Position,
		&createdChapter.Updated,
	)
	if err != nil {
		return models.Chapter{}, fmt.Errorf("insert chapter: %w", err)
	}

	return createdChapter, nil
}

func (s *Storage) UpdateChapter(ctx context.Context, chapter models.Chapter) (models.Chapter, error) {
	query := `
		UPDATE courses.chapters
		SET name = $1,
			description = $2,
			"position" = $3,
			course_id = $4,
			updated = CURRENT_TIMESTAMP
		WHERE id = $5
		RETURNING id, name, description, course_id, "position", updated
	`

	var updatedChapter models.Chapter
	err := s.psql.QueryRow(
		ctx,
		query,
		chapter.Name,
		chapter.Description,
		chapter.Position,
		chapter.Course,
		chapter.ID,
	).Scan(
		&updatedChapter.ID,
		&updatedChapter.Name,
		&updatedChapter.Description,
		&updatedChapter.Course,
		&updatedChapter.Position,
		&updatedChapter.Updated,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return models.Chapter{}, fmt.Errorf("chapter with id %s not found", chapter.ID)
		}
		return models.Chapter{}, fmt.Errorf("update chapter: %w", err)
	}

	return updatedChapter, nil
}

func (s *Storage) DeleteChapter(ctx context.Context, chapterID string) error {
	result, err := s.psql.Exec(ctx, `DELETE FROM courses.chapters WHERE id = $1`, chapterID)
	if err != nil {
		return fmt.Errorf("delete chapter: %w", err)
	}

	if result.RowsAffected() == 0 {
		return pgx.ErrNoRows
	}

	return nil
}
