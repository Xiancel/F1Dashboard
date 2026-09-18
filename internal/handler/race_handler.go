package handler

import (
	"F1Dashboard/internal/api"

	"github.com/go-chi/chi/v5"
)

type RaceHandler struct {
	client *api.Client
}

func (h *RaceHandler) RegisterRoutes(r chi.Router) {
	r.Group(func(r chi.Router) {
		r.Get("/races", h.GetRaces)
		r.Get("/race", h.GetNextRace)
	})
}
