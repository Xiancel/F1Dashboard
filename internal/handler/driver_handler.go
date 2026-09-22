package handler

import (
	"F1Dashboard/internal/api"
	"F1Dashboard/internal/handler/pages"
	"html/template"
	"net/http"

	"github.com/go-chi/chi/v5"
)

type DriverHandler struct {
	client    *api.Client
	templates *template.Template
}

func (h *DriverHandler) RegisterRoutes(r chi.Router) {
	r.Group(func(r chi.Router) {
		r.Get("/drivers", h.GetDriverStanding)
		r.Get("/driver/{id}", h.GetDriverInfo)
		r.Get("/driver-stats/{id}", h.GetDriverCareer)
	})
}

func (h *DriverHandler) GetDriverStanding(w http.ResponseWriter, r *http.Request) {
	drivers, err := h.client.GetDriverStandings("current")
	if err != nil {
		http.Error(w, "failed to get drivers standing", http.StatusInternalServerError)
		return
	}

	data := pages.DriverStandingPage{
		Drivers: drivers,
	}

	err = h.templates.ExecuteTemplate(w, " ", data)
	if err != nil {
		http.Error(w, "failed render page", http.StatusInternalServerError)
		return
	}
}
func (h *DriverHandler) GetDriverInfo(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")

	driver, err := h.client.GetDriverInfo(id)
	if err != nil {
		http.Error(w, "failed to get driver info", http.StatusInternalServerError)
		return
	}

	data := pages.DriverInfoPage{
		Driver: driver,
	}

	err = h.templates.ExecuteTemplate(w, " ", data)
	if err != nil {
		http.Error(w, "failed render page", http.StatusInternalServerError)
		return
	}
}
func (h *DriverHandler) GetDriverCareer(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")

	driver, err := h.client.GetDriverCareerStats(id)
	if err != nil {
		http.Error(w, "failed to get driver info", http.StatusInternalServerError)
		return
	}

	data := pages.DriverCareerStatsPage{
		Driver: driver,
	}

	err = h.templates.ExecuteTemplate(w, " ", data)
	if err != nil {
		http.Error(w, "failed render page", http.StatusInternalServerError)
		return
	}
}
