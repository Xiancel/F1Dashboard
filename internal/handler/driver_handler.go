package handler

import (
	"F1Dashboard/internal/api"

	"github.com/go-chi/chi/v5"
)

type DriverHandler struct {
	client *api.Client
}

func (h *DriverHandler) RegisterRoutes(r chi.Router) {
	r.Group(func(r chi.Router) {
		r.Get("/drivers", h.GetDriverStanding)
		r.Get("/driver/{id}", h.GetDriverInfo)
		r.Get("/driver-stats/{id}", h.GetDriverCareer)
	})
}
