package models

import "time"

type Course struct {
	ID          string    `json:"id"`
	Name        string    `json:"name"`
	Description string    `json:"description"`
	Updated     time.Time `json:"updated"`
	LogoPath    *string   `json:"logo_path,omitempty"`
	IsPublished bool      `json:"is_published,omitempty"`
}

// Lesson belongs to a course and groups its dialogues and exercises.
// List endpoints return lessons without nested content; GET /lessons/{id}
// includes ordered dialogues and exercises.
type Lesson struct {
	ID          string     `json:"id"`
	Course      string     `json:"course_id,omitempty"`
	Title       string     `json:"title"`
	Description string     `json:"description"`
	Updated     time.Time  `json:"updated"`
	Position    int        `json:"position,omitempty"`
	Dialogs     []Dialogue `json:"dialogs,omitempty"`
	Exercises   []Exercise `json:"exercises,omitempty"`
}
