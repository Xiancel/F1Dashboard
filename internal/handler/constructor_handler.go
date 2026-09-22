package handler

import (
	"F1Dashboard/internal/api"

	"github.com/go-chi/chi/v5"
)

type ConstructorHandler struct {
	client *api.Client
}

func (h *ConstructorHandler) RegisterRoutes(r chi.Router) {
	r.Group(func(r chi.Router) {
		r.Get("/constructors", h.GetConstructorStandings)
	})
}
