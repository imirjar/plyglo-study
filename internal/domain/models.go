package models

import (
	"encoding/json"
	"time"
)

type Course struct {
	ID          string    `json:"id"`
	Name        string    `json:"name"`
	Description string    `json:"description"`
	Updated     time.Time `json:"updated"`
	LogoPath    *string   `json:"logo_path,omitempty"`
	IsPublished bool      `json:"is_published,omitempty"`
}

type Chapter struct {
	ID          string    `json:"id"`
	Name        string    `json:"name"`
	Description string    `json:"description"`
	Updated     time.Time `json:"updated"`
	Course      string    `json:"course_id,omitempty"`
	Position    int       `json:"position,omitempty"`
}

type Lesson struct {
	ID            string          `json:"id"`
	Chapter       string          `json:"chapter_id,omitempty"`
	Title         string          `json:"title"`
	Text          string          `json:"text,omitempty"`
	Content       json.RawMessage `json:"content,omitempty" swaggertype:"object"`
	Solutions     json.RawMessage `json:"-" swaggertype:"object"`
	SchemaVersion int             `json:"schema_version,omitempty"`
	Updated       time.Time       `json:"updated"`
	Position      int             `json:"position,omitempty"`
}

// UnmarshalJSON accepts solutions from trusted write requests while the
// json:"-" tag keeps them out of every JSON response.
func (l *Lesson) UnmarshalJSON(data []byte) error {
	type lessonAlias Lesson

	aux := struct {
		*lessonAlias
		Solutions json.RawMessage `json:"solutions"`
	}{
		lessonAlias: (*lessonAlias)(l),
	}

	if err := json.Unmarshal(data, &aux); err != nil {
		return err
	}

	l.Solutions = aux.Solutions
	return nil
}
