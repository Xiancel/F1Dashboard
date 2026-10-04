package handler

import (
	"F1Dashboard/internal/api"
	"F1Dashboard/internal/handler/pages"
	"html/template"
	"net/http"

	"github.com/go-chi/chi/v5"
)

type ConstructorHandler struct {
	client    *api.Client
	templates *template.Template
}

func (h *ConstructorHandler) RegisterRoutes(r chi.Router) {
	r.Group(func(r chi.Router) {
		r.Get("/constructors", h.GetConstructorStandings)
	})
}

func (h *ConstructorHandler) GetConstructorStandings(w http.ResponseWriter, r *http.Request) {
	constructor, err := h.client.GetConstructorStandings("current")
	if err != nil {
		http.Error(w, "failed to get constructor standings", http.StatusInternalServerError)
		return
	}

	data := pages.ConstructorStandingPage{
		Constructor: constructor,
	}

	err = h.templates.ExecuteTemplate(w, " ", data)
	if err != nil {
		http.Error(w, "failed to execute constructor standings", http.StatusInternalServerError)
		return
	}
}
