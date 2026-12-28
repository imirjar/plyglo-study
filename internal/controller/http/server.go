package controller

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"net/url"
	"strings"

	"github.com/gorilla/mux"
	_ "github.com/imirjar/polyglo-study/docs"
	models "github.com/imirjar/polyglo-study/internal/domain"
	"github.com/rs/cors"
	httpSwagger "github.com/swaggo/http-swagger"
)

// @title Language course API
// @version 1.0
// @description API for the educational platform

// @contact.name Artem Zadorov
// @contact.email azadorov1234@gmail.com

// @license.name MIT
// @license.url https://opensource.org/licenses/MIT

// @BasePath /
type HttpServer struct {
	Port    string
	server  *http.Server
	Service Service
}

// New creates a new HTTP server instance
func New(opts ...func(*HttpServer)) *HttpServer {
	server := &HttpServer{}

	for _, opt := range opts {
		opt(server)
	}
	return server
}

// Run starts the HTTP server and configures all routes
func (srv *HttpServer) Run() error {
	return srv.server.ListenAndServe()
}

func (srv *HttpServer) Stop(ctx context.Context) error {
	log.Println("Stopping HTTP server...")
	return srv.server.Shutdown(ctx)
}

// Service defines the interface for business logic operations.
// All methods handle CRUD operations for courses, lessons, dialogues, and exercises.
type Service interface {
	// Course operations
	ReadCourses(context.Context) ([]models.Course, error)
	CreateCourse(context.Context, models.Course) (models.Course, error)
	UpdateCourse(context.Context, models.Course) (models.Course, error)
	ReadCourse(context.Context, string) (models.Course, error)
	DeleteCourse(context.Context, string) error

	// Lesson operations
	ReadLessons(context.Context, string) ([]models.Lesson, error)
	CreateLesson(context.Context, models.Lesson) (models.Lesson, error)
	UpdateLesson(context.Context, models.Lesson) (models.Lesson, error)
	ReadLesson(context.Context, string) (models.Lesson, error)
	DeleteLesson(context.Context, string) error

	// Dialogue operations
	ReadDialogues(context.Context, string) ([]models.Dialogue, error)
	CreateDialogue(context.Context, models.Dialogue) (models.Dialogue, error)
	UpdateDialogue(context.Context, models.Dialogue) (models.Dialogue, error)
	ReadDialogue(context.Context, string) (models.Dialogue, error)
	DeleteDialogue(context.Context, string) error

	// Exercise operations
	ReadExercises(context.Context, string) ([]models.Exercise, error)
	CreateExercise(context.Context, models.Exercise) (models.Exercise, error)
	UpdateExercise(context.Context, models.Exercise) (models.Exercise, error)
	ReadExercise(context.Context, string) (models.Exercise, error)
	DeleteExercise(context.Context, string) error

	// CheckExercise checks answers for a single exercise.
	CheckExercise(context.Context, string, []string) (models.ExerciseCheckResponse, error)

	Health(ctx context.Context) error
}

// ErrorResponse represents an error message returned to the client
type ErrorResponse struct {
	Error string `json:"error" example:"error description"`
	Code  int    `json:"code,omitempty" example:"400"`
}

func WithService(service Service) func(*HttpServer) {
	return func(s *HttpServer) {
		s.Service = service
	}
}

func WithServer(port string) func(*HttpServer) {
	return func(srv *HttpServer) {
		router := mux.NewRouter()

		// Course routes
		router.Handle("/courses", srv.CoursesHandler()).Methods("GET", "POST")
		router.Handle("/courses/{course_id}", srv.CourseHandler()).Methods("GET", "PUT", "DELETE")

		// Lesson routes
		router.Handle("/lessons", srv.LessonsHandler()).Methods("GET", "POST")
		router.Handle("/lessons/{lesson_id}", srv.LessonHandler()).Methods("GET", "PUT", "DELETE")

		// Dialogue routes
		router.Handle("/dialogues", srv.DialoguesHandler()).Methods("GET", "POST")
		router.Handle("/dialogues/{dialogue_id}", srv.DialogueHandler()).Methods("GET", "PUT", "DELETE")

		// Exercise routes
		router.Handle("/exercises", srv.ExercisesHandler()).Methods("GET", "POST")
		router.Handle("/exercises/{exercise_id}", srv.ExerciseHandler()).Methods("GET", "PUT", "DELETE")
		router.Handle("/exercises/{exercise_id}/check", srv.ExerciseCheckHandler()).Methods("POST")

		// Swagger documentation endpoint
		router.PathPrefix("/swagger/").Handler(httpSwagger.WrapHandler)
		router.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
			http.Redirect(w, r, "/swagger/index.html", http.StatusFound)
		}).Methods("GET")

		router.Handle("/health", srv.HealthHandler())

		// Настройка CORS
		c := cors.New(cors.Options{
			AllowOriginFunc: func(origin string) bool {
				// Пустой Origin — не браузерный запрос (curl, Postman, мобильные клиенты).
				// Такие запросы CORS не касается, но раз уж функция вызвана — разрешаем.
				if origin == "" {
					return true
				}

				u, err := url.Parse(origin)
				if err != nil {
					return false
				}

				// Любой localhost / 127.0.0.1 / ::1 на любом порту
				switch u.Hostname() {
				case "localhost", "127.0.0.1", "::1":
					return true
				}

				// Прод-домены
				return origin == "https://study.plyglo.com" || origin == "https://dashboard.plyglo.com"
			},
			AllowedMethods:   []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
			AllowedHeaders:   []string{"Content-Type", "Authorization"},
			AllowCredentials: true,
			MaxAge:           300,
		})

		addr := port
		if !strings.HasPrefix(addr, ":") {
			addr = fmt.Sprintf(":%s", addr)
		}

		srv.server = &http.Server{
			Addr:    addr,
			Handler: c.Handler(router),
		}
	}
}
