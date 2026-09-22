package handler

import (
	"F1Dashboard/internal/api"

	"github.com/go-chi/chi/v5"
)

type ResultHandler struct {
	client *api.Client
}

func (h *ResultHandler) RegisterRoutes(r chi.Router) {
	r.Group(func(r chi.Router) {
		r.Get("/raceResult/{id}", h.GetRaceResult)
	})
}
