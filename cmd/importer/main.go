package main

import (
	"context"
	"errors"
	"flag"
	"log"
	"os"
	"time"

	models "github.com/imirjar/polyglo-study/internal/domain"
	"github.com/imirjar/polyglo-study/internal/importer"
	"github.com/imirjar/polyglo-study/internal/storage/postgres"
	"github.com/jackc/pgx/v5"
)

func main() {
	var (
		dbConn = flag.String("db", os.Getenv("DB_CONN"), "PostgreSQL connection string (default: DB_CONN)")

		mdPath        = flag.String("md", "", "path to lesson markdown")
		exercisesPath = flag.String("exercises", "", "path to lesson exercises yaml")

		courseID        = flag.String("course-id", "", "course id")
		courseTitle     = flag.String("course-title", "", "course title (default: course id)")
		chapterID       = flag.String("chapter-id", "", "chapter id")
		chapterTitle    = flag.String("chapter-title", "", "chapter title (default: chapter id)")
		chapterPosition = flag.Int("chapter-position", 1, "chapter position")
		lessonID        = flag.String("lesson-id", "", "lesson id (default: lesson_id from yaml)")
		lessonTitle     = flag.String("lesson-title", "", "lesson title (default: title from yaml)")
		lessonPosition  = flag.Int("lesson-position", 1, "lesson position")
		dryRun          = flag.Bool("dry-run", false, "validate files and exit without touching the database")
	)

	flag.Parse()

	if *mdPath == "" {
		log.Fatal("-md is required")
	}
	if *exercisesPath == "" {
		log.Fatal("-exercises is required")
	}
	if *courseID == "" {
		log.Fatal("-course-id is required")
	}
	if *chapterID == "" {
		log.Fatal("-chapter-id is required")
	}

	spec, err := importer.Load(*exercisesPath)
	if err != nil {
		log.Fatal(err)
	}

	content, solutions, err := spec.Build()
	if err != nil {
		log.Fatal(err)
	}

	text, err := os.ReadFile(*mdPath)
	if err != nil {
		log.Fatalf("read markdown %s: %v", *mdPath, err)
	}

	if *lessonID == "" {
		*lessonID = spec.LessonID
	}
	if *lessonID == "" {
		log.Fatal("-lesson-id is required (or lesson_id in yaml)")
	}
	if *lessonTitle == "" {
		*lessonTitle = spec.Title
	}
	if *courseTitle == "" {
		*courseTitle = *courseID
	}
	if *chapterTitle == "" {
		*chapterTitle = *chapterID
	}

	if *dryRun {
		log.Printf("validated lesson %s (%d exercises, %d markdown bytes)", *lessonID, len(spec.Exercises), len(text))
		return
	}

	if *dbConn == "" {
		log.Fatal("DB_CONN or -db is required")
	}

	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()

	storage := postgres.New(*dbConn)
	if err := storage.Conn(ctx); err != nil {
		log.Fatalf("connect storage: %v", err)
	}
	defer func() {
		if err := storage.Close(context.Background()); err != nil {
			log.Printf("close storage: %v", err)
		}
	}()

	if err := ensureCourse(ctx, storage, *courseID, *courseTitle); err != nil {
		log.Fatalf("ensure course: %v", err)
	}
	if err := ensureChapter(ctx, storage, *chapterID, *courseID, *chapterTitle, *chapterPosition); err != nil {
		log.Fatalf("ensure chapter: %v", err)
	}

	lesson := models.Lesson{
		ID:            *lessonID,
		Chapter:       *chapterID,
		Title:         *lessonTitle,
		Text:          string(text),
		Content:       content,
		Solutions:     solutions,
		SchemaVersion: 1,
		Position:      *lessonPosition,
	}

	if err := upsertLesson(ctx, storage, lesson); err != nil {
		log.Fatalf("upsert lesson: %v", err)
	}

	log.Printf("imported lesson %s (%d exercises)", lesson.ID, len(spec.Exercises))
}

func ensureCourse(ctx context.Context, storage *postgres.Storage, id, title string) error {
	_, err := storage.SelectCourse(ctx, id)
	if err == nil {
		return nil
	}
	if !errors.Is(err, pgx.ErrNoRows) {
		return err
	}

	_, err = storage.InsertCourse(ctx, models.Course{
		ID:          id,
		Name:        title,
		IsPublished: true,
	})
	return err
}

func ensureChapter(ctx context.Context, storage *postgres.Storage, id, courseID, title string, position int) error {
	_, err := storage.SelectChapter(ctx, id)
	if err == nil {
		return nil
	}
	if !errors.Is(err, pgx.ErrNoRows) {
		return err
	}

	_, err = storage.InsertChapter(ctx, models.Chapter{
		ID:       id,
		Course:   courseID,
		Name:     title,
		Position: position,
	})
	return err
}

func upsertLesson(ctx context.Context, storage *postgres.Storage, lesson models.Lesson) error {
	_, err := storage.SelectLesson(ctx, lesson.ID)
	switch {
	case err == nil:
		_, err = storage.UpdateLesson(ctx, lesson)
		return err
	case errors.Is(err, pgx.ErrNoRows):
		_, err = storage.InsertLesson(ctx, lesson)
		return err
	default:
		return err
	}
}
