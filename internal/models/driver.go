package models

import "time"

type Driver struct {
	Position int
	Name     string
	Team     string
	Points   float64
}

type DriverInfo struct {
	ID          string
	Number      int
	Code        string
	Name        string
	DateOfBirth time.Time
	Nationality string
}

type DriverCareerStats struct {
	Name        string
	Wins        int
	SecondPlace int
	ThirdPlace  int
	Podiums     int
}
