package importer

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"

	models "github.com/imirjar/polyglo-study/internal/domain"
	"gopkg.in/yaml.v3"
)

var supportedTypes = map[string]struct{}{
	"single_choice":   {},
	"multiple_choice": {},
	"true_false":      {},
}

// LessonSpec is the authoring format for a lesson's exercises.
type LessonSpec struct {
	LessonID  string     `yaml:"lesson_id"`
	Title     string     `yaml:"title"`
	Exercises []Exercise `yaml:"exercises"`
}

type Exercise struct {
	ID          string   `yaml:"id"`
	Type        string   `yaml:"type"`
	Prompt      string   `yaml:"prompt"`
	Options     []Option `yaml:"options"`
	Correct     []string `yaml:"correct"`
	Explanation string   `yaml:"explanation,omitempty"`
}

type Option struct {
	ID   string `yaml:"id"`
	Text string `yaml:"text"`
}

// PublicContent is stored in lessons.content and returned to clients.
type PublicContent struct {
	Exercises []PublicExercise `json:"exercises"`
}

type PublicExercise struct {
	ID          string         `json:"id"`
	Type        string         `json:"type"`
	Prompt      string         `json:"prompt"`
	Options     []PublicOption `json:"options"`
	Explanation string         `json:"explanation,omitempty"`
}

type PublicOption struct {
	ID   string `json:"id"`
	Text string `json:"text"`
}

func Load(path string) (*LessonSpec, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read exercises %s: %w", path, err)
	}

	var spec LessonSpec
	if err := yaml.Unmarshal(data, &spec); err != nil {
		return nil, fmt.Errorf("parse exercises %s: %w", path, err)
	}

	if err := spec.Validate(); err != nil {
		return nil, fmt.Errorf("validate exercises %s: %w", path, err)
	}

	return &spec, nil
}

func (s *LessonSpec) Validate() error {
	if strings.TrimSpace(s.Title) == "" {
		return fmt.Errorf("title is required")
	}
	if len(s.Exercises) == 0 {
		return fmt.Errorf("at least one exercise is required")
	}

	exerciseIDs := make(map[string]struct{}, len(s.Exercises))
	for i, exercise := range s.Exercises {
		where := fmt.Sprintf("exercise %d", i+1)

		if strings.TrimSpace(exercise.ID) == "" {
			return fmt.Errorf("%s: id is required", where)
		}
		if _, ok := exerciseIDs[exercise.ID]; ok {
			return fmt.Errorf("%s: duplicate id %q", where, exercise.ID)
		}
		exerciseIDs[exercise.ID] = struct{}{}

		if _, ok := supportedTypes[exercise.Type]; !ok {
			return fmt.Errorf("%s (%s): unsupported type %q", where, exercise.ID, exercise.Type)
		}
		if strings.TrimSpace(exercise.Prompt) == "" {
			return fmt.Errorf("%s (%s): prompt is required", where, exercise.ID)
		}
		if len(exercise.Options) == 0 {
			return fmt.Errorf("%s (%s): options are required", where, exercise.ID)
		}

		optionIDs := make(map[string]struct{}, len(exercise.Options))
		for j, option := range exercise.Options {
			if strings.TrimSpace(option.ID) == "" {
				return fmt.Errorf("%s (%s): option %d id is required", where, exercise.ID, j+1)
			}
			if _, ok := optionIDs[option.ID]; ok {
				return fmt.Errorf("%s (%s): duplicate option id %q", where, exercise.ID, option.ID)
			}
			if strings.TrimSpace(option.Text) == "" {
				return fmt.Errorf("%s (%s): option %s text is required", where, exercise.ID, option.ID)
			}
			optionIDs[option.ID] = struct{}{}
		}

		if len(exercise.Correct) == 0 {
			return fmt.Errorf("%s (%s): correct answer is required", where, exercise.ID)
		}

		correctIDs := make(map[string]struct{}, len(exercise.Correct))
		for _, correct := range exercise.Correct {
			if _, ok := optionIDs[correct]; !ok {
				return fmt.Errorf("%s (%s): correct option %q does not exist", where, exercise.ID, correct)
			}
			if _, ok := correctIDs[correct]; ok {
				return fmt.Errorf("%s (%s): duplicate correct option %q", where, exercise.ID, correct)
			}
			correctIDs[correct] = struct{}{}
		}

		if (exercise.Type == "single_choice" || exercise.Type == "true_false") && len(correctIDs) != 1 {
			return fmt.Errorf("%s (%s): %s requires exactly one correct option", where, exercise.ID, exercise.Type)
		}
	}

	return nil
}

// Build splits the authoring spec into public content and private solutions.
func (s *LessonSpec) Build() (json.RawMessage, json.RawMessage, error) {
	if err := s.Validate(); err != nil {
		return nil, nil, err
	}

	content := PublicContent{
		Exercises: make([]PublicExercise, 0, len(s.Exercises)),
	}
	solutions := make(models.ExerciseSolutions, len(s.Exercises))

	for _, exercise := range s.Exercises {
		publicExercise := PublicExercise{
			ID:          exercise.ID,
			Type:        exercise.Type,
			Prompt:      exercise.Prompt,
			Explanation: exercise.Explanation,
			Options:     make([]PublicOption, 0, len(exercise.Options)),
		}

		for _, option := range exercise.Options {
			publicExercise.Options = append(publicExercise.Options, PublicOption{
				ID:   option.ID,
				Text: option.Text,
			})
		}

		content.Exercises = append(content.Exercises, publicExercise)
		solutions[exercise.ID] = models.ExerciseSolution{
			Type:    exercise.Type,
			Correct: exercise.Correct,
		}
	}

	contentJSON, err := json.Marshal(content)
	if err != nil {
		return nil, nil, fmt.Errorf("marshal content: %w", err)
	}

	solutionsJSON, err := json.Marshal(solutions)
	if err != nil {
		return nil, nil, fmt.Errorf("marshal solutions: %w", err)
	}

	return contentJSON, solutionsJSON, nil
}
