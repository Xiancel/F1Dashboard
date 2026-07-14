package models

import "time"

type Race struct {
	Round     int
	GrandPrix string
	Country   string
	Circuit   string
	RaceDate  time.Time
}
