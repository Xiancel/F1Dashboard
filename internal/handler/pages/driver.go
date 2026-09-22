package pages

import "F1Dashboard/internal/models"

type DriverStandingPage struct {
	Drivers []models.Driver
}

type DriverInfoPage struct {
	Driver models.DriverInfo
}

type DriverCareerStatsPage struct {
	Driver models.DriverCareerStats
}
