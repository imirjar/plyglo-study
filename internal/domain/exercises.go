package models

// ExerciseSolution describes how a single exercise is checked.
// It is stored in lessons.solutions and never serialized to API clients.
type ExerciseSolution struct {
	Type    string   `json:"type"`
	Correct []string `json:"correct"`
}

// ExerciseSolutions maps exercise_id to its checking rules.
type ExerciseSolutions map[string]ExerciseSolution

// ExerciseCheckResult is returned for every checked exercise.
type ExerciseCheckResult struct {
	ExerciseID string   `json:"exercise_id"`
	Correct    bool     `json:"correct"`
	Selected   []string `json:"selected,omitempty"`
}
