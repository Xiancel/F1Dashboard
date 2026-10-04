package pages

import "F1Dashboard/internal/models"

type RacesPage struct {
	Race []models.Race
}

type NextRacePage struct {
	Race models.Race
}
