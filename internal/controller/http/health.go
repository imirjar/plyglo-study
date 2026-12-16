package controller

import (
	"net/http"
	"time"

	"github.com/alexliesenfeld/health"
)

func (srv *HttpServer) HealthHandler() http.HandlerFunc {
	h := health.NewChecker(
		health.WithTimeout(5*time.Second),
		health.WithCheck(health.Check{
			Name:    "postgres",
			Timeout: 2 * time.Second,
			Check:   srv.Service.Health,
		}),
	)

	return health.NewHandler(h)
}
