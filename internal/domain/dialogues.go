package models

import "time"

// Dialogue is a visual-novel step inside a lesson.
type Dialogue struct {
	ID       string    `json:"id"`
	Lesson   string    `json:"lesson_id,omitempty"`
	Text     string    `json:"text"`
	ImageSVG string    `json:"image_svg,omitempty"`
	Position int       `json:"position,omitempty"`
	Updated  time.Time `json:"updated"`
}
