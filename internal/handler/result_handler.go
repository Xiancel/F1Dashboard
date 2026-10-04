package handler

import (
	"F1Dashboard/internal/api"
	"F1Dashboard/internal/handler/pages"
	"html/template"
	"net/http"

	"github.com/go-chi/chi/v5"
)

type ResultHandler struct {
	client    *api.Client
	templates *template.Template
}

func (h *ResultHandler) RegisterRoutes(r chi.Router) {
	r.Group(func(r chi.Router) {
		r.Get("/raceResult/{id}", h.GetRaceResult)
	})
}

func (h *ResultHandler) GetRaceResult(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")

	race, err := h.client.GetRaceResult(id)
	if err != nil {
		http.Error(w, "failed to get race result", http.StatusInternalServerError)
		return
	}

	data := pages.RaceResultPage{
		Race: race,
	}

	err = h.templates.ExecuteTemplate(w, " ", data)
	if err != nil {
		http.Error(w, "failed execute template", http.StatusInternalServerError)
		return
	}
}
