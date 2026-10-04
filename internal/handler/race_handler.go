package handler

import (
	"F1Dashboard/internal/api"
	"F1Dashboard/internal/handler/pages"
	"html/template"
	"net/http"

	"github.com/go-chi/chi/v5"
)

type RaceHandler struct {
	client    *api.Client
	templates *template.Template
}

func (h *RaceHandler) RegisterRoutes(r chi.Router) {
	r.Group(func(r chi.Router) {
		r.Get("/races", h.GetRaces)
		r.Get("/race", h.GetNextRace)
	})
}

func (h *RaceHandler) GetRaces(w http.ResponseWriter, r *http.Request) {
	races, err := h.client.GetRaces("current")
	if err != nil {
		http.Error(w, "failed to get races", http.StatusInternalServerError)
		return
	}

	data := pages.RacesPage{
		Race: races,
	}

	err = h.templates.ExecuteTemplate(w, "", data)
	if err != nil {
		http.Error(w, "failed to execute template", http.StatusInternalServerError)
		return
	}

}

func (h *RaceHandler) GetNextRace(w http.ResponseWriter, r *http.Request) {
	race, err := h.client.GetNextRace()
	if err != nil {
		http.Error(w, "failed to get next race", http.StatusInternalServerError)
		return
	}
	data := pages.NextRacePage{
		Race: race,
	}
	err = h.templates.ExecuteTemplate(w, "", data)
	if err != nil {
		http.Error(w, "failed to execute template", http.StatusInternalServerError)
		return
	}
}
